//go:build linux

package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/github"
	"github.com/wailsapp/wails/v3/internal/operatingsystem"
)

func TestCharCapabilities(t *testing.T) {
	dir, log := charTools(t)
	charStub(t, dir, "pkg-config", `case " $CHAR_PKGS " in *" $2 "*) exit 0;; esac; exit 1`)
	for _, c := range []struct{ pkgs, recommended string }{
		{"gtk4 webkitgtk-6.0 gtk+-3.0 webkit2gtk-4.1", "gtk4"},
		{"gtk4 gtk+-3.0 webkit2gtk-4.1", "gtk3"},
		{"gtk4", "none"},
	} {
		t.Setenv("CHAR_PKGS", c.pkgs)
		assert.Equal(t, c.recommended, detectLinuxCapabilities().Recommended, c.pkgs)
	}
	assert.Contains(t, charRead(t, log), "pkg-config --exists webkit2gtk-4.1")
	full := capsToJSON(Capabilities{Platform: "linux", Arch: "amd64", Linux: detectLinuxCapabilities()})
	require.True(t, json.Valid([]byte(full)))
	charSnapshot(t, "capabilities.json", full+"\n"+capsToJSON(Capabilities{Platform: "darwin", Arch: "arm64"})+"\n")
	_, err := charOutput(t, func() error { return ToolCapabilities(nil) })
	require.NoError(t, err)
}

func TestCharConstants(t *testing.T) {
	t.Chdir(t.TempDir())
	charWrite(t, "constants.go", "package main\n\nconst (\n\tName = \"char\"\n\tCount = 3\n\tOn = true\n)\n")
	require.NoError(t, GenerateConstants(&GenerateConstantsOptions{ConstantsFilename: "constants.go", OutputFilename: "constants.js"}))
	charSnapshot(t, "constants.js", charRead(t, "constants.js"))
	assert.Error(t, GenerateConstants(&GenerateConstantsOptions{ConstantsFilename: "absent"}))
	charWrite(t, "bad.go", "not go")
	assert.Error(t, GenerateConstants(&GenerateConstantsOptions{ConstantsFilename: "bad.go", OutputFilename: "x.js"}))
}

func TestCharServiceInit(t *testing.T) {
	var names strings.Builder
	for _, name := range []string{"hello", "my-cool service", "SQLite", "a_1b", ""} {
		fmt.Fprintf(&names, "%q -> %s\n", name, toCamelCasePlugin(name))
	}
	charSnapshot(t, "service_names.txt", names.String())

	root := t.TempDir()
	t.Chdir(root)
	options := &flags.ServiceInit{Name: "my-svc", Description: "d", Version: "v1", Author: "a", Website: "https://example.invalid", License: "MIT", OutputDir: "."}
	_, err := charOutput(t, func() error { return ServiceInit(options) })
	require.NoError(t, err)
	assert.Equal(t, "MySvcPlugin", options.PackageName)
	var tree strings.Builder
	for _, name := range charTree(t, root) {
		fmt.Fprintf(&tree, "=== %s\n%s", name, charRead(t, filepath.Join(root, filepath.FromSlash(name))))
	}
	charSnapshot(t, "service_init.txt", tree.String(), root, "<root>")
}

