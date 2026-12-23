package constructor

import (
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
)

// DefaultPanelLayoutFile sits beside the recent projects list, or is empty when
// there is no configuration directory.
func DefaultPanelLayoutFile() string {
	recent := defaultRecentProjectsFile()
	if recent == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(recent), "panels.json")
}

// KeepPanelLayout restores each stage's panels from path, and the stage the person was
// last in, and saves them there when they change. A missing or unusable file leaves the
// first arrangement, and Reset layout always returns a stage to it.
func (e *Editor) KeepPanelLayout(path string) {
	if path == "" {
		return
	}
	e.restoreStages(path)
	e.Workspace.OnChange = func(state workspaces.State) {
		if !e.restoring {
			e.stageLayouts[e.stage] = state
			e.keepStages()
		}
	}
}

func writeFileAtomically(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, data, 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}
