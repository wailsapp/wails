package constructor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

const maxProjectBytes = 32 << 20

func Load(path string) (*Document, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxProjectBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxProjectBytes {
		return nil, fmt.Errorf("Constructor project exceeds %d bytes", maxProjectBytes)
	}
	var project viewdoc.Project
	if err := json.Unmarshal(data, &project); err != nil {
		return nil, fmt.Errorf("read Constructor project: %w", err)
	}
	return NewDocument(&project)
}

// matchesFile reports whether a file holds the project as last loaded or saved,
// whatever its formatting.
func (d *Document) matchesFile(data []byte) bool {
	var project viewdoc.Project
	if json.Unmarshal(data, &project) != nil {
		return false
	}
	saved, err := json.Marshal(project)
	return err == nil && bytes.Equal(saved, d.saved)
}

// Save atomically replaces a constructor.json file. A failed write leaves the
// existing file and the document's saved checkpoint untouched.
func (d *Document) Save(path string) error {
	if err := viewdoc.CheckProject(d.Project); err != nil {
		return err
	}
	compact, err := json.Marshal(d.Project)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(d.Project, "", "  ")
	if err != nil {
		return err
	}
	if len(data) > maxProjectBytes {
		return fmt.Errorf("Constructor project exceeds %d bytes", maxProjectBytes)
	}
	mode := os.FileMode(0644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".constructor-*.json")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(mode); err != nil {
		f.Close()
		return err
	}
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
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	d.saved = compact
	return nil
}
