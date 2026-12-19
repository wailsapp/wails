package updater

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestXMLPlistString(t *testing.T) {
	doc := func(body string) string { return `<plist version="1.0"><dict>` + body + `</dict></plist>` }
	for _, tc := range []struct {
		name, data, value string
		ok                bool
	}{
		{"found", doc(`<key> CFBundleExecutable </key><string> app </string>`), "app", true},
		{"nested key ignored", doc(`<key>d</key><dict><key>CFBundleExecutable</key><string>x</string></dict>`), "", true},
		{"absent", doc(`<key>other</key><string>x</string>`), "", true},
		{"wrong type", doc(`<key>CFBundleExecutable</key><integer>1</integer>`), "", false},
		{"not plist", `<a/>`, "", false},
		{"not dict", `<plist><array/></plist>`, "", false},
		{"two dicts", `<plist><dict/><dict/></plist>`, "", false},
		{"two plists", `<plist><dict/></plist><plist/>`, "", false},
		{"text outside", `<plist>x<dict/></plist>`, "", false},
		{"truncated", `<plist><dict>`, "", false},
		{"bad element body", doc(`<key><b></key>`), "", false},
		{"empty", "", "", false},
	} {
		value, ok := xmlPlistString([]byte(tc.data), "CFBundleExecutable")
		assert.Equal(t, tc.ok, ok, tc.name)
		if tc.ok {
			assert.Equal(t, tc.value, value, tc.name)
		}
	}
}

func TestBundleExecutableRejectsPathsAndOversize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Info.plist")
	for _, name := range []string{".", "..", "a/b", `a\b`} {
		require.NoError(t, os.WriteFile(path, []byte(`<plist><dict><key>CFBundleExecutable</key><string>`+name+`</string></dict></plist>`), 0o600))
		_, ok := bundleExecutable(path)
		assert.False(t, ok, name)
	}
	require.NoError(t, os.WriteFile(path, []byte(strings.Repeat(" ", maxPlistSize+1)), 0o600))
	_, ok := bundleExecutable(path)
	assert.False(t, ok)
	_, ok = bundleExecutable(path + "-absent")
	assert.False(t, ok)
	assert.True(t, isBinaryPlist([]byte("bplist00")))
	assert.False(t, isBinaryPlist([]byte("<?xml")))
}

func TestCheckPayloadShapes(t *testing.T) {
	dir := t.TempDir()
	file := func(name, content string, mode os.FileMode) string {
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(content), mode))
		return path
	}
	assert.NoError(t, checkPayload(file("ok", "x", 0o600), false))
	assert.EqualError(t, checkPayload(file("empty", "", 0o600), false), "staged payload empty is empty")
	assert.EqualError(t, checkPayload(file("plain.app", "x", 0o600), true), "staged application bundle is not a directory")
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "hollow", "sub"), 0o755))
	assert.EqualError(t, checkPayload(filepath.Join(dir, "hollow"), false), "staged payload hollow is an empty directory")
	file("full/sub/f", "x", 0o600)
	assert.NoError(t, checkPayload(filepath.Join(dir, "full"), false))
	err := validatePayloadForTarget(filepath.Join(dir, "absent"), "x.app")
	assert.ErrorIs(t, err, errNotInstallable)
	assert.ErrorIs(t, err, os.ErrNotExist)
	if runtime.GOOS != "windows" {
		require.NoError(t, os.Symlink("ok", filepath.Join(dir, "link")))
		assert.EqualError(t, checkPayload(filepath.Join(dir, "link"), false), "staged payload link is a symbolic link")
	}

	bundle := filepath.Join(dir, "A.app")
	require.NoError(t, os.MkdirAll(bundle, 0o755))
	assert.ErrorContains(t, checkPayload(bundle, true), "bundle has no readable Contents/Info.plist")
	file("A.app/Contents/Info.plist", "<plist><dict/></plist>", 0o600)
	assert.ErrorContains(t, checkPayload(bundle, true), "bundle has no readable Contents/MacOS")
	require.NoError(t, os.MkdirAll(filepath.Join(bundle, "Contents", "MacOS", "dir"), 0o755))
	assert.EqualError(t, checkPayload(bundle, true), "bundle Contents/MacOS holds no non-empty executable")
	file("A.app/Contents/MacOS/bin", "x", 0o755)
	assert.NoError(t, checkPayload(bundle, true))
	file("A.app/Contents/Info.plist", "<plist><dict><key>CFBundleExecutable</key><string>main</string></dict></plist>", 0o600)
	assert.ErrorContains(t, checkPayload(bundle, true), "bundle executable Contents/MacOS/main unreadable")
	file("A.app/Contents/MacOS/main", "", 0o755)
	assert.EqualError(t, checkPayload(bundle, true), "bundle executable Contents/MacOS/main is not a non-empty executable file")
	file("A.app/Contents/Info.plist", "junk<", 0o600)
	assert.EqualError(t, checkPayload(bundle, true), "bundle Contents/Info.plist is malformed or unreadable")
}

// A shell script stands in for codesign so every verdict can be driven.
func TestCodesignVerdicts(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell stub")
	}
	for _, tc := range []struct {
		name, script, note, verdict string
	}{
		{"pass", "exit 0", "", ""},
		{"unsigned", "echo 'x: code object is not signed at all'; exit 1", "bundle carries no signature, integrity not checked", ""},
		{"linker only", `if [ "$1" = -dv ]; then echo 'CodeDirectory v=1 flags=0x20002(adhoc,linker-signed)'; exit 0; fi; echo '` + noResources + `'; exit 1`,
			"bundle executable carries only its linker signature, bundle resources not checked", ""},
		{"resources missing", `if [ "$1" = -dv ]; then echo 'CodeDirectory v=1 flags=0x2(adhoc)'; exit 0; fi; echo '` + noResources + `'; exit 1`, "", noResources},
		{"rejected", "echo 'invalid signature'; echo detail; exit 1", "", "invalid signature"},
		{"silent", "exit 1", "", "no output"},
	} {
		tool := filepath.Join(t.TempDir(), "codesign")
		require.NoError(t, os.WriteFile(tool, []byte("#!/bin/sh\n"+tc.script+"\n"), 0o700))
		note, verdict := codesignVerify(tool, "bundle")
		assert.Equal(t, tc.note, note, tc.name)
		if tc.verdict == "" {
			assert.NoError(t, verdict, tc.name)
		} else {
			assert.EqualError(t, verdict, tc.verdict, tc.name)
		}
	}
	assert.Equal(t, "one", firstLine([]byte("one")))
}
