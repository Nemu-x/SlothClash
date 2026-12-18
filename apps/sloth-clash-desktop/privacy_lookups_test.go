package main

import (
	"context"
	"embed"
	"sync/atomic"
	"testing"
)

func isolatePrivacyPrefs(t *testing.T) {
	t.Helper()
	isolateAppDataRoot(t)
	prefsMu.Lock()
	prev := prefsCurrent.Privacy
	prefsCurrent.Privacy = PrivacySettings{}
	prefsMu.Unlock()
	t.Cleanup(func() {
		prefsMu.Lock()
		prefsCurrent.Privacy = prev
		prefsMu.Unlock()
	})
}

// stubLookups replaces the three third-party requests and counts them.
func stubLookups(t *testing.T) *atomic.Int32 {
	t.Helper()
	var n atomic.Int32
	e, d, g := lookupExitIP, lookupDirectIP, lookupGeo
	t.Cleanup(func() { lookupExitIP, lookupDirectIP, lookupGeo = e, d, g })
	lookupExitIP = func(context.Context, int) (string, error) { n.Add(1); return "192.0.2.1", nil }
	lookupDirectIP = func(context.Context) (string, error) { n.Add(1); return "192.0.2.2", nil }
	lookupGeo = func(context.Context, string) (geoSnapshot, error) {
		n.Add(1)
		return geoSnapshot{Label: "Testland", ISO2: "DE"}, nil
	}
	return &n
}

func connectedInsightApp() *App {
	a := NewApp(embed.FS{})
	a.mu.Lock()
	a.state.Connection.Status = "connected"
	a.state.Mode.Current = "rule"
	a.state.Core.ControllerAddr = "127.0.0.1:1"
	a.state.Core.MixedPort = 1
	a.mu.Unlock()
	return a
}

func TestHomeInsightLookupsFollowTheSetting(t *testing.T) {
	isolatePrivacyPrefs(t)
	n := stubLookups(t)
	a := connectedInsightApp()

	st, _ := a.RefreshHomeInsight()
	if n.Load() != 4 || st.Insight.ExitIP != "192.0.2.1" || st.Insight.DirectIP != "192.0.2.2" {
		t.Fatalf("default on: requests=%d insight=%+v", n.Load(), st.Insight)
	}

	a.SetOnlineLookupsEnabled(false)
	if in := a.GetAppState().Insight; in.ExitIP != "" || in.ExitFlagIso2 != "" || in.DirectIP != "" || in.DirectFlagIso2 != "" {
		t.Fatalf("addresses kept after switching off: %+v", in)
	}
	n.Store(0)
	st, _ = a.RefreshHomeInsight()
	if n.Load() != 0 || st.Insight.ExitIP != "" || st.Insight.DirectIP != "" {
		t.Fatalf("off: requests=%d insight=%+v", n.Load(), st.Insight)
	}
}

// Switching off while a lookup is in flight: no further request, no result.
func TestHomeInsightLookupsStopMidRefresh(t *testing.T) {
	isolatePrivacyPrefs(t)
	n := stubLookups(t)
	a := connectedInsightApp()
	lookupExitIP = func(context.Context, int) (string, error) {
		n.Add(1)
		a.SetOnlineLookupsEnabled(false)
		return "192.0.2.1", nil
	}
	st, _ := a.RefreshHomeInsight()
	if n.Load() != 1 || st.Insight.ExitIP != "" || st.Insight.DirectIP != "" {
		t.Fatalf("requests=%d insight=%+v", n.Load(), st.Insight)
	}
}

func TestInstallerLookupsChoice(t *testing.T) {
	isolatePrivacyPrefs(t)
	a := NewApp(embed.FS{})
	want := func(step string, on bool) {
		t.Helper()
		if got := onlineLookupsEnabled(); got != on {
			t.Fatalf("%s: enabled = %v, want %v", step, got, on)
		}
	}
	applyInstallerLookupsChoice(false, false)
	want("no installer choice", true)
	applyInstallerLookupsChoice(false, true)
	want("unticked on install", false)
	a.SetOnlineLookupsEnabled(true)
	applyInstallerLookupsChoice(false, true)
	want("same choice on upgrade keeps the app setting", true)
	applyInstallerLookupsChoice(true, true)
	applyInstallerLookupsChoice(false, true)
	want("changed on upgrade", false)

	prefsMu.Lock()
	prefsCurrent.Privacy = PrivacySettings{}
	prefsMu.Unlock()
	loadDesktopPrefs()
	want("persisted", false)
}
