// Copyright 2025 The Ebitengine Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build !js

package file_test

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/file"
)

func TestFSReadDir(t *testing.T) {
	vfs := newVirtualFS(t, []string{"testdata/foo.txt", "testdata/dir"})

	rootEnts, err := fs.ReadDir(vfs, ".")
	if err != nil {
		t.Fatal(err)
	}
	if len(rootEnts) != 2 {
		t.Errorf("len(ents): got: %d, want: %d", len(rootEnts), 2)
	}
	slices.SortFunc(rootEnts, func(a, b fs.DirEntry) int {
		return strings.Compare(a.Name(), b.Name())
	})
	if got, want := rootEnts[0].Name(), "dir"; got != want {
		t.Errorf("ents[0].Name(): got: %s, want: %s", got, want)
	}
	if got, want := rootEnts[0].IsDir(), true; got != want {
		t.Errorf("ents[0].IsDir(): got: false, want: true")
	}
	if got, want := rootEnts[1].Name(), "foo.txt"; got != want {
		t.Errorf("ents[1].Name(): got: %s, want: %s", got, want)
	}
	if got, want := rootEnts[1].IsDir(), false; got != want {
		t.Errorf("ents[1].IsDir(): got: true, want: false")
	}

	subEnts, err := fs.ReadDir(vfs, "dir")
	if err != nil {
		t.Fatal(err)
	}
	if len(subEnts) != 2 {
		t.Errorf("len(ents): got: %d, want: %d", len(subEnts), 1)
	}
	slices.SortFunc(subEnts, func(a, b fs.DirEntry) int {
		return strings.Compare(a.Name(), b.Name())
	})
	if got, want := subEnts[0].Name(), "foo.txt"; got != want {
		t.Errorf("ents[0].Name(): got: %s, want: %s", got, want)
	}
	if got, want := subEnts[0].IsDir(), false; got != want {
		t.Errorf("ents[0].IsDir(): got: false, want: true")
	}
	if got, want := subEnts[1].Name(), "qux.txt"; got != want {
		t.Errorf("ents[1].Name(): got: %s, want: %s", got, want)
	}
	if got, want := subEnts[1].IsDir(), false; got != want {
		t.Errorf("ents[1].IsDir(): got: true, want: false")
	}

	if _, err := fs.ReadDir(vfs, "baz.txt"); err == nil {
		t.Errorf("fs.ReadDir on a file must return an error")
	}
}

func TestFSReadFile(t *testing.T) {
	vfs := newVirtualFS(t, []string{"testdata/foo.txt", "testdata/dir"})

	content, err := fs.ReadFile(vfs, "foo.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(content), "foo\n"; got != want {
		t.Errorf("content: got: %q, want: %q", got, want)
	}

	subContent, err := fs.ReadFile(vfs, "dir/foo.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(subContent), "dir/foo\n"; got != want {
		t.Errorf("content: got: %q, want: %q", got, want)
	}

	if _, err := fs.ReadFile(vfs, "."); err == nil {
		t.Errorf("fs.ReadFile on the root directory must return an error")
	}

	if _, err := fs.ReadFile(vfs, "dir"); err == nil {
		t.Errorf("fs.ReadFile on a directory must return an error")
	}

	if _, err := fs.ReadFile(vfs, "bar.txt"); err == nil {
		t.Errorf("fs.ReadFile on a file not in the file system must return an error")
	}
}

func newVirtualFS(t *testing.T, paths []string) fs.FS {
	t.Helper()

	vfs, err := file.NewVirtualFS(paths)
	if err != nil {
		t.Fatal(err)
	}
	return vfs
}

func dirEntryNames(t *testing.T, vfs fs.FS, name string) []string {
	t.Helper()

	ents, err := fs.ReadDir(vfs, name)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(ents))
	for _, ent := range ents {
		names = append(names, ent.Name())
	}
	slices.Sort(names)
	return names
}

