package main

import (
	"context"
	"errors"
	"strings"
	"time"

	"SlothClashDesktop/internal/desync"
)

// desyncProbeSpec is what a built-in service's probe URL has to answer.
type desyncProbeSpec struct {
	// expected is the only status range that counts (the core's `expected`).
	expected string
	// minBytes > 0 marks a volume target: the body is known to be larger, and
	// that much of it has to arrive. A network that freezes a connection after
	// its first kilobytes passes every small target.
	minBytes int
	// capture is how much of the body to return.
	capture int
	// timeout ends the probe in the core (0: 10 s, the caller's ends it first).
	timeout time.Duration
}

// desyncProbeSpecs are the probe URLs of the built-in services. A service is
// more than its page: each host below carries a part of it, and filters treat
// them differently, so a strategy has to pass all of them. Statuses and sizes
// were measured 2026-12-25.
var desyncProbeSpecs = map[string]desyncProbeSpec{
	"https://www.youtube.com/generate_204": {expected: "204"},
	// Names the video servers this network is given; about 50 bytes.
	desyncVideoMapping: {expected: "200", capture: 256},
	// About 900 KB.
	"https://www.youtube.com/": {expected: "200", minBytes: desyncVolumeMinBytes},
	// The API of the apps and of the player.
	"https://youtubei.googleapis.com/generate_204": {expected: "204"},
	// Thumbnails and channel pictures.
	"https://i.ytimg.com/generate_204":   {expected: "204"},
	"https://yt3.ggpht.com/generate_204": {expected: "204"},

	"https://discord.com/api/v10/gateway": {expected: "200"},
	// The WebSocket that delivers messages; a plain GET is answered 404.
	"https://gateway.discord.gg/": {expected: "404"},
	// About 67 KB.
	"https://discord.com/login": {expected: "200", minBytes: desyncVolumeMinBytes},
	// Attachments and pictures: a default soundboard sound, 46 KB.
	"https://cdn.discordapp.com/soundboard-sounds/2": {expected: "200", minBytes: desyncVolumeMinBytes},
}

// desyncSmallHello after a target repeats its probe with desyncCompactHello.
const desyncSmallHello = "#small-hello"

// desyncTargets are the probes of a service, the cheapest and most telling
// first: how far a candidate gets also ranks the partly working ones. The
// probes with a small ClientHello are last, so a strategy that fails only them
// ranks above every other: see acceptDesyncBrowserOnly.
func desyncTargets(service string) []string {
	targets := desyncBrowserTargets(service)
	if !desyncHelloCoreSupported() {
		return targets // the core would send the same hello twice
	}
	if service == "youtube" {
		return append(targets, targets[0]+desyncSmallHello, desyncVideoTarget+desyncSmallHello)
	}
	return append(targets, "https://gateway.discord.gg/"+desyncSmallHello)
}

// desyncBrowserTargets are the probes with a browser's ClientHello: what has to
// pass for the service to work.
func desyncBrowserTargets(service string) []string {
	if service == "youtube" {
		return []string{
			"https://www.youtube.com/generate_204",
			desyncVideoTarget,
			"https://www.youtube.com/",
			"https://youtubei.googleapis.com/generate_204",
			"https://i.ytimg.com/generate_204",
			"https://yt3.ggpht.com/generate_204",
		}
	}
	return []string{
		"https://discord.com/api/v10/gateway",
		"https://gateway.discord.gg/",
		"https://discord.com/login",
		"https://cdn.discordapp.com/soundboard-sounds/2",
	}
}

// desyncVideoTarget stands for the video servers of YouTube: probeDesyncVideo.
const desyncVideoTarget = "youtube-video"

// desyncVideoTimeout is for the second of the two requests that have to fit
// into desyncProbeTimeout.
const desyncVideoTimeout = 3 * time.Second

const desyncVideoMapping = "https://redirector.googlevideo.com/report_mapping?di=no"

// desyncVideoHost returns the first video server of the cluster named in the
// answer of report_mapping, "" when there is none in it. The answer is
// "<address> => <cluster> (<range>)". The server names spell the cluster with
// a fixed substitution of letters and digits.
func desyncVideoHost(mapping string) string {
	_, rest, ok := strings.Cut(mapping, "=>")
	fields := strings.Fields(rest)
	if !ok || len(fields) == 0 || len(fields[0]) > 40 {
		return ""
	}
	const digits = "0123456789abcdefghijklmnopqrstuvwxyz"
	name := []byte(strings.ToLower(fields[0]))
	for i, c := range name {
		if c == '-' && i > 0 && i < len(name)-1 {
			continue
		}
		at := strings.IndexByte(digits, c)
		if at < 0 {
			return ""
		}
		name[i] = digits[(7*at+7)%36]
	}
	return "r1---sn-" + string(name) + ".googlevideo.com"
}

