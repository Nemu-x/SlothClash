package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"SlothClashDesktop/internal/runtimecfg"
	"SlothClashDesktop/internal/runtimecfg/runtimecfgtest"
)

func TestFailedConnections(t *testing.T) {
	cleared := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/connections/failed" {
			http.NotFound(w, r)
			return
		}
		if r.Method == http.MethodDelete {
			cleared = true
			w.WriteHeader(http.StatusNoContent)
			return
		}
		row := `{"id":"%d","start":"2026-12-24T00:00:00Z","metadata":{"network":"tcp","host":"a.example","destinationPort":"443","inboundUser":"not-for-the-ui"},"chains":["node","Group"],"rule":"MATCH","error":"dial timeout","durationMs":5000}`
		rows := make([]string, 300)
		for i := range rows {
			rows[i] = fmt.Sprintf(row, i)
		}
		_, _ = fmt.Fprintf(w, `{"failedTotal":900,"connections":[%s]}`, strings.Join(rows, ","))
	}))
	defer srv.Close()
	a := &App{core: coreProcess{listen: strings.TrimPrefix(srv.URL, "http://")}}

	withDesyncCoreFeatures(t, "desync")
	if got := a.FetchFailedConnections(); got.Supported || len(got.Connections) != 0 {
		t.Fatalf("a core without the list: %+v", got)
	}
	withDesyncCoreFeatures(t, "failed-connections")
	got := a.FetchFailedConnections()
	if got.LastError != "" || !got.Supported || len(got.Connections) != maxFailedConnections {
		t.Fatalf("rows %d, error %q", len(got.Connections), got.LastError)
	}
	if first, last := got.Connections[0].ID, got.Connections[maxFailedConnections-1].ID; first != "299" || last != "44" {
		t.Fatalf("not the newest first: %s … %s", first, last)
	}
	if c := got.Connections[0]; c.Metadata.Host != "a.example" || c.Error != "dial timeout" || c.Chains[0] != "node" || c.DurationMS != 5000 {
		t.Fatalf("row %+v", c)
	}
	if err := a.ClearFailedConnections(); err != nil || !cleared {
		t.Fatalf("clear: %v, %v", cleared, err)
	}
	if err := (&App{}).ClearFailedConnections(); err == nil {
		t.Fatal("clearing without a core must fail")
	}
}

// The view needs the core's history, which is off unless the config asks for
// it: the pipeline does, whatever the profile says, and the core takes it.
func TestFailedConnectionsAreTurnedOn(t *testing.T) {
	restorePrefs(t)
	dir := t.TempDir()
	if err := runtimecfg.Write(runtimecfg.Input{
		DataDir: dir, SubURL: "https://example.com/sub", CtrlPort: 9090, MixedPort: 7890,
		Secret: "secret", Traffic: "rule", Env: currentRuntimeConfigEnv(),
	}, nil); err != nil {
		t.Fatal(err)
	}
	cfg := runtimecfgtest.ReadYAMLMap(t, filepath.Join(dir, "config.yaml"))
	section, _ := cfg["failed-connections"].(map[string]any)
	if section["enable"] != true || section["size"] != maxFailedConnections || section["max-age"] != 3600 {
		t.Fatalf("section: %v", cfg["failed-connections"])
	}
	bin := runtimecfgtest.CoreBinary()
	if bin == "" {
		t.Skip("no core binary available (set SLOTH_MIHOMO_BIN or run `pnpm run prebuild`)")
	}
	if err := runtimecfg.Preflight(bin, dir, currentRuntimeConfigPrefs()); err != nil {
		t.Fatalf("core rejected the section: %v", err)
	}
}
