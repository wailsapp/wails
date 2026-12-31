package cfd

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeDialog struct {
	calls []string
	fail  string
}

func (f *fakeDialog) do(name string, args ...any) error {
	f.calls = append(f.calls, fmt.Sprintf("%s%v", name, args))
	if name == f.fail {
		return errors.New(name)
	}
	return nil
}
func (f *fakeDialog) Show() error                       { return f.do("Show") }
func (f *fakeDialog) SetParentWindowHandle(h uintptr)   { _ = f.do("Parent", h) }
func (f *fakeDialog) ShowAndGetResult() (string, error) { return "", f.do("ShowAndGetResult") }
func (f *fakeDialog) SetTitle(v string) error           { return f.do("Title", v) }
func (f *fakeDialog) SetRole(v string) error            { return f.do("Role", v) }
func (f *fakeDialog) SetDefaultFolder(v string) error   { return f.do("DefaultFolder", v) }
func (f *fakeDialog) SetFolder(v string) error          { return f.do("Folder", v) }
func (f *fakeDialog) GetResult() (string, error)        { return "", f.do("GetResult") }
func (f *fakeDialog) SetFileName(v string) error        { return f.do("FileName", v) }
func (f *fakeDialog) Release() error                    { return f.do("Release") }

type fakeFileDialog struct{ fakeDialog }

func (f *fakeFileDialog) SetFileFilters(v []FileFilter) error { return f.do("Filters", v) }
func (f *fakeFileDialog) SetSelectedFileFilterIndex(i uint) error {
	return f.do("FilterIndex", i)
}
func (f *fakeFileDialog) SetDefaultExtension(v string) error { return f.do("Extension", v) }

func TestApply(t *testing.T) {
	dir := t.TempDir()
	full := DialogConfig{
		Title: "t", Role: "r", Folder: dir, DefaultFolder: dir, FileName: "f", ParentWindowHandle: 7,
		FileFilters: []FileFilter{{"Text", "*.txt"}}, SelectedFileFilterIndex: 1, DefaultExtension: "txt",
	}
	dialog := &fakeFileDialog{}
	require.NoError(t, full.apply(dialog))
	assert.Equal(t, []string{
		"Title[t]", "Role[r]", "Folder[" + dir + "]", "DefaultFolder[" + dir + "]", "FileName[f]", "Parent[7]",
		"Filters[[{Text *.txt}]]", "FilterIndex[1]", "Extension[txt]",
	}, dialog.calls)

	empty := &fakeFileDialog{}
	require.NoError(t, (&DialogConfig{}).apply(empty))
	assert.Equal(t, []string{"Parent[0]", "Filters[[{All Files (*.*) *.*}]]"}, empty.calls)

	folderOnly := &fakeDialog{}
	require.NoError(t, full.apply(folderOnly))
	assert.Len(t, folderOnly.calls, 6, "filters are only applied to file dialogs")

	for i, name := range []string{"Title", "Role", "Folder", "DefaultFolder", "FileName"} {
		failing := &fakeFileDialog{fakeDialog{fail: name}}
		assert.EqualError(t, full.apply(failing), name)
		assert.Len(t, failing.calls, i+1)
	}
	for _, name := range []string{"Filters", "FilterIndex", "Extension"} {
		assert.EqualError(t, full.apply(&fakeFileDialog{fakeDialog{fail: name}}), name)
	}

	// The index is checked with ">", so an index equal to the length is accepted.
	out := full
	out.SelectedFileFilterIndex = 2
	assert.EqualError(t, out.apply(&fakeFileDialog{}), "selected file filter index out of range")

	missing := filepath.Join(dir, "missing")
	assert.Error(t, (&DialogConfig{Folder: missing}).apply(&fakeFileDialog{}))
	assert.Error(t, (&DialogConfig{DefaultFolder: missing}).apply(&fakeFileDialog{}))
}