func TestCharUpdateToVersion(t *testing.T) {
	charHome(t)
	dir, log := charTools(t)
	charStub(t, dir, "go", `[ -z "$CHAR_GO_FAIL" ] || { echo broken; exit 2; }`)
	var transcript strings.Builder
	for _, c := range []struct {
		target, current string
		force           bool
	}{
		{"3.0.0", "v3.0.0", false},
		{"3.0.1", "v3.0.0", false},
		{"2.9.0", "v3.0.0", false},
		{"2.9.0", "v3.0.0", true},
		{"3.1.0-nightly.1", "v3.0.0", false},
		{"3.0.0-nightly.1", "v3.0.0", false},
		{"3.0.0", "v3.0.0-beta.1", false},
		{"3.0.0-beta.2", "v3.0.0-beta.1", false},
		{"3.0.0-beta.1", "v3.0.0-beta.2", false},
	} {
		require.NoError(t, os.WriteFile(log, nil, 0o644))
		target, err := github.NewSemanticVersion(c.target)
		require.NoError(t, err)
		_, err = charOutput(t, func() error { return updateToVersion(target, c.force, c.current) })
		fmt.Fprintf(&transcript, "%s -> %s force=%v: err=%s ran=%q\n", c.current, c.target, c.force, charErr(err), strings.TrimSpace(charRead(t, log)))
	}
	charSnapshot(t, "update_to_version.txt", transcript.String())

	target, err := github.NewSemanticVersion("3.0.1")
	require.NoError(t, err)
	_, err = charOutput(t, func() error { return updateToVersion(target, false, "garbage") })
	assert.Error(t, err)
	t.Setenv("CHAR_GO_FAIL", "1")
	_, err = charOutput(t, func() error { return updateToVersion(target, true, "v3.0.0") })
	assert.ErrorContains(t, err, "exit status 2")

	previous := debug.LocalModulePath
	t.Cleanup(func() { debug.LocalModulePath = previous })
	debug.LocalModulePath = "/src/wails"
	require.NoError(t, os.WriteFile(log, nil, 0o644))
	_, err = charOutput(t, func() error { return UpdateCLI(&UpdateCLIOptions{}) })
	require.NoError(t, err)
	assert.Empty(t, charRead(t, log))
}

func TestCharUpdaterSign(t *testing.T) {
	t.Chdir(t.TempDir())
	assert.EqualError(t, UpdaterSign(&UpdaterSignOptions{}, []string{"a"}), "please provide the private key with -key")
	assert.EqualError(t, UpdaterSign(&UpdaterSignOptions{Key: "k"}, nil), "please provide at least one file to sign")
	assert.Error(t, UpdaterSign(&UpdaterSignOptions{Key: "absent"}, []string{"a"}))
	_, err := charOutput(t, func() error { return UpdaterGenKey(&UpdaterGenKeyOptions{Out: "keys/u.key"}) })
	require.NoError(t, err)
	charWrite(t, "app-linux-amd64", "binary")
	output, err := charOutput(t, func() error { return UpdaterSign(&UpdaterSignOptions{Key: "keys/u.key"}, []string{"app-linux-amd64"}) })
	require.NoError(t, err)
	var signatures []updaterArtifactSig
	require.NoError(t, json.Unmarshal([]byte(output), &signatures))
	require.Len(t, signatures, 1)
	assert.NotEmpty(t, signatures[0].Signature)
	signatures[0].Signature = "<signature>"
	data, err := json.MarshalIndent(signatures, "", "  ")
	require.NoError(t, err)
	charSnapshot(t, "updater_sign.json", string(data)+"\n")
	_, err = charOutput(t, func() error { return UpdaterSign(&UpdaterSignOptions{Key: "keys/u.key"}, []string{"absent"}) })
	assert.Error(t, err)
}

func TestCharTemplateIcon(t *testing.T) {
	t.Chdir(t.TempDir())
	source := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	source.Set(0, 0, color.NRGBA{R: 200, G: 100, B: 50, A: 255})
	source.Set(1, 0, color.NRGBA{R: 200, G: 100, B: 50, A: 128})
	var data bytes.Buffer
	require.NoError(t, png.Encode(&data, source))
	require.NoError(t, GenerateTemplateIcon(data.Bytes(), "out.png"))
	decoded, err := png.Decode(strings.NewReader(charRead(t, "out.png")))
	require.NoError(t, err)
	var pixels []string
	for x := range 2 {
		r, g, b, a := decoded.At(x, 0).RGBA()
		pixels = append(pixels, fmt.Sprintf("%d,%d,%d,%d", r, g, b, a))
	}
	// Alpha is taken from the 16-bit value truncated to 8 bits.
	assert.Equal(t, []string{"0,0,0,65535", "0,0,0,32896"}, pixels)
	assert.ErrorContains(t, GenerateTemplateIcon([]byte("no"), "out.png"), "failed to decode input file as PNG")
	assert.ErrorContains(t, GenerateTemplateIcon(data.Bytes(), "absent/out.png"), "failed to create output file")
}

