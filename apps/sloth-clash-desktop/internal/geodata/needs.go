// Package geodata provides the geo databases a mihomo config refers to. The
// app ships none: it finds out which ones the final config needs, keeps those
// already on disk and downloads the rest before the core starts.
package geodata

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Kind is one database, named by its key in geox-url and geox-sha256.
type Kind string

const (
	GeoIP   Kind = "geoip"   // .dat, geodata-mode: true
	MMDB    Kind = "mmdb"    // the same job with geodata-mode: false
	GeoSite Kind = "geosite" // .dat in both modes
	ASN     Kind = "asn"
)

// Kinds lists every database in display order.
var Kinds = []Kind{GeoSite, GeoIP, MMDB, ASN}

// fileNames are the names mihomo looks for in its home directory, ignoring
// case; the first is the one the app writes.
var fileNames = map[Kind][]string{
	GeoIP:   {"geoip.dat"},
	MMDB:    {"Country.mmdb", "geoip.metadb", "geoip.db"},
	GeoSite: {"geosite.dat"},
	ASN:     {"ASN.mmdb"},
}

// FileName is the name the app stores the database under.
func (k Kind) FileName() string { return fileNames[k][0] }

// Find returns the database file in dir the core would use, or "".
func (k Kind) Find(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		for _, name := range fileNames[k] {
			if strings.EqualFold(e.Name(), name) {
				return filepath.Join(dir, e.Name())
			}
		}
	}
	return ""
}

// Needs maps every database a config refers to onto the first entry that
// does, for the message the user gets when it is missing.
type Needs map[Kind]string

// nestedGeoRule finds geo rules at any depth of AND / OR / NOT / SUB-RULE.
var nestedGeoRule = regexp.MustCompile(`(?i)(?:^|\()\s*(GEOSITE|GEOIP|SRC-GEOIP|IP-ASN|SRC-IP-ASN)\s*,\s*([^,()\s]+)`)

type collector struct {
	needs Needs
	ip    Kind // GeoIP or MMDB, by geodata-mode
}

func (c *collector) add(k Kind, reason string) {
	if _, ok := c.needs[k]; !ok {
		if len(reason) > 120 {
			reason = reason[:120] + "…"
		}
		c.needs[k] = reason
	}
}

// rule takes one rule line; a line without geo rules adds nothing.
func (c *collector) rule(line string) {
	for _, m := range nestedGeoRule.FindAllStringSubmatch(line, -1) {
		switch strings.ToUpper(m[1]) {
		case "GEOSITE":
			c.add(GeoSite, line)
		case "GEOIP", "SRC-GEOIP":
			// LAN is a built-in list
			if !strings.EqualFold(m[2], "lan") {
				c.add(c.ip, line)
			}
		default:
			c.add(ASN, line)
		}
	}
}

func (c *collector) rules(v any) {
	list, _ := v.([]any)
	for _, r := range list {
		if s, ok := r.(string); ok {
			c.rule(s)
		}
	}
}

// matcher takes a geosite:/geoip: entry of a domain or address list.
func (c *collector) matcher(where, s string) {
	low := strings.ToLower(strings.TrimSpace(s))
	switch {
	case strings.HasPrefix(low, "geosite:"):
		c.add(GeoSite, where+": "+s)
	case strings.HasPrefix(low, "geoip:") && low != "geoip:lan":
		c.add(c.ip, where+": "+s)
	}
}

// walk visits every key and string of a dns or sniffer block.
func (c *collector) walk(where string, v any) {
	switch t := v.(type) {
	case map[string]any:
		for k, sub := range t {
			c.matcher(where, k)
			c.walk(where, sub)
		}
	case []any:
		for _, sub := range t {
			c.walk(where, sub)
		}
	case string:
		c.matcher(where, t)
		c.rule(t) // fake-ip-filter takes whole rules in rule mode
	}
}

func section(m map[string]any, key string) map[string]any {
	s, _ := m[key].(map[string]any)
	return s
}

func isFalse(v any) bool {
	b, ok := v.(bool)
	return ok && !b
}

// Needed says which databases the core will load for config m. dir is the
// core's home directory: classical rule providers may hold geo rules as well,
// and the ones already downloaded are read from there.
func Needed(m map[string]any, dir string) Needs {
	c := &collector{needs: Needs{}, ip: MMDB}
	if b, ok := m["geodata-mode"].(bool); ok && b {
		c.ip = GeoIP
	}
	c.rules(m["rules"])
	for _, sub := range section(m, "sub-rules") {
		c.rules(sub)
	}
	for _, p := range section(m, "rule-providers") {
		c.provider(p, dir)
	}
	dns := section(m, "dns")
	c.walk("dns", dns)
	c.walk("sniffer", section(m, "sniffer"))
	if fallback, _ := dns["fallback"].([]any); len(fallback) > 0 {
		// geoip is on unless it is switched off, with the code CN
		filter := section(dns, "fallback-filter")
		code, _ := filter["geoip-code"].(string)
		if !isFalse(filter["geoip"]) && !strings.EqualFold(code, "lan") {
			c.add(c.ip, "dns.fallback-filter.geoip")
		}
		if sites, _ := filter["geosite"].([]any); len(sites) > 0 {
			c.add(GeoSite, "dns.fallback-filter.geosite")
		}
	}
	return c.needs
}

// maxProviderFile bounds the rule provider files read for geo rules.
const maxProviderFile = 16 << 20

func (c *collector) provider(v any, dir string) {
	p, _ := v.(map[string]any)
	if behavior, _ := p["behavior"].(string); !strings.EqualFold(behavior, "classical") {
		return
	}
	c.rules(p["payload"])
	path, _ := p["path"].(string)
	if path == "" {
		return
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() > maxProviderFile {
		return
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.Trim(strings.TrimPrefix(strings.TrimSpace(line), "- "), " \t\r'\"")
		if !strings.HasPrefix(line, "#") {
			c.rule(line)
		}
	}
}

// Sources is what a config says about where its databases come from.
type Sources struct {
	URLs map[Kind]string // geox-url
	Pins map[Kind]string // geox-sha256, lower case
}

// SourcesOf reads geox-url and geox-sha256.
func SourcesOf(m map[string]any) Sources {
	s := Sources{URLs: map[Kind]string{}, Pins: map[Kind]string{}}
	for _, k := range Kinds {
		if u, _ := section(m, "geox-url")[string(k)].(string); strings.TrimSpace(u) != "" {
			s.URLs[k] = strings.TrimSpace(u)
		}
		if pin, ok := section(m, "geox-sha256")[string(k)]; ok && pin != nil {
			if p := strings.ToLower(strings.TrimSpace(fmt.Sprint(pin))); p != "" {
				s.Pins[k] = p
			}
		}
	}
	return s
}

// ReadConfig loads the config.yaml of dir.
func ReadConfig(dir string) (map[string]any, error) {
	b, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := yaml.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}
