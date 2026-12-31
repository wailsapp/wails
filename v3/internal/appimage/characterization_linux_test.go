//go:build linux

package appimage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func put(t *testing.T, filename string, data []byte) string {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(filename), 0o755))
	require.NoError(t, os.WriteFile(filename, data, 0o755))
	return filename
}

func TestNormalizationSnapshot(t *testing.T) {
	var out strings.Builder
	clean := func(options Options, err error) string {
		if err == nil {
			return "<nil>"
		}
		return strings.ReplaceAll(strings.ReplaceAll(err.Error(), options.Root, "$ROOT"), runtime.GOARCH, "$HOSTARCH")
	}
	for _, tc := range []struct {
		name  string
		alter func(*Options)
	}{
		{"valid", func(*Options) {}},
		{"no binaries", func(o *Options) { o.Binaries = nil }},
		{"no icon", func(o *Options) { o.Icon = "" }},
		{"no desktop file", func(o *Options) { o.DesktopFile = "" }},
		{"arch", func(o *Options) { o.Arch = "riscv64" }},
		{"gtk", func(o *Options) { o.GTKVersion = 2 }},
		{"name", func(o *Options) { o.Name = "a/b" }},
		{"update info", func(o *Options) { o.UpdateInfo = "a\nb" }},
		{"icon name", func(o *Options) { o.IconName = ".DirIcon" }},
		{"binary name", func(o *Options) { o.Binaries = []Binary{{"..", "app"}} }},
		{"duplicate", func(o *Options) { o.Binaries = []Binary{{"app", "app"}, {"app", "helper"}} }},
		{"output is input", func(o *Options) { o.Output = "icon.png" }},
		{"zsync is input", func(o *Options) { o.Output, o.Icon, o.UpdateInfo = "x", "x.zsync", "u" }},
	} {
		options := appImageFixture(t)
		tc.alter(&options)
		native, err := normalizeNativeOptions(options)
		fmt.Fprintf(&out, "native %s: %s\n", tc.name, clean(native, err))
		options.Runner = func(context.Context, Command) error { return nil }
		external, err := normalizeOptions(options)
		fmt.Fprintf(&out, "external %s: %s\n", tc.name, clean(external, err))
	}
	options := appImageFixture(t)
	options.Name, options.Output, options.Arch = "", "", ""
	native, err := normalizeNativeOptions(options)
	require.NoError(t, err)
	assert.Equal(t, "app", native.Name)
	assert.Equal(t, runtime.GOARCH, native.Arch)
	assert.True(t, strings.HasPrefix(filepath.Base(native.Output), "app-"))
	options.Runner = func(context.Context, Command) error { return nil }
	options.Binaries = []Binary{{"app", "icon.png"}}
	_, err = normalizeOptions(options)
	// The icon is not an ELF file. The message differs between Go releases.
	assert.Error(t, err)
	other := map[string]string{"amd64": "arm64", "arm64": "amd64"}[runtime.GOARCH]
	put(t, filepath.Join(options.Root, "foreign"), minimalELF(other, false))
	options.Binaries = []Binary{{"app", "foreign"}}
	_, err = normalizeOptions(options)
	assert.ErrorContains(t, err, `executable "app" does not match AppImage architecture`)
	_, err = options.prepareNativeDirectory(context.Background(), t.TempDir())
	assert.ErrorContains(t, err, `executable "app" does not match`)
	assertGolden(t, "normalization.txt", out.String())
}

func TestOutputNames(t *testing.T) {
	name, err := OutputName("My Great App", "amd64")
	require.NoError(t, err)
	assert.Equal(t, "my-great-app-x86_64.AppImage", name)
	name, err = OutputName("a", "arm64")
	require.NoError(t, err)
	assert.Equal(t, "a-aarch64.AppImage", name)
	for _, bad := range []string{"", ".", "..", "a\\b", "a\x00"} {
		_, err = OutputName(bad, "amd64")
		assert.Error(t, err, "%q", bad)
	}
	_, err = OutputName("a", "386")
	assert.EqualError(t, err, `unsupported AppImage architecture "386"`)
}

