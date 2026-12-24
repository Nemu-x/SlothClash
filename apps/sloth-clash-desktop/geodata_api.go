package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	wailsrt "github.com/wailsapp/wails/v2/pkg/runtime"

	"SlothClashDesktop/internal/geodata"
)

// The app ships no geo databases. Before a core starts or reloads,
// ensureGeoData looks at the finished config and fetches the ones it refers to
// (internal/geodata); a config without geo rules downloads nothing. A database
// already in the runtime folder, from an earlier version of the app or put
// there by hand, is used as it is.

// geoDataEvent tells the UI that a database is being downloaded; an empty file
// means the download is over.
const geoDataEvent = "geodata:download"

// geoDataMaxAge is when a database is refreshed in the background after a
// successful Connect. The app used to bring fresh ones with every update.
const geoDataMaxAge = 30 * 24 * time.Hour

var (
	geoDataMu sync.Mutex // one download at a time

	geoDataStateMu   sync.Mutex
	geoDataBusy      geodata.Kind
	geoDataLastError string
)

// GeoDataDownload is the payload of geoDataEvent.
type GeoDataDownload struct {
	File   string `json:"file"`
	Source string `json:"source,omitempty"`
}

func (a *App) setGeoDataBusy(k geodata.Kind, source string) {
	geoDataStateMu.Lock()
	geoDataBusy = k
	geoDataStateMu.Unlock()
	payload := GeoDataDownload{Source: source}
	if k != "" {
		payload.File = k.FileName()
		a.appendRuntimeDiag("geo.download", payload.File+" from "+source)
	}
	if a.ctx != nil {
		wailsrt.EventsEmit(a.ctx, geoDataEvent, payload)
	}
}

func (a *App) setGeoDataError(err error) {
	geoDataStateMu.Lock()
	defer geoDataStateMu.Unlock()
	geoDataLastError = ""
	if err != nil {
		geoDataLastError = err.Error()
	}
}

func (a *App) geoDataProvider(dataDir string, m map[string]any) *geodata.Provider {
	p := &geodata.Provider{
		Dir:        dataDir,
		Sources:    geodata.SourcesOf(m),
		OnDownload: a.setGeoDataBusy,
	}
	if entries, err := os.ReadDir(filepath.Dir(dataDir)); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				p.Siblings = append(p.Siblings, filepath.Join(filepath.Dir(dataDir), e.Name()))
			}
		}
	}
	return p
}

// geoDataContext ends when the app quits or another Connect / Disconnect
// takes over: connectGen has moved on from gen, maybe before this call.
func (a *App) geoDataContext(gen uint64) (context.Context, context.CancelFunc) {
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	if a.connectGen.Load() != gen {
		cancel()
		return ctx, cancel
	}
	go func() {
		tick := time.NewTicker(200 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				if a.connectGen.Load() != gen {
					cancel()
					return
				}
			}
		}
	}()
	return ctx, cancel
}

// ensureGeoData provides what the config.yaml in dataDir needs. An error means
// the core would refuse the config or lose rules, so the caller stops. gen is
// connectGen from when the caller began to write that config.
func (a *App) ensureGeoData(dataDir string, gen uint64) error {
	m, err := geodata.ReadConfig(dataDir)
	if err != nil {
		return nil // preflight reports a missing or broken config better
	}
	needs := geodata.Needed(m, dataDir)
	if len(needs) == 0 {
		return nil
	}
	ctx, cancel := a.geoDataContext(gen)
	defer cancel()
	geoDataMu.Lock()
	defer geoDataMu.Unlock()
	fetched, err := a.geoDataProvider(dataDir, m).Ensure(ctx, needs)
	if err != nil && ctx.Err() != nil {
		a.setGeoDataBusy("", "")
		return errConnectAborted
	}
	if len(fetched) > 0 || err != nil {
		a.setGeoDataBusy("", "")
	}
	a.setGeoDataError(err)
	if err != nil {
		a.appendRuntimeDiag("geo.download", err.Error())
		return fmt.Errorf("GeoData: %w", err)
	}
	return nil
}

// refreshStaleGeoData downloads new copies of databases older than
// geoDataMaxAge. The core reads them at its next start; a failure changes
// nothing and is tried again after the next Connect.
func (a *App) refreshStaleGeoData(dataDir string, gen uint64) {
	m, err := geodata.ReadConfig(dataDir)
	if err != nil {
		return
	}
	if auto, _ := m["geo-auto-update"].(bool); auto {
		return // the core does it itself
	}
	ctx, cancel := a.geoDataContext(gen)
	defer cancel()
	geoDataMu.Lock()
	defer geoDataMu.Unlock()
	p := a.geoDataProvider(dataDir, m)
	p.OnDownload = nil
	for k := range geodata.Needed(m, dataDir) {
		st, err := os.Stat(k.Find(dataDir))
		if err != nil || time.Since(st.ModTime()) < geoDataMaxAge {
			continue
		}
		if err := p.Download(ctx, k); err != nil {
			a.appendRuntimeDiag("geo.refresh", k.FileName()+": "+err.Error())
			continue
		}
		a.appendRuntimeDiag("geo.refresh", k.FileName()+": ok")
	}
}