// charActool fakes macOS with an actool that emits the files named in
// CHAR_ACTOOL_FILES.
func charActool(t *testing.T) {
	t.Helper()
	dir, _ := charTools(t)
	charHostOS(t, "darwin")
	previousInfo, previousPath := macOSInfo, actoolPath
	t.Cleanup(func() { macOSInfo, actoolPath = previousInfo, previousPath })
	macOSInfo = func() (*operatingsystem.OS, error) {
		return &operatingsystem.OS{Version: os.Getenv("CHAR_MACOS")}, nil
	}
	t.Setenv("CHAR_MACOS", "26.1")
	t.Setenv("CHAR_ACTOOL_VERSION", "26.2")
	t.Setenv("CHAR_ACTOOL_FILES", "Assets.car temp.plist appicon.icns")
	actoolPath = charStub(t, dir, "actool", `if [ "$1" = --version ]; then
  [ -z "$CHAR_VERSION_PLIST" ] || { printf '%s' "$CHAR_VERSION_PLIST"; exit 0; }
  printf '<plist version="1.0"><dict><key>com.apple.actool.version</key><dict><key>short-bundle-version</key><string>%s</string></dict></dict></plist>' "$CHAR_ACTOOL_VERSION"
  exit 0
fi
[ -z "$CHAR_COMPILE_PLIST" ] || { printf '%s' "$CHAR_COMPILE_PLIST"; exit 0; }
printf '<plist version="1.0"><dict><key>com.apple.actool.compilation-results</key><dict><key>output-files</key><array>'
for f in $CHAR_ACTOOL_FILES; do : > "$3/$f"; printf '<string>%s/%s</string>' "$3" "$f"; done
printf '</array></dict></dict></plist>'`)
}

func TestCharMacAssets(t *testing.T) {
	charActool(t)
	t.Chdir(t.TempDir())
	root, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll("out", 0o755))
	options := &IconsOptions{IconComposerInput: "My.icon", MacAssetDir: "out"}
	require.NoError(t, GenerateIcons(options))
	assert.Equal(t, []string{"Assets.car", "icons.icns"}, charTree(t, "out"))
	charSnapshot(t, "actool_calls.txt", charRead(t, os.Getenv("CHAR_LOG")), root, "<root>", filepath.Dir(actoolPath), "<tools>")

	var transcript strings.Builder
	for _, c := range []struct{ key, value string }{
		{"CHAR_MACOS", "26"}, {"CHAR_MACOS", "x.1"}, {"CHAR_MACOS", "15.0"},
		{"CHAR_VERSION_PLIST", "junk{"}, {"CHAR_VERSION_PLIST", "<plist><dict/></plist>"},
		{"CHAR_VERSION_PLIST", "<plist><dict><key>com.apple.actool.version</key><dict/></dict></plist>"},
		{"CHAR_ACTOOL_VERSION", "x"}, {"CHAR_ACTOOL_VERSION", "16.0"},
		{"CHAR_COMPILE_PLIST", "junk{"}, {"CHAR_COMPILE_PLIST", "<plist><dict/></plist>"},
		{"CHAR_COMPILE_PLIST", "<plist><dict><key>com.apple.actool.compilation-results</key><dict/></dict></plist>"},
		{"CHAR_COMPILE_PLIST", "<plist><dict><key>com.apple.actool.compilation-results</key><dict><key>output-files</key><array><integer>1</integer></array></dict></dict></plist>"},
		{"CHAR_ACTOOL_FILES", "temp.plist appicon.icns"}, {"CHAR_ACTOOL_FILES", "Assets.car appicon.icns"}, {"CHAR_ACTOOL_FILES", "Assets.car temp.plist"},
	} {
		previous, had := os.LookupEnv(c.key)
		require.NoError(t, os.Setenv(c.key, c.value))
		err := generateMacAsset(options)
		fmt.Fprintf(&transcript, "%s=%q: %s\n", c.key, c.value, strings.ReplaceAll(charErr(err), root, "<root>"))
		if had {
			require.NoError(t, os.Setenv(c.key, previous))
		} else {
			require.NoError(t, os.Unsetenv(c.key))
		}
	}
	charSnapshot(t, "actool_errors.txt", transcript.String())

	// An unsupported host falls back to the PNG input when there is one.
	charHostOS(t, "linux")
	var data bytes.Buffer
	require.NoError(t, png.Encode(&data, image.NewNRGBA(image.Rect(0, 0, 64, 64))))
	charWrite(t, "in.png", data.String())
	require.NoError(t, GenerateIcons(&IconsOptions{Input: "in.png", IconComposerInput: "My.icon", MacAssetDir: "out", MacFilename: "fallback.icns"}))
	assert.FileExists(t, "fallback.icns")
	assert.Error(t, GenerateIcons(options))
}

