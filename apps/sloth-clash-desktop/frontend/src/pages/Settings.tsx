import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import type { main } from '../api/models'
import { DesyncSummaryCard } from '../components/DesyncSummaryCard'
import { FingerprintCard } from '../components/FingerprintCard'
import type { SettingsResetMode } from '../components/SettingsResetModal'
import { APP_DOWNLOADS_URL, APP_REPO_URL, APP_TELEGRAM_URL } from '../constants'
import { useCoreBuild } from '../hooks/queries/useCoreBuild'
import type { DesktopPrefs } from '../hooks/useDesktopPrefs'
import type { CompactSettings } from '../types/app'
import {
  STOCK_ACCENTS,
  ensureReadableAccent,
  normalizeHex,
} from '../utils/accent'
import { UI_SCALE_OPTIONS } from '../utils/settings'
import { friendlyErrorMessage } from '../utils/yaml'

export type ThemeMode = 'dark' | 'light' | 'system'
export type Lang = 'en' | 'ru' | 'zh'

// iOS-style sliding switch for boolean settings (scoped to Settings; the Home
// Proxy/TUN selector keeps its own .trafficKnob style).
function SettingsSwitch({
  checked,
  disabled,
  onToggle,
  label,
}: {
  checked: boolean
  disabled?: boolean
  onToggle: () => void
  label: string
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      disabled={disabled}
      className={`settingsSwitch${checked ? ' on' : ''}`}
      onClick={onToggle}
    >
      <span className="settingsSwitchKnob" aria-hidden />
    </button>
  )
}

// "Lock port" row: pins the local mixed-port to a fixed value so external tools
// pointed at 127.0.0.1:<port> keep working across reconnects / subscription
// switches. 0 = auto (random free port each start, the default). The number
// input commits on blur / Enter (not per keystroke) since a change rebinds the
// core. Turning the lock on pins the currently-running port.
function PortLockRow({
  mixedPort,
  runningMixedPort,
  onSetMixedPort,
}: {
  mixedPort: number
  runningMixedPort: number
  onSetMixedPort: (next: number) => void
}) {
  const { t } = useTranslation()
  const locked = mixedPort > 0
  const [draft, setDraft] = useState<string>(locked ? String(mixedPort) : '')

  const commit = () => {
    const v = parseInt(draft, 10)
    if (!Number.isNaN(v) && v >= 1 && v <= 65535) {
      if (v !== mixedPort) onSetMixedPort(v)
    } else {
      setDraft(String(mixedPort)) // revert invalid input to the pinned value
    }
  }

  const toggle = () => {
    if (locked) {
      setDraft('')
      onSetMixedPort(0)
    } else {
      const p =
        runningMixedPort >= 1 && runningMixedPort <= 65535
          ? runningMixedPort
          : 7890
      setDraft(String(p))
      onSetMixedPort(p)
    }
  }

  return (
    <>
      <div className="settingsToggleRow">
        <span>{t('settings.lockPort')}</span>
        <SettingsSwitch
          checked={locked}
          label={t('settings.lockPort')}
          onToggle={toggle}
        />
      </div>
      {locked ? (
        <div className="settingsToggleRow">
          <span className="muted small">{t('settings.lockPortValue')}</span>
          <input
            type="number"
            className="input settingsPortInput"
            min={1}
            max={65535}
            value={draft}
            aria-label={t('settings.lockPortValue')}
            onChange={(e) => setDraft(e.target.value)}
            onBlur={commit}
            onKeyDown={(e) => {
              if (e.key === 'Enter') (e.target as HTMLInputElement).blur()
            }}
          />
        </div>
      ) : null}
    </>
  )
}

