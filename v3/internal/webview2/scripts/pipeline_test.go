package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"updater/generator"
	"updater/generator/types"
)

// TestCommittedBindingsUpToDate is the determinism gate: regenerating from
// the IDL named in latest_version.txt must reproduce ../pkg/webview2 exactly,
// with no generated file missing, changed or stale. A hand edit to a
// generated file, or a generator change without regenerating, fails here.
func TestCommittedBindingsUpToDate(t *testing.T) {
	version := strings.TrimSpace(latestVersionProcessed)
	idl, err := os.ReadFile("WebView2." + version + ".idl")
	if err != nil {
		t.Fatalf("the IDL for latest_version.txt (%s) must be committed: %v", version, err)
	}
	files, err := generator.ParseIDL(idl)
	if err != nil {
		t.Fatal(err)
	}
	write, remove, unchanged, err := planBindings(bindingsDir, files)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range write {
		t.Errorf("%s is out of date; run `go run . -force -version %s`", f.FileName, version)
	}
	for _, name := range remove {
		t.Errorf("%s is a stale generated file", name)
	}
	if unchanged != len(files) {
		t.Errorf("%d of %d generated files match", unchanged, len(files))
	}
}

// TestCommittedBindingsCompile type-checks the bindings for every Windows
// architecture. The generator only checks that its output parses, so this is
// what catches generated code that parses but does not compile.
func TestCommittedBindingsCompile(t *testing.T) {
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not on PATH")
	}
	for _, arch := range []string{"amd64", "386", "arm64"} {
		cmd := exec.Command(goTool, "vet", "./internal/webview2/pkg/webview2/", "./internal/webview2/pkg/doublecall/")
		cmd.Dir = "../../.." // the v3 module
		cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH="+arch, "GOWORK=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("GOARCH=%s: %v\n%s", arch, err, out)
		}
	}
}

func TestLatestStable(t *testing.T) {
	index := []byte(`{"versions":["0.8.355","1.0.2903.40","1.0.4370.26","1.0.4392-prerelease","1.0.999.1","1.0.10000.1-prerelease"]}`)
	got, err := latestStable(index)
	if err != nil || got != "1.0.4370.26" {
		t.Fatalf("latestStable = %q, %v", got, err)
	}
	if _, err := latestStable([]byte(`{"versions":["1.0.1-prerelease"]}`)); err == nil {
		t.Fatal("expected an error without stable versions")
	}
	if _, err := latestStable([]byte(`<html>`)); err == nil {
		t.Fatal("expected an error for a non-JSON index")
	}
}

const notesPage = `---
title: Release SDK 1.0.4370.26, for Runtime 158 (Nov. 16, 2026)
ms.date: 11/16/2026
---
# Release SDK 1.0.4370.26, for Runtime 158 (Nov. 16, 2026)

Release notes for Microsoft Edge WebView2 SDK, release date: Nov. 16, 2026.

For full API compatibility, this Release version of the WebView2 SDK requires WebView2 158.0.4370.26 or later.


<!-- ====================================================================== -->
## See also

* [Prerelease SDK](./1-0-4365-prerelease.md)
`

func TestParseReleaseNotes(t *testing.T) {
	notes, err := parseReleaseNotes("1.0.4370.26", "https://example/notes", notesPage)
	if err != nil {
		t.Fatal(err)
	}
	if notes.RuntimeVersion != "158.0.4370.26" {
		t.Errorf("runtime version %q", notes.RuntimeVersion)
	}
	if strings.Contains(notes.Notes, "See also") || strings.Contains(notes.Notes, "title:") || !strings.HasPrefix(notes.Notes, "Release notes for") {
		t.Errorf("notes body %q", notes.Notes)
	}
	linked := "# Release SDK 1.0.4258.31\n\nFor full API compatibility, this Release version of the WebView2 SDK requires WebView2 [Runtime 154.0.4258.31 (Sep. 28, 2026)](../runtime/154.md) or later.\n"
	if notes, err := parseReleaseNotes("1.0.4258.31", "", linked); err != nil || notes.RuntimeVersion != "154.0.4258.31" {
		t.Errorf("linked runtime requirement: %+v, %v", notes, err)
	}
	if _, err := parseReleaseNotes("1.0.1.1", "", "# nothing here"); err == nil {
		t.Error("expected an error when the page names no runtime version")
	}
}

func TestUpdateVersionMapKeepsEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "version_map.go")
	initial := "//go:build windows\n\npackage edge\n\nvar versionMapping = map[string]Version{\n" +
		"\t\"1.0.2903.40\": {\n\t\tSDKVersion: \"1.0.2903.40\",\n\t\tReleaseNotes: \"u\",\n\t\tRuntimeVersion: \"131.0.2903.40\",\n\t\tNotes: `old\nnotes`,\n\t},\n}\n"
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	for range 2 { // idempotent
		if err := updateVersionMap(path, &ReleaseNotes{SDKVersion: "1.0.4370.26", RuntimeVersion: "158.0.4370.26", Notes: "has `ticks`"}); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := readVersionMap(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries["1.0.2903.40"].Notes != "old\nnotes" || entries["1.0.4370.26"].Notes != "has `ticks`" {
		t.Fatalf("entries %+v", entries)
	}
	data, _ := os.ReadFile(path)
	if !bytes.HasPrefix(data, []byte(welsh+"// Code generated ")) || !bytes.Contains(data, []byte("\n//go:build windows\n")) {
		t.Errorf("the version map does not start with the Welsh line, or lost its build constraint:\n%.300s", data)
	}
	if bytes.Index(data, []byte(`"1.0.4370.26"`)) > bytes.Index(data, []byte(`"1.0.2903.40"`)) {
		t.Error("newest version should come first")
	}
}

// welsh is the line every file Wails generates starts with. It is written
// out here, not taken from the generator, so a change to it is seen.
const welsh = "// Cynhyrchwyd y ffeil hon yn awtomatig. PEIDIWCH Â MODIWL\n"

// TestGeneratedFilesStartInWelsh: every file the generator writes starts
// with the Welsh line, then the line Go tools look for, and keeps its
// build constraint.
func TestGeneratedFilesStartInWelsh(t *testing.T) {
	version := strings.TrimSpace(latestVersionProcessed)
	idl, err := os.ReadFile("WebView2." + version + ".idl")
	if err != nil {
		t.Fatal(err)
	}
	files, err := generator.ParseIDL(idl)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		c := f.Content.String()
		if !strings.HasPrefix(c, welsh+"// Code generated ") || !strings.Contains(c, "DO NOT EDIT.\n") {
			t.Errorf("%s does not start with the Welsh line and the DO NOT EDIT line:\n%.200s", f.FileName, c)
		}
		if !strings.Contains(c, "\n//go:build windows\n") {
			t.Errorf("%s lost its build constraint", f.FileName)
		}
	}
}

// TestCommittedVersionMapUpToDate: writing ../pkg/edge/version_map.go
// again from its own entries, as an update does, gives the committed file,
// which starts in Welsh.
func TestCommittedVersionMapUpToDate(t *testing.T) {
	want, err := os.ReadFile(versionMapFile)
	if err != nil {
		t.Fatal(err)
	}
	want = normalize(want)
	if !bytes.HasPrefix(want, []byte(welsh+"// Code generated ")) {
		t.Errorf("%s does not start with the Welsh line and the DO NOT EDIT line", versionMapFile)
	}
	entries, err := readVersionMap(versionMapFile)
	if err != nil {
		t.Fatal(err)
	}
	latest := entries[strings.TrimSpace(latestVersionProcessed)]
	if latest == nil {
		t.Fatalf("%s has no entry for latest_version.txt", versionMapFile)
	}
	path := filepath.Join(t.TempDir(), "version_map.go")
	if err := os.WriteFile(path, want, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := updateVersionMap(path, latest); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if !bytes.Equal(got, want) {
		t.Errorf("the generator writes %s differently from the committed file:\n%.300s", versionMapFile, got)
	}
}

func generated(name, body string) *types.GeneratedFile {
	return &types.GeneratedFile{FileName: name, Content: bytes.NewBufferString(types.GeneratedHeader + body)}
}

func TestWriteBindingsPrunesOnlyGeneratedFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("kept.go", types.GeneratedHeader+"package webview2\n")
	write("stale.go", types.GeneratedHeader+"package webview2\n")
	write("hand_test.go", "package webview2\n")
	write("notes.txt", types.GeneratedHeader)

	summary, err := writeBindings(dir, []*types.GeneratedFile{
		generated("kept.go", "package webview2\n"),
		generated("new.go", "package webview2\n"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if summary != dir+": 1 written, 1 unchanged, 1 removed" {
		t.Errorf("summary %q", summary)
	}
	for name, want := range map[string]bool{"kept.go": true, "new.go": true, "stale.go": false, "hand_test.go": true, "notes.txt": true} {
		if _, err := os.Stat(filepath.Join(dir, name)); (err == nil) != want {
			t.Errorf("%s exists=%v, want %v", name, err == nil, want)
		}
	}

	write("crlf.go", strings.ReplaceAll(types.GeneratedHeader+"package webview2\n", "\n", "\r\n"))
	if _, remove, unchanged, err := planBindings(dir, []*types.GeneratedFile{generated("crlf.go", "package webview2\n")}); err != nil || unchanged != 1 {
		t.Errorf("a CRLF checkout of an unchanged file: unchanged=%d err=%v", unchanged, err)
	} else if len(remove) != 2 {
		t.Errorf("remove = %v, want the two other generated files", remove)
	}

	if _, err := writeBindings(dir, []*types.GeneratedFile{generated("hand_test.go", "package webview2\n")}); err == nil {
		t.Error("expected an error when a generated file would replace a hand-written one")
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "hand_test.go")); string(data) != "package webview2\n" {
		t.Error("hand-written file was modified")
	}
}
