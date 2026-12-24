import { useTranslation } from 'react-i18next'

import type { main } from '../api/models'

function failedAt(start: string | undefined): string {
  const d = new Date(start ?? '')
  return Number.isNaN(d.getTime()) ? '—' : d.toLocaleTimeString()
}

function matches(c: main.FailedConnection, q: string): boolean {
  if (!q) return true
  const m = c.metadata
  return [
    m?.host,
    m?.destinationIP,
    m?.process,
    c.rule,
    c.rulePayload,
    c.error,
    ...(c.chains ?? []),
  ]
    .join(' ')
    .toLowerCase()
    .includes(q)
}

/** The Failed view of the Connections screen: when, where, through what, why. */
export function FailedConnections({
  overview,
  search,
}: {
  overview: main.FailedConnectionsOverview | null
  search: string
}) {
  const { t } = useTranslation()
  const q = search.trim().toLowerCase()
  const rows = (overview?.connections ?? []).filter((c) => matches(c, q))
  if (overview?.lastError)
    return <p className="error tight">{overview.lastError}</p>
  if (rows.length === 0)
    return <p className="muted">{t('ui.connections.failedEmpty')}</p>
  return (
    <div className="rulesTableWrap rulesTableWrapFull">
      <table className="rulesTable">
        <thead>
          <tr>
            <th>{t('ui.connections.time')}</th>
            <th>{t('ui.connections.host')}</th>
            <th>{t('ui.connections.process')}</th>
            <th>{t('ui.connections.rule')}</th>
            <th>{t('ui.connections.node')}</th>
            <th>{t('ui.connections.reason')}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((c) => {
            const m = c.metadata
            const chains = c.chains ?? []
            return (
              <tr key={c.id}>
                <td className="monoTight" title={c.start}>
                  {failedAt(c.start)}
                </td>
                <td className="rulesPayload">
                  {m?.host || m?.destinationIP || '—'}
                  {m?.destinationPort ? `:${m.destinationPort}` : ''}
                  {m?.network ? ` (${m.network})` : ''}
                </td>
                <td>{m?.process || '—'}</td>
                <td className="rulesPayload">
                  {c.rulePayload || c.rule || '—'}
                </td>
                <td title={[...chains].reverse().join(' → ')}>
                  {chains[0] || t('ui.connections.direct')}
                </td>
                <td className="rulesPayload" title={c.error}>
                  {c.error}
                </td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}
