package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"SlothClashDesktop/internal/desync"
)

const tlsFailed = "TLS handshake failed"

// helloAware makes n note which ClientHello a probe asks for.
func helloAware(t *testing.T, n *blockedNet) *atomic.Bool {
	small := new(atomic.Bool)
	inner := n.srv.Config.Handler
	n.srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		small.Store(r.URL.Query().Get("fingerprint") == desyncCompactHello)
		inner.ServeHTTP(w, r)
	})
	withDesyncCoreFeatures(t, "desync", "desync-outbound", "transfer-test", "transfer-hello")
	return small
}

func shorten(t *testing.T, d *time.Duration, to time.Duration) {
	old := *d
	*d = to
	t.Cleanup(func() { *d = old })
}

// A strategy that fails a browser's probe in the second round neither hides the
// one that always works for browsers nor is taken for one.
func TestDesyncFlakyIsNotBrowserOnly(t *testing.T) {
	for _, reliable := range []string{"tlsrec-dense-disorder-1", ""} {
		var small *atomic.Bool
		var page atomic.Int32
		n, a := newBlockedNet(t, "youtube", func(preset, target string) (int, string) {
			switch {
			case preset == reliable && !small.Load():
				return http.StatusOK, ""
			case preset == "split-1s":
				if strings.HasSuffix(target, "youtube.com/generate_204") && !small.Load() && page.Add(1) == 2 {
					return http.StatusServiceUnavailable, tlsFailed
				}
				return http.StatusOK, ""
			}
			return http.StatusServiceUnavailable, tlsFailed
		})
		small = helloAware(t, n)
		found, err := n.calibrate(a, "youtube")
		if found.winner.Preset != reliable || (err == nil) != (reliable != "") {
			t.Fatalf("winner %q, err %v, want %q", found.winner.Preset, err, reliable)
		}
	}
}

// The core joins the errors of all addresses: no route to an IPv6 one is no lack
// of a network when an IPv4 one answered.
func TestDesyncJoinedUnreachable(t *testing.T) {
	const v6 = "connect: A socket operation was attempted to an unreachable network."
	for text, want := range map[string]bool{
		v6:                                   true,
		v6 + "\n" + v6:                       true,
		"connect: network is unreachable":    true,
		"connect: connection refused\n" + v6: false,
		v6 + "\ni/o timeout":                 false,
	} {
		if got := desyncInconclusive(errors.New(text)); got != want {
			t.Errorf("%q: %t", text, got)
		}
	}
}

// After a skipped candidate, one cut off by the end of the budget is not failed
// but goes on in the next budget; the skipped one stays known.
func TestDesyncCutOffAfterSkip(t *testing.T) {
	shorten(t, &desyncSearchBudget, 250*time.Millisecond)
	shorten(t, &desyncSearchBudgetGap, time.Millisecond)
	shorten(t, &desyncBusyPause, 100*time.Millisecond)
	order := desync.Candidates("youtube", desyncCaps)
	var second atomic.Bool
	n, a := newBlockedNet(t, "youtube", func(preset, _ string) (int, string) {
		switch preset {
		case order[0].Preset:
			return http.StatusServiceUnavailable, errDesyncBusyProbe.Error()
		case order[1].Preset:
			if !second.Swap(true) {
				time.Sleep(100 * time.Millisecond) // past the end of the budget
			}
			return http.StatusOK, ""
		}
		return http.StatusServiceUnavailable, tlsFailed
	})
	found, err := n.calibrate(a, "youtube")
	if err != nil || found.winner.ID != order[1].ID {
		t.Fatalf("winner %q, err %v, attempts %+v", found.winner.Preset, err, a.GetDesyncAutoStatus().Attempts)
	}
}

// The strategy brought back from the reserve is the first one tested then.
func TestDesyncRestoredWinnerIsFirst(t *testing.T) {
	n, a := newBlockedNet(t, "youtube", func(preset, _ string) (int, string) {
		if preset == "oob-1" {
			return http.StatusOK, ""
		}
		return http.StatusServiceUnavailable, tlsFailed
	})
	network := a.desyncCtl.status.Network
	found, err := a.findDesyncTCP(context.Background(), 1, network, a.core.listen, "", "youtube", desync.YouTubeRoute, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.restoreDesync(context.Background(), 1, network, a.core.listen, "", "youtube", desync.YouTubeRoute, found.winner); err != nil {
		t.Fatal(err)
	}
	n.mu.Lock()
	n.probes = nil
	n.mu.Unlock()
	if _, err := n.calibrate(a, "youtube"); err != nil || !strings.HasPrefix(n.probes[0], "oob-1 ") {
		t.Fatalf("err %v, probes %v", err, n.probes)
	}
}

// A full fake queue or a core that reloads moves nothing away from the strategy
// that worked, with a reserve or without.
func TestDesyncUndecidedKeepsTheStrategy(t *testing.T) {
	shorten(t, &desyncBusyPause, time.Millisecond)
	shorten(t, &desyncInconclusiveRetry, time.Hour)
	for _, noReserve := range []bool{true, false} {
		for name, reply := range map[string]func(string) (int, string){
			"busy": func(preset string) (int, string) {
				if preset == "fake-ttl5" {
					return http.StatusServiceUnavailable, errDesyncBusyProbe.Error()
				}
				return http.StatusServiceUnavailable, tlsFailed
			},
			"reload": func(string) (int, string) { return http.StatusNotFound, "resource not found" },
		} {
			n, a := newBlockedNet(t, "discord", func(preset, _ string) (int, string) { return reply(preset) })
			saveDesyncSelection(a.desyncCtl.status.Network, "discord", presetIDOf("fake-ttl5"))
			n.now = desync.DiscordRoute + "-" + presetIDOf("fake-ttl5")
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan struct{})
			go func() {
				defer close(done)
				a.runDesyncTCPService(ctx, 1, a.desyncCtl.status.Network, a.core.listen, "", "discord", desync.DiscordRoute, noReserve)
			}()
			waitPhase(t, "checking", 10*time.Second, func() bool { return a.GetDesyncAutoStatus().Discord.Phase == "checking" })
			cancel()
			<-done
			if got := n.selected(); len(got) != 0 {
				t.Errorf("%s, no reserve %t: selected %v", name, noReserve, got)
			}
		}
	}
}

// Nothing in the report identifies the network.
func TestDesyncReportHidesTheNetworkKey(t *testing.T) {
	_, a := newBlockedNet(t, "youtube", nil)
	a.desyncAttempt(1, DesyncAutoAttempt{Service: "youtube", Candidate: "x"})
	key := a.desyncCtl.status.Network
	if report := a.GetDesyncDiagnosticReport(); key == "" || strings.Contains(report, key) {
		t.Fatalf("the report contains the network key %q", key)
	}
	if a.GetDesyncAutoStatus().Attempts[0].Network != key {
		t.Fatal("making the report changed the history")
	}
}
