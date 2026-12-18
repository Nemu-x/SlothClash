package main

import "time"

// Third-party lookups behind the Home IP rows. Variables so tests can prove
// that nothing is requested while the setting is off.
var (
	lookupExitIP   = fetchExitIPViaMixed
	lookupDirectIP = fetchIPDirect
	lookupGeo      = geoForIP
)

// IsOnlineLookupsEnabled: default true (nil pointer or absent field on disk).
func (p PrivacySettings) IsOnlineLookupsEnabled() bool {
	return p.OnlineLookupsEnabled == nil || *p.OnlineLookupsEnabled
}

func onlineLookupsEnabled() bool {
	return currentDesktopPrefs().Privacy.IsOnlineLookupsEnabled()
}

// clearLookups drops everything the third-party lookups produced.
func (h *HomeInsight) clearLookups() {
	h.ExitIP, h.ExitLine, h.ExitFlagIso2 = "", "", ""
	h.DirectIP, h.DirectFlagIso2, h.DirectError = "", "", ""
	h.LastError = ""
}

// SetOnlineLookupsEnabled toggles the exit / direct IP lookups and flag images.
// Turning it off also drops the addresses already shown.
func (a *App) SetOnlineLookupsEnabled(enabled bool) DesktopPrefs {
	v := enabled
	prefsMu.Lock()
	prefsCurrent.Privacy.OnlineLookupsEnabled = &v
	snapshot := prefsCurrent
	savePrefsBestEffort(snapshot)
	prefsMu.Unlock()

	if enabled {
		a.safeGo("insight", func() { _, _ = a.RefreshHomeInsight() })
		return snapshot
	}
	a.mu.Lock()
	a.state.Insight.clearLookups()
	a.state.UpdatedAt = time.Now().Unix()
	a.mu.Unlock()
	a.emitAppStateChanged()
	return snapshot
}

// applyInstallerLookupsChoice copies the choice made in the Windows installer
// into the prefs, once per change: an upgrade that repeats the previous choice
// never overrides what the user has since set in the app.
func applyInstallerLookupsChoice(choice bool, known bool) {
	if !known {
		return
	}
	prefsMu.Lock()
	defer prefsMu.Unlock()
	seen := prefsCurrent.Privacy.OnlineLookupsInstaller
	if seen != nil && *seen == choice {
		return
	}
	enabled, applied := choice, choice
	prefsCurrent.Privacy.OnlineLookupsEnabled = &enabled
	prefsCurrent.Privacy.OnlineLookupsInstaller = &applied
	savePrefsBestEffort(prefsCurrent)
}
