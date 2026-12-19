//go:build linux

package commands

// Drives huh forms in accessible mode (TERM=dumb) through a pseudo terminal:
// canonical mode hands each field's scanner exactly one line, and password
// fields require a real terminal.

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/keychain"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"golang.org/x/sys/unix"
)

func charAnswers(t *testing.T, answers ...string) {
	t.Helper()
	t.Setenv("TERM", "dumb")
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Skipf("no pseudo terminal: %v", err)
	}
	require.NoError(t, unix.IoctlSetPointerInt(int(master.Fd()), unix.TIOCSPTLCK, 0))
	number, err := unix.IoctlGetInt(int(master.Fd()), unix.TIOCGPTN)
	require.NoError(t, err)
	terminal, err := os.OpenFile("/dev/pts/"+strconv.Itoa(number), os.O_RDWR|unix.O_NOCTTY, 0)
	require.NoError(t, err)
	_, err = master.WriteString(strings.Join(answers, "\n") + "\n\x04")
	require.NoError(t, err)
	go func() { _, _ = io.Copy(io.Discard, master) }()
	previous := os.Stdin
	os.Stdin = terminal
	t.Cleanup(func() {
		os.Stdin = previous
		_ = terminal.Close()
		_ = master.Close()
	})
}

// charSecrets replaces the keychain writer and returns what was stored.
func charSecrets(t *testing.T, failure error) map[string]string {
	t.Helper()
	stored := map[string]string{}
	previous := storeSigningSecret
	storeSigningSecret = func(key, value string) error {
		if failure == nil {
			stored[key] = value
		}
		return failure
	}
	t.Cleanup(func() { storeSigningSecret = previous })
	return stored
}

func charLegacyProject(t *testing.T) {
	t.Helper()
	charHome(t)
	t.Setenv("WAILS_EXP_USE_WAKE", "")
	require.NoError(t, os.Unsetenv("WAILS_EXP_USE_WAKE"))
	t.Setenv("WAILS_WINDOWS_CERT_PASSWORD", "")
	t.Setenv("WAILS_PGP_PASSWORD", "")
	t.Chdir(t.TempDir())
	for _, platform := range []string{"darwin", "windows", "linux"} {
		charWrite(t, filepath.Join("build", platform, "Taskfile.yml"),
			"version: '3'\nvars:\n  KEEP: me\ntasks:\n  custom:\n    cmds: ['echo keep']\n")
	}
}

// charTaskfiles renders the three legacy Taskfiles. Variable order comes from a
// map iteration, so the vars block is sorted.
func charTaskfiles(t *testing.T) string {
	t.Helper()
	var result strings.Builder
	for _, platform := range []string{"darwin", "windows", "linux"} {
		lines := strings.Split(charRead(t, filepath.Join("build", platform, "Taskfile.yml")), "\n")
		result.WriteString("=== " + platform + "\n" + charSortVars(lines))
	}
	return result.String()
}

func TestCharSigningSetupWindowsFile(t *testing.T) {
	charLegacyProject(t)
	stored := charSecrets(t, nil)
	charAnswers(t, "1", "certs/signing.pfx", "hunter2", "", "http://ts.example")
	_, err := charOutput(t, func() error { return SigningSetup(&flags.SigningSetup{Platforms: []string{"windows"}}) })
	require.NoError(t, err)
	assert.Equal(t, map[string]string{keychain.KeyWindowsCertPassword: "hunter2"}, stored)
	charSnapshot(t, "signing_setup_windows_file.txt", charTaskfiles(t))
}

func TestCharSigningSetupWindowsStore(t *testing.T) {
	charLegacyProject(t)
	stored := charSecrets(t, nil)
	charAnswers(t, "2", "", "", "ABC123", "")
	_, err := charOutput(t, func() error { return SigningSetup(&flags.SigningSetup{Platforms: []string{"windows"}}) })
	require.NoError(t, err)
	assert.Empty(t, stored)
	charSnapshot(t, "signing_setup_windows_store.txt", charTaskfiles(t))
}

func TestCharSigningSetupDarwin(t *testing.T) {
	charLegacyProject(t)
	// Off macOS no identities are listed, so the manual option is the only one.
	charAnswers(t, "1", "Developer ID Application: Me (TEAM)", "y", "my-profile", "build/darwin/entitlements.plist")
	_, err := charOutput(t, func() error { return SigningSetup(&flags.SigningSetup{Platforms: []string{"darwin"}}) })
	require.NoError(t, err)
	charSnapshot(t, "signing_setup_darwin.txt", charTaskfiles(t))
}

