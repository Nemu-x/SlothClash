package runtimecfg

// FailedConnectionsSize is how many failed connections the core keeps for the
// Failed view of the Connections screen.
const FailedConnectionsSize = 256

// applyFailedConnectionsOverlay turns the core's history of failed connections
// on (core patch 0048, off by default there). The view belongs to the app, so
// the section of a profile does not decide it. A core without the patch
// ignores the key.
func applyFailedConnectionsOverlay(m map[string]any) {
	m["failed-connections"] = map[string]any{"enable": true, "size": FailedConnectionsSize, "max-age": 3600}
}
