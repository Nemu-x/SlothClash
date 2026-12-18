//go:build !windows

package main

func installerLookupsChoice() (choice bool, known bool) { return false, false }