func TestCharSigningSetupLinuxExistingKey(t *testing.T) {
	charLegacyProject(t)
	stored := charSecrets(t, nil)
	charAnswers(t, "1", "signing-key.asc", "pw", "", "", "", "2")
	_, err := charOutput(t, func() error { return SigningSetup(&flags.SigningSetup{Platforms: []string{"linux"}}) })
	require.NoError(t, err)
	assert.Equal(t, map[string]string{keychain.KeyPGPPassword: "pw"}, stored)
	charSnapshot(t, "signing_setup_linux_existing.txt", charTaskfiles(t))
}

func TestCharSigningSetupLinuxGenerateInManifestProject(t *testing.T) {
	charLegacyProject(t)
	t.Setenv("WAILS_EXP_USE_WAKE", "1")
	root, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, manifest.WriteMinimal(root, manifest.Project{Name: "app", ProductName: "App", Identifier: "com.example.app", Version: "1.0.0"}))
	stored := charSecrets(t, nil)
	charAnswers(t, "2", "", "", "Test Person", "test@example.invalid", "genpw", "1")
	// With no --platform a manifest project targets the host platform.
	_, err = charOutput(t, func() error { return SigningSetup(&flags.SigningSetup{}) })
	require.NoError(t, err)
	assert.Equal(t, map[string]string{keychain.KeyPGPPassword: "genpw"}, stored)
	assert.Contains(t, charRead(t, "signing-key.asc"), "BEGIN PGP PRIVATE KEY BLOCK")
	assert.Contains(t, charRead(t, "signing-key.pub.asc"), "BEGIN PGP PUBLIC KEY BLOCK")
	charSnapshot(t, "signing_setup_linux_wails.yaml", charRead(t, "wails.yaml"))
}

func TestCharSigningSetupKeychainFailure(t *testing.T) {
	charLegacyProject(t)
	charSecrets(t, assert.AnError)
	for platform, answers := range map[string][]string{
		"windows": {"1", "a.pfx", "pw", "", ""},
		"linux":   {"1", "k.asc", "pw", "", "", "", "1"},
	} {
		charAnswers(t, answers...)
		_, err := charOutput(t, func() error { return SigningSetup(&flags.SigningSetup{Platforms: []string{platform}}) })
		assert.ErrorContains(t, err, "failed to store password in keychain", platform)
	}
}

func TestCharSigningSetupPlatformSelection(t *testing.T) {
	charLegacyProject(t)
	assert.Equal(t, []string{"darwin", "windows", "linux"}, detectPlatforms())
	assert.EqualError(t, SigningSetup(&flags.SigningSetup{Platforms: []string{"plan9"}}), `unsupported signing platform "plan9"`)
	t.Chdir(t.TempDir())
	assert.EqualError(t, SigningSetup(&flags.SigningSetup{}), "could not infer a signing platform; pass --platform darwin,windows,linux")
	_, err := getMacOSSigningIdentities()
	assert.EqualError(t, err, "not running on macOS")
}

func TestCharSelectAndroidValue(t *testing.T) {
	charAnswers(t, "2")
	var value string
	output, err := charOutput(t, func() (err error) {
		value, err = selectAndroidValue("Pick", "one of them", []androidSelection{{Label: "First", Value: "a"}, {Label: "Second", Value: "b"}})
		return err
	})
	require.NoError(t, err)
	assert.Equal(t, "b", value)
	assert.Contains(t, output, "Second")
}

func TestCharEntitlementsSetup(t *testing.T) {
	var transcript strings.Builder
	for _, c := range []struct {
		name    string
		output  string
		answers []string
	}{
		{"dev", "", []string{"1"}},
		{"prod", "", []string{"2"}},
		{"both", "", []string{"3"}},
		{"appstore", "custom/dir/ignored.plist", []string{"4"}},
		{"custom", "", []string{"5", "2", "1", "2", "0"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			charHome(t)
			t.Chdir(t.TempDir())
			charAnswers(t, c.answers...)
			_, err := charOutput(t, func() error { return EntitlementsSetup(&flags.EntitlementsSetup{Output: c.output}) })
			require.NoError(t, err)
			for _, file := range charTree(t, ".") {
				transcript.WriteString("=== " + c.name + ": " + file + "\n" + charRead(t, file))
			}
		})
	}
	charSnapshot(t, "entitlements_presets.plist.txt", transcript.String())
}

func TestCharEntitlementsUnwritable(t *testing.T) {
	charHome(t)
	t.Chdir(t.TempDir())
	charWrite(t, "build", "a file, not a directory")
	for _, answers := range [][]string{{"1"}, {"3"}} {
		charAnswers(t, answers...)
		_, err := charOutput(t, func() error { return EntitlementsSetup(&flags.EntitlementsSetup{}) })
		assert.ErrorContains(t, err, "failed to create directory")
	}
	require.NoError(t, os.MkdirAll("out/entitlements.plist", 0o755))
	assert.ErrorContains(t, writeEntitlementsFile("out/entitlements.plist", nil), "failed to write entitlements file")
}