func TestCharPrepareMacOSOutput(t *testing.T) {
	dir, _ := charTools(t)
	charHostOS(t, "darwin")
	charStub(t, dir, "xattr", `[ -z "$CHAR_XATTR_FAIL" ] || exit 1; [ -z "$CHAR_PROVIDER" ] || case "$1" in *project*) echo com.apple.FinderInfo;; esac`)
	previousFooter := DisableFooter
	t.Cleanup(func() { DisableFooter = previousFooter })

	base, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	outputRoot := filepath.Join(base, "local")
	t.Setenv("WAILS_MACOS_OUTPUT_ROOT", outputRoot)
	project := filepath.Join(base, "project")
	require.NoError(t, os.MkdirAll(project, 0o755))
	t.Chdir(project)

	assert.EqualError(t, ToolPrepareMacOSOutput(nil), "build output directory is required")
	assert.EqualError(t, ToolPrepareMacOSOutput(&PrepareMacOSOutputOptions{Dir: "."}), "build output directory must not be the project root")
	require.NoError(t, ToolPrepareMacOSOutput(&PrepareMacOSOutputOptions{Dir: "../outside"}))
	assert.NoFileExists(t, filepath.Join(base, "outside", ".wails-provider-checked"))

	require.NoError(t, ToolPrepareMacOSOutput(&PrepareMacOSOutputOptions{Dir: "bin"}))
	assert.True(t, macOSOutputIsLocal("bin"))
	require.NoError(t, ToolPrepareMacOSOutput(&PrepareMacOSOutputOptions{Dir: "bin"}))

	t.Setenv("CHAR_XATTR_FAIL", "1")
	assert.ErrorContains(t, ToolPrepareMacOSOutput(&PrepareMacOSOutputOptions{Dir: "bin2"}), "read macOS signing metadata")
	t.Setenv("CHAR_XATTR_FAIL", "")

	t.Setenv("CHAR_PROVIDER", "1")
	charWrite(t, "bin3/app", "artifact")
	require.NoError(t, ToolPrepareMacOSOutput(&PrepareMacOSOutputOptions{Dir: "bin3"}))
	target, err := os.Readlink("bin3")
	require.NoError(t, err)
	assert.Equal(t, outputRoot, filepath.Dir(target))
	assert.Regexp(t, `^project-[0-9a-f]{16}$`, filepath.Base(target))
	assert.Equal(t, "artifact", charRead(t, "bin3/app"))

	// The probe also rejects an output root that the provider manages.
	t.Setenv("WAILS_MACOS_OUTPUT_ROOT", filepath.Join(project, "inside"))
	_, err = localMacOSOutputRoot()
	assert.ErrorContains(t, err, "reattaches Finder metadata")

	require.NoError(t, os.Symlink(filepath.Join(base, "gone"), "broken"))
	assert.ErrorContains(t, ToolPrepareMacOSOutput(&PrepareMacOSOutputOptions{Dir: "broken"}), "is broken")
	charWrite(t, "file", "x")
	assert.ErrorContains(t, ToolPrepareMacOSOutput(&PrepareMacOSOutputOptions{Dir: "file"}), "is not a directory")

	charHostOS(t, "linux")
	require.NoError(t, ToolPrepareMacOSOutput(nil))
}

