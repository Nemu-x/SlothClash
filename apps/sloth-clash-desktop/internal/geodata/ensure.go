package geodata

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// defaultURLs are tried in order after the config's own geox-url: the release
// mihomo itself downloads from, then two CDN copies of it.
var defaultURLs = func() map[Kind][]string {
	out := map[Kind][]string{}
	for k, name := range map[Kind]string{GeoIP: "geoip.dat", MMDB: "country.mmdb", GeoSite: "geosite.dat", ASN: "GeoLite2-ASN.mmdb"} {
		out[k] = []string{
			"https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/" + name,
			"https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/" + name,
			"https://fastly.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/" + name,
		}
	}
	return out
}()

const (
	maxSize        = 256 << 20
	attemptTimeout = 90 * time.Second
	stallTimeout   = 20 * time.Second
)

// Provider keeps the databases of one core home directory.
type Provider struct {
	Dir      string
	Sources  Sources
	Siblings []string // home directories of other profiles, asked before the network
	// OnDownload is told before each download attempt; may be nil.
	OnDownload func(k Kind, source string)

	client   *http.Client      // nil = the default one
	defaults map[Kind][]string // nil = defaultURLs
	stall    time.Duration     // 0 = stallTimeout
}

// Ensure makes every database in needs available in Dir and returns the ones it
// had to fetch. A file that is there and usable is never touched. An error
// names the database, the entry that needs it and why every source failed.
func (p *Provider) Ensure(ctx context.Context, needs Needs) ([]Kind, error) {
	var fetched []Kind
	for _, k := range Kinds {
		reason, ok := needs[k]
		if !ok {
			continue
		}
		if path := k.Find(p.Dir); path != "" && p.usable(k, path) {
			continue
		}
		if p.fromSibling(k) {
			continue
		}
		if err := p.Download(ctx, k); err != nil {
			return fetched, fmt.Errorf("the profile needs the %s database (%s), but it could not be downloaded: %w", k.FileName(), reason, err)
		}
		fetched = append(fetched, k)
	}
	return fetched, nil
}

// usable: the file is a whole database and matches the pin, if there is one.
func (p *Provider) usable(k Kind, path string) bool {
	if CheckFile(k, path) != nil {
		return false
	}
	pin := p.Sources.Pins[k]
	if pin == "" {
		return true
	}
	sum, err := fileSHA256(path)
	return err == nil && sum == pin
}

// fromSibling copies the database another profile already has, if both take it
// from the same address. The newest one wins.
func (p *Provider) fromSibling(k Kind) bool {
	best, bestTime := "", time.Time{}
	for _, dir := range p.Siblings {
		if filepath.Clean(dir) == filepath.Clean(p.Dir) {
			continue
		}
		path := k.Find(dir)
		if path == "" {
			continue
		}
		m, err := ReadConfig(dir)
		if err != nil || SourcesOf(m).URLs[k] != p.Sources.URLs[k] {
			continue
		}
		if st, err := os.Stat(path); err == nil && st.ModTime().After(bestTime) && p.usable(k, path) {
			best, bestTime = path, st.ModTime()
		}
	}
	if best == "" {
		return false
	}
	f, err := os.Open(best)
	if err != nil {
		return false
	}
	defer f.Close()
	if p.store(k, f) != nil {
		return false
	}
	_ = os.Chtimes(p.target(k), bestTime, bestTime) // its age is the data's age
	return true
}

// Download fetches the database from the first source that serves a good one
// and replaces the file in Dir as a whole. On an error the old file stays.
func (p *Provider) Download(ctx context.Context, k Kind) error {
	defaults := p.defaults
	if defaults == nil {
		defaults = defaultURLs
	}
	var sources []string
	seen := map[string]bool{}
	for _, u := range append([]string{p.Sources.URLs[k]}, defaults[k]...) {
		if u != "" && !seen[u] {
			seen[u] = true
			sources = append(sources, u)
		}
	}
	var errs []string
	for _, u := range sources {
		if p.OnDownload != nil {
			p.OnDownload(k, displayURL(u))
		}
		err := p.fetch(ctx, k, u)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err // the outer one repeats the address with its query
		}
		errs = append(errs, displayURL(u)+": "+err.Error())
	}
	return errors.New(strings.Join(errs, "; "))
}

