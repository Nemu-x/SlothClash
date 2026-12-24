package runtimecfg

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFingerprintOverlayIsTheUsersChoice(t *testing.T) {
	for in, want := range map[string]string{"": "modern", "modern": "modern", " Compatibility ": "compatibility", "junk": "modern"} {
		// what the profile says does not matter
		m := map[string]any{"client-fingerprint-policy": "from-profile"}
		applyFingerprintOverlay(m, in)
		if m["client-fingerprint-policy"] != want {
			t.Errorf("%q: got %v, want %s", in, m["client-fingerprint-policy"], want)
		}
	}
}

// The header goes to the host the user added and to nobody it redirects to,
// also after the chain has left and come back or gone on.
func TestFingerprintHeaderStaysWithTheProvider(t *testing.T) {
	seen := map[string]string{}
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, _ := strings.Cut(r.Host, ":")
		seen[host+r.URL.Path] = r.Header.Get(FingerprintPolicyHeader)
		port := srv.URL[strings.LastIndex(srv.URL, ":"):]
		switch host + r.URL.Path {
		case "127.0.0.1/start":
			http.Redirect(w, r, "/same", http.StatusFound)
		case "127.0.0.1/same":
			http.Redirect(w, r, "http://localhost"+port+"/other", http.StatusFound)
		case "localhost/other":
			http.Redirect(w, r, "/third", http.StatusFound)
		default:
			_, _ = w.Write([]byte("proxies: []\n"))
		}
	}))
	defer srv.Close()

	if _, _, err := FetchSubscriptionBody(context.Background(), srv.URL+"/start", "", SubscriptionClient{FingerprintModern: true}); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"127.0.0.1/start": "modern", "127.0.0.1/same": "modern", "localhost/other": "", "localhost/third": ""}
	for k, v := range want {
		if got, ok := seen[k]; !ok || got != v {
			t.Errorf("%s: header %q (requested: %v), want %q", k, got, ok, v)
		}
	}

	clear(seen)
	if _, _, err := FetchSubscriptionBody(context.Background(), srv.URL+"/start", "", SubscriptionClient{}); err != nil {
		t.Fatal(err)
	}
	for k, v := range seen {
		if v != "" {
			t.Errorf("%s: header sent under compatibility", k)
		}
	}
}
