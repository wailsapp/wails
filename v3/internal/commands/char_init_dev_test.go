//go:build linux

package commands

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/setupwizard"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

func charInitOptions(t *testing.T) *flags.Init {
	t.Helper()
	return &flags.Init{
		TemplateName: "vanilla", PackageName: "main", ProjectDir: filepath.Join(t.TempDir(), "app"),
		ProductName: "My Product", ProductDescription: "My Product Description", ProductVersion: "0.1.0",
		ProductCompany: "My Company", ProductCopyright: "© now, My Company", SkipGoModTidy: true, Quiet: true, ProductIdentifier: "com.example.app",
	}
}

func TestCharInitWizardOutcomes(t *testing.T) {
	charHome(t)
	want := errors.New("wizard failed")
	options := charInitOptions(t)
	options.UI, options.Quiet = true, false
	require.ErrorIs(t, initWithWizard(options, func(*flags.Init) (*setupwizard.WakeSetupConfig, error) { return nil, want }), want)
	// A closed wizard leaves no project name and creates nothing.
	require.NoError(t, initWithWizard(options, func(*flags.Init) (*setupwizard.WakeSetupConfig, error) { return nil, nil }))
	assert.NoDirExists(t, options.ProjectDir)
	options.UI = false
	assert.ErrorContains(t, initWithWizard(options, nil), "please use the -n flag")
}

func TestCharInitGit(t *testing.T) {
	tools, log := charTools(t)
	charHome(t)
	charStub(t, tools, "git", "exit 0")
	t.Setenv(features.WakeEnv, "") // restores the previous state afterwards
	require.NoError(t, os.Unsetenv(features.WakeEnv))

	options := charInitOptions(t)
	options.ProjectName, options.Git, options.Quiet = "my app", "git@example.com:me/app.git", false
	t.Chdir(t.TempDir())
	require.NoError(t, initWithWizard(options, nil))
	assert.Equal(t, "my_app", options.ProjectName)
	assert.Equal(t, "example.com/me/app", options.ModulePath)
	assert.FileExists(t, filepath.Join(options.ProjectDir, ".gitignore"))
	assert.FileExists(t, filepath.Join(options.ProjectDir, "build", "config.yml"))
	charSnapshot(t, "init_git_calls.txt", charRead(t, log), options.ProjectDir, "$PROJECT")

	for _, c := range []struct{ fail, message string }{
		{"*\" init \"*", "failed to initialize git repository"},
		{"*\" remote \"*", "failed to create git remote"},
		{"*\" add .\"*", "failed to stage files"},
	} {
		charStub(t, tools, "git", "case \" $* \" in "+c.fail+") exit 1;; esac")
		assert.ErrorContains(t, initGitRepository(t.TempDir(), "url"), c.message)
	}
}

func TestCharInitBuildManifest(t *testing.T) {
	charHome(t)
	t.Setenv(features.WakeEnv, "1")

	options := charInitOptions(t)
	options.ProjectName = "app"
	require.NoError(t, os.MkdirAll(options.ProjectDir, 0o755))
	require.NoError(t, initialiseTemplateBuildManifest(options, false))
	require.True(t, manifest.Exists(options.ProjectDir))
	// A second pass updates the manifest that is already there.
	require.NoError(t, initialiseTemplateBuildManifest(options, false))

	broken := charInitOptions(t)
	broken.ProjectName, broken.Quiet = "app", false
	charWrite(t, filepath.Join(broken.ProjectDir, "Taskfile.yml"), "version: '3'\ntasks: [\n")
	assert.ErrorContains(t, initialiseTemplateBuildManifest(broken, false), "analyse community template Taskfile")

	custom := charInitOptions(t)
	custom.ProjectName, custom.Quiet = "app", false
	charWrite(t, filepath.Join(custom.ProjectDir, "Taskfile.yml"), "version: '3'\ntasks:\n  build:\n    cmds:\n      - echo custom\n")
	require.NoError(t, initialiseTemplateBuildManifest(custom, false))
	assert.False(t, manifest.Exists(custom.ProjectDir))
	assert.FileExists(t, filepath.Join(custom.ProjectDir, manifest.MigratedFilename))
}

func TestCharInitSmallHelpers(t *testing.T) {
	assert.Equal(t, "changeme", gitURLToModulePath("https://exa mple.com/%zz"))
	require.NoError(t, printTemplates())
}

