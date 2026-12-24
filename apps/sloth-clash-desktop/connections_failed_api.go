package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

// FailedConnection is a connection whose outbound could not be reached. The
// core (patch 0048) keeps the last 256 of them in memory; the error text comes
// redacted from there.
type FailedConnection struct {
	ID          string         `json:"id"`
	Metadata    ConnectionMeta `json:"metadata"`
	Start       string         `json:"start,omitempty"`
	Chains      []string       `json:"chains,omitempty"`
	Rule        string         `json:"rule,omitempty"`
	RulePayload string         `json:"rulePayload,omitempty"`
	Error       string         `json:"error"`
	DurationMS  int64          `json:"durationMs,omitempty"`
}

// FailedConnectionsOverview is the Failed view of the Connections screen.
type FailedConnectionsOverview struct {
	Supported   bool               `json:"supported"` // false: the core has no such list
	Total       int64              `json:"total"`     // since the core started or the last clear
	Connections []FailedConnection `json:"connections"`
	LastError   string             `json:"lastError,omitempty"`
}

// maxFailedConnections is the core's own bound, kept here as well.
const maxFailedConnections = 256

func (a *App) coreEndpoint() (ep, secret string) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return strings.TrimSpace(a.effectiveCoreEndpointLocked()), a.core.secret
}

// FetchFailedConnections reads GET /connections/failed, newest first.
func (a *App) FetchFailedConnections() FailedConnectionsOverview {
	out := FailedConnectionsOverview{Supported: embeddedCoreHas("failed-connections"), Connections: []FailedConnection{}}
	ep, secret := a.coreEndpoint()
	if ep == "" || !out.Supported {
		return out
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	resp, err := coreDoWithEndpoint(ctx, ep, secret, http.MethodGet, "/connections/failed", nil)
	if err != nil {
		out.LastError = err.Error()
		return out
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		out.Supported = false
		return out
	}
	if resp.StatusCode != http.StatusOK {
		out.LastError = "GET /connections/failed: HTTP " + resp.Status
		return out
	}
	body, err := readBounded(resp.Body, "GET /connections/failed", coreConnectionsMaxJSONBytes)
	if err != nil {
		out.LastError = err.Error()
		return out
	}
	var raw struct {
		FailedTotal int64              `json:"failedTotal"`
		Connections []FailedConnection `json:"connections"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		out.LastError = err.Error()
		return out
	}
	out.Total = raw.FailedTotal
	out.Connections = append(out.Connections, raw.Connections[:min(len(raw.Connections), maxFailedConnections)]...)
	return out
}

// ClearFailedConnections empties the core's list and its counter.
func (a *App) ClearFailedConnections() error {
	ep, secret := a.coreEndpoint()
	if ep == "" {
		return errors.New("core controller is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	resp, err := coreDoWithEndpoint(ctx, ep, secret, http.MethodDelete, "/connections/failed", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return errors.New("clear failed connections: HTTP " + resp.Status)
	}
	return nil
}
