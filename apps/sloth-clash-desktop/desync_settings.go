package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"strconv"
	"strings"

	"SlothClashDesktop/internal/runtimecfg"
)

type DesyncSettings struct {
	Enabled    bool `json:"enabled"`
	YouTube    bool `json:"youtube"`
	Discord    bool `json:"discord"`
	DiscordUDP bool `json:"discordUDP"`
	// Custom is the user's custom domains. Absent in prefs written before it
	// existed (= none). Only the AddDesyncCustomDomain family changes it;
	// SetDesyncSettings keeps the stored list.
	Custom []DesyncCustomEntry `json:"custom,omitempty"`
}

type DesyncStatus struct {
	Settings         DesyncSettings `json:"settings"`
	Platform         string         `json:"platform"`
	CoreSupported    bool           `json:"coreSupported"`
	UDPCoreSupported bool           `json:"udpCoreSupported"`
	Connected        bool           `json:"connected"`
	Mode             string         `json:"mode"`
	Traffic          string         `json:"traffic"`
	// DesyncOnly reports that the active profile is a Desync-only one: no
	// subscription reserve exists, so a route that finds no strategy goes
	// direct (no_strategy) instead of to the reserve.
	DesyncOnly bool `json:"desyncOnly"`
	// ProviderMode is the active profile's provider X-Desync-Desktop-Mode:
	// "off", "deny" or "" (desync_provider.go).
	ProviderMode string `json:"providerMode"`
}

// currentDesyncSettings is the active profile's effective settings
// (desync_profile.go).
func currentDesyncSettings() DesyncSettings {
	return effectiveDesyncSettings(currentDesktopPrefs().Desync)
}

// effectiveDesyncSettings sanitizes the stored custom list.
func effectiveDesyncSettings(s DesyncSettings) DesyncSettings {
	s.Custom = sanitizeDesyncCustom(s.Custom)
	return s
}

// desyncCoreSupported reports a core with the "type: desync" outbound
// (patch 0023), which every generated strategy is.
func desyncCoreSupported() bool {
	return embeddedCoreHas("desync-outbound")
}

// desyncTransferCoreSupported reports the transfer test (patch 0025): probes
// then read the response body over HTTP/2 instead of stopping at the headers.
func desyncTransferCoreSupported() bool {
	return embeddedCoreHas("transfer-test")
}

// desyncUDPCoreSupported also needs the UDP burst and voice probes (0019).
func desyncUDPCoreSupported() bool {
	return desyncCoreSupported() && embeddedCoreHas("desync-udp")
}

func embeddedCoreHas(token string) bool {
	for _, feature := range embeddedCoreFeatures() {
		if feature == token {
			return true
		}
	}
	return false
}

func validateDesyncSettings(s DesyncSettings, platform string, coreSupported bool) (DesyncSettings, error) {
	if s.Enabled {
		if !coreSupported {
			return s, desyncErr("unsupported_core")
		}
		if !desyncHasSelection(s) {
			return s, desyncErr("no_selection")
		}
		if (s.Discord || s.DiscordUDP) && platform != "windows" {
			return s, desyncErr("discord_platform")
		}
	}
	return s, nil
}

func (a *App) GetDesyncStatus() DesyncStatus {
	a.mu.RLock()
	connected := a.state.Connection.Status == "connected" && a.state.Core.Running
	mode := a.state.Mode.Current
	traffic := a.state.Traffic
	desyncOnly := a.activeProfileIsDesyncOnlyLocked()
	providerMode := a.activeDesyncProviderModeLocked()
	a.mu.RUnlock()
	return DesyncStatus{Settings: currentDesyncSettings(), Platform: runtime.GOOS, CoreSupported: desyncCoreSupported(), UDPCoreSupported: desyncUDPCoreSupported(), Connected: connected, Mode: mode, Traffic: traffic, DesyncOnly: desyncOnly, ProviderMode: providerMode}
}

