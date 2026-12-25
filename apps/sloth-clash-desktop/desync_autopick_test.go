package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"SlothClashDesktop/internal/desync"
)

// blockedNet is a core with the transfer test on a network that filters: what
// a strategy (by preset name) gets through is up to reply.
type blockedNet struct {
	mu     sync.Mutex
	probes []string // "preset host"
	puts   []string
	now    string
	// reply answers one probe: an HTTP status of the controller and a message.
	reply func(preset, target string) (int, string)
	srv   *httptest.Server
}

// mappingOf is what YouTube's redirector says about the test network.
func mappingOf(target string) string {
	if target == desyncVideoMapping {
		return "192.0.2.7 => examplenet-abc5 (192.0.2.0/24)\n"
	}
	return ""
}

const frozen = "transfer stalled after 8192 bytes: nothing arrived for 2000 ms"

func newBlockedNet(t *testing.T, service string, reply func(preset, target string) (int, string)) (*blockedNet, *App) {
	t.Helper()
	withDesyncCoreFeatures(t, "desync", "desync-outbound", "transfer-test")
	presets := map[string]string{}
	for _, c := range desync.Candidates(service, desyncCaps) {
		presets[c.ID] = c.Preset
	}
	n := &blockedNet{reply: reply}
	n.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPut:
			var body struct {
				Name string `json:"name"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			id := body.Name[strings.LastIndex(body.Name, "-")+1:]
			n.mu.Lock()
			n.now = body.Name
			if preset, ok := presets[id]; ok {
				id = preset
			}
			n.puts = append(n.puts, id)
			n.mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		case strings.HasSuffix(r.URL.Path, "/transfer"):
			name := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/proxies/"), "/transfer")
			target := r.URL.Query().Get("url")
			u, _ := url.Parse(target)
			n.mu.Lock()
			if name == desync.YouTubeRoute || name == desync.DiscordRoute {
				name = n.now
			}
			preset := presets[name[strings.LastIndex(name, "-")+1:]]
			n.probes = append(n.probes, preset+" "+u.Host)
			n.mu.Unlock()
			status, message := reply(preset, target)
			if status != http.StatusOK {
				w.WriteHeader(status)
				_ = json.NewEncoder(w).Encode(map[string]string{"message": message})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"delay": 12, "bytes": 65536, "body": mappingOf(target)})
		default:
			n.mu.Lock()
			defer n.mu.Unlock()
			fmt.Fprintf(w, `{"type":"Selector","all":["candidate","PASS"],"now":%q}`, n.now)
		}
	}))
	t.Cleanup(n.srv.Close)

	prefsMu.Lock()
	previous := prefsCurrent
	prefsCurrent.Desync = DesyncSettings{Enabled: true, YouTube: true, Discord: true}
	prefsCurrent.DesyncCache = nil
	prefsMu.Unlock()
	t.Cleanup(func() { prefsMu.Lock(); prefsCurrent = previous; prefsMu.Unlock() })
	a := &App{core: coreProcess{listen: strings.TrimPrefix(n.srv.URL, "http://")}}
	a.state.Connection.Status = "connected"
	a.state.Core.Running = true
	a.state.Mode.Current = "rule"
	a.desyncCtl.epoch = 1
	a.desyncCtl.status.Network = desyncNetworkKey()
	return n, a
}

func (n *blockedNet) selected() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]string(nil), n.puts...)
}

func (n *blockedNet) probed(want string) int {
	n.mu.Lock()
	defer n.mu.Unlock()
	count := 0
	for _, p := range n.probes {
		if p == want {
			count++
		}
	}
	return count
}

func (n *blockedNet) calibrate(a *App, service string) (desyncSearch, error) {
	route := desync.YouTubeRoute
	if service == "discord" {
		route = desync.DiscordRoute
	}
	return a.calibrateDesyncTCP(context.Background(), 1, a.desyncCtl.status.Network, a.core.listen, "", service, route, true)
}

// Discord behind a filter that lets the handshake through and freezes the
// connection after 8 KB: its API and gateway answer, nothing larger loads. A
// record split must not win there; the decoy that gets data through must, and
// soon.
func TestDesyncFrozenTransferIsNotSuccess(t *testing.T) {
	n, a := newBlockedNet(t, "discord", func(preset, target string) (int, string) {
		if desyncProbeSpecs[target].minBytes > 0 && !strings.HasPrefix(preset, "fake-") {
			return http.StatusServiceUnavailable, frozen
		}
		return http.StatusOK, ""
	})
	if _, err := n.calibrate(a, "discord"); err != nil {
		t.Fatal(err)
	}
	if got := n.selected(); len(got) != 1 || got[0] != "fake-ttl5" {
		t.Fatalf("selected %v, want fake-ttl5", got)
	}
	attempts := a.GetDesyncAutoStatus().Attempts
	if len(attempts) > 3 || attempts[0].Code != "stalled" {
		t.Fatalf("attempts %+v: want the freeze reported and the decoy tried early", attempts)
	}
}

// The YouTube page opens but googlevideo.com does not: videos would not play.
func TestDesyncPageWithoutVideoIsNotSuccess(t *testing.T) {
	video := func(target string) bool { return strings.Contains(target, "googlevideo.com") }
	n, a := newBlockedNet(t, "youtube", func(preset, target string) (int, string) {
		if video(target) && preset != "tlsrec-multi" {
			return http.StatusGatewayTimeout, "transfer test timed out"
		}
		return http.StatusOK, ""
	})
	if _, err := n.calibrate(a, "youtube"); err != nil {
		t.Fatal(err)
	}
	if got := n.selected(); len(got) != 1 || got[0] != "tlsrec-multi" {
		t.Fatalf("selected %v, want the strategy that carries video", got)
	}
}

// Every built-in service checks the hosts its content comes from, and each of
// them is routed through Desync.
func TestDesyncTargetsCoverTheServices(t *testing.T) {
	for service, want := range map[string]struct {
		hosts   []string
		domains []string
	}{
		"youtube": {[]string{"www.youtube.com", "redirector.googlevideo.com", "youtubei.googleapis.com", "i.ytimg.com", "yt3.ggpht.com"}, desync.YouTubeDomains},
		"discord": {[]string{"discord.com", "gateway.discord.gg", "cdn.discordapp.com"}, desync.DiscordDomains},
	} {
		probed := map[string]bool{}
		for _, target := range desyncTargets(service) {
			if target == desyncVideoTarget {
				target = desyncVideoMapping
			}
			u, err := url.Parse(target)
			if err != nil || u.Scheme != "https" {
				t.Fatalf("%s: %q", service, target)
			}
			probed[u.Host] = true
			routed := false
			for _, d := range want.domains {
				routed = routed || desync.CoversDomain(d, u.Host)
			}
			if !routed {
				t.Errorf("%s: %s is probed but not routed", service, u.Host)
			}
		}
		for _, host := range want.hosts {
			if !probed[host] {
				t.Errorf("%s: %s is not probed", service, host)
			}
		}
	}
}

// An unexpected status, a server error included, is not a working service.
func TestDesyncUnexpectedStatusIsNotSuccess(t *testing.T) {
	for target, spec := range desyncProbeSpecs {
		for _, status := range []int{301, 302, 403, 451, 500, 502} {
			if statusExpected(spec.expected, status) {
				t.Errorf("%s accepts HTTP %d", target, status)
			}
		}
	}
	for status, want := range map[int]bool{200: true, 302: true, 404: true, 451: false, 500: false, 503: false} {
		if statusExpected(desyncProbeReachable.expected(), status) != want {
			t.Errorf("a custom site answering %d: want %t", status, want)
		}
	}
}

// The core reloads during a search: its answers stop being about the strategies.
// None is blamed, the selection stays, and the search resumes where it was.
func TestDesyncReloadDuringSearchBlamesNobody(t *testing.T) {
	reloading := true
	n, a := newBlockedNet(t, "youtube", func(preset, target string) (int, string) {
		if reloading && preset != "disorder-sni-pieces" {
			return http.StatusNotFound, "resource not found"
		}
		if preset == "tlsrec-1s" {
			return http.StatusOK, ""
		}
		return http.StatusServiceUnavailable, "TLS handshake failed"
	})
	_, err := n.calibrate(a, "youtube")
	if !desyncInconclusive(err) || desyncErrorCode(err) != "core" {
		t.Fatalf("err %v", err)
	}
	if got := n.selected(); len(got) != 0 {
		t.Fatalf("the selection changed to %v", got)
	}
	if attempts := a.GetDesyncAutoStatus().Attempts; len(attempts) != 1 {
		t.Fatalf("attempts %+v: only the first strategy was tested", attempts)
	}
	reloading = false
	if _, err := n.calibrate(a, "youtube"); err != nil {
		t.Fatal(err)
	}
	if got := n.selected(); len(got) != 1 || got[0] != "tlsrec-1s" || n.probed("disorder-sni-pieces www.youtube.com") != 1 {
		t.Fatalf("selected %v after %v", got, n.probes)
	}
	n.srv.Close()
	if _, err := probeDesyncOutbound(context.Background(), a.core.listen, "", "R", "https://discord.com/login"); !desyncInconclusive(err) {
		t.Fatalf("a controller that is gone: %v", err)
	}
}

// A probe that got no slot for its fake is skipped, not failed: it leaves no
// failed attempt and the search does not count as exhausted.
func TestDesyncQueueTimeoutIsNotAFailure(t *testing.T) {
	pause := desyncBusyPause
	desyncBusyPause = time.Millisecond
	t.Cleanup(func() { desyncBusyPause = pause })
	n, a := newBlockedNet(t, "discord", func(preset, _ string) (int, string) {
		if strings.Contains(preset, "fake") {
			return http.StatusServiceUnavailable, errDesyncBusyProbe.Error()
		}
		return http.StatusServiceUnavailable, "TLS handshake failed"
	})
	_, err := n.calibrate(a, "discord")
	if err != errDesyncSkipped || desyncErrorCode(err) != "busy" {
		t.Fatalf("err %v", err)
	}
	for _, attempt := range a.GetDesyncAutoStatus().Attempts {
		if attempt.Code == "busy" {
			t.Fatalf("a busy probe was recorded as a failure: %+v", attempt)
		}
	}
}

// A cached winner is only the first to try: one that stopped working loses its
// place to the one that works now. One that still works stays, and does not
// expire while it does.
func TestDesyncCachedWinnerIsTestedAgain(t *testing.T) {
	n, a := newBlockedNet(t, "youtube", func(preset, _ string) (int, string) {
		if preset == "tlsrec-1s" {
			return http.StatusOK, ""
		}
		return http.StatusServiceUnavailable, "TLS handshake failed"
	})
	network := a.desyncCtl.status.Network
	saveDesyncSelection(network, "youtube", presetIDOf("tlsrec-multi"))
	if _, err := n.calibrate(a, "youtube"); err != nil {
		t.Fatal(err)
	}
	if n.probes[0] != "tlsrec-multi www.youtube.com" || desyncCachedSelection(network, "youtube") != presetIDOf("tlsrec-1s") {
		t.Fatalf("probes %v, cached %s", n.probes, desyncCachedSelection(network, "youtube"))
	}

	old := time.Now().Add(-13 * 24 * time.Hour).Unix()
	prefsMu.Lock()
	prefsCurrent.DesyncCache[0].Updated = old
	prefsMu.Unlock()
	refreshDesyncSelection(network, "youtube")
	if cache := currentDesktopPrefs().DesyncCache; cache[0].Updated <= old || cache[0].YouTube != presetIDOf("tlsrec-1s") {
		t.Fatalf("a working winner was not kept: %+v", cache)
	}
}

// A failed search changes neither the last strategy that worked nor its place as
// the first to try.
func TestDesyncFailedSearchKeepsLastKnownGood(t *testing.T) {
	n, a := newBlockedNet(t, "youtube", func(string, string) (int, string) {
		return http.StatusServiceUnavailable, "TLS handshake failed"
	})
	network := a.desyncCtl.status.Network
	saveDesyncSelection(network, "youtube", presetIDOf("tlsrec-multi"))
	if _, err := n.calibrate(a, "youtube"); err != errDesyncExhausted {
		t.Fatalf("err %v", err)
	}
	if got := desyncCachedSelection(network, "youtube"); got != presetIDOf("tlsrec-multi") || len(n.selected()) != 0 {
		t.Fatalf("cached %s, selected %v", got, n.selected())
	}
}

// A search that does not fit in one budget goes on at once with the candidate
// that was cut off, which is not counted as failed.
func TestDesyncSearchSpansBudgets(t *testing.T) {
	budget, gap := desyncSearchBudget, desyncSearchBudgetGap
	desyncSearchBudget, desyncSearchBudgetGap = 250*time.Millisecond, time.Millisecond
	t.Cleanup(func() { desyncSearchBudget, desyncSearchBudgetGap = budget, gap })
	n, a := newBlockedNet(t, "youtube", func(preset, _ string) (int, string) {
		if preset == "oob-1" {
			return http.StatusOK, ""
		}
		time.Sleep(60 * time.Millisecond)
		return http.StatusServiceUnavailable, "TLS handshake failed"
	})
	start := time.Now()
	if _, err := n.calibrate(a, "youtube"); err != nil {
		t.Fatal(err)
	}
	if got := n.selected(); got[0] != "oob-1" || time.Since(start) > 10*time.Second {
		t.Fatalf("selected %v after %v", got, time.Since(start))
	}
	for _, attempt := range a.GetDesyncAutoStatus().Attempts {
		if attempt.Code == "timeout" || attempt.Code == "canceled" {
			t.Fatalf("a cut-off candidate was counted as failed: %+v", attempt)
		}
	}
}

// Desync-only profile, nothing passes everything: the strategy that got furthest
// is used, and the service says limited, not ready. Once nothing helps at all it
// goes direct; once one works fully, it is ready.
func TestDesyncPartialServiceIsReportedAsSuch(t *testing.T) {
	retry := desyncNoStrategyRetry
	desyncNoStrategyRetry = 20 * time.Millisecond
	t.Cleanup(func() { desyncNoStrategyRetry = retry })
	var mu sync.Mutex
	state := "partial"
	set := func(s string) { mu.Lock(); state = s; mu.Unlock() }
	n, a := newBlockedNet(t, "youtube", func(preset, target string) (int, string) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case state == "full" && preset == "oob-1",
			state == "partial" && preset == "split-1" && !strings.Contains(target, "googlevideo.com"):
			return http.StatusOK, ""
		}
		return http.StatusServiceUnavailable, "TLS handshake failed"
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.runDesyncTCPService(ctx, 1, a.desyncCtl.status.Network, a.core.listen, "", "youtube", desync.YouTubeRoute, true)
	}()
	defer func() { cancel(); <-done }()
	phase := func() DesyncAutoService { return a.GetDesyncAutoStatus().YouTube }
	waitPhase(t, "limited", 15*time.Second, func() bool { return phase().Phase == "limited" })
	if s := phase(); s.Candidate != presetIDOf("split-1") || s.Code == "" || s.Route != "desync" {
		t.Fatalf("state %+v", s)
	}
	set("none")
	waitPhase(t, "no_strategy", 15*time.Second, func() bool { return phase().Phase == "no_strategy" })
	set("full")
	waitPhase(t, "ready", 15*time.Second, func() bool { return phase().Phase == "ready" })
	got := n.selected()
	if len(got) != 3 || got[0] != "split-1" || got[1] != "PASS" || got[2] != "oob-1" {
		t.Fatalf("selections %v", got)
	}
}

// The network key follows the network, not the moment: a router whose link
// address is not known for a while is the same one, another router with the same
// private address is another network.
func TestDesyncNetworkKeyTellsNetworksApart(t *testing.T) {
	home := desyncGateway{adapter: "Wi-Fi", network: "192.168.1.0/24", address: "192.168.1.1", mac: "aa"}
	unresolved, work, wired := home, home, home
	unresolved.mac, work.mac, wired.adapter = "", "bb", "Ethernet"
	key := func(g ...desyncGateway) string { return desyncNetworkDigest(gatewayParts(g)) }
	base := key(home)
	if key(unresolved) != base {
		t.Error("an unresolved router looks like another network")
	}
	if key(work) == base {
		t.Error("two networks with the same private addresses share a key")
	}
	if key(wired) == base || key(home, wired) == base {
		t.Error("switching between Wi-Fi and Ethernet keeps the key")
	}
	if a, b := desyncNetworkKey(), desyncNetworkKey(); a != b || len(a) != 24 {
		t.Errorf("unstable key: %s %s", a, b)
	}
}

// Everything of YouTube answers, its redirector included, except the video
// servers inside the provider's network: the page opens and no video plays.
func TestDesyncVideoServersDecide(t *testing.T) {
	const server = "r1---sn-xm5h2axoxu-5cj6.googlevideo.com"
	n, a := newBlockedNet(t, "youtube", func(preset, target string) (int, string) {
		if strings.Contains(target, server) && preset != "tlsrec-multi" {
			return http.StatusGatewayTimeout, "transfer test timed out after 3000 ms"
		}
		return http.StatusOK, ""
	})
	if _, err := n.calibrate(a, "youtube"); err != nil {
		t.Fatal(err)
	}
	if got := n.selected(); len(got) != 1 || got[0] != "tlsrec-multi" || n.probed("tlsrec-multi "+server) != 2 {
		t.Fatalf("selected %v after %v", got, n.probes)
	}
}

func TestDesyncVideoHost(t *testing.T) {
	for mapping, want := range map[string]string{
		"192.0.2.7 => examplenet-abc5 (192.0.2.0/24)\n":        "r1---sn-xm5h2axoxu-5cj6.googlevideo.com",
		"192.0.2.7 => fra24s04 : router: \"x\" (192.0.2.0/24)": "r1---sn-4g5lzn7z.googlevideo.com",
		"192.0.2.7 => a.b/../c (192.0.2.0/24)":                 "",
		"192.0.2.7 => -x":                                      "",
		"192.0.2.7 =>":                                         "",
		"<html>blocked</html>":                                 "",
		"":                                                     "",
		"x => " + strings.Repeat("a", 64):                      "",
	} {
		if got := desyncVideoHost(mapping); got != want {
			t.Errorf("%q: %q, want %q", mapping, got, want)
		}
	}
}

// The server's name is derived. One that cannot be reached is no evidence
// against the strategy; a connection that was made and broke is.
func TestDesyncVideoServerOutOfReach(t *testing.T) {
	var answer map[string]any
	var asked []url.Values
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		asked = append(asked, q)
		if q.Get("url") == desyncVideoMapping {
			_ = json.NewEncoder(w).Encode(map[string]any{"delay": 9, "body": mappingOf(desyncVideoMapping)})
			return
		}
		w.WriteHeader(http.StatusGatewayTimeout)
		_ = json.NewEncoder(w).Encode(answer)
	}))
	defer core.Close()
	withDesyncCoreFeatures(t, "desync", "desync-outbound", "transfer-test", "transfer-hello")
	probe := func() error {
		_, err := probeDesyncOutbound(context.Background(), strings.TrimPrefix(core.URL, "http://"), "", "R", desyncVideoTarget)
		return err
	}
	answer = map[string]any{"message": "dial timeout", "connected": false}
	if err := probe(); err != nil {
		t.Fatalf("a server out of reach was held against the strategy: %v", err)
	}
	answer["connected"] = true
	if err := probe(); err == nil {
		t.Fatal("a broken connection to the video server passed")
	}
	if asked[0].Get("capture") != "256" || asked[0].Get("fingerprint") != desyncBrowserHello || asked[1].Get("fingerprint") != desyncBrowserHello || asked[1].Get("timeout") != "3000" {
		t.Fatalf("queries %v", asked)
	}
	// A core without the parameters is not sent them.
	withDesyncCoreFeatures(t, "desync", "desync-outbound", "transfer-test")
	asked = nil
	if err := probe(); err == nil || asked[0].Has("fingerprint") || asked[0].Has("capture") {
		t.Fatalf("queries %v, err %v", asked, err)
	}
}

// A filter reads the name of a ClientHello that fits one packet although a
// browser's gets past it. The strategy that hides both is preferred; without
// one, the strategy that works for browsers is, and checks keep it.
func TestDesyncSmallHello(t *testing.T) {
	for _, tc := range []struct {
		name string
		both string // the preset that passes with either hello
		want string
	}{
		{"one passes both", "split-1s", "split-1s"},
		{"browsers only", "", "tlsrec-dense-disorder-1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var small atomic.Bool // the hello of the probe being answered; they come one at a time
			n, a := newBlockedNet(t, "youtube", func(preset, _ string) (int, string) {
				if preset == tc.both || preset == "tlsrec-dense-disorder-1" && !small.Load() {
					return http.StatusOK, ""
				}
				return http.StatusServiceUnavailable, "TLS handshake failed"
			})
			inner := n.srv.Config.Handler
			n.srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				small.Store(r.URL.Query().Get("fingerprint") == desyncCompactHello)
				inner.ServeHTTP(w, r)
			})
			withDesyncCoreFeatures(t, "desync", "desync-outbound", "transfer-test", "transfer-hello")
			found, err := n.calibrate(a, "youtube")
			if err != nil {
				t.Fatal(err)
			}
			if got := n.selected(); len(got) != 1 || got[0] != tc.want || found.winner.Preset != tc.want {
				t.Fatalf("selected %v, winner %s, want %s", got, found.winner.Preset, tc.want)
			}
			if s := a.GetDesyncAutoStatus().YouTube; s.Phase != "ready" {
				t.Fatalf("status %+v", s)
			}
			if err := desyncTCPCheck(context.Background(), a.core.listen, "", "youtube", found.winner.Name(desync.YouTubeRoute)); err != nil {
				t.Fatalf("the periodic check gives the winner up: %v", err)
			}
			if tc.both != "" {
				return
			}
			// A background search comes to the same strategy again, as the
			// return from the reserve requires.
			for range 2 {
				again, err := a.findDesyncTCP(context.Background(), 1, a.desyncCtl.status.Network, a.core.listen, "", "youtube", desync.YouTubeRoute, true, false)
				if err != nil || again.winner.Preset != tc.want {
					t.Fatalf("again: %s, %v", again.winner.Preset, err)
				}
			}
		})
	}
}

// Without the core's support for choosing a hello, nothing is probed twice.
func TestDesyncSmallHelloNeedsTheCore(t *testing.T) {
	withDesyncCoreFeatures(t, "desync", "desync-outbound", "transfer-test")
	for _, service := range []string{"youtube", "discord"} {
		if got, want := desyncTargets(service), desyncBrowserTargets(service); len(got) != len(want) {
			t.Errorf("%s: %v", service, got)
		}
	}
	withDesyncCoreFeatures(t, "desync", "desync-outbound", "transfer-test", "transfer-hello")
	for _, service := range []string{"youtube", "discord"} {
		if got := desyncTargets(service); !strings.HasSuffix(got[len(got)-1], desyncSmallHello) || strings.HasSuffix(got[0], desyncSmallHello) {
			t.Errorf("%s: %v", service, got)
		}
	}
}
