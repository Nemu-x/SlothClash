package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func geoTestDir(t *testing.T, config string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "runtime", "p1")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// A config without geo rules starts with no database and no request.
func TestEnsureGeoDataWithoutGeoRules(t *testing.T) {
	dir := geoTestDir(t, "rules: ['GEOIP,LAN,DIRECT','MATCH,DIRECT']\ngeox-url: {geosite: 'http://127.0.0.1:1/x'}\n")
	if err := (&App{}).ensureGeoData(dir, 0); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatalf("files %v", entries)
	}
}

// The profile's own source is used, and what is on disk afterwards stays.
func TestEnsureGeoDataDownloadsOnce(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		_, _ = w.Write([]byte("\x0a\x02cn"))
	}))
	defer srv.Close()
	dir := geoTestDir(t, "rules: ['GEOSITE,cn,DIRECT']\ngeox-url: {geosite: '"+srv.URL+"/g.dat'}\n")
	a := &App{}
	for range 2 {
		if err := a.ensureGeoData(dir, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "geosite.dat")); err != nil || hits != 1 {
		t.Fatalf("%d requests, %v", hits, err)
	}
}

// Another Connect or a Disconnect ends a download that hangs, and one that
// came while the config was still being written prevents it.
func TestEnsureGeoDataIsCancelledByTheNextConnect(t *testing.T) {
	a := &App{}
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		hits++
		a.connectGen.Add(1)
		<-r.Context().Done()
	}))
	defer srv.Close()
	dir := geoTestDir(t, "rules: ['GEOSITE,cn,DIRECT']\ngeox-url: {geosite: '"+srv.URL+"'}\n")
	start := time.Now()
	for range 2 { // the second call starts out superseded
		if err := a.ensureGeoData(dir, 0); !errors.Is(err, errConnectAborted) {
			t.Fatalf("got %v", err)
		}
	}
	if d := time.Since(start); hits != 1 || d > 10*time.Second {
		t.Fatalf("%d requests in %s", hits, d)
	}
}

func TestNoGeoDataInTheBundle(t *testing.T) {
	entries, err := bundledResources.ReadDir("build/resources")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		low := strings.ToLower(e.Name())
		if strings.HasSuffix(low, ".dat") || strings.HasSuffix(low, "mmdb") || strings.HasSuffix(low, ".metadb") || strings.HasPrefix(low, "geo") {
			t.Errorf("%s is bundled", e.Name())
		}
	}
}
