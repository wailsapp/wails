package applesign

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func describe(out *strings.Builder, ids []CodeIdentity) {
	for _, id := range ids {
		fmt.Fprintf(out, "  cpu=%#x id=%s hashType=%d cdhash=%x\n", id.CPU, id.Identifier, id.HashType, id.CDHash)
	}
}

// Ad-hoc signing is deterministic, so the exact output is a snapshot of the
// whole CodeDirectory and signature layout.
func TestAdHocSignatureSnapshot(t *testing.T) {
	var out strings.Builder
	for _, name := range []string{"amd64.macho", "arm64.macho", "framework.macho"} {
		for _, hardened := range []bool{false, true} {
			dir := t.TempDir()
			input, output := filepath.Join(dir, "in"), filepath.Join(dir, "out")
			writeTest(t, input, fixture(t, name))
			options := Options{Identifier: "org.wails.snapshot", TeamID: "TEAM", HardenedRuntime: hardened}
			if hardened {
				options.Entitlements = fixture(t, "entitlements.plist")
				options.Entitlements = bytes.ReplaceAll(options.Entitlements, []byte("\r\n"), []byte("\n"))
			}
			ids, err := SignMachO(context.Background(), input, output, options)
			require.NoError(t, err)
			signed, err := os.ReadFile(output)
			require.NoError(t, err)
			fmt.Fprintf(&out, "%s hardened=%t size=%d sha256=%x\n", name, hardened, len(signed), sha256.Sum256(signed))
			describe(&out, ids)
			inspected, err := Inspect(output)
			require.NoError(t, err)
			assert.Equal(t, ids, inspected)
		}
	}
	output := filepath.Join(t.TempDir(), "signed.dmg")
	id, err := SignDMG(context.Background(), filepath.Join("testdata", "unsigned.dmg"), output, Options{Identifier: "org.wails.snapshot"})
	require.NoError(t, err)
	signed, err := os.ReadFile(output)
	require.NoError(t, err)
	fmt.Fprintf(&out, "unsigned.dmg size=%d sha256=%x\n", len(signed), sha256.Sum256(signed))
	describe(&out, []CodeIdentity{id})
	again := output + ".again"
	resigned, err := SignDMG(context.Background(), output, again, Options{Identifier: "org.wails.snapshot"})
	require.NoError(t, err)
	assert.Equal(t, id, resigned, "re-signing replaces the signature")
	inspected, err := Inspect(again)
	require.NoError(t, err)
	assert.Equal(t, []CodeIdentity{id}, inspected)
	assertGolden(t, "adhoc.txt", out.String())
}

func TestMachORejectionSnapshot(t *testing.T) {
	base := fixture(t, "arm64.macho")
	le := binary.LittleEndian
	command := func(b []byte, want uint32) int {
		for i, off := 0, 32; i < int(le.Uint32(b[16:])); i++ {
			if le.Uint32(b[off:]) == want {
				return off
			}
			off += int(le.Uint32(b[off+4:]))
		}
		t.Fatalf("no load command %#x", want)
		return 0
	}
	linkedit := func(b []byte) int {
		for off := 32; ; off += int(le.Uint32(b[off+4:])) {
			if le.Uint32(b[off:]) == 0x19 && string(b[off+8:off+18]) == "__LINKEDIT" {
				return off
			}
		}
	}
	// replace turns the UUID command into another command of the same size.
	replace := func(b []byte, kind uint32, words ...uint32) {
		off := command(b, 0x1b)
		le.PutUint32(b[off:], kind)
		for i, w := range words {
			le.PutUint32(b[off+8+4*i:], w)
		}
	}
	var out strings.Builder
	for _, tc := range []struct {
		name  string
		patch func([]byte) []byte
	}{
		{"short", func(b []byte) []byte { return b[:8] }},
		{"magic", func(b []byte) []byte { b[0] = 0; return b }},
		{"cpu", func(b []byte) []byte { le.PutUint32(b[4:], 7); return b }},
		{"file type", func(b []byte) []byte { le.PutUint32(b[12:], 1); return b }},
		{"command bounds", func(b []byte) []byte { le.PutUint32(b[20:], 1<<23); return b }},
		{"too many commands", func(b []byte) []byte { le.PutUint32(b[16:], le.Uint32(b[16:])+1); return b }},
		{"too few commands", func(b []byte) []byte { le.PutUint32(b[16:], le.Uint32(b[16:])-1); return b }},
		{"command size", func(b []byte) []byte { le.PutUint32(b[36:], 4); return b }},
		{"short segment", func(b []byte) []byte { replace(b, 0x19); return b }},
		{"segment outside", func(b []byte) []byte { le.PutUint64(b[linkedit(b)+40:], 1<<40); return b }},
		{"sections", func(b []byte) []byte { le.PutUint32(b[linkedit(b)+64:], 99); return b }},
		{"no linkedit", func(b []byte) []byte { copy(b[linkedit(b)+8:], "__OTHER\x00\x00\x00"); return b }},
		{"linkedit not last", func(b []byte) []byte { return append(b, 0) }},
		{"old build version", func(b []byte) []byte { le.PutUint32(b[command(b, 0x32)+12:], 0x000a0b00); return b }},
		{"version min of the wrong size is ignored", func(b []byte) []byte { replace(b, 0x24, 0x000a0b00); return b }},
		{"encrypted", func(b []byte) []byte { replace(b, 0x2c, 0, 0, 1); return b }},
		{"bad signature command", func(b []byte) []byte { replace(b, 0x1d); return b }},
	} {
		dir := t.TempDir()
		input, output := filepath.Join(dir, "in"), filepath.Join(dir, "out")
		writeTest(t, input, tc.patch(bytes.Clone(base)))
		_, err := SignMachO(context.Background(), input, output, Options{Identifier: "x"})
		if err != nil {
			assert.NoFileExists(t, output, tc.name)
		}
		fmt.Fprintf(&out, "%s: %v\n", tc.name, err)
	}
	assertGolden(t, "macho-rejections.txt", out.String())
}

