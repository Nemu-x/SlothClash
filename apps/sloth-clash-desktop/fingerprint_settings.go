package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"SlothClashDesktop/internal/runtimecfg"
)

// FingerprintSettings decides what the generic client-fingerprint names of a
// profile ("chrome", "firefox", "auto") send; core patch 0047 reads it as the
// top-level key client-fingerprint-policy. Versioned names never change.
type FingerprintSettings struct {
	Policy string `json:"policy,omitempty"` // "" = modern; modern|compatibility
}

// coreHasFingerprintPolicy: a core without the patch ignores the key, so the
// app must not tell a provider that its fingerprints are current.
func coreHasFingerprintPolicy() bool { return embeddedCoreHas("fingerprint-policy") }

// SetFingerprintSettings stores the policy and reloads the running core; new
// connections use it, open ones keep their handshake.
func (a *App) SetFingerprintSettings(next FingerprintSettings) (DesktopPrefs, error) {
	next.Policy = runtimecfg.NormalizeFingerprintPolicy(next.Policy)
	if next.Policy == "modern" {
		next.Policy = ""
	}
	prefsMu.Lock()
	prefsCurrent.Fingerprint = next
	snapshot := prefsCurrent
	savePrefsBestEffort(snapshot)
	prefsMu.Unlock()

	a.triggerRuntimeReloadForPrefs()
	return snapshot, nil
}

// EffectiveFingerprint is what a client-fingerprint name sends right now.
type EffectiveFingerprint struct {
	Name    string `json:"name"`
	Client  string `json:"client"`
	Version string `json:"version"`
	MLKEM   bool   `json:"mlkem"`
}

// FingerprintStatus is the running core's own answer, not a guess of the app:
// the policy it uses and what the generic names resolve to. It holds browser
// names only.
type FingerprintStatus struct {
	Supported bool                   `json:"supported"` // the bundled core knows the policy
	Running   bool                   `json:"running"`
	Policy    string                 `json:"policy,omitempty"`
	Names     []EffectiveFingerprint `json:"names"`
	LastError string                 `json:"lastError,omitempty"`
}

// fingerprintStatusNames are the names Settings lists, in this order.
var fingerprintStatusNames = []string{"auto", "chrome", "firefox", "safari", "edge", "ios", "android"}

const clientFingerprintsPath = "/configs/client-fingerprints"

// GetFingerprintStatus asks the running core (GET /configs/client-fingerprints).
func (a *App) GetFingerprintStatus() FingerprintStatus {
	out := FingerprintStatus{Supported: coreHasFingerprintPolicy(), Names: []EffectiveFingerprint{}}
	a.mu.RLock()
	running := a.state.Core.Running
	ep := a.effectiveCoreEndpointLocked()
	secret := a.core.secret
	a.mu.RUnlock()
	if !running || strings.TrimSpace(ep) == "" || !out.Supported {
		return out
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if err := fetchFingerprintStatus(ctx, ep, secret, &out); err != nil {
		out.LastError = err.Error()
	}
	return out
}

func fetchFingerprintStatus(ctx context.Context, ep, secret string, out *FingerprintStatus) error {
	resp, err := coreDoWithEndpoint(ctx, ep, secret, http.MethodGet, clientFingerprintsPath, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: HTTP %s", clientFingerprintsPath, resp.Status)
	}
	body, err := readBounded(resp.Body, "GET "+clientFingerprintsPath, 64<<10)
	if err != nil {
		return err
	}
	var raw struct {
		Policy       string                 `json:"policy"`
		Fingerprints []EffectiveFingerprint `json:"fingerprints"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return err
	}
	out.Running, out.Policy = true, raw.Policy
	for _, name := range fingerprintStatusNames {
		for _, fp := range raw.Fingerprints {
			if fp.Name == name {
				out.Names = append(out.Names, fp)
			}
		}
	}
	return nil
}