func TestCharRestoreManifestApp(t *testing.T) {
	root := t.TempDir()
	binary := charWrite(t, filepath.Join(root, "app"), "#!/bin/sh\nexec /bin/sleep 30\n")
	require.NoError(t, os.Chmod(binary, 0o755))
	previous, err := startManifestApp(root, binary, "http://127.0.0.1:1", 1)
	require.NoError(t, err)
	t.Cleanup(func() { previous.stop(time.Second) })
	previous.stop(time.Second)

	previous.restartImage = []byte("#!/bin/sh\nexec /bin/sleep 30\n")
	restored, err := restoreManifestWindowsApp(context.Background(), root, previous, "http://127.0.0.1:1", 1)
	require.NoError(t, err)
	t.Cleanup(func() { restored.stop(time.Second) })
	restored.stop(time.Second)

	previous.restartImage = []byte("#!/bin/sh\nexit 3\n")
	_, err = restoreManifestWindowsApp(context.Background(), root, previous, "http://127.0.0.1:1", 1)
	assert.Error(t, err, "restored app exits before it is stable")

	previous.restartImage = []byte("not executable format")
	_, err = restoreManifestWindowsApp(context.Background(), root, previous, "http://127.0.0.1:1", 1)
	assert.Error(t, err)
}

func TestCharManifestDevBindingsGuards(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	assert.ErrorIs(t, manifestDevBindings(ctx, &manifest.Loaded{}), context.Canceled)
	loaded := &manifest.Loaded{}
	loaded.Config.Frontend.Disabled = true
	assert.ErrorContains(t, manifestDevBindings(context.Background(), loaded), "frontend is disabled")

	_, err := manifestDevBinaryPath("root", manifestPipelineRun{}, "linux", "amd64")
	assert.ErrorContains(t, err, "has no compile output")
}

func TestCharAndroidDeployCommands(t *testing.T) {
	tools, log := charTools(t)
	charStub(t, tools, "adb", `printf 'List of devices attached\n'`)
	out, err := charOutput(t, func() error { return AndroidDevices(&AndroidDevicesOptions{}) })
	require.NoError(t, err)
	assert.Equal(t, "No Android devices or emulators found.\n", out)

	charStub(t, tools, "adb", `printf 'List of devices attached\nemulator-5554 device model:Pixel\nABC123 unauthorized\n'`)
	out, err = charOutput(t, func() error { return AndroidDevices(&AndroidDevicesOptions{}) })
	require.NoError(t, err)
	charSnapshot(t, "android_devices.txt", out)

	charStub(t, tools, "adb", "echo broken; exit 1")
	assert.ErrorContains(t, AndroidDevices(&AndroidDevicesOptions{}), "list Android devices: broken")

	assert.ErrorContains(t, AndroidRun(&AndroidRunOptions{Device: "a", Emulator: "b"}, nil), "mutually exclusive")
	assert.Error(t, AndroidRun(&AndroidRunOptions{Profile: "a"}, []string{"b"}))

	charStub(t, tools, "emulator", "echo nope; exit 1")
	_, err = listAndroidAVDs(context.Background())
	assert.ErrorContains(t, err, "list Android emulators: nope")

	// The emulator exiting before the device appears aborts the wait.
	t.Chdir(t.TempDir())
	none := func(context.Context) ([]androidDevice, error) { return nil, nil }
	for _, c := range []struct{ body, message string }{
		{"exit 0", "exited before becoming ready; see"},
		{"exit 2", "exited before becoming ready: "},
	} {
		charStub(t, tools, "emulator", c.body)
		_, err = startAndroidAVD(context.Background(), "a/b", none, nil)
		assert.ErrorContains(t, err, c.message)
	}
	assert.FileExists(t, filepath.Join(".wails", "android", "emulator-a-b.log"))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	charStub(t, tools, "emulator", "exec /bin/sleep 30")
	_, err = startAndroidAVD(ctx, "pixel", none, nil)
	assert.ErrorIs(t, err, context.Canceled)

	_, err = startAndroidAVD(context.Background(), "pixel", func(context.Context) ([]androidDevice, error) { return nil, os.ErrClosed }, nil)
	assert.ErrorIs(t, err, os.ErrClosed)
	assert.Contains(t, charRead(t, log), "emulator -avd a/b -no-snapshot-save")
}