// displayURL is an address without user info and query, where tokens live.
func displayURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "invalid address"
	}
	u.User, u.RawQuery, u.Fragment = nil, "", ""
	return u.String()
}

func (p *Provider) fetch(ctx context.Context, k Kind, rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return errors.New("not an http or https address")
	}
	ctx, cancel := context.WithTimeout(ctx, attemptTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return errors.New("not a valid address")
	}
	stall := p.stall
	if stall == 0 {
		stall = stallTimeout
	}
	// One timer covers the wait for the headers and every pause in the body.
	var stalled = make(chan struct{})
	timer := time.AfterFunc(stall, func() { close(stalled); cancel() })
	defer timer.Stop()
	client := p.client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("server answered %s", resp.Status)
		}
		err = p.store(k, &progressReader{r: resp.Body, tick: func() { timer.Reset(stall) }})
	}
	if err != nil {
		select {
		case <-stalled:
			return fmt.Errorf("nothing arrived for %s", stall)
		default:
		}
	}
	return err
}

type progressReader struct {
	r    io.Reader
	tick func()
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	if n > 0 {
		p.tick()
	}
	return n, err
}

// target is the file a new database goes to: over the one in use, so that Dir
// never holds two of a kind.
func (p *Provider) target(k Kind) string {
	if path := k.Find(p.Dir); path != "" {
		return path
	}
	return filepath.Join(p.Dir, k.FileName())
}

// store writes body to a temporary file in Dir, checks it and renames it into
// place.
func (p *Provider) store(k Kind, body io.Reader) (err error) {
	if err = os.MkdirAll(p.Dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(p.Dir, ".geodata-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer func() {
		if err != nil {
			_ = os.Remove(tmp)
		}
	}()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(body, maxSize+1))
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if n > maxSize {
		return errors.New("larger than any geo database")
	}
	if pin := p.Sources.Pins[k]; pin != "" && pin != hex.EncodeToString(h.Sum(nil)) {
		return errors.New("SHA-256 differs from geox-sha256")
	}
	if err = CheckFile(k, tmp); err != nil {
		return err
	}
	if err = os.Chmod(tmp, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p.target(k))
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// CheckFile tells whether path holds a whole database of kind k, the way core
// patch 0051 does: an error page or half a download does not pass.
func CheckFile(k Kind, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if k == MMDB || k == ASN {
		return checkMMDB(f)
	}
	return checkDat(f)
}

// checkMMDB looks for the metadata section, which ends the file.
func checkMMDB(f *os.File) error {
	st, err := f.Stat()
	if err != nil {
		return err
	}
	const tailSize = 128 << 10 // the format's own limit
	start := max(st.Size()-tailSize, 0)
	tail, err := io.ReadAll(io.NewSectionReader(f, start, tailSize))
	if err != nil {
		return err
	}
	if !bytes.Contains(tail, []byte("\xAB\xCD\xEFMaxMind.com")) {
		return errors.New("not a whole MMDB database")
	}
	return nil
}

// checkDat walks the entries of a .dat file: protobuf field 1, repeated, up to
// the last byte.
func checkDat(f *os.File) error {
	r := bufio.NewReader(f)
	for entries := 0; ; entries++ {
		tag, err := r.ReadByte()
		if err == io.EOF {
			if entries == 0 {
				return errors.New("the geo database is empty")
			}
			return nil
		}
		if err != nil {
			return err
		}
		if tag != 1<<3|2 {
			return errors.New("not a geo database")
		}
		size, err := binary.ReadUvarint(r)
		if err != nil || size > maxSize {
			return errors.New("the geo database is damaged")
		}
		if _, err := r.Discard(int(size)); err != nil {
			return errors.New("the geo database is cut off")
		}
	}
}