func TestCharAppImage(t *testing.T) {
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		t.Skip("unsupported AppImage architecture")
	}
	dir, log := charTools(t)
	arch := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
	charStub(t, dir, "ldd", `printf '\t%s => /usr/lib/%s\n' "$CHAR_GTK" "$CHAR_GTK"`)
	charStub(t, dir, "readelf", `echo " .relr.dyn "`)
	charStub(t, dir, "patchelf", "")
	previousRoots := gtkSearchRoots
	previousFooter := DisableFooter
	t.Cleanup(func() { gtkSearchRoots, DisableFooter = previousRoots, previousFooter })
	for _, key := range []string{"DEPLOY_GTK_VERSION", "OUTPUT", "NO_STRIP"} {
		t.Setenv(key, "")
	}
	libraries := t.TempDir()
	gtkSearchRoots = []string{libraries, filepath.Join(libraries, "absent")}
	for _, name := range []string{"webkit/WebKitWebProcess", "webkit/WebKitNetworkProcess", "webkit/WebKitGPUProcess", "webkit/libwebkitgtkinjectedbundle.so", "webkit/libwebkit2gtkinjectedbundle.so"} {
		charWrite(t, filepath.Join(libraries, filepath.FromSlash(name)), "elf")
	}

	t.Setenv("CHAR_HELPER_DIR", filepath.Join(libraries, "webkit"))
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	userCache, cacheErr := os.UserCacheDir()
	require.NoError(t, cacheErr)
	tools := filepath.Join(userCache, "wails", "tools", "appimage", runtime.GOARCH)
	require.NoError(t, os.MkdirAll(tools, 0o755))

	run := func() (GenerateAppImageOptions, error) {
		work := t.TempDir()
		t.Chdir(work)
		charWrite(t, "My App", "binary")
		charWrite(t, "icon.png", "icon")
		charWrite(t, "app.desktop", "[Desktop Entry]")
		require.NoError(t, os.MkdirAll("out", 0o755))
		require.NoError(t, os.MkdirAll("build", 0o755))
		// Present in the user's tool cache already, so nothing is downloaded.
		charStub(t, tools, "linuxdeploy.AppImage", `case "$*" in
  *"--plugin gtk"*) command -v linuxdeploy-plugin-gtk.sh >/dev/null || { echo plugin not on PATH; exit 1; }
    [ -z "$CHAR_PLUGIN_FAIL" ] || { echo plugin broke; exit 1; }
    mkdir -p "$3/usr/lib"; printf '\0%s\0' "$CHAR_HELPER_DIR" > "$3/usr/lib/libwebkitgtk-6.0.so";;
  *) [ -z "$CHAR_PACK_FAIL" ] || { echo pack broke; exit 1; }; : > "$OUTPUT";;
esac`)
		options := GenerateAppImageOptions{Binary: "My App", Icon: "icon.png", DesktopFile: "app.desktop", OutputDir: "out", BuildDir: "build"}
		_, err := charOutput(t, func() error { return GenerateAppImage(&options) })
		return options, err
	}

	for _, gtk := range []string{"libgtk-4.so.1", "libgtk-3.so.0", "libgtk-x11-2.0.so.0"} {
		require.NoError(t, os.WriteFile(log, nil, 0o644))
		t.Setenv("CHAR_GTK", gtk)
		options, err := run()
		require.NoError(t, err, gtk)
		assert.True(t, filepath.IsAbs(options.Binary))
		assert.Equal(t, map[string]string{"libgtk-4.so.1": "4", "libgtk-3.so.0": "3", "libgtk-x11-2.0.so.0": "2"}[gtk], os.Getenv("DEPLOY_GTK_VERSION"))
		if gtk != "libgtk-4.so.1" {
			continue
		}
		appDirs, err := filepath.Glob(filepath.Join(options.BuildDir, "*.AppDir"))
		require.NoError(t, err)
		require.Len(t, appDirs, 1)
		var tree []string
		for _, name := range charTree(t, appDirs[0]) {
			tree = append(tree, strings.Replace(name, strings.TrimPrefix(filepath.ToSlash(libraries), "/"), "<libraries>", 1))
		}
		produced := charTree(t, options.OutputDir)
		charSnapshot(t, "appimage_layout.txt", strings.ReplaceAll(fmt.Sprintf("%s\n%s\n== output\n%s\n", filepath.Base(appDirs[0]), strings.Join(tree, "\n"), strings.Join(produced, "\n")), arch, "<arch>"))
		charSnapshot(t, "appimage_AppRun", charRead(t, filepath.Join(appDirs[0], "AppRun")))
	}

	t.Setenv("CHAR_GTK", "libqt.so")
	_, err := run()
	assert.ErrorContains(t, err, "unable to determine GTK version")
	t.Setenv("CHAR_GTK", "libgtk-4.so.1")
	t.Setenv("CHAR_PLUGIN_FAIL", "1")
	_, err = run()
	assert.ErrorContains(t, err, "exit status 1")
	t.Setenv("CHAR_PLUGIN_FAIL", "")
	t.Setenv("CHAR_PACK_FAIL", "1")
	_, err = run()
	assert.ErrorContains(t, err, "linuxdeploy failed: exit status 1\npack broke")
	gtkSearchRoots = []string{t.TempDir()}
	_, err = run()
	assert.ErrorContains(t, err, "Unable to locate all required files: WebKitWebProcess, WebKitNetworkProcess, libwebkitgtkinjectedbundle.so")

	for _, options := range []GenerateAppImageOptions{{}, {Binary: "b"}, {Binary: "b", Icon: "i"}} {
		assert.Error(t, GenerateAppImage(&options))
	}
	assert.Equal(t, "b\nc", commandOutputTail("a\nb\nc\n", 2))
}