// REALITY handshake policy, handed to the core through two config keys (core
// patch series, docs/core-patches.md). Auto lets the core learn per server
// which key share it needs; Always / Never pin it. The client version is what
// Xray's minClientVer / maxClientVer compare against; empty = core default.
// Saving reloads the core config, so new connections use it right away.
function isValidRealityVersion(raw: string): boolean {
  const v = raw.trim()
  if (v === '') return true
  const m = v.match(/^v?(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/)
  return !!m && m.slice(1).every((p) => Number(p) <= 255)
}

function RealityCard({
  prefs,
  onCommit,
}: {
  prefs: main.RealitySettings
  onCommit: (patch: Partial<main.RealitySettings>) => void
}) {
  const { t } = useTranslation()
  const saved = prefs.clientVersion ?? ''
  const [draft, setDraft] = useState<string>(saved)
  // Adjust-during-render (not an effect): a saved value from the backend
  // (normalized, or reset) resyncs the text draft.
  const [lastSaved, setLastSaved] = useState(saved)
  if (saved !== lastSaved) {
    setLastSaved(saved)
    setDraft(saved)
  }
  const invalid = !isValidRealityVersion(draft)
  const commit = () => {
    if (invalid) {
      setDraft(saved) // revert invalid input to the saved value
      return
    }
    if (draft.trim() !== saved) onCommit({ clientVersion: draft.trim() })
  }
  return (
    <div className="homeCard settingsCardCompact">
      <h3 className="homeCardTitle">
        <span className="settingsCardIcon" aria-hidden>
          🔐
        </span>
        {t('settings.reality.title')}
      </h3>
      <label className="field">
        <span className="fieldLab">{t('settings.reality.mlkem')}</span>
        <select
          className="selectModern"
          value={prefs.mlkem || 'auto'}
          onChange={(e) => onCommit({ mlkem: e.target.value })}
        >
          <option value="auto">{t('settings.reality.mlkemAuto')}</option>
          <option value="always">{t('settings.reality.mlkemAlways')}</option>
          <option value="never">{t('settings.reality.mlkemNever')}</option>
        </select>
      </label>
      <div className="settingsToggleRow">
        <span>{t('settings.reality.clientVersion')}</span>
        <input
          type="text"
          className={
            invalid
              ? 'input realityVersionInput invalid'
              : 'input realityVersionInput'
          }
          value={draft}
          placeholder={t('settings.reality.clientVersionPlaceholder')}
          spellCheck={false}
          aria-label={t('settings.reality.clientVersion')}
          aria-invalid={invalid}
          title={
            invalid ? t('settings.reality.clientVersionInvalid') : undefined
          }
          onChange={(e) => setDraft(e.target.value)}
          onBlur={commit}
          onKeyDown={(e) => {
            if (e.key === 'Enter') (e.target as HTMLInputElement).blur()
          }}
        />
      </div>
      <p className="muted settingsMicroHint">{t('settings.reality.hint')}</p>
      <p className="muted settingsMicroHint">
        {t('settings.reality.applyHint')}
      </p>
    </div>
  )
}

// Accent color field: picker + hex input + per-theme applied previews + reset.
// The stored value is the raw user hex; swatches show what actually renders
// after the contrast guard per theme.
function AccentField({
  accent,
  onSetAccent,
}: {
  accent: string | null
  onSetAccent: (hex: string | null) => void
}) {
  const { t } = useTranslation()
  const [draft, setDraft] = useState<string>(accent ?? '')
  // Adjust-during-render (not an effect): external accent changes — e.g. the
  // app-wide settings reset — resync the text draft.
  const [lastAccent, setLastAccent] = useState(accent)
  if (accent !== lastAccent) {
    setLastAccent(accent)
    setDraft(accent ?? '')
  }
  const normalized = normalizeHex(draft)
  const invalid = draft.trim() !== '' && !normalized
  const pickerValue = normalized ?? accent ?? STOCK_ACCENTS.dark
  const darkApplied = ensureReadableAccent(accent ?? STOCK_ACCENTS.dark, 'dark')
  const lightApplied = ensureReadableAccent(
    accent ?? STOCK_ACCENTS.light,
    'light',
  )
  const commit = (raw: string) => {
    setDraft(raw)
    const hex = normalizeHex(raw)
    if (hex) onSetAccent(hex)
  }
  return (
    <label className="field">
      <span className="fieldLab">{t('settings.accent')}</span>
      <div className="accentRow">
        <input
          type="color"
          className="accentPicker"
          value={pickerValue}
          aria-label={t('settings.accent')}
          onChange={(e) => commit(e.target.value)}
        />
        <input
          type="text"
          className={
            invalid ? 'input accentHexInput invalid' : 'input accentHexInput'
          }
          value={draft}
          placeholder={t('settings.accentHexPlaceholder')}
          spellCheck={false}
          aria-invalid={invalid}
          title={invalid ? t('settings.accentInvalid') : undefined}
          onChange={(e) => commit(e.target.value)}
        />
        <span
          className="accentSwatch"
          style={{ background: darkApplied }}
          title={t('settings.accentPreviewDark')}
          aria-hidden
        />
        <span
          className="accentSwatch accentSwatchLight"
          style={{ background: lightApplied }}
          title={t('settings.accentPreviewLight')}
          aria-hidden
        />
        {accent ? (
          <button
            type="button"
            className="btn ghost accentResetBtn"
            onClick={() => {
              onSetAccent(null)
              setDraft('')
            }}
          >
            {t('settings.accentReset')}
          </button>
        ) : null}
      </div>
    </label>
  )
}

export function SettingsPage({
  theme,
  accent,
  onSetAccent,
  lang,
  prefs,
  tunBanner,
  onDismissBanner,
  runningMixedPort,
  state,
  updateSnap,
  error,
  onBrowserOpen,
  onSetTheme,
  onSetLang,
  onInstallService,
  serviceInfo,
  onEnsureTun,
  onShowTunModal,
  onOpenDesync,
  onApplyDefaultAutoUpdate,
  onRefreshAllSubs,
  onExportDiagnostics,
  onClearCache,
  onOpenResetModal,
  onCheckUpdates,
  onApplyUpdate,
  updateProgress,
}: {
  theme: ThemeMode
  lang: Lang
  // Compact settings + backend-owned prefs.json sections (useDesktopPrefs).
  prefs: DesktopPrefs
  tunBanner: string
  onDismissBanner: () => void
  // The port the running core listens on (seeds "lock port").
  runningMixedPort: number
  state: any
  updateSnap: any
  error: string | null
  onBrowserOpen: (url: string) => void
  onSetTheme: (theme: ThemeMode) => void
  // Custom accent: raw #rrggbb or null = built-in; null resets.
  accent: string | null
  onSetAccent: (hex: string | null) => void
  onSetLang: (lang: Lang) => void
  onInstallService: () => void
  serviceInfo: main.ServiceRuntimeInfo | null
  onEnsureTun: () => void
  onShowTunModal: () => void
  /** Opens the Desync modal (the Settings card is only a summary). */
  onOpenDesync: () => void
  onApplyDefaultAutoUpdate: () => void
  onRefreshAllSubs: () => void
  onExportDiagnostics: () => void
  onClearCache: () => void
  onOpenResetModal: (mode: SettingsResetMode) => void
  onCheckUpdates: () => void
  onApplyUpdate: () => void
  updateProgress: { downloaded: number; total: number; pct: number } | null
}) {
  const { t } = useTranslation()
  const coreBuild = useCoreBuild()
  // Prefs fields under the names the cards below were written against.
  const {
    settings,
    settingsBusy,
    trayAvailable,
    trayIconStyle,
    tunPrefs,
    trafficPrefs,
    realityPrefs,
    fingerprintPrefs,
    appUpdateEnabled,
    corpVpnEnabled,
    connectionPrefs,
  } = prefs
  const onSetTrayIconStyle = prefs.commitTrayIconStyle
  const tunStackValue: string = tunPrefs.stack ?? ''
  // Backend-owned (prefs.json): opens the local proxy to the LAN.
  const allowLan = connectionPrefs.allowLan === true
  const onSetAllowLan = (next: boolean) =>
    void prefs.commitConnectionPrefs({ allowLan: next })
  const dnsIpv6 = connectionPrefs.dnsIpv6 !== false
  const onSetDnsIpv6 = (next: boolean) =>
    void prefs.commitConnectionPrefs({ dnsIpv6: next })
  const smartDns = connectionPrefs.smartDns === true
  const onSetSmartDns = (next: boolean) =>
    void prefs.commitConnectionPrefs({ smartDns: next })
  // Fixed mixed-port ("lock port"): 0 = auto/random, 1–65535 = pinned.
  const mixedPort = connectionPrefs.mixedPort ?? 0
  const onSetMixedPort = (next: number) =>
    void prefs.commitConnectionPrefs({ mixedPort: next })
  const onSetReality = (patch: Partial<main.RealitySettings>) =>
    void prefs.commitRealityPrefs(patch)
  const onSetSetting = prefs.setSetting
  // Backend-owned (prefs.json) startup/window toggles — written atomically
  // by Go rather than cached in localStorage.
  const onSetUiPref = prefs.setUiPref
  const onSetLaunchOnStartup = prefs.setLaunchOnStartup
  const onToggleAppUpdate = prefs.toggleAppUpdate
  const onToggleCorpVpn = prefs.toggleCorpVpn
  return (
    <div className="panel settingsPanel">
      <div className="settingsTopBar">
        <h2>{t('settings.title')}</h2>
        <div className="settingsTopActions">
          <button
            type="button"
            className="settingsGithubBtn settingsGithubTopBtn"
            title={t('settings.openGithubRepo')}
            aria-label={t('settings.openGithubRepo')}
            onClick={() => onBrowserOpen(APP_REPO_URL)}
          >
            <svg
              className="settingsGithubSvg"
              viewBox="0 0 24 24"
              width="22"
              height="22"
              aria-hidden
            >
              <path
                fill="currentColor"
                d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"
              />
            </svg>
          </button>
          <button
            type="button"
            className="settingsGithubBtn settingsGithubTopBtn"
            title={t('settings.openTelegram')}
            aria-label={t('settings.openTelegram')}
            onClick={() => onBrowserOpen(APP_TELEGRAM_URL)}
          >
            <svg
              className="settingsGithubSvg"
              viewBox="0 0 24 24"
              width="22"
              height="22"
              aria-hidden
            >
              <path
                fill="currentColor"
                d="M9.78 18.65l.28-4.23 7.68-6.92c.34-.31-.07-.46-.52-.19L7.74 13.3 3.64 12c-.88-.25-.89-.86.2-1.3l15.97-6.16c.73-.33 1.43.18 1.15 1.3l-2.72 12.81c-.19.91-.74 1.13-1.5.71L12.6 16.3l-1.99 1.93c-.23.23-.42.42-.83.42z"
              />
            </svg>
          </button>
        </div>
      </div>
      <p className="muted settingsPanelLead">{t('settings.lead')}</p>

      <div className="settingsGridCompact">
        <div className="settingsCol">
          <div className="homeCard settingsCardCompact">
            <h3 className="homeCardTitle">
              <span className="settingsCardIcon" aria-hidden>
                ⚙️
              </span>
              {t('settings.general')}
            </h3>
            <label className="field">
              <span className="fieldLab">{t('settings.theme')}</span>
              <div className="segPill">
                {(['system', 'dark', 'light'] as const).map((th) => (
                  <button
                    key={th}
                    type="button"
                    className={theme === th ? 'pillOpt active' : 'pillOpt'}
                    onClick={() => onSetTheme(th)}
                  >
                    {th === 'system'
                      ? t('settings.themeSystem')
                      : th === 'dark'
                        ? t('settings.themeDark')
                        : t('settings.themeLight')}
                  </button>
                ))}
              </div>
            </label>
            <AccentField accent={accent} onSetAccent={onSetAccent} />
            <label className="field">
              <span className="fieldLab">{t('settings.language')}</span>
              <select
                className="selectModern"
                value={lang}
                onChange={(e) => onSetLang(e.target.value as Lang)}
              >
                <option value="en">English</option>
                <option value="ru">Русский</option>
                <option value="zh">简体中文</option>
              </select>
            </label>
            <label className="field">
              <span className="fieldLab">{t('settings.uiScale')}</span>
              <select
                className="selectModern"
                value={String(settings.uiScale)}
                onChange={(e) =>
                  onSetSetting('uiScale', Number(e.target.value))
                }
              >
                {UI_SCALE_OPTIONS.map((s) => (
                  <option key={s} value={String(s)}>
                    {Math.round(s * 100)}%
                  </option>
                ))}
              </select>
            </label>
            {trayAvailable ? (
              <label className="field">
                <span className="fieldLab">{t('settings.trayIcon')}</span>
                <select
                  className="selectModern"
                  value={trayIconStyle}
                  onChange={(e) => onSetTrayIconStyle(e.target.value)}
                >
                  <option value="">{t('settings.trayIconAuto')}</option>
                  <option value="colorful">
                    {t('settings.trayIconColorful')}
                  </option>
                  <option value="mono">{t('settings.trayIconMono')}</option>
                </select>
                <p className="muted settingsMicroHint">
                  {t('settings.trayIconHint')}
                </p>
              </label>
            ) : null}
            <div className="settingsToggleRow">
              <span>{t('settings.startMinimized')}</span>
              <SettingsSwitch
                checked={settings.startMinimized}
                label={t('settings.startMinimized')}
                onToggle={() =>
                  onSetUiPref('startMinimized', !settings.startMinimized)
                }
              />
            </div>
            <div className="settingsToggleRow">
              <span>{t('settings.launchOnStartup')}</span>
              <SettingsSwitch
                checked={settings.launchOnStartup}
                label={t('settings.launchOnStartup')}
                onToggle={() => onSetLaunchOnStartup(!settings.launchOnStartup)}
              />
            </div>
            <div className="settingsToggleRow">
              <span>{t('settings.autoConnectOnStartup')}</span>
              <SettingsSwitch
                checked={settings.autoConnectOnStartup}
                label={t('settings.autoConnectOnStartup')}
                onToggle={() =>
                  onSetUiPref(
                    'autoConnectOnStartup',
                    !settings.autoConnectOnStartup,
                  )
                }
              />
            </div>
            <div className="settingsToggleRow">
              <span>{t('settings.closeToTray')}</span>
              <SettingsSwitch
                checked={settings.closeToTray}
                disabled={!trayAvailable}
                label={t('settings.closeToTray')}
                onToggle={() =>
                  onSetUiPref('closeToTray', !settings.closeToTray)
                }
              />
            </div>
          </div>

          <div className="homeCard settingsCardCompact">
            <h3 className="homeCardTitle">
              <span className="settingsCardIcon" aria-hidden>
                🌐
              </span>
              {t('settings.connection')}
            </h3>
            <div className="settingsToggleRow">
              <span>{t('settings.smartDns')}</span>
              <SettingsSwitch
                checked={smartDns}
                label={t('settings.smartDns')}
                onToggle={() => onSetSmartDns(!smartDns)}
              />
            </div>
            <div className="settingsToggleRow">
              <span>{t('settings.ipv6Dns')}</span>
              <SettingsSwitch
                checked={dnsIpv6}
                label={t('settings.ipv6Dns')}
                onToggle={() => onSetDnsIpv6(!dnsIpv6)}
              />
            </div>
            <div className="settingsToggleRow">
              <span>{t('settings.allowLanBinding')}</span>
              <SettingsSwitch
                checked={allowLan}
                label={t('settings.allowLanBinding')}
                onToggle={() => onSetAllowLan(!allowLan)}
              />
            </div>
            <PortLockRow
              mixedPort={mixedPort}
              runningMixedPort={runningMixedPort}
              onSetMixedPort={onSetMixedPort}
            />
            <p className="muted settingsMicroHint">
              {t('settings.lockPortHint')}
            </p>
            <p className="muted settingsMicroHint">{t('settings.dnsHint')}</p>
            {serviceInfo?.updateRequired ? (
              <div className="serviceUpdateBanner" role="alert">
                <span className="serviceUpdateIcon" aria-hidden>
                  ⚠️
                </span>
                <div className="serviceUpdateBody">
                  <strong>{t('settings.serviceUpdateTitle')}</strong>
                  <span className="muted">
                    {t('settings.serviceUpdateBody', {
                      version: serviceInfo.version || '—',
                      expected: serviceInfo.expectedVersion,
                    })}
                  </span>
                  <span className="serviceUpdateHint muted">
                    {t('settings.serviceUpdateAdminHint')}
                  </span>
                </div>
                <button
                  type="button"
                  className="btn primary"
                  onClick={onInstallService}
                >
                  {t('settings.serviceUpdateAction')}
                </button>
              </div>
            ) : null}
            <div className="row">
              <button
                type="button"
                className="btn ghost"
                onClick={onInstallService}
              >
                {t('settings.installService')}
              </button>
              <button type="button" className="btn ghost" onClick={onEnsureTun}>
                {t('settings.guidedTun')}
              </button>
            </div>
          </div>

          <FingerprintCard
            prefs={fingerprintPrefs}
            onCommit={(policy) => void prefs.commitFingerprintPolicy(policy)}
          />
          <RealityCard prefs={realityPrefs} onCommit={onSetReality} />
          <DesyncSummaryCard
            connected={state?.connection?.status === 'connected'}
            mode={String(state?.mode?.current ?? '')}
            traffic={String(state?.traffic ?? '')}
            onOpen={onOpenDesync}
          />

          <div className="homeCard settingsCardCompact">
            <h3 className="homeCardTitle">
              <span className="settingsCardIcon" aria-hidden>
                🛡️
              </span>
              {t('settings.tun.title')}
            </h3>
            <p className="muted settingsMicroHint">{t('settings.tun.hint')}</p>
            <div className="settingsTunSummary">
              <span className="settingsTunSummaryItem">
                <span className="settingsTunSummaryLabel">
                  {t('settings.tun.stackLabel')}:
                </span>
                <span className="settingsTunSummaryValue">
                  {tunStackValue || t('settings.tun.inherit')}
                </span>
              </span>
              <span className="settingsTunSummaryItem">
                <span className="settingsTunSummaryLabel">
                  {t('settings.tun.autoRouteLabel')}:
                </span>
                <span className="settingsTunSummaryValue">
                  {tunPrefs.autoRoute === undefined
                    ? t('settings.tun.inherit')
                    : tunPrefs.autoRoute
                      ? t('common.on')
                      : t('common.off')}
                </span>
              </span>
              <span className="settingsTunSummaryItem">
                <span className="settingsTunSummaryLabel">
                  {t('settings.tun.snifferLabel')}:
                </span>
                <span className="settingsTunSummaryValue">
                  {trafficPrefs.snifferEnabled === undefined
                    ? t('settings.tun.inherit')
                    : trafficPrefs.snifferEnabled
                      ? t('common.on')
                      : t('common.off')}
                </span>
              </span>
            </div>
            <div className="settingsInlineActions">
              <button type="button" className="btn" onClick={onShowTunModal}>
                {t('settings.tun.configure')}
              </button>
            </div>
          </div>
        </div>

        <div className="settingsCol">
          <div className="homeCard settingsCardCompact">
            <h3 className="homeCardTitle">
              <span className="settingsCardIcon" aria-hidden>
                🔄
              </span>
              {t('settings.profilesUpdates')}
            </h3>
            <label className="field">
              <span className="fieldLab">
                Default auto-update interval (min)
              </span>
              <input
                className="input"
                value={String(settings.defaultAutoUpdateMinutes)}
                onChange={(e) =>
                  onSetSetting(
                    'defaultAutoUpdateMinutes',
                    Math.max(5, Number(e.target.value || 360)),
                  )
                }
                placeholder="360"
              />
            </label>
            <div className="settingsToggleRow">
              <span>{t('settings.reconnectOnManualProfileUpdate')}</span>
              <SettingsSwitch
                checked={settings.reconnectOnManualProfileUpdate}
                label={t('settings.reconnectOnManualProfileUpdate')}
                onToggle={() =>
                  onSetSetting(
                    'reconnectOnManualProfileUpdate',
                    !settings.reconnectOnManualProfileUpdate,
                  )
                }
              />
            </div>
            <div className="row">
              <button
                type="button"
                className="btn ghost"
                disabled={settingsBusy}
                onClick={onApplyDefaultAutoUpdate}
              >
                {t('settings.applyDefaultsToProfiles')}
              </button>
              <button
                type="button"
                className="btn"
                disabled={settingsBusy}
                onClick={onRefreshAllSubs}
              >
                {t('settings.refreshAllSubs')}
              </button>
            </div>
          </div>

          <div className="homeCard settingsCardCompact">
            <h3 className="homeCardTitle">
              <span className="settingsCardIcon" aria-hidden>
                🧰
              </span>
              {t('settings.dataDiag')}
            </h3>
            <label className="field">
              <span className="fieldLab">{t('settings.logLevel')}</span>
              <select
                className="selectModern"
                value={settings.logLevel}
                onChange={(e) =>
                  onSetSetting(
                    'logLevel',
                    e.target.value as CompactSettings['logLevel'],
                  )
                }
              >
                <option value="error">error</option>
                <option value="warn">warn</option>
                <option value="info">info</option>
                <option value="debug">debug</option>
              </select>
            </label>
            <div className="row">
              <button
                type="button"
                className="btn ghost"
                disabled={settingsBusy}
                onClick={onExportDiagnostics}
              >
                {t('settings.exportDiagnostics')}
              </button>
              <button
                type="button"
                className="btn ghost"
                onClick={onClearCache}
              >
                {t('settings.clearCache')}
              </button>
            </div>
            <div className="row">
              <button
                type="button"
                className="btn ghost"
                onClick={() => onOpenResetModal('keep_profiles')}
              >
                {t('settings.resetAppSettings')}
              </button>
              <button
                type="button"
                className="btn ghost"
                onClick={() => onOpenResetModal('with_profiles')}
              >
                {t('settings.resetRemoveProfiles')}
              </button>
            </div>
          </div>

          <div className="homeCard settingsCardCompact settingsInfoDevCard">
            <h3 className="homeCardTitle settingsInfoDevTitle">
              <span className="settingsCardIcon" aria-hidden>
                ℹ️
              </span>
              {t('settings.info')}
            </h3>
            <div className="settingsInfoDevBody">
              <div className="settingsKpiGrid">
                <div className="settingsKpi">
                  <span>Core</span>
                  <strong title={t('settings.coreTitle')}>
                    {state?.core?.version?.trim() ? state.core.version : '—'}
                  </strong>
                </div>
                <div className="settingsKpi">
                  <span>{t('settings.appVersionLabel')}</span>
                  <strong>
                    {String(updateSnap?.currentVersion ?? '').trim()
                      ? String(updateSnap.currentVersion)
                      : ((import.meta.env.VITE_APP_VERSION as
                          | string
                          | undefined) ?? 'dev')}
                  </strong>
                </div>
                <div className="settingsKpi">
                  <span>{t('settings.updateChannelLabel')}</span>
                  <strong>{updateSnap?.channel ?? 'stable'}</strong>
                </div>
                {/* Privileged service version. Previously only visible inside
                    the "update required" banner, so a healthy install had no
                    way to show which service is actually running. */}
                <div className="settingsKpi">
                  <span>{t('settings.serviceVersionLabel')}</span>
                  <strong title={serviceInfo?.expectedVersion}>
                    {!serviceInfo?.installed
                      ? t('settings.serviceNotInstalled')
                      : serviceInfo?.version?.trim()
                        ? serviceInfo.version
                        : '—'}
                  </strong>
                </div>
                <div className="settingsKpi">
                  <span>{t('settings.lastCheckedLabel')}</span>
                  <strong>
                    {updateSnap?.lastCheckedAt
                      ? new Date(
                          (updateSnap.lastCheckedAt as number) * 1000,
                        ).toLocaleString()
                      : 'Never'}
                  </strong>
                </div>
              </div>
              {coreBuild?.source ? (
                <p className="small muted settingsCoreBuild">
                  <span>
                    {coreBuild.source === 'patched'
                      ? t('settings.coreBuildPatched', {
                          version: coreBuild.version,
                          count: coreBuild.patches?.length ?? 0,
                        })
                      : coreBuild.source === 'stock'
                        ? t('settings.coreBuildStock', {
                            version: coreBuild.version,
                          })
                        : t('settings.coreBuildLocal', {
                            version: coreBuild.version,
                          })}
                  </span>
                  {coreBuild.source !== 'stock' ? (
                    <>
                      <button
                        type="button"
                        className="linkBtn"
                        onClick={() => onBrowserOpen(coreBuild.patchesUrl)}
                      >
                        {t('settings.coreBuildPatches')}
                      </button>
                      <button
                        type="button"
                        className="linkBtn"
                        onClick={() => onBrowserOpen(coreBuild.docUrl)}
                      >
                        {t('settings.coreBuildDoc')}
                      </button>
                    </>
                  ) : null}
                </p>
              ) : null}
              <div className="settingsInfoDevActions">
                <div className="settingsToggleRow">
                  <span>{t('settings.autoUpdate')}</span>
                  <SettingsSwitch
                    checked={appUpdateEnabled}
                    label={t('settings.autoUpdate')}
                    onToggle={() => onToggleAppUpdate(!appUpdateEnabled)}
                  />
                </div>
                <div className="settingsToggleRow">
                  <div>
                    <span>{t('settings.onlineLookups')}</span>
                    <p className="small muted">
                      {t('settings.onlineLookupsHint')}
                    </p>
                  </div>
                  <SettingsSwitch
                    checked={prefs.onlineLookups === true}
                    label={t('settings.onlineLookups')}
                    onToggle={() =>
                      prefs.toggleOnlineLookups(prefs.onlineLookups !== true)
                    }
                  />
                </div>
                <div className="settingsToggleRow">
                  <div>
                    <span>{t('settings.corpVpnToggle')}</span>
                    <p className="small muted">{t('settings.corpVpnHint')}</p>
                  </div>
                  <SettingsSwitch
                    checked={corpVpnEnabled}
                    label={t('settings.corpVpnToggle')}
                    onToggle={() => onToggleCorpVpn(!corpVpnEnabled)}
                  />
                </div>
                {updateSnap?.hasUpdate ? (
                  <p className="banner" role="status">
                    {t('settings.updateAvailable', {
                      version: String(updateSnap.latestVersion ?? ''),
                    })}
                  </p>
                ) : updateSnap?.lastCheckedAt && !updateSnap?.lastError ? (
                  <p className="small settingsUpToDate" role="status">
                    ✓ {t('settings.upToDate')}
                  </p>
                ) : null}
                {updateSnap?.lastError ? (
                  <p className="error small">{String(updateSnap.lastError)}</p>
                ) : null}
                {updateSnap?.hasUpdate &&
                !String(updateSnap?.assetDownloadUrl ?? '').trim() ? (
                  <p className="muted small">
                    {t('settings.updatePlatformNote')}
                  </p>
                ) : null}
                {updateSnap?.hasUpdate &&
                String(updateSnap?.releaseNotes ?? '').trim() ? (
                  <details className="settingsChangelog">
                    <summary>{t('settings.whatsNew')}</summary>
                    <pre className="settingsChangelogBody">
                      {String(updateSnap.releaseNotes)}
                    </pre>
                  </details>
                ) : null}
                {updateProgress ? (
                  <div className="updateProgress">
                    <div className="updateProgressTrack">
                      <div
                        className={`updateProgressBar${updateProgress.pct < 0 ? ' indeterminate' : ''}`}
                        style={
                          updateProgress.pct >= 0
                            ? {
                                width: `${Math.min(100, Math.max(0, updateProgress.pct))}%`,
                              }
                            : undefined
                        }
                      />
                    </div>
                    <span className="muted small">
                      {updateProgress.pct >= 100
                        ? t('settings.updateStarting')
                        : t('settings.updateDownloading', {
                            pct:
                              updateProgress.pct >= 0
                                ? Math.round(updateProgress.pct)
                                : '…',
                          })}
                    </span>
                  </div>
                ) : null}
                <div className="row settingsInfoDevBtnRow">
                  <button
                    type="button"
                    className="btn"
                    onClick={onCheckUpdates}
                  >
                    {t('settings.checkUpdates')}
                  </button>
                  {updateSnap?.hasUpdate &&
                  String(updateSnap?.assetDownloadUrl ?? '').trim() ? (
                    <button
                      type="button"
                      className="btn primary"
                      disabled={Boolean(updateProgress)}
                      onClick={onApplyUpdate}
                    >
                      {t('settings.downloadInstaller')}
                    </button>
                  ) : null}
                  <button
                    type="button"
                    className="btn ghost"
                    onClick={() => onBrowserOpen(APP_DOWNLOADS_URL)}
                  >
                    {t('settings.openReleasePage')}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
      {tunBanner ? (
        <div className="banner bannerDismissable" role="status">
          <span>{tunBanner}</span>
          <button
            type="button"
            className="bannerClose"
            aria-label={t('common.dismiss')}
            title={t('common.dismiss')}
            onClick={onDismissBanner}
          >
            ✕
          </button>
        </div>
      ) : null}
      {error ? <p className="error">{friendlyErrorMessage(error)}</p> : null}
    </div>
  )
}
