package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"SlothClashDesktop/internal/runtimecfg"
)

func TestSubscriptionPeekErrorHidesTheURL(t *testing.T) {
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	out, err := fetchSubscriptionPeekHeaders(context.Background(), dead.URL+"/PATHTOKEN?token=QUERYTOKEN", "ua", runtimecfg.SubscriptionClient{})
	if err == nil || strings.Contains(err.Error()+out.LastError, "TOKEN") || !strings.Contains(out.LastError, dead.URL) {
		t.Fatalf("err %v, lastError %q", err, out.LastError)
	}
}