func TestRuntimeTreeResolutionAndConflicts(t *testing.T) {
	_, err := newRuntimeDeployment("/r", "mips", 0, nil)
	assert.EqualError(t, err, `unsupported Linux runtime architecture "mips"`)
	_, err = newRuntimeDeployment("/r", "amd64", 0, []string{"relative"})
	assert.EqualError(t, err, "runtime library directory must be absolute within the Linux tree: relative")
	root := t.TempDir()
	d, err := newRuntimeDeployment(root, "amd64", 0, []string{"/opt/lib"})
	require.NoError(t, err)
	assert.Equal(t, []string{"/opt/lib", "/lib/x86_64-linux-gnu", "/usr/lib/x86_64-linux-gnu", "/lib64", "/usr/lib64", "/lib", "/usr/lib", "/usr/local/lib"}, d.dirs)

	target := put(t, filepath.Join(root, "usr/real/file"), []byte("x"))
	require.NoError(t, os.Symlink("/usr/real", filepath.Join(root, "absolute")))
	require.NoError(t, os.Symlink("loop", filepath.Join(root, "loop")))
	require.NoError(t, os.Symlink("../..", filepath.Join(root, "escape")))
	got, err := d.resolve("/absolute/file")
	require.NoError(t, err)
	assert.Equal(t, target, got, "absolute links stay inside the tree")
	_, err = d.resolve("/loop")
	assert.Error(t, err)
	_, err = d.resolve("/escape/x")
	assert.ErrorContains(t, err, "escapes root")
	_, err = d.resolve("/absent")
	assert.ErrorIs(t, err, os.ErrNotExist)
	_, err = d.library("dir/lib.so")
	assert.ErrorContains(t, err, "path-qualified ELF dependency is unsupported")
	_, err = d.library("libnone.so")
	assert.EqualError(t, err, "Linux amd64 runtime library libnone.so not found in "+root)

	same := put(t, filepath.Join(root, "same"), []byte("x"))
	different := put(t, filepath.Join(root, "different"), []byte("y"))
	require.NoError(t, d.add("usr/lib/a", target))
	require.NoError(t, d.add("usr/lib/a", target))
	require.NoError(t, d.add("usr/lib/a", same))
	assert.ErrorContains(t, d.add("usr/lib/a", different), "runtime files conflict at usr/lib/a")
	assert.ErrorIs(t, d.add("usr/lib/a", filepath.Join(root, "gone")), os.ErrNotExist)

	for name, want := range map[string]bool{"libc.so.6": true, "ld-linux-aarch64.so.1": true, "libgcc_s.so.1": false, "libgtk-4.so.1": false} {
		assert.Equal(t, want, systemRuntimeLibrary(name), name)
	}
	assert.EqualError(t, d.profile(context.Background(), false), "GUI runtime requires GTK version 3 or 4")
}

func TestStageModesAndLoaderCacheRewrite(t *testing.T) {
	source := t.TempDir()
	cache := put(t, filepath.Join(source, "loaders.cache"), []byte("# comment\n\"/usr/lib/loaders/libpng.so\"\n\"/usr/share/doc\" 1\n\"png\" 5\n\"/unterminated\n"))
	plain := put(t, filepath.Join(source, "plain"), []byte("data"))
	d := &runtimeDeployment{files: map[string]string{
		"usr/lib/gdk-pixbuf-2.0/2.10.0/loaders.cache": cache,
		"usr/libexec/webkitgtk-6.0/WebKitWebProcess":  plain,
		"usr/share/plain": plain,
	}}
	appdir := t.TempDir()
	require.NoError(t, d.stage(context.Background(), appdir))
	rewritten, err := os.ReadFile(filepath.Join(appdir, "usr/lib/gdk-pixbuf-2.0/2.10.0/loaders.cache"))
	require.NoError(t, err)
	assert.Equal(t, "# comment\n\"libpng.so\"\n\"/usr/share/doc\" 1\n\"png\" 5\n\"/unterminated\n", string(rewritten))
	helper, err := os.Stat(filepath.Join(appdir, "usr/libexec/webkitgtk-6.0/WebKitWebProcess"))
	require.NoError(t, err)
	assert.NotZero(t, helper.Mode()&0o100)
	data, err := os.Stat(filepath.Join(appdir, "usr/share/plain"))
	require.NoError(t, err)
	assert.Zero(t, data.Mode()&0o111)

	for module, cacheName := range map[string]string{
		"usr/lib/gdk-pixbuf-2.0/2.10.0/loaders/a.so": "usr/lib/gdk-pixbuf-2.0/2.10.0/loaders.cache",
		"usr/lib/gtk-3.0/3.0.0/immodules/a.so":       "usr/lib/gtk-3.0/3.0.0/immodules.cache",
	} {
		missing := &runtimeDeployment{files: map[string]string{module: plain}}
		assert.EqualError(t, missing.checkLoaderCaches(), "runtime tree must include pre-generated "+cacheName+" for its loader modules")
		missing.files[cacheName] = cache
		assert.NoError(t, missing.checkLoaderCaches())
	}
}