func TestCharRunTask(t *testing.T) {
	charHome(t)
	charSkipWindows(t)
	t.Chdir(t.TempDir())
	_, err := charOutput(t, func() error { return RunTask(&RunTaskOptions{Init: true}, nil) })
	require.NoError(t, err)
	assert.FileExists(t, "Taskfile.yml")
	charWrite(t, "Taskfile.yml", "version: '3'\nvars:\n  WHO: nobody\ntasks:\n  default: echo default >> log\n  greet:\n    desc: Greets\n    cmds: ['echo hello {{.WHO}} >> log']\n")
	for _, c := range []struct {
		options RunTaskOptions
		args    []string
	}{
		{RunTaskOptions{Name: "greet"}, []string{"WHO=name"}},
		{RunTaskOptions{}, []string{"greet", "WHO=args"}},
		{RunTaskOptions{Name: "default"}, nil},
		{RunTaskOptions{EntryPoint: filepath.Join(".", "Taskfile.yml"), Name: "greet"}, nil},
		{RunTaskOptions{List: true}, nil},
	} {
		c.options.Silent = c.options.Silent || !c.options.List
		_, err := charOutput(t, func() error { return RunTask(&c.options, c.args) })
		require.NoError(t, err)
	}
	charSnapshot(t, "task_log.txt", charRead(t, "log"))
	// Current behaviour: silent listing runs before the Taskfile is loaded.
	assert.Panics(t, func() { _ = RunTask(&RunTaskOptions{ListAll: true, Silent: true}, nil) })
	assert.ErrorContains(t, RunTask(&RunTaskOptions{Dir: "a", EntryPoint: "b"}, nil), "--dir and --taskfile")
	assert.ErrorContains(t, RunTask(&RunTaskOptions{OutputGroupBegin: "x"}, nil), "--output-group-begin")
	assert.ErrorContains(t, RunTask(&RunTaskOptions{OutputGroupEnd: "x"}, nil), "--output-group-end")
	BuildSettings["mod.github.com/wailsapp/task/v3"] = "vchar"
	defer delete(BuildSettings, "mod.github.com/wailsapp/task/v3")
	output, err := charOutput(t, func() error { return RunTask(&RunTaskOptions{Version: true}, nil) })
	require.NoError(t, err)
	assert.Equal(t, "Task Version: vchar\n", output)
}

func TestCharWatcherConfigErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	assert.Error(t, Watcher(&WatcherOptions{Config: "absent.yml"}))
	charWrite(t, "bad.yml", "{")
	assert.Error(t, Watcher(&WatcherOptions{Config: "bad.yml"}))
	charWrite(t, "url.yml", "dev_mode:\n  executes:\n    - cmd: wails3 task common:dev:frontend\n      type: background\n")
	t.Setenv("FRONTEND_DEVSERVER_URL", "nonsense")
	assert.ErrorContains(t, Watcher(&WatcherOptions{Config: "url.yml"}), "invalid frontend readiness")
	require.Nil(t, manifestDevInput(context.Background()), "tests have no terminal")
}
