package runtimecfg

import (
	"net/http"
	"strings"
)

// FingerprintPolicyHeader tells the subscription provider that the client's
// generic fingerprints are current (docs/fingerprints.md). It is this app's
// own contract: the only value ever sent is "modern", and nothing the server
// answers changes a fingerprint.
const FingerprintPolicyHeader = "X-Client-Fingerprint-Policy"

// NormalizeFingerprintPolicy returns modern|compatibility; anything else is
// the default, modern.
func NormalizeFingerprintPolicy(v string) string {
	if strings.EqualFold(strings.TrimSpace(v), "compatibility") {
		return "compatibility"
	}
	return "modern"
}

// applyFingerprintOverlay writes the policy the generic client-fingerprint
// names follow (core patch 0047). It is always the user's: the names in the
// profile stay as the provider wrote them.
func applyFingerprintOverlay(m map[string]any, policy string) {
	m["client-fingerprint-policy"] = NormalizeFingerprintPolicy(policy)
}

// CheckSubscriptionRedirect is the redirect policy of every subscription
// request: a bounded number of hops, and the fingerprint policy header only for
// the host the user added. net/http copies the first request's headers onto
// each hop before it asks here, so the header has to go on every hop.
func CheckSubscriptionRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= SubscriptionMaxRedirects {
		return ErrTooManyRedirects
	}
	if len(via) > 0 && !strings.EqualFold(req.URL.Hostname(), via[0].URL.Hostname()) {
		req.Header.Del(FingerprintPolicyHeader)
	}
	return nil
}
