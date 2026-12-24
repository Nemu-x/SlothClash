package geodata

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func dat(entries ...string) []byte {
	var b []byte
	for _, e := range entries {
		b = append(append(b, 1<<3|2, byte(len(e))), e...)
	}
	return b
}

func parse(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := yaml.Unmarshal([]byte(s), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestNeeded(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "cls.yaml"), []byte("payload:\n  # - GEOSITE,no\n  - 'DOMAIN,a.example'\n  - IP-ASN,64500\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		cfg  string
		want []Kind
	}{
		"nothing":             {"rules: [DOMAIN-SUFFIX,geosite.example,DIRECT, MATCH,PROXY]", nil},
		"names are not rules": {"proxies: [{name: 'GEOIP,CN'}]\nrules: ['MATCH,GEOSITE']", nil},
		"lan is built in":     {"rules: ['GEOIP,LAN,DIRECT,no-resolve', 'MATCH,PROXY']", nil},
		"mmdb mode":           {"rules: ['GEOIP,CN,DIRECT']", []Kind{MMDB}},
		"dat mode":            {"geodata-mode: true\nrules: ['geoip,cn,DIRECT', 'GEOSITE,cn,DIRECT']", []Kind{GeoSite, GeoIP}},
		"source":              {"rules: ['SRC-GEOIP,CN,DIRECT','SRC-IP-ASN,64500,DIRECT']", []Kind{MMDB, ASN}},
		"nested":              {"rules: ['AND,((NETWORK,UDP),(OR,((GEOSITE,cn),(DOMAIN,a)))),DIRECT']", []Kind{GeoSite}},
		"sub-rules":           {"sub-rules: {a: ['IP-ASN,64500,DIRECT']}", []Kind{ASN}},
		"sub-rule condition":  {"rules: ['SUB-RULE,(GEOSITE,cn),a']", []Kind{GeoSite}},
		"policy":              {"dns: {nameserver-policy: {'geosite:cn,private': system}}", []Kind{GeoSite}},
		"fake-ip-filter":      {"dns: {fake-ip-filter: ['*.lan', 'geosite:cn']}", []Kind{GeoSite}},
		"fake-ip rules":       {"dns: {fake-ip-filter-mode: rule, fake-ip-filter: ['GEOSITE,cn,fake-ip']}", []Kind{GeoSite}},
		"fallback default":    {"dns: {fallback: [1.1.1.1]}", []Kind{MMDB}},
		"fallback no geoip":   {"dns: {fallback: [1.1.1.1], fallback-filter: {geoip: false, geosite: [gfw]}}", []Kind{GeoSite}},
		"filter alone":        {"dns: {fallback: [], fallback-filter: {geoip: true, geosite: [gfw]}}", nil},
		"sniffer":             {"sniffer: {skip-domain: ['geosite:cn'], skip-dst-address: ['geoip:cn','geoip:lan']}", []Kind{GeoSite, MMDB}},
		"inline provider":     {"rule-providers: {a: {type: inline, behavior: classical, payload: ['GEOSITE,cn']}}", []Kind{GeoSite}},
		"cached provider":     {"rule-providers: {a: {type: http, behavior: classical, path: ./cls.yaml}}", []Kind{ASN}},
		"domain provider":     {"rule-providers: {a: {type: http, behavior: domain, path: ./cls.yaml}}", nil},
	} {
		t.Run(name, func(t *testing.T) {
			needs := Needed(parse(t, tc.cfg), dir)
			var got []Kind
			for _, k := range Kinds {
				if _, ok := needs[k]; ok {
					got = append(got, k)
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", needs, tc.want)
			}
		})
	}
}

type mirror struct {
	*httptest.Server
	hits int
}

func serve(t *testing.T, h http.HandlerFunc) *mirror {
	m := &mirror{}
	m.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { m.hits++; h(w, r) }))
	t.Cleanup(m.Close)
	return m
}

func body(b []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(b) }
}

func provider(t *testing.T, custom string, defaults ...string) *Provider {
	return &Provider{
		Dir: t.TempDir(), Sources: Sources{URLs: map[Kind]string{GeoSite: custom}, Pins: map[Kind]string{}},
		defaults: map[Kind][]string{GeoSite: defaults}, stall: 300 * time.Millisecond,
	}
}

var needSite = Needs{GeoSite: "GEOSITE,cn,DIRECT"}

func files(t *testing.T, dir string) (names []string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return
}

func TestNothingNeededNothingDownloaded(t *testing.T) {
	m := serve(t, body(dat("a")))
	p := provider(t, "", m.URL)
	if got, err := p.Ensure(context.Background(), Needs{}); err != nil || len(got) != 0 || m.hits != 0 || len(files(t, p.Dir)) != 0 {
		t.Fatalf("%v %v, %d requests, %v", got, err, m.hits, files(t, p.Dir))
	}
}