// probeDesyncVideo tests what plays: first the host that hands out the video
// servers, then the server it names for this network. Providers keep them in
// their own network, where another filter can be in the way: a strategy that
// opens the page and the redirector may still not get one byte of a video.
//
// The server's name is derived, so not reaching it (no such name, no answer at
// its address) is not held against the strategy. A connection that is made and
// then broken is.
func probeDesyncVideo(ctx context.Context, endpoint, secret, route, hello string) (int, error) {
	first, err := desyncTransfer(ctx, endpoint, secret, route, desyncVideoMapping, hello, desyncProbeSpecs[desyncVideoMapping])
	if err != nil {
		return 0, err
	}
	host := desyncVideoHost(first.Body)
	if host == "" {
		return first.Delay, nil
	}
	// Any answer will do: the certificate was verified. The core's own timeout
	// has to end it, since only the core knows whether there was a connection.
	timeout := desyncVideoTimeout
	if deadline, ok := ctx.Deadline(); ok {
		// The caller's limit would hide whether there was a connection. With
		// too little left to tell, it ends the probe.
		if left := time.Until(deadline) - 250*time.Millisecond; left > desyncVideoTimeout/2 {
			timeout = min(timeout, left)
		}
	}
	_, err = desyncTransfer(ctx, endpoint, secret, route, "https://"+host+"/generate_204", hello, desyncProbeSpec{expected: "200-499", timeout: timeout})
	var failed *desyncTransferError
	if errors.As(err, &failed) && !failed.Connected {
		err = nil
	}
	return first.Delay, err
}

// errDesyncCoreUnavailable marks a probe the core did not run: its controller
// did not answer, or the outbound is not there (a reload in progress).
var errDesyncCoreUnavailable = errors.New("core did not run the probe")

// desyncInconclusive reports a failure that says nothing about the strategy:
// the probe was not run, or this computer has no network.
func desyncInconclusive(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errDesyncCoreUnavailable) || errors.Is(err, context.Canceled) {
		return true
	}
	// The core joins the errors of the addresses it tried, one per line. That
	// there is no route to an IPv6 one says nothing when an IPv4 one refused.
	for line := range strings.Lines(strings.ToLower(err.Error())) {
		if strings.TrimSpace(line) != "" && !strings.Contains(line, "unreachable network") && !strings.Contains(line, "network is unreachable") {
			return false
		}
	}
	return true
}

// Errors of a search that found no strategy.
var (
	// errDesyncExhausted: every candidate was tried and failed.
	errDesyncExhausted = errors.New("no candidate passed")
	// errDesyncSkipped: the others failed, but some never got to send their
	// fake, so the search is not finished.
	errDesyncSkipped = errors.New("no candidate passed, some were not tested: probe slots busy")
)

// desyncProbeTimeout bounds one probe of a search.
const desyncProbeTimeout = 5 * time.Second

// desyncBusyRetries is how often a busy probe is repeated before its candidate
// is skipped.
const desyncBusyRetries = 2

// chooseDesyncTCP returns the first candidate that passes every target in two
// independent rounds, rather than rewarding a single warm connection or a
// filtered site's error page. A probe that proves nothing about the strategy
// is not held against it: a busy one is repeated and then skipped (recorded
// with its busy error), an inconclusive one ends the search with its error.
func chooseDesyncTCP(ctx context.Context, targets []string, candidates []desync.Candidate, probe func(context.Context, desync.Candidate, string) error, record func(desync.Candidate, int, error, time.Duration)) (desync.Candidate, error) {
	skipped := false
	for i, c := range candidates {
		if ctx.Err() != nil {
			return desync.Candidate{}, ctx.Err()
		}
		start := time.Now()
		var err error
		for round := 0; round < 2 && err == nil; round++ {
			for _, target := range targets {
				attempt := func() error {
					one, cancel := context.WithTimeout(ctx, desyncProbeTimeout)
					defer cancel()
					return probe(one, c, target)
				}
				err = attempt()
				for retry := 0; retry < desyncBusyRetries && desyncFakeBusy(err) && desyncWait(ctx, desyncBusyPause); retry++ {
					err = attempt()
				}
				if err != nil {
					break
				}
			}
		}
		if ctx.Err() != nil {
			err = ctx.Err()
		} else if desyncInconclusive(err) {
			return desync.Candidate{}, err
		} else if desyncFakeBusy(err) {
			skipped = true
			record(c, i+1, err, time.Since(start))
			continue
		}
		record(c, i+1, err, time.Since(start))
		if ctx.Err() != nil {
			return desync.Candidate{}, ctx.Err()
		}
		if err == nil {
			return c, nil
		}
	}
	if skipped {
		return desync.Candidate{}, errDesyncSkipped
	}
	return desync.Candidate{}, errDesyncExhausted
}
