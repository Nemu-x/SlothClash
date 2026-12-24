package main

import (
	"crypto/sha256"
	"encoding/hex"

	"net"
	"net/netip"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"SlothClashDesktop/internal/desync"
)

// desyncCaps is what the desync library implements on this OS; the config
// generation and the calibration only use strategies it covers. A variable
// so tests pin one platform's set.
var desyncCaps = desync.Platform

type DesyncNetworkCache struct {
	Network string `json:"network"`
	YouTube string `json:"youtube,omitempty"`
	Discord string `json:"discord,omitempty"`
	Voice   string `json:"voice,omitempty"`
	// Custom maps a custom entry key (domain, or preset:<id>) to its winner
	// (desync.CacheEntry.Custom).
	Custom  map[string]string `json:"custom,omitempty"`
	Updated int64             `json:"updated"`
}

// desyncCacheRevision names what a cached winner has passed. Change it with the
// probe targets: a winner of weaker checks is not one of the current ones.
const desyncCacheRevision = "desync-auto-v2"

// desyncNetworkKey identifies the network this computer is on, for the winner
// cache and to end a calibration that began on another one. It is a digest only;
// neither addresses nor interface identifiers leave this helper. The embedded
// core (and with it the desync library) is part of it: a cached strategy belongs
// to the build that tested it.
func desyncNetworkKey() string {
	return desyncNetworkDigest(desyncNetworkParts())
}

func desyncNetworkDigest(parts []string) string {
	parts = append([]string(nil), parts...)
	sort.Strings(parts)
	build, _ := bundledResources.ReadFile(embeddedCoreBuildFile)
	sum := sha256.Sum256(append([]byte(desyncCacheRevision+"\n"+strings.Join(parts, "\n")), build...))
	return hex.EncodeToString(sum[:12])
}

// desyncNetworkParts prefers the networks this computer has a router on
// (desyncGatewayParts): virtual adapters that come and go, and a new address in
// the same network, are no network change. Where the platform does not tell, it
// falls back to the addresses of every interface.
func desyncNetworkParts() []string {
	if parts := desyncGatewayParts(); len(parts) > 0 {
		return parts
	}
	var parts []string
	interfaces, _ := net.Interfaces()
	for _, i := range interfaces {
		if desyncOwnAdapter(i.Name) || i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, _ := i.Addrs()
		for _, a := range addresses {
			prefix, err := netip.ParsePrefix(a.String())
			if err != nil || desyncOwnAddress(prefix.Addr()) || prefix.Addr().IsLinkLocalUnicast() {
				continue
			}
			value := prefix.String()
			if prefix.Addr().Is6() {
				value = desyncIPv6Network(prefix) // privacy addresses change by the hour
			}
			parts = append(parts, i.Name+":"+value)
		}
	}
	sort.Strings(parts)
	return slices.Compact(parts)
}

func desyncIPv6Network(prefix netip.Prefix) string {
	bits := prefix.Bits()
	if bits > 64 {
		bits = 64
	}
	network, _ := prefix.Addr().WithZone("").Prefix(bits)
	return network.String()
}

func desyncOwnAdapter(name string) bool {
	name = strings.ToLower(name)
	return strings.Contains(name, "sloth") || strings.Contains(name, "wintun") || strings.HasPrefix(name, "utun")
}

// desyncOwnAddress reports an address of the core's TUN.
func desyncOwnAddress(a netip.Addr) bool {
	return netip.MustParsePrefix("198.18.0.0/15").Contains(a.Unmap())
}

// desyncGateway is a router this computer is connected to.
type desyncGateway struct {
	adapter, network, address string
	// mac is the router's link address, "" while the system has not resolved it.
	mac string
}

// desyncGatewayMACs remembers the link address last seen for a router, so that
// a neighbour entry that is missing for a moment does not look like another
// network.
var desyncGatewayMACs = struct {
	sync.Mutex
	seen map[string]string
}{seen: map[string]string{}}

// gatewayParts describes the networks behind gateways. The router's link address
// tells apart two networks that use the same private addresses (at home and at
// work, both 192.168.1.0/24 behind 192.168.1.1).
func gatewayParts(gateways []desyncGateway) []string {
	desyncGatewayMACs.Lock()
	defer desyncGatewayMACs.Unlock()
	var parts []string
	for _, g := range gateways {
		place := g.adapter + ":" + g.network + ":" + g.address
		if g.mac == "" {
			g.mac = desyncGatewayMACs.seen[place]
		} else {
			if len(desyncGatewayMACs.seen) >= 64 {
				clear(desyncGatewayMACs.seen)
			}
			desyncGatewayMACs.seen[place] = g.mac
		}
		parts = append(parts, place+":"+g.mac)
	}
	sort.Strings(parts)
	return slices.Compact(parts)
}

// desyncCacheEntries converts the persisted winner cache to the catalog's type
// (same fields; DesyncNetworkCache only adds the JSON tags).
func desyncCacheEntries(cache []DesyncNetworkCache) []desync.CacheEntry {
	if len(cache) == 0 {
		return nil
	}
	out := make([]desync.CacheEntry, len(cache))
	for i, c := range cache {
		out[i] = desync.CacheEntry(c)
	}
	return out
}

func desyncCachedSelection(network, service string) string {
	return desync.CachedSelection(desyncCacheEntries(currentDesktopPrefs().DesyncCache), network, service)
}

// desyncRefreshEvery is how often a winner that keeps passing its checks is
// saved again.
const desyncRefreshEvery = time.Hour

// refreshDesyncSelection keeps the cached winner of a service that just passed
// its check from expiring while it works.
func refreshDesyncSelection(network, service string) {
	prefsMu.RLock()
	var updated int64
	for _, c := range prefsCurrent.DesyncCache {
		if c.Network == network {
			updated = c.Updated
		}
	}
	prefsMu.RUnlock()
	if updated == 0 || time.Since(time.Unix(updated, 0)) < desyncRefreshEvery {
		return
	}
	if id := desyncCachedSelection(network, service); id != "" {
		saveDesyncSelection(network, service, id)
	}
}

func saveDesyncSelection(network, service, id string) {
	prefsMu.Lock()
	defer prefsMu.Unlock()
	entries := append([]DesyncNetworkCache(nil), prefsCurrent.DesyncCache...)
	var entry DesyncNetworkCache
	filtered := []DesyncNetworkCache{}
	for _, c := range entries {
		if c.Network == network {
			entry = c
		} else {
			filtered = append(filtered, c)
		}
	}
	entry.Network = network
	entry.Updated = time.Now().Unix()
	if domain, ok := desync.CustomServiceDomain(service); ok {
		// Keep winners of current entries only (the active profile's and
		// the other profiles'), so the cache stays bounded by the entries.
		current := map[string]bool{}
		for _, e := range sanitizeDesyncCustom(prefsCurrent.Desync.Custom) {
			if e.calibrated() {
				current[e.key()] = true
			}
		}
		for key := range desyncOtherProfileKeys {
			current[key] = true
		}
		custom := map[string]string{}
		for d, winner := range entry.Custom {
			if current[d] {
				custom[d] = winner
			}
		}
		custom[domain] = id
		entry.Custom = custom
	}
	switch service {
	case "youtube":
		entry.YouTube = id
	case "discord":
		entry.Discord = id
	case "voice":
		entry.Voice = id
	}
	filtered = append(filtered, entry)
	if len(filtered) > 6 {
		filtered = filtered[len(filtered)-6:]
	}
	prefsCurrent.DesyncCache = filtered
	savePrefsBestEffort(prefsCurrent)
}