func TestUpdateControlSnapshot(t *testing.T) {
	image := put(t, filepath.Join(t.TempDir(), "My App.AppImage"), bytes.Repeat([]byte("wails"), 1000))
	require.NoError(t, writeUpdateControl(context.Background(), image))
	control, err := os.ReadFile(image + ".zsync")
	require.NoError(t, err)
	header, blocks, found := bytes.Cut(control, []byte("\n\n"))
	require.True(t, found)
	assertGolden(t, "zsync.txt", fmt.Sprintf("%s\nblock bytes=%d sha256=%x\n", header, len(blocks), sha256.Sum256(blocks)))
	assert.ErrorIs(t, writeUpdateControl(context.Background(), image), os.ErrExist)
	assert.ErrorIs(t, writeUpdateControl(context.Background(), image+"-absent"), os.ErrNotExist)
	newline := put(t, filepath.Join(t.TempDir(), "a\nb"), []byte("x"))
	assert.ErrorContains(t, writeUpdateControl(context.Background(), newline), "invalid update filename")
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	assert.ErrorIs(t, writeUpdateControl(cancelled, image), context.Canceled)
}

func TestEnsureToolResponses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			_, _ = w.Write([]byte("tool"))
		case "/empty":
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	ctx := context.Background()
	filename := filepath.Join(t.TempDir(), "cache", "tool")
	assert.EqualError(t, ensureTool(ctx, server.Client(), server.URL+"/no", filename, false), "download "+server.URL+"/no: HTTP 404 Not Found")
	assert.EqualError(t, ensureTool(ctx, nil, server.URL+"/empty", filename, false), "download "+server.URL+"/empty was empty")
	assert.NoFileExists(t, filename)
	require.NoError(t, ensureTool(ctx, server.Client(), server.URL+"/ok", filename, false))
	require.NoError(t, os.Chmod(filename, 0o600))
	require.NoError(t, ensureTool(ctx, server.Client(), server.URL+"/no", filename, false), "cached file is reused")
	info, err := os.Stat(filename)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o755), info.Mode().Perm())
	assert.Error(t, ensureTool(ctx, server.Client(), server.URL+"/no", filename, true), "force downloads again")
	assert.Error(t, ensureTool(ctx, server.Client(), "://", filename, true))
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	assert.ErrorIs(t, ensureTool(cancelled, nil, server.URL+"/ok", filename, false), context.Canceled)
	entries, err := os.ReadDir(filepath.Dir(filename))
	require.NoError(t, err)
	assert.Len(t, entries, 1, "no temporary files remain")
}

