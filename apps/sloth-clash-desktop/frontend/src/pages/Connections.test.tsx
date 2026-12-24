import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { useConnectionsView } from '../hooks/useConnectionsView'
import { connectionsOverview } from '../test/fixtures'
import { renderWithProviders } from '../test/render'
import { wailsApp } from '../test/wailsMock'

import { ConnectionsPage } from './Connections'

const CONN_COUNT = 5_000

// The Connections wiring from App.tsx: the real useConnectionsView.
function ConnectionsScreen() {
  const view = useConnectionsView(true)
  return (
    <ConnectionsPage
      view={view}
      onCloseAll={() => void view.closeAll()}
      onClose={(ids) => void view.closeByIds(ids)}
      onClearFailed={() => void view.clearFailed()}
    />
  )
}

function bodyRows(container: HTMLElement) {
  return container.querySelectorAll<HTMLTableRowElement>('tbody > tr')
}

// Text queries scoped to the summary chips: screen-wide getByText walks every
// cell of a 20k-row table.
function summary(container: HTMLElement) {
  const row = container.querySelector<HTMLElement>('.rulesSummaryRow')
  if (!row) throw new Error('summary row not rendered')
  return within(row)
}

// Compare plain numbers: a failing toHaveLength on a 20k-node NodeList
// pretty-prints every node on each waitFor retry and stalls the run.
function rowCount(container: HTMLElement): number {
  return bodyRows(container).length
}

function cellTexts(row: HTMLTableRowElement | undefined): string[] {
  return [...(row?.cells ?? [])].map((c) => c.textContent ?? '')
}

describe('ConnectionsPage with a large connection list', () => {
  it('renders every connection, counts and search', async () => {
    const fetch = wailsApp.stub('FetchConnectionsOverview', () =>
      connectionsOverview(CONN_COUNT),
    )
    const { container } = renderWithProviders(<ConnectionsScreen />)

    await waitFor(() => expect(rowCount(container)).toBe(CONN_COUNT))
    // The overview polls every 3.5s; a slow runner can render 5k rows past
    // one interval, so only require that the snapshot was fetched.
    expect(fetch).toHaveBeenCalled()
    expect(
      summary(container).getByText(`Total: ${CONN_COUNT}/${CONN_COUNT}`),
    ).toBeVisible()

    const rows = bodyRows(container)
    // [id, host, process, rule, node, traffic]; index 0 is DIRECT (no chain).
    expect(cellTexts(rows[0]).slice(0, 5)).toEqual([
      '00000000',
      'site-0.example.com:443',
      'chrome.exe',
      'private',
      'Direct',
    ])
    const last = cellTexts(rows[CONN_COUNT - 1])
    expect(last.slice(0, 4)).toEqual([
      String(CONN_COUNT - 1).padStart(8, '0'),
      `site-${CONN_COUNT - 1}.example.com:443`,
      'discord.exe',
      `site-${CONN_COUNT - 1}.example.com`,
    ])
    // The id cell shows the first 8 chars; each row must render its own id.
    const ids = new Set([...rows].map((r) => r.cells[0]?.textContent))
    expect(ids.size).toBe(CONN_COUNT)
    // Exit node is chains[0]; the tooltip reads entry group -> exit node.
    const chip = rows[CONN_COUNT - 1]?.querySelector('.connNodeChip')
    expect(chip).toHaveAttribute('title', 'Proxy → 🇩🇪 Germany 01')
    expect(chip).toHaveTextContent('Germany 01')

    const searchBox = screen.getByPlaceholderText(
      'Search host / process / rule',
    )
    fireEvent.change(searchBox, { target: { value: 'DISCORD.exe' } })
    await waitFor(() => expect(rowCount(container)).toBe(CONN_COUNT / 2))
    expect(
      summary(container).getByText(`Total: ${CONN_COUNT / 2}/${CONN_COUNT}`),
    ).toBeVisible()

    fireEvent.change(searchBox, { target: { value: 'site-4999.example' } })
    await waitFor(() => expect(rowCount(container)).toBe(1))

    fireEvent.change(searchBox, { target: { value: '' } })
    await waitFor(() => expect(rowCount(container)).toBe(CONN_COUNT))
  }, 60_000)

  it('closes all connections and refetches the snapshot', async () => {
    const fetch = wailsApp.stub('FetchConnectionsOverview', () =>
      connectionsOverview(3),
    )
    const closeAll = wailsApp.stub('CloseAllConnections', () => undefined)
    const { container } = renderWithProviders(<ConnectionsScreen />)
    await waitFor(() => expect(rowCount(container)).toBe(3))

    const fetchesBeforeClose = fetch.mock.calls.length
    fireEvent.click(screen.getByRole('button', { name: 'Close all' }))
    await waitFor(() =>
      expect(fetch.mock.calls.length).toBeGreaterThan(fetchesBeforeClose),
    )
    expect(closeAll).toHaveBeenCalledTimes(1)
  })

  it('closes a single connection from its row', async () => {
    const fetch = wailsApp.stub('FetchConnectionsOverview', () =>
      connectionsOverview(3),
    )
    const close = wailsApp.stub('CloseConnections', () => 1)
    const closeAll = wailsApp.stub('CloseAllConnections', () => undefined)
    const { container } = renderWithProviders(<ConnectionsScreen />)
    await waitFor(() => expect(rowCount(container)).toBe(3))
    const ids = (connectionsOverview(3).connections ?? []).map((c) => c.id)

    const fetchesBeforeClose = fetch.mock.calls.length
    const row = bodyRows(container)[1]
    if (!row) throw new Error('row 1 not rendered')
    fireEvent.click(
      within(row).getByRole('button', { name: 'Close connection' }),
    )
    await waitFor(() =>
      expect(fetch.mock.calls.length).toBeGreaterThan(fetchesBeforeClose),
    )
    expect(close).toHaveBeenCalledWith([ids[1]])
    expect(closeAll).not.toHaveBeenCalled()
  })

  it('closes only the connections matching the search', async () => {
    wailsApp.stub('FetchConnectionsOverview', () => connectionsOverview(4))
    const close = wailsApp.stub('CloseConnections', () => 2)
    const { container } = renderWithProviders(<ConnectionsScreen />)
    await waitFor(() => expect(rowCount(container)).toBe(4))
    // No search -> no "close shown": it would just duplicate "Close all".
    expect(screen.queryByRole('button', { name: /Close shown/ })).toBeNull()

    fireEvent.change(
      screen.getByPlaceholderText('Search host / process / rule'),
      {
        target: { value: 'discord.exe' },
      },
    )
    await waitFor(() => expect(rowCount(container)).toBe(2))
    const shownIds = [...bodyRows(container)].map(
      (r) => r.cells[0]?.textContent ?? '',
    )
    fireEvent.click(screen.getByRole('button', { name: 'Close shown (2)' }))
    await waitFor(() => expect(close).toHaveBeenCalledTimes(1))
    const sent = close.mock.calls[0]?.[0] as string[]
    expect(sent).toHaveLength(2)
    expect(sent.map((id) => id.slice(0, 8))).toEqual(shownIds)
  })
})

