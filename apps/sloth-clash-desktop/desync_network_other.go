//go:build !windows

package main

// desyncGatewayParts: the default routers are read on Windows only.
func desyncGatewayParts() []string { return nil }