func TestPrepareToolsAndDirectory(t *testing.T) {
	ctx := context.Background()
	options := appImageFixture(t)
	tools, err := options.PrepareTools(ctx)
	require.NoError(t, err)
	assert.Equal(t, Tools{LinuxDeploy: filepath.Join(options.Root, "linuxdeploy"), AppRun: filepath.Join(options.Root, "AppRun")}, tools)
	label, err := architectureLabel(options.Arch)
	require.NoError(t, err)
	cached := put(t, filepath.Join(options.Root, ".wake/appimage-tools", options.Arch, "linuxdeploy.AppImage"), []byte(label))
	options.Tools = Tools{}
	tools, err = options.PrepareTools(ctx)
	require.NoError(t, err)
	assert.Equal(t, cached, tools.LinuxDeploy)
	options.Arch = "mips"
	_, err = options.PrepareTools(ctx)
	assert.Error(t, err)

	options = appImageFixture(t)
	for i := range options.Binaries { // prepareDirectory expects normalized paths
		options.Binaries[i].Path = options.path(options.Binaries[i].Path)
	}
	options.IconName = "a/b"
	_, _, err = options.prepareDirectory(ctx, t.TempDir(), "", "")
	assert.EqualError(t, err, `invalid bundled icon name "a/b"`)
	options.IconName = ""
	appdir, helpers, err := options.prepareDirectory(ctx, t.TempDir(), "", "")
	require.NoError(t, err)
	assert.Empty(t, helpers)
	launcher, err := os.ReadFile(filepath.Join(appdir, "AppRun"))
	require.NoError(t, err)
	assert.Equal(t, string(Launcher("app")), string(launcher))
	link, err := os.Readlink(filepath.Join(appdir, "icon.png"))
	require.NoError(t, err)
	assert.Equal(t, ".DirIcon", link)
}

func TestVerifyAndStageReporting(t *testing.T) {
	dir := t.TempDir()
	assert.ErrorIs(t, verify(filepath.Join(dir, "absent"), "amd64"), os.ErrNotExist)
	assert.Error(t, verify(put(t, filepath.Join(dir, "short"), []byte("x")), "amd64"))
	assert.EqualError(t, verify(put(t, filepath.Join(dir, "plain"), minimalELF("amd64", false)), "amd64"), "invalid type-2 AppImage")
	assert.EqualError(t, verify(put(t, filepath.Join(dir, "arm"), minimalELF("arm64", true)), "amd64"), "AppImage output architecture does not match amd64")
	assert.NoError(t, verify(put(t, filepath.Join(dir, "good"), minimalELF("amd64", true)), "amd64"))

	var progress []string
	options := Options{Progress: func(line string) { progress = append(progress, line) }}
	require.NoError(t, options.runStage("ok", func() error { return nil }))
	assert.EqualError(t, options.runStage("bad", func() error { return os.ErrClosed }), "bad: file already closed")
	require.Len(t, progress, 4)
	assert.Regexp(t, "^ok completed in ", progress[1])
	assert.Regexp(t, "^bad failed in ", progress[3])

	_, err := Options{}.RuntimeIdentity(context.Background())
	assert.EqualError(t, err, "runtime identity requires executable inputs")
	_, err = imageEntries(filepath.Join(dir, "absent"))
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestLinuxdeployEnvironment(t *testing.T) {
	stage := t.TempDir()
	var commands []Command
	options := Options{Output: "/o/x.AppImage", UpdateInfo: "info", Env: map[string]string{"PATH": "/bin", "LD_LIBRARY_PATH": "/extra"}, Root: "/r", Arch: "amd64", LibraryDirs: []string{"libs"}, GTKPlugin: []byte("plugin"),
		Runner: func(_ context.Context, command Command) error { commands = append(commands, command); return nil }}
	require.NoError(t, options.runLinuxdeploy(context.Background(), stage, "tool", "appdir", elfAnalysis{gtk: "4", relr: true}, nil))
	require.Len(t, commands, 1)
	env := commands[0].Env
	assert.Equal(t, "1", env["NO_STRIP"])
	assert.Equal(t, "info", env["LDAI_UPDATE_INFORMATION"])
	assert.Equal(t, "4", env["DEPLOY_GTK_VERSION"])
	assert.Equal(t, stage+":/bin", env["PATH"])
	assert.Equal(t, []string{"--appimage-extract-and-run", "--appdir", "appdir", "--output", "appimage", "--plugin", "gtk"}, commands[0].Args)
	assert.Equal(t, []string{"/r/libs", "/extra"}, options.libraryDirs()[:2])
	options.Runner = func(context.Context, Command) error { return os.ErrPermission }
	assert.ErrorIs(t, options.runLinuxdeploy(context.Background(), stage, "tool", "appdir", elfAnalysis{}, nil), os.ErrPermission)
}

// webKitTree builds a minimal Linux runtime tree that satisfies the GTK4 profile.
func webKitTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	elf := minimalELF(runtime.GOARCH, false)
	for _, name := range []string{"libglib-2.0.so.0", "libgobject-2.0.so.0", "libgio-2.0.so.0", "libsoup-3.0.so.0", "libgtk-4.so.1", "libwebkitgtk-6.0.so.4", "libjavascriptcoregtk-6.0.so.1", "libX11.so.6"} {
		put(t, filepath.Join(root, "usr/lib", name), elf)
	}
	for _, name := range []string{"WebKitWebProcess", "WebKitNetworkProcess", "injected-bundle/libwebkitgtkinjectedbundle.so"} {
		put(t, filepath.Join(root, "usr/lib/webkitgtk-6.0", name), elf)
	}
	put(t, filepath.Join(root, "usr/share/glib-2.0/schemas/gschemas.compiled"), []byte("schemas"))
	put(t, filepath.Join(root, "usr/lib/gio/modules/libgiognutls.so"), elf)
	put(t, filepath.Join(root, "usr/lib/girepository-1.0/Gtk-4.0.typelib"), []byte("typelib"))
	return root
}