func TestFSSameBaseNames(t *testing.T) {
	vfs := newVirtualFS(t, []string{"testdata/foo.txt", "testdata/dir/foo.txt"})

	// The paths are not in the same directory, so the root directory is their common ancestor directory.
	if got, want := dirEntryNames(t, vfs, "."), []string{"dir", "foo.txt"}; !slices.Equal(got, want) {
		t.Errorf("names: got: %v, want: %v", got, want)
	}

	// "dir" is not a given path. Only the given path under it must be listed.
	if got, want := dirEntryNames(t, vfs, "dir"), []string{"foo.txt"}; !slices.Equal(got, want) {
		t.Errorf("names: got: %v, want: %v", got, want)
	}

	// The files share their base names, but must be distinguishable.
	content, err := fs.ReadFile(vfs, "foo.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(content), "foo\n"; got != want {
		t.Errorf("content: got: %q, want: %q", got, want)
	}

	subContent, err := fs.ReadFile(vfs, "dir/foo.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(subContent), "dir/foo\n"; got != want {
		t.Errorf("content: got: %q, want: %q", got, want)
	}

	if _, err := fs.ReadFile(vfs, "dir/qux.txt"); err == nil {
		t.Errorf("fs.ReadFile on a file not in the file system must return an error")
	}
}

func TestFSPathUnderAnotherPath(t *testing.T) {
	vfs := newVirtualFS(t, []string{"testdata/dir", "testdata/dir/foo.txt"})

	if got, want := dirEntryNames(t, vfs, "."), []string{"dir"}; !slices.Equal(got, want) {
		t.Errorf("names: got: %v, want: %v", got, want)
	}

	// "dir" itself is given, so its content must be listed as it is.
	if got, want := dirEntryNames(t, vfs, "dir"), []string{"foo.txt", "qux.txt"}; !slices.Equal(got, want) {
		t.Errorf("names: got: %v, want: %v", got, want)
	}
}

func TestFSRootDirectoryPath(t *testing.T) {
	vfs := newVirtualFS(t, []string{string(filepath.Separator), "testdata/foo.txt"})

	if got, want := dirEntryNames(t, vfs, "."), []string{"foo.txt"}; !slices.Equal(got, want) {
		t.Errorf("names: got: %v, want: %v", got, want)
	}
}

func absPath(t *testing.T, entry any) string {
	t.Helper()

	a, ok := entry.(interface{ AbsPath() string })
	if !ok {
		t.Fatalf("%T must have an AbsPath method", entry)
	}
	return a.AbsPath()
}

func TestFSAbsPath(t *testing.T) {
	vfs := newVirtualFS(t, []string{"testdata/foo.txt", "testdata/dir/foo.txt"})

	base, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}

	// "dir" is not a given path, but it still has a path in the real file system.
	want := map[string]string{
		"dir":     filepath.Join(base, "dir"),
		"foo.txt": filepath.Join(base, "foo.txt"),
	}
	ents, err := fs.ReadDir(vfs, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, ent := range ents {
		if got, want := absPath(t, ent), want[ent.Name()]; got != want {
			t.Errorf("AbsPath() for %s: got: %s, want: %s", ent.Name(), got, want)
		}
	}

	subEnts, err := fs.ReadDir(vfs, "dir")
	if err != nil {
		t.Fatal(err)
	}
	if len(subEnts) != 1 {
		t.Fatalf("len(subEnts): got: %d, want: %d", len(subEnts), 1)
	}
	if got, want := absPath(t, subEnts[0]), filepath.Join(base, "dir", "foo.txt"); got != want {
		t.Errorf("AbsPath(): got: %s, want: %s", got, want)
	}

	// An opened file reports its path as well.
	f, err := vfs.Open("dir/foo.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = f.Close()
	}()
	if got, want := absPath(t, f), filepath.Join(base, "dir", "foo.txt"); got != want {
		t.Errorf("AbsPath(): got: %s, want: %s", got, want)
	}
}
