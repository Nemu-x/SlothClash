package runtimecfg

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A subscription URL is a credential: a failed download may name the host only,
// in what the UI shows and in what goes to the log.
func TestSubscriptionErrorHidesTheURL(t *testing.T) {
	loop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/PATHTOKEN?token=QUERYTOKEN", http.StatusFound)
	}))
	defer loop.Close()
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	for name, base := range map[string]string{"refused": dead.URL, "redirect loop": loop.URL} {
		_, _, err := FetchSubscriptionBody(context.Background(), base+"/PATHTOKEN?token=QUERYTOKEN", "", SubscriptionClient{})
		if err == nil {
			t.Fatalf("%s: no error", name)
		}
		if msg := err.Error(); strings.Contains(msg, "TOKEN") || !strings.Contains(msg, strings.TrimPrefix(base, "http://")) {
			t.Errorf("%s: %s", name, msg)
		}
		if name == "redirect loop" && !errors.Is(err, ErrTooManyRedirects) {
			t.Errorf("%s: the cause is lost: %v", name, err)
		}
	}
}