// SetDesyncSettings applies the switches of next (on/off, YouTube, Discord)
// to the active profile. Its custom list is kept: it has its own methods.
//
// Turning off the last selected service while Desync is on turns Desync off,
// as removing or switching off the last custom entry does
// (updateDesyncCustom): an enabled Desync with nothing selected is not a
// valid state. Switching Desync on with nothing selected is refused
// (no_selection). A Desync-only profile stays on and may select nothing.
func (a *App) SetDesyncSettings(next DesyncSettings) (DesyncStatus, error) {
	a.desyncCtl.invalidate()
	next, err := a.updateActiveDesync(func(current DesyncSettings, desyncOnly bool) (DesyncSettings, error) {
		// A settings object the UI read before an add/remove must not roll
		// the list back.
		next.Custom = current.Custom
		check := next
		switch {
		case desyncOnly:
			next.Enabled = true
			check.Enabled = desyncHasSelection(next)
		case next.Enabled && current.Enabled && !desyncHasSelection(next):
			next.Enabled = false
			check.Enabled = false
		}
		if _, err := validateDesyncSettings(check, runtime.GOOS, desyncCoreSupported()); err != nil {
			return current, err
		}
		if check.Enabled && next.DiscordUDP && !desyncUDPCoreSupported() {
			return current, desyncErr("unsupported_udp_core")
		}
		return next, nil
	})
	if err != nil {
		return a.GetDesyncStatus(), err
	}
	a.appendRuntimeDiag("desync.settings", fmt.Sprintf("enabled=%t youtube=%t discord=%t discord_udp=%t", next.Enabled, next.YouTube, next.Discord, next.DiscordUDP))
	a.triggerRuntimeReloadForPrefs()
	return a.GetDesyncStatus(), nil
}

// errNoDesyncProfile: Desync settings belong to a profile, and none is
// active.
var errNoDesyncProfile = desyncErr("no_profile")

// updateActiveDesync applies change to the active profile's effective Desync
// settings (a copy; desyncOnly tells whether it is a Desync-only profile)
// and stores the result in the profile, profiles.json and the live copy.
// A failed save changes nothing.
func (a *App) updateActiveDesync(change func(current DesyncSettings, desyncOnly bool) (DesyncSettings, error)) (DesyncSettings, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	idx := a.activeProfileIndexLocked()
	if idx < 0 {
		return DesyncSettings{}, errNoDesyncProfile
	}
	p := a.profiles[idx]
	current := profileDesyncSettings(p)
	current.Custom = append([]DesyncCustomEntry(nil), current.Custom...)
	next, err := change(current, profileIsDesyncOnly(p))
	if err != nil {
		return current, err
	}
	if next.Enabled && !current.Enabled && p.DesyncProviderMode == desyncProviderDeny {
		return current, errDesyncProviderDenied
	}
	stored := next
	a.profiles[idx].Desync = &stored
	if err := a.persistProfilesLocked(); err != nil {
		a.profiles[idx].Desync = p.Desync
		return current, err
	}
	a.syncActiveDesyncLocked()
	return next, nil
}

// desyncProbeMode is what a probe through a Desync outbound has to prove.
type desyncProbeMode int

const (
	// desyncProbeStrict: a successful HTTP status from a fixed service URL
	// (YouTube, Discord). An error page does not count.
	desyncProbeStrict desyncProbeMode = iota
	// desyncProbeReachable (custom domains): an HTTP response over TLS that
	// verified for the URL's host. The user's site has no known-good URL, so
	// its status says little about DPI; the verified certificate proves the
	// connection reached the real server rather than a block page. A server
	// error (5xx) or "unavailable for legal reasons" (451) is no working site
	// though, however it was reached.
	desyncProbeReachable
)

// expected is the core delay API's status filter for the mode. The core
// (adapter.URLTest) always verifies TLS against the system roots for the
// URL's host, does not follow redirects, and with patch 0020 fails a response
// outside this range.
func (m desyncProbeMode) expected() string {
	if m == desyncProbeReachable {
		return "200-450/452-499"
	}
	return "200-299"
}

// desyncCustomTarget is the probe URL of a custom domain.
func desyncCustomTarget(domain string) string { return "https://" + domain + "/" }

// desyncProbeMaxBytes is how much of a response body a transfer probe reads.
// Networks that freeze a connection let its first tens of kilobytes through
// (about 16 KB is the reported threshold), so a probe reading past that sees
// the freeze where the headers alone would pass.
const desyncProbeMaxBytes = 64 << 10

// desyncVolumeMinBytes is how much a volume target must deliver: twice the
// reported freeze threshold, small enough for a 5 s probe on a slow link.
const desyncVolumeMinBytes = 32 << 10

func probeDesyncOutbound(ctx context.Context, endpoint, secret, route, target string) (int, error) {
	return probeDesyncOutboundMode(ctx, endpoint, secret, route, target, desyncProbeStrict)
}

