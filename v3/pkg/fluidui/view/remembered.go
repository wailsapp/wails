package view

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A component with remember set keeps its value between launches. The values live in
// remembered.json, beside data.db in the folder data.OpenApp keeps an application's
// database in, by view file and node. A view builds its components with them, and
// each flush of its UI notes what they hold now; a value that has stayed put for
// rememberedSaveDelay is written, so dragging a slider writes once, when it stops, and
// closing the window writes whatever is still waiting.

const (
	rememberedFile      = viewdoc.RememberedFile
	rememberedSaveDelay = 300 * time.Millisecond
)

// rememberedFolder is the folder an application keeps its data in: under the user's
// configuration folder, named as wails3 edit sync names the application's database,
// by the last part of its module path.
var rememberedFolder = func() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, applicationFolder()), nil
}

func applicationFolder() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Path != "" && info.Main.Path != "command-line-arguments" {
		parts := strings.Split(info.Main.Path, "/")
		return parts[len(parts)-1]
	}
	exe, err := os.Executable()
	if err != nil {
		return "wails-app"
	}
	base := filepath.Base(exe)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// rememberedStore is the values of one remembered.json, which every view of the
// application shares.
type rememberedStore struct {
	path string
	mu   sync.Mutex
	// values are by view file, then node.
	values map[string]map[string]any
	timer  *time.Timer
	dirty  bool
	// failed is the last write's error, said once.
	failed error
}

var (
	rememberedStoresMu sync.Mutex
	rememberedStores   = map[string]*rememberedStore{}
)

// openRemembered is the store of the application's remembered values, read from disk
// the first time.
func openRemembered() (*rememberedStore, error) {
	folder, err := rememberedFolder()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(folder, rememberedFile)
	rememberedStoresMu.Lock()
	defer rememberedStoresMu.Unlock()
	if store := rememberedStores[path]; store != nil {
		return store, nil
	}
	store := &rememberedStore{path: path, values: map[string]map[string]any{}}
	raw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		if err := json.Unmarshal(raw, &store.values); err != nil {
			// A file that does not read is no reason not to start: it is written anew.
			store.values = map[string]map[string]any{}
		}
	}
	rememberedStores[path] = store
	return store, nil
}

// of is a copy of a view's remembered values, by node.
func (s *rememberedStore) of(view string) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	values := make(map[string]any, len(s.values[view]))
	for node, value := range s.values[view] {
		values[node] = value
	}
	return values
}

// set notes a node's value, and writes it once it has stayed put.
func (s *rememberedStore) set(view, node string, value any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.values[view] == nil {
		s.values[view] = map[string]any{}
	}
	if same, ok := s.values[view][node]; ok && same == value {
		return
	}
	s.values[view][node] = value
	s.dirty = true
	if s.timer != nil {
		s.timer.Stop()
	}
	s.timer = time.AfterFunc(rememberedSaveDelay, func() { _ = s.save() })
}

// save writes the values if any changed since they were last written.
func (s *rememberedStore) save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if !s.dirty {
		return nil
	}
	raw, err := json.MarshalIndent(s.values, "", "  ")
	if err == nil {
		err = os.MkdirAll(filepath.Dir(s.path), 0o755)
	}
	if err == nil {
		temp := s.path + ".tmp"
		if err = os.WriteFile(temp, raw, 0o600); err == nil {
			err = os.Rename(temp, s.path)
		}
	}
	if err != nil {
		s.failed = err
		return fmt.Errorf("remembering values: %w", err)
	}
	s.dirty = false
	return nil
}

// rememberValues gives the build the values the view's remembered components kept.
func (v *View) rememberValues() {
	v.remembered, v.render.Remembered = nil, nil
	nodes := viewdoc.RememberedNodes(v.window)
	if len(nodes) == 0 {
		return
	}
	if v.rememberStore == nil {
		store, err := openRemembered()
		if err != nil {
			v.report(fmt.Errorf("remembered values: %w", err))
			return
		}
		v.rememberStore = store
	}
	v.remembered, v.rememberSeen = nodes, nil
	v.render.Remembered = v.rememberStore.of(v.name)
	// A value bound both ways is the application's too: it hears the one kept, as it
	// would hear the person choose it, before the binding shows it.
	for _, binding := range v.bindings {
		value, kept := v.render.Remembered[binding.node.ID]
		if !kept || !binding.twoWay || binding.property.set == nil || binding.property.readOnly ||
			!viewdoc.RemembersValue(binding.node) || binding.target != viewdoc.RememberedProperty(binding.node.Type) {
			continue
		}
		if value, kept = viewdoc.UsableRememberedValue(binding.node, value); kept {
			binding.property.set(value)
		}
	}
}

// followRemembered notes what the remembered components hold, on every flush of the UI.
func (v *View) followRemembered() {
	if len(v.remembered) == 0 {
		return
	}
	if v.rememberFlush {
		v.noteRemembered() // what they were built with
		return
	}
	v.rememberFlush = true // once per UI: a reload hands the same UI to what replaces it
	v.native.UI.AddFlush(uihost.Key{}, func() bool {
		v.noteRemembered()
		return false
	})
	v.noteRemembered() // what they were built with
}

// noteRemembered keeps what a remembered component holds once it differs from what it
// was built with, so that opening a window writes nothing.
func (v *View) noteRemembered() {
	if v.rememberStore == nil || v.native == nil {
		return
	}
	if v.rememberSeen == nil {
		v.rememberSeen = map[string]any{}
	}
	for _, node := range v.remembered {
		value, ok := viewdoc.RememberedValue(v.native.UI, node)
		if !ok {
			continue
		}
		seen, known := v.rememberSeen[node.ID]
		v.rememberSeen[node.ID] = value
		if known && seen != value {
			v.rememberStore.set(v.name, node.ID, value)
		}
	}
}

// forgetRemembered writes what is still waiting, as the view closes.
func (v *View) forgetRemembered() {
	if v.rememberStore == nil {
		return
	}
	if v.native != nil {
		v.noteRemembered()
	}
	v.remembered = nil
	if err := v.rememberStore.save(); err != nil {
		v.report(err)
	}
}
