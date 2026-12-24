// Package desync is the DPI-desync catalog shared by the config generation
// (which writes the managed proxies, groups and rules) and the runtime prober
// in main (which picks a working candidate per network): route names, the
// domains each route covers, and the candidate strategies.
package desync

import "strings"

// Route group names, and the key that marks a generated (managed) entry.
const YouTubeRoute = "SLOTH-DESYNC-YOUTUBE"
const DiscordRoute = "SLOTH-DESYNC-DISCORD"
const DiscordUDPRoute = "SLOTH-DESYNC-DISCORD-UDP"
const ManagedKey = "_sloth-desync-managed"

// CustomRoutePrefix starts the hidden group name of a custom-domain entry; the
// rest is the entry's stable ID (see CustomRoute).
const CustomRoutePrefix = "SLOTH-DESYNC-CUSTOM-"

// Domains routed through each route.
var YouTubeDomains = []string{"youtube.com", "youtu.be", "googlevideo.com", "ytimg.com", "youtubei.googleapis.com", "youtube.googleapis.com", "ggpht.com", "yt3.googleusercontent.com", "youtube-nocookie.com", "youtubekids.com", "yt.be"}
var DiscordDomains = []string{"discord.com", "discord.gg", "discordapp.com", "discordapp.net", "discord.media", "discordcdn.com", "discord.co", "discord.dev", "discord.gift", "discord.new", "discordstatus.com", "dis.gd"}

// Rules returns the managed rules sending domains through route.
func Rules(domains []string, route string) []string {
	var rules []string
	for _, domain := range domains {
		rules = append(rules, MatchRules("DOMAIN-SUFFIX", domain, route)...)
	}
	return rules
}

// MatchRules returns the managed rules sending what one matcher (DOMAIN,
// DOMAIN-SUFFIX or PROCESS-NAME with its value) matches through a Desync
// route: TCP, plus UDP/443 so the route's candidates can reject QUIC and the
// application falls back to TCP, where the transform applies.
func MatchRules(matcher, value, route string) []string {
	return []string{
		"AND,((NETWORK,udp),(DST-PORT,443),(" + matcher + "," + value + "))," + route,
		"AND,((NETWORK,tcp),(" + matcher + "," + value + "))," + route,
	}
}

// DiscordUDPRules returns the managed rule for Discord voice (UDP).
func DiscordUDPRules() []string {
	return []string{"AND,((NETWORK,udp),(PROCESS-NAME,Discord.exe),(DST-PORT,1024-65535))," + DiscordUDPRoute}
}

// CustomRoute is the hidden group of the custom entry with the given ID. The
// name follows the entry, not its list position, so removing or reordering
// entries never moves another entry's stored selection.
func CustomRoute(id string) string { return CustomRoutePrefix + id }

// CustomService is the cache/service key of a custom domain.
func CustomService(domain string) string { return "custom:" + domain }

// CustomServiceDomain returns the domain of a CustomService key.
func CustomServiceDomain(service string) (string, bool) {
	return strings.CutPrefix(service, "custom:")
}

// BuiltinDomainFor returns the built-in service ("youtube" or "discord") whose
// domain list already covers domain (equal to, or a subdomain of, one of its
// entries), or "".
func BuiltinDomainFor(domain string) string {
	for _, list := range []struct {
		service string
		domains []string
	}{{"youtube", YouTubeDomains}, {"discord", DiscordDomains}} {
		for _, d := range list.domains {
			if domain == d || strings.HasSuffix(domain, "."+d) {
				return list.service
			}
		}
	}
	return ""
}
