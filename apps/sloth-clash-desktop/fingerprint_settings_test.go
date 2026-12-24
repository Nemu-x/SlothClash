package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"SlothClashDesktop/internal/runtimecfg"
	"SlothClashDesktop/internal/runtimecfg/runtimecfgtest"
)

func restorePrefs(t *testing.T) {
	t.Helper()
	prev := currentDesktopPrefs()
	t.Cleanup(func() {
		prefsMu.Lock()
		prefsCurrent = prev
		prefsMu.Unlock()
	})
}

// The header is sent only when the bundled core really has the policy.
func TestFingerprintHeaderNeedsThePatchedCore(t *testing.T) {
	header := func(p DesktopPrefs) string {
		req := httptest.NewRequest(http.MethodGet, "https://example.com/sub", nil)
		runtimecfg.ApplyIdentityHeaders(req, subscriptionClientFor(p))
		return req.Header.Get(runtimecfg.FingerprintPolicyHeader)
	}
	compat := DesktopPrefs{Fingerprint: FingerprintSettings{Policy: "compatibility"}}
	withDesyncCoreFeatures(t, "desync")
	if got := header(DesktopPrefs{}); got != "" {
		t.Errorf("a core without the policy sent %q", got)
	}
	withDesyncCoreFeatures(t, "fingerprint-policy")
	if got := header(DesktopPrefs{}); got != "modern" {
		t.Errorf("modern sent %q", got)
	}
	if got := header(compat); got != "" {
		t.Errorf("compatibility sent %q", got)
	}
}

func TestFetchFingerprintStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/configs/client-fingerprints" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"policy":"modern","fingerprints":[{"name":"360","client":"360"},{"name":"auto","client":"Chrome","version":"155","tls":true,"reality":true,"mlkem":true},{"name":"chrome","client":"Chrome","version":"155","mlkem":true}]}`))
	}))
	defer srv.Close()
	var out FingerprintStatus
	if err := fetchFingerprintStatus(context.Background(), strings.TrimPrefix(srv.URL, "http://"), "", &out); err != nil {
		t.Fatal(err)
	}
	if !out.Running || out.Policy != "modern" || len(out.Names) != 2 || out.Names[0].Name != "auto" || out.Names[1].Version != "155" {
		t.Fatalf("got %+v", out)
	}
}

// The pipeline writes the key, leaves the profile's names alone, and the core
// takes the config.
func TestFingerprintPolicyReachesTheCore(t *testing.T) {
	restorePrefs(t)
	prefsMu.Lock()
	prefsCurrent.Fingerprint = FingerprintSettings{Policy: "compatibility"}
	prefsMu.Unlock()
	dir := t.TempDir()
	if err := runtimecfg.Write(runtimecfg.Input{
		DataDir: dir, SubURL: "https://example.com/sub", CtrlPort: 9090, MixedPort: 7890,
		Secret: "secret", Traffic: "rule", Env: currentRuntimeConfigEnv(),
	}, nil); err != nil {
		t.Fatal(err)
	}
	cfg := runtimecfgtest.ReadYAMLMap(t, filepath.Join(dir, "config.yaml"))
	if cfg["client-fingerprint-policy"] != "compatibility" {
		t.Fatalf("policy not written: %v", cfg["client-fingerprint-policy"])
	}
	bin := runtimecfgtest.CoreBinary()
	if bin == "" {
		t.Skip("no core binary available (set SLOTH_MIHOMO_BIN or run `pnpm run prebuild`)")
	}
	if err := runtimecfg.Preflight(bin, dir, currentRuntimeConfigPrefs()); err != nil {
		t.Fatalf("core rejected the policy key: %v", err)
	}
}