func TestOptionAndInputValidation(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	input := filepath.Join(dir, "in")
	writeTest(t, input, fixture(t, "arm64.macho"))
	for message, options := range map[string]Options{
		"signing requires an identifier of at most 1024 bytes without NUL": {},
		"invalid signing team identifier":                                  {Identifier: "x", TeamID: "a\x00"},
		"entitlements exceed 1 MiB":                                        {Identifier: "x", Entitlements: make([]byte, 1<<20+1)},
	} {
		_, err := SignMachO(ctx, input, filepath.Join(dir, "o"), options)
		assert.EqualError(t, err, message)
		_, err = SignDMG(ctx, input, filepath.Join(dir, "o"), options)
		if len(options.Entitlements) == 0 {
			assert.EqualError(t, err, message)
		}
	}
	valid := Options{Identifier: "x"}
	_, err := SignMachO(ctx, filepath.Join(dir, "absent"), filepath.Join(dir, "o"), valid)
	assert.ErrorIs(t, err, os.ErrNotExist)
	_, err = SignMachO(ctx, dir, filepath.Join(dir, "o"), valid)
	assert.EqualError(t, err, "Mach-O input must be a regular file")
	_, err = SignMachO(ctx, input, input, valid)
	assert.ErrorIs(t, err, os.ErrExist)
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = SignMachO(cancelled, input, filepath.Join(dir, "o"), valid)
	assert.ErrorIs(t, err, context.Canceled)
	failing := Options{Identifier: "x", SignCMS: func(context.Context, []byte) ([]byte, error) { return nil, errors.New("no key") }}
	_, err = SignMachO(ctx, input, filepath.Join(dir, "o"), failing)
	assert.ErrorContains(t, err, "no key")
	assert.NoFileExists(t, filepath.Join(dir, "o"))
	huge := Options{Identifier: "x", SignCMS: func(context.Context, []byte) ([]byte, error) { return make([]byte, 1<<20), nil }}
	_, err = SignMachO(ctx, input, filepath.Join(dir, "o"), huge)
	assert.EqualError(t, err, "CMS signer returned an empty or oversized signature")

	_, err = SignDMG(ctx, input, filepath.Join(dir, "o"), Options{Identifier: "x", HardenedRuntime: true})
	assert.EqualError(t, err, "DMG signatures do not take entitlements or hardened runtime")
	_, err = SignDMG(ctx, filepath.Join(dir, "absent"), filepath.Join(dir, "o"), valid)
	assert.ErrorIs(t, err, os.ErrNotExist)
	_, err = SignDMG(ctx, dir, filepath.Join(dir, "o"), valid)
	assert.EqualError(t, err, "DMG must be a regular UDIF image")
	_, err = SignDMG(ctx, input, filepath.Join(dir, "o"), valid)
	assert.EqualError(t, err, "unsupported UDIF trailer")
	_, err = SignDMG(ctx, filepath.Join("testdata", "unsigned.dmg"), input, valid)
	assert.ErrorIs(t, err, os.ErrExist)

	_, err = Inspect(filepath.Join(dir, "absent"))
	assert.ErrorIs(t, err, os.ErrNotExist)
	_, err = Inspect(dir)
	assert.EqualError(t, err, "signature input must be a regular file")
	// The toolchain's fixture already carries an ad-hoc signature.
	ids, err := Inspect(input)
	require.NoError(t, err)
	assert.Len(t, ids, 1)
	notMachO := filepath.Join(dir, "text")
	writeTest(t, notMachO, bytes.Repeat([]byte("x"), 64))
	_, err = Inspect(notMachO)
	assert.Error(t, err)
}

