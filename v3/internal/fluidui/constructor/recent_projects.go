package constructor

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const recentProjectsLimit = 12

// StateEnv names a folder that takes the place of the user's for what Constructor
// remembers. Whatever runs Constructor to test it sets this, so that its projects never
// reach the person's Start screen.
const StateEnv = "WAILS_CONSTRUCTOR_STATE"

// userConfigDir is replaced by tests, which must never reach the user's files.
var userConfigDir = os.UserConfigDir

// StateFolder is where Constructor keeps what is its own, rather than a project's.
func StateFolder() string {
	if state := os.Getenv(StateEnv); state != "" {
		return state
	}
	if file := userRecentProjectsFile(); file != "" {
		return filepath.Dir(file)
	}
	return ""
}

func defaultRecentProjectsFile() string {
	if state := os.Getenv(StateEnv); state != "" {
		return filepath.Join(state, "recent-projects.json")
	}
	return userRecentProjectsFile()
}

func userRecentProjectsFile() string {
	base, err := userConfigDir()
	if err != nil || base == "" {
		return ""
	}
	return filepath.Join(base, "FluidUI", "Constructor", "recent-projects.json")
}

// ReadRecentProjects reads the persisted project paths in most-recent-first order.
// A missing or malformed preferences file is treated as an empty recent list.
func ReadRecentProjects(path string) ([]string, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var paths []string
	if err := json.Unmarshal(data, &paths); err != nil {
		return nil, nil
	}
	return cleanRecentProjects(paths), nil
}

// WriteRecentProjects atomically persists a de-duplicated, bounded list.
func WriteRecentProjects(path string, projects []string) error {
	if path == "" {
		return fmt.Errorf("recent projects path is empty")
	}
	data, err := json.MarshalIndent(cleanRecentProjects(projects), "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".recent-projects-*.json")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err := f.Write(append(data, '\n')); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// recentFolderGone reports that the folder of a recent entry has gone: the project's,
// or the one that held its file. A file gone from a folder that is still there is a
// different matter, and the Start screen says so.
func recentFolderGone(path string) bool {
	if filepath.Ext(path) == ".json" {
		path = filepath.Dir(path)
	}
	_, err := os.Stat(path)
	return err != nil
}

// inTemporaryFolder reports a path in the system's temporary folder.
func inTemporaryFolder(path string) bool {
	root, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		return false
	}
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	inside, err := filepath.Rel(root, path)
	return err == nil && inside != ".." && !strings.HasPrefix(inside, ".."+string(filepath.Separator))
}

func cleanRecentProjects(paths []string) []string {
	out := make([]string, 0, min(len(paths), recentProjectsLimit))
	seen := make(map[string]bool, len(paths))
	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		if absolute, err := filepath.Abs(path); err == nil {
			path = absolute
		}
		path = filepath.Clean(path)
		if seen[path] {
			continue
		}
		seen[path] = true
		out = append(out, path)
		if len(out) == recentProjectsLimit {
			break
		}
	}
	return out
}

func prependRecentProject(paths []string, path string) []string {
	return cleanRecentProjects(append([]string{path}, slices.Clone(paths)...))
}
