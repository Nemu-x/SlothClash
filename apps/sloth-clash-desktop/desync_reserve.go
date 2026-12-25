package main

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"SlothClashDesktop/internal/desync"
)

const desyncProfileSelection = "PASS"

type desyncProfileProbe struct {
	OK         bool   `json:"ok"`
	Route      string `json:"route"`
	Code       string `json:"code"`
	DurationMS int64  `json:"durationMS"`
	desyncUDPProbe
}

// Recovery requires separated successes of the same candidate and a minimum
// dwell. An intervening failure or another candidate starts a new sequence.
type desyncReserveRecovery struct {
	since, last time.Time
	candidate   string
	passed      int
}

// desyncRecoveryGap is the longest pause between two successes: the wait
// between background searches, one search budget and the checks after it.
const desyncRecoveryGap = 110 * time.Second

func (r *desyncReserveRecovery) observe(now time.Time, candidate string, ok bool) bool {
	if !r.last.IsZero() && now.Sub(r.last) > desyncRecoveryGap {
		r.passed = 0
		r.last = time.Time{}
	}
	if !ok || candidate == "" {
		r.candidate = ""
		r.passed = 0
		r.last = time.Time{}
		return false
	}
	if r.candidate != candidate {
		r.candidate = candidate
		r.passed = 0
		r.last = time.Time{}
	}
	if r.last.IsZero() || now.Sub(r.last) >= 20*time.Second {
		r.passed++
		r.last = now
	}
	return r.ready(now)
}

func (r *desyncReserveRecovery) ready(now time.Time) bool {
	return r.passed >= 3 && now.Sub(r.since) >= 3*time.Minute && !r.last.IsZero() && now.Sub(r.last) <= desyncRecoveryGap
}