func listTree(t *testing.T, root string) string {
	t.Helper()
	var out strings.Builder
	require.NoError(t, filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		require.NoError(t, err)
		rel, err := filepath.Rel(root, path)
		require.NoError(t, err)
		rel = filepath.ToSlash(rel)
		switch {
		case entry.IsDir():
			fmt.Fprintf(&out, "%s/\n", rel)
		case entry.Type()&os.ModeSymlink != 0:
			target, err := os.Readlink(path)
			require.NoError(t, err)
			fmt.Fprintf(&out, "%s -> %s\n", rel, target)
		default:
			data, err := os.ReadFile(path)
			require.NoError(t, err)
			fmt.Fprintf(&out, "%s %x\n", rel, sha256.Sum256(data))
		}
		return nil
	}))
	return out.String()
}

func TestAdHocBundleSnapshot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks")
	}
	dir := t.TempDir()
	input, output := filepath.Join(dir, "In.app"), filepath.Join(dir, "Out.app")
	makeBundle(t, input, true)
	require.NoError(t, SignBundle(context.Background(), input, output, Options{Identifier: "ignored"}))
	assertGolden(t, "bundle.txt", listTree(t, output))
}

func TestBundleRejectionSnapshot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks")
	}
	plist := func(executable, identifier string) []byte {
		return []byte(`<plist><dict><key>CFBundleExecutable</key><string>` + executable + `</string><key>CFBundleIdentifier</key><string>` + identifier + `</string></dict></plist>`)
	}
	var out strings.Builder
	for _, tc := range []struct {
		name  string
		alter func(root string)
	}{
		{"extra top level", func(r string) { writeTest(t, filepath.Join(r, "extra"), nil) }},
		{"bad plist", func(r string) { writeTest(t, filepath.Join(r, "Contents/Info.plist"), []byte("<plist>")) }},
		{"bad executable", func(r string) { writeTest(t, filepath.Join(r, "Contents/Info.plist"), plist("../x", "i")) }},
		{"no identifier", func(r string) { writeTest(t, filepath.Join(r, "Contents/Info.plist"), plist("probe", "")) }},
		{"huge plist", func(r string) { writeTest(t, filepath.Join(r, "Contents/Info.plist"), make([]byte, 1<<20+1)) }},
		{"missing executable", func(r string) { require.NoError(t, os.Remove(filepath.Join(r, "Contents/MacOS/probe"))) }},
		{"directory executable", func(r string) {
			require.NoError(t, os.Remove(filepath.Join(r, "Contents/MacOS/probe")))
			require.NoError(t, os.Mkdir(filepath.Join(r, "Contents/MacOS/probe"), 0o755))
		}},
		{"script in code directory", func(r string) { writeTest(t, filepath.Join(r, "Contents/MacOS/script"), []byte("#!/bin/sh\n")) }},
		{"escaping link", func(r string) { require.NoError(t, os.Symlink("../../..", filepath.Join(r, "Contents/out"))) }},
		{"absolute link", func(r string) { require.NoError(t, os.Symlink("/", filepath.Join(r, "Contents/abs"))) }},
		{"unsupported nested bundle", func(r string) { require.NoError(t, os.MkdirAll(filepath.Join(r, "Contents/PlugIns/a.xpc"), 0o755)) }},
	} {
		dir := t.TempDir()
		input, output := filepath.Join(dir, "In.app"), filepath.Join(dir, "Out.app")
		makeBundle(t, input, false)
		tc.alter(input)
		err := SignBundle(context.Background(), input, output, Options{Identifier: "x"})
		require.Error(t, err, tc.name)
		assert.NoDirExists(t, output, tc.name)
		message := strings.ReplaceAll(err.Error(), dir, "$DIR")
		fmt.Fprintf(&out, "%s: %s\n", tc.name, filepath.ToSlash(message))
	}
	assertGolden(t, "bundle-rejections.txt", out.String())

	ctx := context.Background()
	dir := t.TempDir()
	makeBundle(t, filepath.Join(dir, "In.app"), false)
	in := filepath.Join(dir, "In.app")
	assert.EqualError(t, CopyBundle(ctx, in, filepath.Join(in, "Contents/inside")), "signed bundle output must be outside its input")
	assert.ErrorIs(t, CopyBundle(ctx, in, dir), os.ErrExist)
	assert.ErrorIs(t, CopyBundle(ctx, filepath.Join(dir, "absent"), filepath.Join(dir, "o")), os.ErrNotExist)
	assert.EqualError(t, CopyBundle(ctx, filepath.Join(in, "Contents/Info.plist"), filepath.Join(dir, "o")), "application input must be a directory, not a symlink")
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	assert.ErrorIs(t, CopyBundle(cancelled, in, filepath.Join(dir, "o")), context.Canceled)
	assert.NoDirExists(t, filepath.Join(dir, "o"))

	main, err := BundleExecutable(in)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(in, "Contents/MacOS/probe"), main)
	_, err = BundleExecutable(filepath.Join(dir, "absent"))
	assert.ErrorIs(t, err, os.ErrNotExist)
	linked := filepath.Join(dir, "Linked.app")
	require.NoError(t, os.Symlink(in, linked))
	_, err = BundleExecutable(linked)
	assert.EqualError(t, err, "bundle code directories must not be symlinks")
}