func TestWebKitProfileSnapshot(t *testing.T) {
	root := webKitTree(t)
	options := appImageFixture(t)
	options.WebKit, options.RuntimeRoot = true, root
	options.Binaries = []Binary{{"app", "app"}}
	inputs, err := options.RuntimeInputs(context.Background())
	require.NoError(t, err)
	var out strings.Builder
	for _, input := range inputs {
		relative, err := filepath.Rel(root, input)
		require.NoError(t, err)
		fmt.Fprintln(&out, filepath.ToSlash(relative))
	}
	assertGolden(t, "webkit-inputs.txt", out.String())

	var failures strings.Builder
	for _, missing := range []string{"usr/lib/libsoup-3.0.so.0", "usr/lib/libX11.so.6", "usr/lib/webkitgtk-6.0/WebKitWebProcess", "usr/lib/webkitgtk-6.0/WebKitNetworkProcess", "usr/lib/webkitgtk-6.0/injected-bundle/libwebkitgtkinjectedbundle.so", "usr/share/glib-2.0/schemas/gschemas.compiled", "usr/lib/gio"} {
		options.RuntimeRoot = webKitTree(t)
		require.NoError(t, os.RemoveAll(filepath.Join(options.RuntimeRoot, missing)))
		_, err := options.RuntimeInputs(context.Background())
		message := "<nil>"
		if err != nil {
			message = strings.ReplaceAll(strings.ReplaceAll(err.Error(), options.RuntimeRoot, "$ROOT"), runtime.GOARCH, "$HOSTARCH")
		}
		fmt.Fprintf(&failures, "without %s: %s\n", missing, message)
	}
	assertGolden(t, "webkit-missing.txt", failures.String())
}

// A program that draws its own windows opens GTK and nothing of WebKit: its image takes
// GTK's part of the same tree, and needs no WebKit to be there.
func TestGTKProfileSnapshot(t *testing.T) {
	inputs := func(root string, webKit bool) []string {
		t.Helper()
		options := appImageFixture(t)
		options.GTK, options.WebKit, options.RuntimeRoot = true, webKit, root
		options.Binaries = []Binary{{"app", "app"}}
		files, err := options.RuntimeInputs(context.Background())
		require.NoError(t, err)
		for i, file := range files {
			relative, err := filepath.Rel(root, file)
			require.NoError(t, err)
			files[i] = filepath.ToSlash(relative)
		}
		return files
	}
	root := webKitTree(t)
	withoutWebKit := inputs(root, false)
	assertGolden(t, "gtk-inputs.txt", strings.Join(withoutWebKit, "\n")+"\n")
	assert.Subset(t, inputs(root, true), withoutWebKit)

	for _, name := range []string{"usr/lib/libsoup-3.0.so.0", "usr/lib/libwebkitgtk-6.0.so.4", "usr/lib/libjavascriptcoregtk-6.0.so.1", "usr/lib/webkitgtk-6.0"} {
		require.NoError(t, os.RemoveAll(filepath.Join(root, name)))
	}
	assert.Equal(t, withoutWebKit, inputs(root, false))
}
