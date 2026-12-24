import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { FailedConnections } from '../components/FailedConnections'
import { FlagMark } from '../components/FlagMark'
import type { ConnectionsView } from '../hooks/useConnectionsView'
import { formatBytesSmart } from '../utils/format'
import {
  extractNodeFlagIso,
  proxyNodeLabelBesideFlag,
} from '../utils/proxyNames'

// mihomo orders `chains` from the exit node (index 0) outward to the entry
// group. The exit node — what the user actually connected THROUGH — is chains[0].
function exitNode(chains: string[] | undefined): string {
  return chains && chains.length > 0 ? chains[0] : ''
}

// Full path read entry-group → … → exit node, for the hover tooltip.
function chainPath(chains: string[] | undefined): string {
  if (!chains || chains.length === 0) return ''
  return [...chains].reverse().join(' → ')
}

export function ConnectionsPage({
  view,
  onCloseAll,
  onClose,
  onClearFailed,
}: {
  // Snapshot + search (useConnectionsView, owned by App so the search
  // survives leaving the screen).
  view: ConnectionsView
  onCloseAll: () => void
  /** Close the given connections (a row's ✕, or "close shown"). */
  onClose: (ids: string[]) => void
  onClearFailed: () => void
}) {
  const { overview, filtered, busy, search, onSearchChange, onRefresh } = view
  const { t } = useTranslation()
  const [tab, setTab] = useState<'active' | 'failed'>('active')
  // The tab exists only for a core that keeps the list (patch 0048).
  const showFailed = tab === 'failed' && view.failed?.supported === true
  const searching = search.trim() !== ''
  const totalCount = (overview?.connections ?? []).length
  return (
    <div className="panel rulesPanel">
      <div className="rulesPanelHead">
        <h2 className="rulesPanelTitle">{t('ui.connections.title')}</h2>
        <div className="row">
          <button
            type="button"
            className="btn ghost"
            disabled={busy}
            onClick={onRefresh}
          >
            {busy
              ? t('ui.connections.refreshing')
              : t('ui.connections.refresh')}
          </button>
          {!showFailed &&
          searching &&
          filtered.length > 0 &&
          filtered.length < totalCount ? (
            <button
              type="button"
              className="btn"
              onClick={() => onClose(filtered.map((c) => c.id))}
            >
              {t('ui.connections.closeShown', { count: filtered.length })}
            </button>
          ) : null}
          {showFailed ? (
            <button
              type="button"
              className="btn"
              disabled={!view.failed?.connections?.length}
              onClick={onClearFailed}
            >
              {t('ui.connections.clearFailed')}
            </button>
          ) : (
            <button type="button" className="btn" onClick={onCloseAll}>
              {t('ui.connections.closeAll')}
            </button>
          )}
        </div>
      </div>
      {view.failed?.supported ? (
        <div className="row" role="tablist">
          {(['active', 'failed'] as const).map((id) => (
            <button
              key={id}
              type="button"
              role="tab"
              aria-selected={tab === id}
              className={tab === id ? 'btn btnCompact' : 'btn ghost btnCompact'}
              onClick={() => setTab(id)}
            >
              {id === 'active'
                ? t('ui.connections.active')
                : t('ui.connections.failed', {
                    total: view.failed?.connections?.length ?? 0,
                  })}
            </button>
          ))}
        </div>
      ) : null}
      {overview?.lastError ? (
        <p className="error tight">{overview.lastError}</p>
      ) : null}
      <div className="rulesSummaryRow">
        <span className="rulesSummaryChip">
          {t('ui.connections.upload')}:{' '}
          {formatBytesSmart(Number(overview?.uploadTotal ?? 0))}
        </span>
        <span className="rulesSummaryChip">
          {t('ui.connections.download')}:{' '}
          {formatBytesSmart(Number(overview?.downloadTotal ?? 0))}
        </span>
        <span className="rulesSummaryChip">
          {t('ui.connections.total')}: {filtered.length}/{totalCount}
        </span>
      </div>
      <input
        className="input rulesFilterSearch"
        value={search}
        onChange={(e) => onSearchChange(e.target.value)}
        placeholder={t('ui.connections.searchPlaceholder')}
      />
      {showFailed ? (
        <FailedConnections overview={view.failed} search={search} />
      ) : (
        <div className="rulesTableWrap rulesTableWrapFull">
          <table className="rulesTable">
            <thead>
              <tr>
                <th>ID</th>
                <th>{t('ui.connections.host')}</th>
                <th>{t('ui.connections.process')}</th>
                <th>{t('ui.connections.rule')}</th>
                <th>{t('ui.connections.node')}</th>
                <th>{t('ui.connections.traffic')}</th>
                <th aria-label={t('ui.connections.close')} />
              </tr>
            </thead>
            <tbody>
              {filtered.map((c) => {
                const meta = c.metadata ?? {}
                return (
                  <tr key={c.id}>
                    <td className="monoTight">{String(c.id).slice(0, 8)}</td>
                    <td className="rulesPayload">
                      {meta.host || meta.destinationIP || '—'}
                      {meta.destinationPort ? `:${meta.destinationPort}` : ''}
                    </td>
                    <td>{meta.process || '—'}</td>
                    <td className="rulesPayload">
                      {c.rulePayload || c.rule || '—'}
                    </td>
                    <td>
                      {exitNode(c.chains) ? (
                        <span
                          className="connNodeChip"
                          title={chainPath(c.chains)}
                        >
                          <FlagMark
                            iso2={extractNodeFlagIso(exitNode(c.chains))}
                            width={16}
                            height={12}
                          />
                          <span className="connNodeLabel">
                            {proxyNodeLabelBesideFlag(exitNode(c.chains))}
                          </span>
                        </span>
                      ) : (
                        <span className="connNodeDirect">
                          {t('ui.connections.direct')}
                        </span>
                      )}
                    </td>
                    <td>
                      ↑ {formatBytesSmart(Number(c.upload ?? 0))} / ↓{' '}
                      {formatBytesSmart(Number(c.download ?? 0))}
                    </td>
                    <td className="connCloseCell">
                      <button
                        type="button"
                        className="connCloseBtn"
                        title={t('ui.connections.close')}
                        aria-label={t('ui.connections.close')}
                        onClick={() => onClose([c.id])}
                      >
                        ✕
                      </button>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}
