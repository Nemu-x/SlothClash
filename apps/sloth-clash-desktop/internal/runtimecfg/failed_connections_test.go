package runtimecfg

import (
	"reflect"
	"testing"
)

func TestFailedConnectionsOverlayReplacesTheProfiles(t *testing.T) {
	want := map[string]any{"enable": true, "size": 256, "max-age": 3600}
	for _, fromProfile := range []any{nil, map[string]any{"enable": false}, "junk"} {
		m := map[string]any{"failed-connections": fromProfile}
		applyFailedConnectionsOverlay(m)
		if !reflect.DeepEqual(m["failed-connections"], want) {
			t.Errorf("%v: got %v", fromProfile, m["failed-connections"])
		}
	}
}
