import { useMemo, useState } from 'react'

import type { main } from '../api/models'
import type { ConnectionsOverview } from '../types/app'

import { useConnectionsOverview } from './queries/useConnectionsOverview'
import { useFailedConnections } from './queries/useFailedConnections'

export type ConnectionRow = NonNullable<
  ConnectionsOverview['connections']
>[number]

/** Case-insensitive search over id, host, destination IP, process and rule. */
export function filterConnections(
  rows: ConnectionRow[],
  search: string,
): ConnectionRow[] {
  const q = search.trim().toLowerCase()
  if (!q) return rows
  return rows.filter((c) => {
    const meta = c.metadata ?? {}
    const hay =
      `${c.id} ${meta.host ?? ''} ${meta.destinationIP ?? ''} ${meta.process ?? ''} ${c.rule ?? ''} ${c.rulePayload ?? ''}`.toLowerCase()
    return hay.includes(q)
  })
}

export type ConnectionsView = {
  overview: ConnectionsOverview | null
  filtered: ConnectionRow[]
  busy: boolean
  search: string
  onSearchChange: (next: string) => void
  onRefresh: () => void
  closeAll: () => Promise<void>
  /** Close specific connections (one row, or every row matching the search). */
  closeByIds: (ids: string[]) => Promise<void>
  /** Connections that never opened; null until the first answer. */
  failed: main.FailedConnectionsOverview | null
  clearFailed: () => Promise<void>
}

/**
 * The Connections screen: the polled snapshot plus the search filter.
 *
 * Called from App, not from ConnectionsPage: the page unmounts on every
 * screen switch and the search must survive leaving and re-opening it.
 */
export function useConnectionsView(enabled: boolean): ConnectionsView {
  const { overview, busy, refresh, closeAll, closeByIds } =
    useConnectionsOverview(enabled)
  const { failed, clear: clearFailed } = useFailedConnections(enabled)
  const [search, setSearch] = useState('')
  const filtered = useMemo(
    () => filterConnections(overview?.connections ?? [], search),
    [overview?.connections, search],
  )
  return {
    overview,
    filtered,
    busy,
    search,
    onSearchChange: setSearch,
    onRefresh: refresh,
    closeAll,
    closeByIds,
    failed,
    clearFailed,
  }
}