// activeRuntimeDir is the runtime folder of the active profile.
func (a *App) activeRuntimeDir() (string, error) {
	a.mu.RLock()
	activeID := strings.TrimSpace(a.state.Profile.ActiveProfileID)
	a.mu.RUnlock()
	if activeID == "" {
		return "", errors.New("no active profile — activate one on Profiles first")
	}
	root, err := slothDataRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "runtime", activeID), nil
}

// UpdateGeoData fetches new copies of the databases the active profile uses.
// A running core does it itself, so that it switches over without a reload;
// if its source fails, the app's list of sources is tried.
func (a *App) UpdateGeoData() error {
	dataDir, err := a.activeRuntimeDir()
	if err != nil {
		return err
	}
	m, err := geodata.ReadConfig(dataDir)
	if err != nil {
		return errors.New("connect once first: the profile has no config yet")
	}
	needs := geodata.Needed(m, dataDir)
	if len(needs) == 0 {
		return nil
	}
	geoDataMu.Lock()
	defer geoDataMu.Unlock()
	a.mu.RLock()
	running := a.state.Core.Running
	a.mu.RUnlock()
	if running {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		err := a.coreUpdateGeoData(ctx)
		cancel()
		if err == nil {
			a.setGeoDataError(nil)
			a.appendRuntimeDiag("geo.update", "ok (core)")
			return nil
		}
		a.appendRuntimeDiag("geo.update", "core: "+err.Error())
	}
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	p := a.geoDataProvider(dataDir, m)
	defer a.setGeoDataBusy("", "")
	for _, k := range geodata.Kinds {
		if _, ok := needs[k]; !ok {
			continue
		}
		if err := p.Download(parent, k); err != nil {
			err = fmt.Errorf("%s: %w", k.FileName(), err)
			a.setGeoDataError(err)
			return err
		}
	}
	a.setGeoDataError(nil)
	a.appendRuntimeDiag("geo.update", "ok")
	if running {
		a.triggerRuntimeReloadForPrefs()
	}
	return nil
}

func (a *App) coreUpdateGeoData(ctx context.Context) error {
	a.mu.RLock()
	ep, secret := a.effectiveCoreEndpointLocked(), a.core.secret
	a.mu.RUnlock()
	resp, err := coreDoWithEndpoint(ctx, ep, secret, http.MethodPost, "/configs/geo", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, readCoreErrorBody(resp.Body))
	}
	return nil
}

// GeoDataFile is one database of the active profile.
type GeoDataFile struct {
	File        string `json:"file"`
	Needed      bool   `json:"needed"`
	Reason      string `json:"reason,omitempty"` // the first config entry that needs it
	Path        string `json:"path,omitempty"`   // "" = not on disk
	Size        int64  `json:"size"`
	Modified    int64  `json:"modified"`
	Downloading bool   `json:"downloading"`
}

// AdvancedGeoStatus is the geo data card of the Advanced screen: the databases
// the active profile needs or has.
type AdvancedGeoStatus struct {
	Files     []GeoDataFile `json:"files"`
	LastError string        `json:"lastError,omitempty"`
}

// GetAdvancedGeoStatus reports the databases of the active profile.
func (a *App) GetAdvancedGeoStatus() AdvancedGeoStatus {
	out := AdvancedGeoStatus{Files: []GeoDataFile{}}
	geoDataStateMu.Lock()
	busy := geoDataBusy
	out.LastError = geoDataLastError
	geoDataStateMu.Unlock()
	dataDir, err := a.activeRuntimeDir()
	if err != nil {
		return out
	}
	m, _ := geodata.ReadConfig(dataDir)
	needs := geodata.Needed(m, dataDir)
	for _, k := range geodata.Kinds {
		f := GeoDataFile{File: k.FileName(), Downloading: k == busy}
		f.Reason, f.Needed = needs[k]
		if path := k.Find(dataDir); path != "" {
			if st, err := os.Stat(path); err == nil {
				f.File, f.Path, f.Size, f.Modified = filepath.Base(path), path, st.Size(), st.ModTime().Unix()
			}
		}
		if f.Needed || f.Path != "" {
			out.Files = append(out.Files, f)
		}
	}
	return out
}