// probeDesyncOutboundMode probes route against target through the core. With
// the transfer test (0025) the core sends GET with ALPN h2 and http/1.1 and
// reads up to desyncProbeMaxBytes of the body, failing on a stall; a volume
// target must also deliver desyncVolumeMinBytes. Without it, the delay test
// checks the response headers only; detail=1 asks the patched core for the
// failure reason and to fail a status outside the expected range (a stock core
// ignores it and reports the latency, the core's own answer by default).
func probeDesyncOutboundMode(ctx context.Context, endpoint, secret, route, target string, mode desyncProbeMode) (int, error) {
	hello := desyncBrowserHello
	if plain, small := strings.CutSuffix(target, desyncSmallHello); small {
		target, hello = plain, desyncCompactHello
	}
	if target == desyncVideoTarget {
		return probeDesyncVideo(ctx, endpoint, secret, route, hello)
	}
	spec, known := desyncProbeSpecs[target]
	if !known || mode != desyncProbeStrict {
		spec = desyncProbeSpec{expected: mode.expected()}
	}
	result, err := desyncTransfer(ctx, endpoint, secret, route, target, hello, spec)
	return result.Delay, err
}

// desyncBrowserHello is the ClientHello of the probes. What passes a filter
// with Go's hello may not pass with the one browsers send (core patch 0055).
const desyncBrowserHello = "chrome155"

// desyncCompactHello is a ClientHello that fits one packet (about 665 bytes),
// as sent by programs without a post-quantum key share. A filter reads the
// server name of such a hello even where a browser's, which takes two packets,
// gets past it.
const desyncCompactHello = "firefox120"

func desyncHelloCoreSupported() bool {
	return desyncTransferCoreSupported() && embeddedCoreHas("transfer-hello")
}

// desyncTransferResult is the core's answer to a passed probe.
type desyncTransferResult struct {
	Delay int    `json:"delay"`
	Body  string `json:"body"` // the first bytes, with desyncHelloCoreSupported
}

// desyncTransferError is a probe that the core made and that failed.
type desyncTransferError struct {
	Status  int
	Message string
	// Connected: the server's address answered, the failure came after. True
	// also when the core does not say.
	Connected bool
}

func (e *desyncTransferError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("core probe: HTTP %d", e.Status)
	}
	return fmt.Sprintf("core probe: HTTP %d: %s", e.Status, e.Message)
}

// desyncTransfer makes one probe of target through route.
func desyncTransfer(ctx context.Context, endpoint, secret, route, target, hello string, spec desyncProbeSpec) (desyncTransferResult, error) {
	var result desyncTransferResult
	q := url.Values{"url": {target}, "timeout": {"10000"}, "expected": {spec.expected}}
	path := "/proxies/" + url.PathEscape(route) + "/delay?" + q.Encode() + "&detail=1"
	if desyncTransferCoreSupported() {
		q.Set("max-bytes", strconv.Itoa(desyncProbeMaxBytes))
		q.Set("stall", "2000") // a frozen connection never resumes; fail before the caller's 5-6 s
		if spec.minBytes > 0 {
			q.Set("min-bytes", strconv.Itoa(spec.minBytes))
		}
		if desyncHelloCoreSupported() {
			q.Set("fingerprint", hello)
			if spec.timeout > 0 {
				q.Set("timeout", strconv.FormatInt(spec.timeout.Milliseconds(), 10))
			}
			if spec.capture > 0 {
				q.Set("capture", strconv.Itoa(spec.capture))
			}
		}
		path = "/proxies/" + url.PathEscape(route) + "/transfer?" + q.Encode()
	}
	resp, err := coreDoWithEndpoint(ctx, endpoint, secret, http.MethodGet, path, nil)
	if err != nil {
		if ctx.Err() == nil {
			err = fmt.Errorf("%w: %w", errDesyncCoreUnavailable, err)
		}
		return result, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if readErr != nil {
			return result, fmt.Errorf("core probe: HTTP %d: %w", resp.StatusCode, readErr)
		}
		var failure struct {
			Message   string `json:"message"`
			Connected *bool  `json:"connected"`
		}
		_ = json.Unmarshal(body, &failure)
		message := strings.TrimSpace(failure.Message)
		if message == "" && !json.Valid(body) {
			message = strings.TrimSpace(string(body))
		}
		if resp.StatusCode != http.StatusServiceUnavailable && resp.StatusCode != http.StatusGatewayTimeout {
			// 503 and 504 are results of a probe; anything else (404: no such
			// outbound, 401) means none was made.
			return result, fmt.Errorf("%w: HTTP %d", errDesyncCoreUnavailable, resp.StatusCode)
		}
		return result, &desyncTransferError{
			Status:    resp.StatusCode,
			Message:   truncateString(runtimecfg.RedactCredentialQuery(message), 1024),
			Connected: failure.Connected == nil || *failure.Connected,
		}
	}
	err = json.NewDecoder(resp.Body).Decode(&result)
	return result, err
}
