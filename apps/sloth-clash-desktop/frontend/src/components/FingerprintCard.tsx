import { useTranslation } from 'react-i18next'

import type { main } from '../api/models'
import { useFingerprintStatus } from '../hooks/queries/useFingerprintStatus'

/**
 * What the generic client-fingerprint names of a profile send (core patch
 * 0047, docs/fingerprints.md). The lines below the choice are the running
 * core's own answer, so they lag behind a change until the reload is through.
 */
export function FingerprintCard({
  prefs,
  onCommit,
}: {
  prefs: main.FingerprintSettings
  onCommit: (policy: string) => void
}) {
  const { t } = useTranslation()
  const policy = prefs.policy || 'modern'
  const status = useFingerprintStatus(policy)
  const names = (status?.names ?? []).filter((n) =>
    ['auto', 'chrome', 'firefox'].includes(n.name),
  )
  return (
    <div className="homeCard settingsCardCompact">
      <h3 className="homeCardTitle">
        <span className="settingsCardIcon" aria-hidden>
          🧬
        </span>
        {t('settings.fingerprint.title')}
      </h3>
      <label className="field">
        <span className="fieldLab">{t('settings.fingerprint.policy')}</span>
        <select
          className="selectModern"
          value={policy}
          onChange={(e) => onCommit(e.target.value)}
        >
          <option value="modern">{t('settings.fingerprint.modern')}</option>
          <option value="compatibility">
            {t('settings.fingerprint.compatibility')}
          </option>
        </select>
      </label>
      {names.map((n) => (
        <div className="statusRow" key={n.name}>
          <span className="monoTight">{n.name}</span>
          <strong>
            {n.client} {n.version}
            {n.mlkem ? ' · ML-KEM' : ''}
          </strong>
        </div>
      ))}
      {status && !status.supported ? (
        <p className="muted settingsMicroHint">
          {t('settings.fingerprint.unsupported')}
        </p>
      ) : null}
      <p className="muted settingsMicroHint">
        {t('settings.fingerprint.hint')}
      </p>
    </div>
  )
}