func desyncWait(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func probeDesyncProfile(ctx context.Context, endpoint, secret, route, target string) (desyncProfileProbe, error) {
	var result desyncProfileProbe
	err := autoCoreJSON(ctx, endpoint, secret, http.MethodPost, "/proxies/"+url.PathEscape(route)+"/desync/profile-probe", map[string]string{"target": target}, &result)
	if err == nil && (!result.OK || result.Route != "remote") {
		code := result.Code
		switch code {
		case "reserve_direct", "reserve_blocked", "reserve_no_udp", "reserve_unavailable", "profile_unavailable", "endpoint_changed", "busy", "reserve_socket", "reserve_udp_loss", "reserve_https":
		default:
			code = "reserve_unavailable"
		}
		err = &desyncControllerError{Status: 503, Code: code}
	}
	return result, err
}

func (a *App) confirmDesyncProfile(ctx context.Context, lease uint64, endpoint, secret, service, route, target string) error {
	rounds := 2
	if service == "voice" {
		rounds = 1
	} // twelve independently validated UDP replies
	for i := 0; i < rounds; i++ {
		p, err := probeDesyncProfile(ctx, endpoint, secret, route, target)
		a.desyncAttempt(lease, DesyncAutoAttempt{Service: service, Candidate: "profile", Target: target, OK: err == nil, Code: desyncErrorCode(err), DurationMS: p.DurationMS, Sent: p.Sent, Received: p.Received})
		if err != nil {
			return err
		}
		if i+1 < rounds && !desyncWait(ctx, time.Second) {
			return ctx.Err()
		}
	}
	return ctx.Err()
}

// desyncTCPCheck reports whether service works through proxy for browsers. A
// route that does is not given up because of a small ClientHello.
func desyncTCPCheck(ctx context.Context, endpoint, secret, service, proxy string) error {
	for _, target := range desyncBrowserTargets(service) {
		one, cancel := context.WithTimeout(ctx, 6*time.Second)
		_, err := probeDesyncOutbound(one, endpoint, secret, proxy, target)
		cancel()
		if err != nil {
			return err
		}
	}
	return nil
}

// One failed scheduled check never changes a route. Follow-up checks use fresh
// connections, are separated in time and remain cancellation bounded. A busy or
// inconclusive one proves nothing against the strategy, so it keeps the route
// too.
func confirmDesyncTCPFailure(ctx context.Context, check func(context.Context) error, pause func(context.Context) bool) bool {
	for i := 0; i < 2; i++ {
		if !pause(ctx) || ctx.Err() != nil {
			return false
		}
		if err := check(ctx); err == nil || desyncFakeBusy(err) || desyncInconclusive(err) {
			return false
		}
	}
	return ctx.Err() == nil
}

// noReserve is the Desync-only profile: there is no subscription to fall back
// to, so the reserve is never verified or selected. The first search then goes
// through the whole catalog. When no strategy passes everything, the one that
// got furthest is used (limited), and with none of any use the group selects
// PASS (which, in that profile, ends at MATCH,DIRECT; no_strategy). Either way
// the search is repeated in the background after a doubling backoff
// (recoverDesyncNoStrategy). With a reserve, a partly working strategy is used
// only when the reserve does not work either.
func (a *App) runDesyncTCPService(ctx context.Context, lease uint64, network, endpoint, secret, service, route string, noReserve bool) {
	var group desyncUDPProxy
	for {
		err := waitDesyncGroup(ctx, endpoint, secret, route)
		if err == nil {
			err = autoCoreJSON(ctx, endpoint, secret, http.MethodGet, "/proxies/"+route, nil, &group)
		}
		if err == nil {
			break
		}
		a.desyncCtl.setService(lease, service, DesyncAutoService{Phase: "failed", Code: desyncErrorCode(err)})
		if !desyncWait(ctx, time.Minute) {
			return
		}
	}
	// A PASS left selected (store-selected) is the reserve only where there is one.
	reserve := !noReserve && group.Now == desyncProfileSelection
	recovery := desyncReserveRecovery{since: time.Now()}
	if reserve {
		a.desyncCtl.setService(lease, service, DesyncAutoService{Phase: "profile", Candidate: "profile"})
	}
	undecided := 0
	for ctx.Err() == nil {
		if !reserve {
			found, err := a.calibrateDesyncTCP(ctx, lease, network, endpoint, secret, service, route, noReserve)
			if ctx.Err() != nil {
				return
			}
			if desyncInconclusive(err) || found.undecided {
				undecided++
			} else {
				undecided = 0
			}
			if undecided > 0 && undecided <= desyncUndecidedMax || noReserve && desyncInconclusive(err) {
				// Nothing was learned about the strategy in use: keep the
				// selection, and look again soon.
				a.desyncCtl.setService(lease, service, DesyncAutoService{Phase: "checking", Code: desyncErrorCode(err)})
				if !desyncWait(ctx, desyncInconclusiveRetry) {
					return
				}
				continue
			}
			if err != nil && noReserve {
				if !a.applyDesyncPartial(ctx, lease, endpoint, secret, service, route, found) {
					a.desyncNoStrategy(ctx, lease, endpoint, secret, service, route, err)
				}
				if !a.recoverDesyncNoStrategy(ctx, lease, network, endpoint, secret, service, route, found) {
					return
				}
				err = nil // a strategy is applied (ready): monitor it below
			}
			if err != nil {
				if fallbackErr := a.confirmDesyncProfile(ctx, lease, endpoint, secret, service, route, ""); fallbackErr == nil {
					if a.applyDesyncCandidate(ctx, lease, endpoint, secret, route, desyncProfileSelection) == nil {
						reserve = true
						recovery = desyncReserveRecovery{since: time.Now()}
						a.desyncCtl.setService(lease, service, DesyncAutoService{Phase: "profile", Candidate: "profile"})
						a.desyncAttempt(lease, DesyncAutoAttempt{Service: service, Candidate: "profile", OK: true, Code: "fallback_applied"})
					}
				} else if !a.applyDesyncPartial(ctx, lease, endpoint, secret, service, route, found) {
					a.desyncCtl.setService(lease, service, DesyncAutoService{Phase: "failed", Code: desyncErrorCode(fallbackErr)})
				}
				if !reserve {
					if !desyncWait(ctx, time.Minute) {
						return
					}
					continue
				}
			} else {
				for desyncWait(ctx, 90*time.Second) {
					check := func(one context.Context) error { return desyncTCPCheck(one, endpoint, secret, service, route) }
					err = check(ctx)
					if err == nil {
						refreshDesyncSelection(network, service)
						continue
					}
					candidate := desyncCachedSelection(network, service)
					a.desyncCtl.setService(lease, service, DesyncAutoService{Phase: "checking", Code: desyncErrorCode(err)})
					if confirmDesyncTCPFailure(ctx, check, func(c context.Context) bool { return desyncWait(c, 3*time.Second) }) {
						break
					}
					if ctx.Err() != nil {
						return
					}
					a.desyncCtl.setService(lease, service, DesyncAutoService{Phase: "ready", Candidate: candidate})
				}
				continue
			}
		}
		// Prospective candidate probes do not disturb the working profile route.
		if !desyncWait(ctx, 45*time.Second) {
			return
		}
		found, err := a.findDesyncTCP(ctx, lease, network, endpoint, secret, service, route, true, false)
		winner := found.winner
		if ctx.Err() != nil {
			return
		}
		if recovery.observe(time.Now(), winner.ID, err == nil) {
			if a.restoreDesync(ctx, lease, network, endpoint, secret, service, route, winner) == nil {
				reserve = false
				continue
			}
		}
		p, e := probeDesyncProfile(ctx, endpoint, secret, route, "")
		phase := "profile"
		if e != nil {
			phase = "profile_failed"
		}
		a.desyncCtl.setService(lease, service, DesyncAutoService{Phase: phase, Candidate: "profile", Code: desyncErrorCode(e)})
		a.desyncAttempt(lease, DesyncAutoAttempt{Service: service, Candidate: "profile", OK: e == nil, Code: desyncErrorCode(e), DurationMS: p.DurationMS})
	}
}

// restoreDesync moves service from its reserve to winner, which the search that
// follows tests first.
func (a *App) restoreDesync(ctx context.Context, lease uint64, network, endpoint, secret, service, route string, winner desync.Candidate) error {
	if err := a.applyDesyncCandidate(ctx, lease, endpoint, secret, route, winner.Name(route)); err != nil {
		return err
	}
	saveDesyncSelection(network, service, winner.ID)
	a.desyncCtl.resetTCP(lease, service)
	a.desyncAttempt(lease, DesyncAutoAttempt{Service: service, Candidate: winner.ID, OK: true, Code: "desync_restored"})
	return nil
}

// desyncNoStrategy is the no-reserve outcome of a failed TCP search: the
// group falls through (PASS, which a Desync-only profile ends at DIRECT)
// instead of keeping a strategy that does not work, and the service reports
// no_strategy with the search's reason.
func (a *App) desyncNoStrategy(ctx context.Context, lease uint64, endpoint, secret, service, route string, cause error) {
	if a.applyDesyncCandidate(ctx, lease, endpoint, secret, route, desyncProfileSelection) == nil {
		a.desyncAttempt(lease, DesyncAutoAttempt{Service: service, Candidate: "direct", OK: true, Code: "no_strategy"})
	}
	a.desyncCtl.setService(lease, service, DesyncAutoService{Phase: "no_strategy", Code: desyncErrorCode(cause)})
}

// applyDesyncPartial selects the strategy that got furthest in a failed search,
// if one passed anything at all: part of the service (its page, say, but not its
// media) works through it, where a direct connection is known to be blocked. The
// service reports limited, never ready, with what fails.
func (a *App) applyDesyncPartial(ctx context.Context, lease uint64, endpoint, secret, service, route string, found desyncSearch) bool {
	if found.passed == 0 || a.applyDesyncCandidate(ctx, lease, endpoint, secret, route, found.partial.Name(route)) != nil {
		return false
	}
	code := desyncErrorCode(found.failure)
	a.desyncCtl.setService(lease, service, DesyncAutoService{Phase: "limited", Candidate: found.partial.ID, Code: code})
	a.desyncAttempt(lease, DesyncAutoAttempt{Service: service, Candidate: found.partial.ID, Code: "partial_applied"})
	return true
}

// desyncInconclusiveRetry is the wait after a search that could not test
// anything (no network, the core reloading).
var desyncInconclusiveRetry = 10 * time.Second

// desyncUndecidedMax is how many searches in a row may end undecided (the core
// reloading, the fake queue full) before the reserve, or what works in part, is
// used.
const desyncUndecidedMax = 3

// The no-strategy retry backoff: 1 minute, doubling up to 30 (as for custom
// domains). A variable so tests can shorten it.
var desyncNoStrategyRetry = time.Minute

const desyncNoStrategyBackoffMax = 30 * time.Minute

// desyncNoStrategyBackoff is the wait before background retry number retry
// (1-based).
func desyncNoStrategyBackoff(retry int) time.Duration {
	return min(desyncNoStrategyRetry<<min(retry-1, 5), desyncNoStrategyBackoffMax)
}

// recoverDesyncNoStrategy repeats a failed no-reserve search until a strategy
// works, then applies it and reports ready (true; false when ctx ends). Every
// retry goes through the whole catalog. The retries are background searches, so
// the visible status stays no_strategy (route direct) or limited instead of
// flashing testing/failed every round; it changes when another strategy gets
// further, or when the partly working one (found) no longer helps. Their
// attempts are still recorded for diagnostics. Check again (RetryDesyncAuto)
// restarts the session, which searches immediately.
func (a *App) recoverDesyncNoStrategy(ctx context.Context, lease uint64, network, endpoint, secret, service, route string, found desyncSearch) bool {
	applied := "" // the strategy that works in part, if one is selected
	if found.passed > 0 {
		applied = found.partial.ID
	}
	for retry := 1; ; retry++ {
		if !desyncWait(ctx, desyncNoStrategyBackoff(retry)) {
			return false
		}
		next, err := a.findDesyncTCP(ctx, lease, network, endpoint, secret, service, route, true, true)
		if ctx.Err() != nil {
			return false
		}
		if desyncInconclusive(err) {
			retry-- // the round did not happen
			continue
		}
		if err != nil {
			progress, tested := next.progress[applied]
			switch {
			case next.passed > 0 && (applied == "" || tested && progress < next.passed):
				if a.applyDesyncPartial(ctx, lease, endpoint, secret, service, route, next) {
					applied = next.partial.ID
				}
			case next.passed == 0 && applied != "" && errors.Is(err, errDesyncExhausted):
				a.desyncNoStrategy(ctx, lease, endpoint, secret, service, route, err)
				applied = ""
			}
			continue
		}
		winner := next.winner
		if err := a.applyDesyncCandidate(ctx, lease, endpoint, secret, route, winner.Name(route)); err != nil {
			if ctx.Err() != nil {
				return false
			}
			continue
		}
		saveDesyncSelection(network, service, winner.ID)
		a.desyncCtl.resetTCP(lease, service)
		a.desyncCtl.setService(lease, service, DesyncAutoService{Phase: "ready", Candidate: winner.ID})
		a.desyncAttempt(lease, DesyncAutoAttempt{Service: service, Candidate: winner.ID, OK: true, Code: "desync_restored"})
		return true
	}
}

// Recheck all relevant owned peers immediately before committing the reserve.
// A recovered peer, a new endpoint or missing telemetry prevents a mutation.
func desyncAllPeersStillStalled(now time.Time, connections []ConnectionItem, activity []desyncUDPActivity) bool {
	active := map[string]bool{}
	for _, c := range connections {
		if target := desyncVoiceTarget([]ConnectionItem{c}); target != "" {
			active[target] = true
		}
	}
	if len(active) == 0 {
		return false
	}
	for _, p := range activity {
		if !active[p.Endpoint] {
			continue
		}
		if now.UnixMilli()-p.FirstMS < 22000 || now.UnixMilli()-p.LastRXMS < 20000 || now.UnixMilli()-p.LastTXMS > 10000 {
			return false
		}
		delete(active, p.Endpoint)
	}
	return len(active) == 0
}

func (a *App) tryDesyncVoiceReserve(ctx context.Context, lease uint64, endpoint, secret, target, selected string) bool {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var overview struct {
		Connections []ConnectionItem `json:"connections"`
	}
	if autoCoreJSON(ctx, endpoint, secret, http.MethodGet, "/connections", nil, &overview) != nil {
		return false
	}
	verified := map[string]bool{}
	for _, c := range overview.Connections {
		if peer := desyncVoiceTarget([]ConnectionItem{c}); peer != "" {
			verified[peer] = true
		}
	}
	if !verified[target] || len(verified) > 8 {
		return false
	}
	for peer := range verified {
		if a.confirmDesyncProfile(ctx, lease, endpoint, secret, "voice", desync.DiscordUDPRoute, peer) != nil {
			return false
		}
	}
	if autoCoreJSON(ctx, endpoint, secret, http.MethodGet, "/connections", nil, &overview) != nil {
		return false
	}
	for _, c := range overview.Connections {
		if peer := desyncVoiceTarget([]ConnectionItem{c}); peer != "" && !verified[peer] {
			return false
		}
	}
	activity, err := readDesyncVoiceActivity(ctx, endpoint, secret, selected, overview.Connections)
	if err != nil || !desyncAllPeersStillStalled(time.Now(), overview.Connections, activity) {
		return false
	}
	if a.applyDesyncCandidate(ctx, lease, endpoint, secret, desync.DiscordUDPRoute, desyncProfileSelection) != nil {
		return false
	}
	a.desyncAttempt(lease, DesyncAutoAttempt{Service: "voice", Candidate: "profile", OK: true, Code: "fallback_applied"})
	for _, c := range overview.Connections {
		if peer := desyncVoiceTarget([]ConnectionItem{c}); peer != "" {
			closeStaleDesyncVoice(ctx, endpoint, secret, peer, desyncProfileSelection, []ConnectionItem{c})
		}
	}
	return true
}

func desyncProfileVoiceTarget(connections []ConnectionItem) (target string, active bool) {
	for _, c := range connections {
		if !isDiscordUDPConnection(c) || c.Metadata.DestinationPort == "443" {
			continue
		}
		// Eligibility, public endpoint and high-port checks stay identical to the
		// Desync monitor; only the synthetic ownership marker differs here.
		copy := c
		copy.Chains = []string{desync.DiscordUDPRoute}
		if peer := desyncVoiceTarget([]ConnectionItem{copy}); peer != "" {
			target = peer
			active = true
		}
	}
	return
}

// Active reserve calls stay on their current sockets. Positive synthetic
// discovery only permits restoring the selector after an idle boundary; it
// never causes a live call/stream to be closed or replayed.
func (a *App) runDesyncVoiceReserve(ctx context.Context, lease uint64, network, endpoint, secret string) {
	recovery := desyncReserveRecovery{since: time.Now()}
	lastProgress := time.Now()
	previous := map[string]int64{}
	nextProbe := time.Now()
	candidates := desync.Ordered("voice", desyncCaps, desyncCachedSelection(network, "voice"))
	nextCandidate := 0
	for ctx.Err() == nil {
		var overview struct {
			Connections []ConnectionItem `json:"connections"`
		}
		var group desyncUDPProxy
		err := autoCoreJSON(ctx, endpoint, secret, http.MethodGet, "/connections", nil, &overview)
		if err == nil {
			err = autoCoreJSON(ctx, endpoint, secret, http.MethodGet, "/proxies/"+desync.DiscordUDPRoute, nil, &group)
		}
		if err != nil {
			lastProgress = time.Now() // an observation gap never establishes idleness
			a.desyncCtl.setService(lease, "voice", DesyncAutoService{Phase: "profile_failed", Candidate: "profile", Code: desyncErrorCode(err)})
			if !desyncWait(ctx, 4*time.Second) {
				return
			}
			continue
		}
		if group.Now != desyncProfileSelection {
			return
		}
		target, _ := desyncProfileVoiceTarget(overview.Connections)
		current := map[string]int64{}
		for _, c := range overview.Connections {
			if _, active := desyncProfileVoiceTarget([]ConnectionItem{c}); !active {
				continue
			}
			current[c.ID] = c.Upload + c.Download
			if total, ok := previous[c.ID]; !ok || total != current[c.ID] {
				lastProgress = time.Now()
			}
		}
		previous = current
		candidate := candidates[nextCandidate]
		if target != "" && time.Now().After(nextProbe) {
			var result desyncUDPProbe
			start := time.Now()
			err = autoCoreJSON(ctx, endpoint, secret, http.MethodPost, "/proxies/"+candidate.Name(desync.DiscordUDPRoute)+"/desync/udp-probe", map[string]string{"target": target}, &result)
			passed := err == nil && result.passed()
			code := desyncErrorCode(err)
			if err == nil && !passed {
				code = "udp_loss"
			}
			a.desyncAttempt(lease, DesyncAutoAttempt{Service: "voice", Candidate: candidate.ID, Target: target, OK: passed, Code: code, DurationMS: time.Since(start).Milliseconds(), Sent: result.Sent, Received: result.Received})
			recovery.observe(time.Now(), candidate.ID, passed)
			if !passed {
				nextCandidate = (nextCandidate + 1) % len(candidates)
			}
			nextProbe = time.Now().Add(time.Minute)
		}
		if recovery.ready(time.Now()) && time.Since(lastProgress) >= 60*time.Second {
			if a.applyDesyncCandidate(ctx, lease, endpoint, secret, desync.DiscordUDPRoute, candidate.Name(desync.DiscordUDPRoute)) == nil {
				a.desyncAttempt(lease, DesyncAutoAttempt{Service: "voice", Candidate: candidate.ID, OK: true, Code: "desync_restored_idle"})
				return
			}
		}
		a.desyncCtl.setService(lease, "voice", DesyncAutoService{Phase: "profile", Candidate: "profile", Code: "sticky_until_idle"})
		if !desyncWait(ctx, 4*time.Second) {
			return
		}
	}
}