// An existing database, however old and under whatever case, is left alone.
func TestExistingFileHasPriority(t *testing.T) {
	m := serve(t, body(dat("new")))
	p := provider(t, m.URL, m.URL)
	old := filepath.Join(p.Dir, "GeoSite.dat")
	if err := os.WriteFile(old, dat("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Ensure(context.Background(), needSite); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(old); m.hits != 0 || string(b) != string(dat("old")) {
		t.Fatalf("%d requests, file %q", m.hits, b)
	}
	// an explicit update replaces that very file
	if err := p.Download(context.Background(), GeoSite); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(old); string(b) != string(dat("new")) || len(files(t, p.Dir)) != 1 {
		t.Fatalf("file %q, %v", b, files(t, p.Dir))
	}
}

func TestSourcesInOrder(t *testing.T) {
	custom := serve(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(404) })
	html := serve(t, body([]byte("<html>")))
	stalls := serve(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(dat("part"))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	good := serve(t, body(dat("good")))
	unused := serve(t, body(dat("unused")))
	p := provider(t, custom.URL, html.URL, stalls.URL, good.URL, unused.URL)
	var asked []string
	p.OnDownload = func(_ Kind, u string) { asked = append(asked, u) }
	if got, err := p.Ensure(context.Background(), needSite); err != nil || !slices.Equal(got, []Kind{GeoSite}) {
		t.Fatal(got, err)
	}
	if want := []string{custom.URL, html.URL, stalls.URL, good.URL}; !slices.Equal(asked, want) {
		t.Fatalf("asked %v, want %v", asked, want)
	}
	if n := files(t, p.Dir); !slices.Equal(n, []string{"geosite.dat"}) {
		t.Fatalf("files %v", n)
	}
}

func TestAllSourcesFail(t *testing.T) {
	bad := serve(t, body([]byte("junk")))
	p := provider(t, "http://user:pass@"+strings.TrimPrefix(bad.URL, "http://")+"/x?token=secret", bad.URL)
	damaged := filepath.Join(p.Dir, "geosite.dat")
	if err := os.WriteFile(damaged, []byte("damaged"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := p.Ensure(context.Background(), needSite)
	if err == nil {
		t.Fatal("a missing database must be an error")
	}
	for _, s := range []string{"geosite.dat", "GEOSITE,cn,DIRECT", bad.URL + "/x: "} {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("%q is not in the message: %v", s, err)
		}
	}
	for _, s := range []string{"secret", "pass"} {
		if strings.Contains(err.Error(), s) {
			t.Errorf("the message leaks %q: %v", s, err)
		}
	}
	if b, _ := os.ReadFile(damaged); string(b) != "damaged" || len(files(t, p.Dir)) != 1 {
		t.Fatalf("file %q, %v", b, files(t, p.Dir))
	}
	if bad.hits != 2 {
		t.Fatalf("%d requests for two sources", bad.hits)
	}
}

func TestPin(t *testing.T) {
	want := dat("pinned")
	wrong, right := serve(t, body(dat("other"))), serve(t, body(want))
	p := provider(t, wrong.URL, right.URL)
	p.Sources.Pins[GeoSite] = fmt.Sprintf("%x", sha256.Sum256(want))
	if err := os.WriteFile(filepath.Join(p.Dir, "geosite.dat"), dat("unpinned"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Ensure(context.Background(), needSite); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(p.Dir, "geosite.dat")); string(b) != string(want) {
		t.Fatalf("file %q", b)
	}
}

func TestCancel(t *testing.T) {
	hang := serve(t, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	next := serve(t, body(dat("x")))
	p := provider(t, hang.URL, next.URL)
	p.stall = 10 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := p.Ensure(ctx, needSite); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if next.hits != 0 || len(files(t, p.Dir)) != 0 {
		t.Fatalf("%d further requests, files %v", next.hits, files(t, p.Dir))
	}
}

func TestSiblingBeforeNetwork(t *testing.T) {
	m := serve(t, body(dat("net")))
	sibling := func(cfg string, data []byte, age time.Duration) string {
		dir := t.TempDir()
		_ = os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(cfg), 0o644)
		f := filepath.Join(dir, "geosite.dat")
		_ = os.WriteFile(f, data, 0o644)
		at := time.Now().Add(-age)
		_ = os.Chtimes(f, at, at)
		return dir
	}
	p := provider(t, "", m.URL)
	p.Siblings = []string{
		sibling("geox-url: {geosite: https://other.example/x}", dat("other"), 0),
		sibling("{}", []byte("damaged"), 0),
		sibling("{}", dat("older"), 48*time.Hour),
		sibling("{}", dat("newer"), 24*time.Hour),
	}
	if got, err := p.Ensure(context.Background(), needSite); err != nil || len(got) != 0 || m.hits != 0 {
		t.Fatal(got, err, m.hits)
	}
	path := filepath.Join(p.Dir, "geosite.dat")
	b, _ := os.ReadFile(path)
	st, _ := os.Stat(path)
	if string(b) != string(dat("newer")) || time.Since(st.ModTime()) < 23*time.Hour {
		t.Fatalf("file %q from %v", b, st.ModTime())
	}
}

func TestCheckMMDB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.mmdb")
	for data, ok := range map[string]bool{"<html>": false, "tree\xAB\xCD\xEFMaxMind.com meta": true} {
		_ = os.WriteFile(path, []byte(data), 0o644)
		if got := CheckFile(ASN, path) == nil; got != ok {
			t.Errorf("%q: %v", data, got)
		}
	}
}