describe('ConnectionsPage: failed connections', () => {
  const failed = (host: string, error: string) => ({
    id: host,
    start: '2026-12-24T10:00:00Z',
    metadata: { host, destinationPort: '443', network: 'tcp' },
    chains: ['node-1', 'Group'],
    rule: 'MATCH',
    error,
  })

  it('has no tab when the core keeps no list', async () => {
    wailsApp.stub('FetchConnectionsOverview', () => connectionsOverview(1))
    wailsApp.stub('FetchFailedConnections', () => ({
      supported: false,
      total: 0,
      connections: [],
    }))
    const { container } = renderWithProviders(<ConnectionsScreen />)
    await waitFor(() => expect(rowCount(container)).toBe(1))
    expect(screen.queryByRole('tab')).toBeNull()
  })

  it('shows when, where, through what and why, and clears', async () => {
    let rows = [
      failed('a.example', 'dial timeout'),
      failed('b.example', 'connection refused'),
    ]
    wailsApp.stub('FetchConnectionsOverview', () => connectionsOverview(1))
    wailsApp.stub('FetchFailedConnections', () => ({
      supported: true,
      total: rows.length,
      connections: rows,
    }))
    const clear = wailsApp.stub('ClearFailedConnections', () => {
      rows = []
    })
    const { container } = renderWithProviders(<ConnectionsScreen />)
    fireEvent.click(await screen.findByRole('tab', { name: 'Failed (2)' }))
    await waitFor(() => expect(rowCount(container)).toBe(2))
    expect(cellTexts(bodyRows(container)[0]).slice(1)).toEqual([
      'a.example:443 (tcp)',
      '—',
      'MATCH',
      'node-1',
      'dial timeout',
    ])
    fireEvent.change(
      screen.getByPlaceholderText('Search host / process / rule'),
      { target: { value: 'refused' } },
    )
    await waitFor(() => expect(rowCount(container)).toBe(1))

    fireEvent.click(screen.getByRole('button', { name: 'Clear list' }))
    await screen.findByText('No failed connections.')
    expect(clear).toHaveBeenCalledTimes(1)
  })
})
