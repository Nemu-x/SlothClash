package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
		row := `{"id":"x","start":"2026-12-24T00:00:00Z","metadata":{"network":"tcp","host":"a.example","destinationPort":"443","inboundUser":"not-for-the-ui"},"chains":["node","Group"],"rule":"MATCH","error":"dial timeout","durationMs":5000}`
		_, _ = fmt.Fprintf(w, `{"failedTotal":900,"connections":[%s]}`, strings.TrimSuffix(strings.Repeat(row+",", 300), ","))
	}))
	defer srv.Close()
	a := &App{core: coreProcess{listen: strings.TrimPrefix(srv.URL, "http://")}}

	withDesyncCoreFeatures(t, "desync")
	if got := a.FetchFailedConnections(); got.Supported || len(got.Connections) != 0 {
		t.Fatalf("a core without the list: %+v", got)
	}
	withDesyncCoreFeatures(t, "failed-connections")
	got := a.FetchFailedConnections()
	if got.LastError != "" || !got.Supported || got.Total != 900 || len(got.Connections) != maxFailedConnections {
		t.Fatalf("total %d, rows %d, error %q", got.Total, len(got.Connections), got.LastError)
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
