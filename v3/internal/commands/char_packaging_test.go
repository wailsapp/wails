//go:build linux

package commands

import (
	"context"
	"encoding/base64"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/flags"
)

func charHostOS(t *testing.T, goos string) {
	t.Helper()
	previous := manifestHostOS
	manifestHostOS = goos
	t.Cleanup(func() { manifestHostOS = previous })
}

const charMSIXConfig = `info:
  companyName: Char Co
  productName: CharApp
  productIdentifier: com.example.char
  description: A char app
  version: 1.2.3
fileAssociations:
  - ext: char
    name: CharFile
    description: Char document
    mimeType: application/char
protocols:
  - scheme: charproto
    description: Char protocol
`

// charMSIXProject prepares a project and fake Windows packaging tools. The
// fake MakeAppx and Packaging Tool copy their inputs into the record directory.
func charMSIXProject(t *testing.T) (record, log string) {
	t.Helper()
	dir, log := charTools(t)
	record = t.TempDir()
	t.Setenv("CHAR_RECORD", record)
	charHostOS(t, "windows")
	previousFooter := DisableFooter
	t.Cleanup(func() { DisableFooter = previousFooter })
	charStub(t, dir, "MakeAppx.exe", `cp -r "$4/." "$CHAR_RECORD/"; exit ${CHAR_MAKEAPPX_EXIT:-0}`)
	charStub(t, dir, "signtool.exe", `exit ${CHAR_SIGNTOOL_EXIT:-0}`)
	charStub(t, dir, "MsixPackagingTool.exe", `cp "$3" "$CHAR_RECORD/template.xml"; exit ${CHAR_TOOL_EXIT:-0}`)
	t.Chdir(t.TempDir())
	charWrite(t, "build/config.yml", charMSIXConfig)
	charWrite(t, "app.exe", "binary")
	charWrite(t, "cert.pfx", "certificate")
	return record, log
}

func charMSIXScrub(t *testing.T, text string) string {
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		if at := strings.Index(line, "wails-msix-"); at >= 0 {
			start := strings.LastIndex(line[:at], " ") + 1
			end := at + strings.IndexAny(line[at:]+" ", "/ ")
			lines[index] = line[:start] + "<tmp>" + line[end:]
		}
	}
	return strings.Join(lines, "\n")
}

func TestCharMSIXWithMakeAppx(t *testing.T) {
	record, log := charMSIXProject(t)
	options := &flags.ToolMSIX{ExecutableName: "app.exe", ExecutablePath: "app.exe", Arch: "amd64", CertificatePath: "cert.pfx", CertificatePassword: "pw"}
	output, err := charOutput(t, func() error { return ToolMSIX(options) })
	require.NoError(t, err)
	assert.Contains(t, output, "MSIX package created successfully: CharApp.msix")
	charSnapshot(t, "msix_makeappx_calls.txt", charMSIXScrub(t, charRead(t, log)))
	charSnapshot(t, "msix_AppxManifest.xml", charRead(t, filepath.Join(record, "AppxManifest.xml")))
	var assets strings.Builder
	for _, name := range charTree(t, record) {
		assets.WriteString(name)
		if strings.HasSuffix(name, ".png") {
			file, err := os.Open(filepath.Join(record, filepath.FromSlash(name)))
			require.NoError(t, err)
			config, err := png.DecodeConfig(file)
			require.NoError(t, file.Close())
			require.NoError(t, err)
			fmt.Fprintf(&assets, " %dx%d", config.Width, config.Height)
		}
		assets.WriteString("\n")
	}
	charSnapshot(t, "msix_layout.txt", assets.String())
}

func TestCharMSIXWithPackagingTool(t *testing.T) {
	record, log := charMSIXProject(t)
	options := &flags.ToolMSIX{ExecutableName: "app.exe", ExecutablePath: "app.exe", Arch: "arm64", Publisher: "CN=Other", OutputPath: "out/x.msix", UseMsixPackagingTool: true, CertificatePath: "cert.pfx", CertificatePassword: "pw"}
	_, err := charOutput(t, func() error { return ToolMSIX(options) })
	require.NoError(t, err)
	charSnapshot(t, "msix_template.xml", charRead(t, filepath.Join(record, "template.xml")))
	charSnapshot(t, "msix_packaging_tool_calls.txt", charMSIXScrub(t, charRead(t, log)))
}

func TestCharMSIXFailures(t *testing.T) {
	charMSIXProject(t)
	base := flags.ToolMSIX{ExecutableName: "app.exe", ExecutablePath: "app.exe", Arch: "x64"}
	run := func(change func(*flags.ToolMSIX)) error {
		options := base
		change(&options)
		_, err := charOutput(t, func() error { return ToolMSIX(&options) })
		return err
	}
	assert.ErrorContains(t, run(func(o *flags.ToolMSIX) { o.ConfigPath = "absent.yml" }), "error reading config file")
	charWrite(t, "bad.yml", "{")
	assert.ErrorContains(t, run(func(o *flags.ToolMSIX) { o.ConfigPath = "bad.yml" }), "error parsing config file")
	charWrite(t, "empty.yml", "info: {}")
	assert.EqualError(t, run(func(o *flags.ToolMSIX) { o.ConfigPath = "empty.yml" }), "product name is required")
	charWrite(t, "noid.yml", "info: {productName: a}")
	assert.EqualError(t, run(func(o *flags.ToolMSIX) { o.ConfigPath = "noid.yml" }), "product identifier is required")
	charWrite(t, "noco.yml", "info: {productName: a, productIdentifier: b}")
	assert.EqualError(t, run(func(o *flags.ToolMSIX) { o.ConfigPath = "noco.yml" }), "company name is required")
	assert.EqualError(t, run(func(o *flags.ToolMSIX) { o.ExecutableName = "" }), "executable name is required")
	assert.EqualError(t, run(func(o *flags.ToolMSIX) { o.ExecutablePath = "" }), "executable path is required")
	assert.EqualError(t, run(func(o *flags.ToolMSIX) { o.ExecutablePath = "nope" }), "executable file not found: nope")
	assert.EqualError(t, run(func(o *flags.ToolMSIX) { o.CertificatePath = "nope" }), "certificate file not found: nope")
	assert.ErrorContains(t, run(func(o *flags.ToolMSIX) { o.Arch = "mips" }), `unsupported MSIX processor architecture "mips"`)
	assert.ErrorContains(t, run(func(o *flags.ToolMSIX) { o.AppxManifest = "nope" }), "error copying AppxManifest.xml")
	assert.ErrorContains(t, run(func(o *flags.ToolMSIX) { o.IconPath = "nope" }), "read MSIX icon")
	assert.ErrorContains(t, run(func(o *flags.ToolMSIX) { o.IconPath = "cert.pfx" }), "decode MSIX icon")

	t.Setenv("CHAR_MAKEAPPX_EXIT", "1")
	assert.ErrorContains(t, run(func(*flags.ToolMSIX) {}), "error creating MSIX package")
	t.Setenv("CHAR_MAKEAPPX_EXIT", "0")
	t.Setenv("CHAR_SIGNTOOL_EXIT", "1")
	assert.ErrorContains(t, run(func(o *flags.ToolMSIX) { o.CertificatePath = "cert.pfx" }), "error signing MSIX package")
	t.Setenv("CHAR_TOOL_EXIT", "1")
	assert.ErrorContains(t, run(func(o *flags.ToolMSIX) { o.UseMsixPackagingTool = true }), "error creating MSIX package")

	t.Setenv("PATH", t.TempDir())
	t.Setenv("ProgramFiles(x86)", t.TempDir())
	assert.ErrorContains(t, run(func(*flags.ToolMSIX) {}), "MakeAppx.exe was not found")
	assert.ErrorContains(t, run(func(o *flags.ToolMSIX) { o.UseMsixPackagingTool = true }), "cannot find Microsoft MSIX Packaging Tool")

	charHostOS(t, "linux")
	assert.EqualError(t, run(func(*flags.ToolMSIX) {}), "MSIX packaging is only supported on Windows")
	_, err := charOutput(t, InstallMSIXTools)
	assert.EqualError(t, err, "MSIX packaging is only supported on Windows")
}

func TestCharMSIXSigntoolMissingAndSDKLookup(t *testing.T) {
	charSkipWindows(t)
	sdk := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	t.Setenv("ProgramFiles(x86)", sdk)
	charHostOS(t, "windows")
	arch := archToMSIX(runtime.GOARCH)
	older := charWrite(t, filepath.Join(sdk, "Windows Kits", "10", "bin", "10.0.1", arch, "MakeAppx.exe"), "")
	newer := charWrite(t, filepath.Join(sdk, "Windows Kits", "10", "bin", "10.0.2", arch, "MakeAppx.exe"), "")
	found, err := findWindowsSDKTool("MakeAppx.exe")
	require.NoError(t, err)
	assert.Equal(t, newer, found)
	assert.NotEqual(t, older, found)
	assert.ErrorContains(t, checkMSIXTools(&flags.ToolMSIX{CertificatePath: "c"}), "signtool.exe was not found")
}

func TestCharInstallMSIXTools(t *testing.T) {
	dir, log := charTools(t)
	charHostOS(t, "windows")
	t.Setenv("ProgramFiles(x86)", t.TempDir())
	charStub(t, dir, "powershell", `case "$*" in *${CHAR_PS_FAIL:-none}*) exit 1;; esac`)
	output, err := charOutput(t, InstallMSIXTools)
	require.NoError(t, err)
	charSnapshot(t, "msix_install_missing_sdk.txt", output+charRead(t, log))
	t.Setenv("CHAR_PS_FAIL", "windows-sdk")
	_, err = charOutput(t, InstallMSIXTools)
	assert.ErrorContains(t, err, "error opening Windows SDK download page")
	t.Setenv("CHAR_PS_FAIL", "ms-windows-store")
	_, err = charOutput(t, InstallMSIXTools)
	assert.ErrorContains(t, err, "error launching Microsoft Store")
	t.Setenv("CHAR_PS_FAIL", "none")
	charStub(t, dir, "MakeAppx.exe", "")
	charStub(t, dir, "signtool.exe", "")
	output, err = charOutput(t, InstallMSIXTools)
	require.NoError(t, err)
	assert.Contains(t, output, "Windows SDK is already installed.")
}

func TestCharSignDispatch(t *testing.T) {
	charHome(t)
	dir, log := charTools(t)
	t.Setenv("WAILS_PGP_PASSWORD", "")
	t.Setenv("WAILS_WINDOWS_CERT_PASSWORD", "")
	for _, tool := range []string{"codesign", "xattr", "dpkg-sig", "rpmsign"} {
		charStub(t, dir, tool, `case " $CHAR_FAIL " in *" `+tool+` "*) exit 1;; esac`)
	}
	charStub(t, dir, "xcrun", `case " $CHAR_FAIL " in *" xcrun "*) echo denied; exit 1;; esac`)
	previousStaple := stapleNotarization
	t.Cleanup(func() { stapleNotarization = previousStaple })
	staple := error(nil)
	stapled := []string{}
	stapleNotarization = func(_ context.Context, input string) error {
		stapled = append(stapled, filepath.Base(input))
		return staple
	}

	t.Chdir(t.TempDir())
	for _, name := range []string{"a.dmg", "a.exe", "a.deb", "a.rpm", "a.pkg.tar.zst", "a.zip", "bin"} {
		charWrite(t, name, "data")
	}
	require.NoError(t, os.MkdirAll("A.app/Contents/MacOS", 0o755))
	charWrite(t, "A.app/Contents/Info.plist", "<plist/>")

	var transcript strings.Builder
	run := func(label string, options flags.Sign, failing string) {
		require.NoError(t, os.WriteFile(log, nil, 0o644))
		t.Setenv("CHAR_FAIL", failing)
		_, err := charOutput(t, func() error { return Sign(&options) })
		calls := strings.Split(charRead(t, log), "\n")
		for index, line := range calls {
			if at := strings.Index(line, "/"); at >= 0 && strings.Contains(line, "wails-notarization-") {
				calls[index] = line[:at] + "<tmp>/application.zip" + line[strings.Index(line, "application.zip")+len("application.zip"):]
			}
		}
		fmt.Fprintf(&transcript, "## %s\n%serror: %s\n", label, strings.Join(calls, "\n"), charErr(err))
	}
	identity := "Developer ID: T"
	run("no input", flags.Sign{}, "")
	run("unsupported", flags.Sign{Input: "a.zip"}, "")
	run("app no identity", flags.Sign{Input: "A.app"}, "")
	run("app", flags.Sign{Input: "A.app", Identity: identity, Entitlements: "e.plist", HardenedRuntime: true, Verbose: true}, "")
	run("app xattr fails", flags.Sign{Input: "A.app", Identity: identity}, "xattr")
	run("app codesign fails", flags.Sign{Input: "A.app", Identity: identity}, "codesign")
	run("app notarize without profile", flags.Sign{Input: "A.app", Identity: identity, Notarize: true}, "")
	run("app notarize", flags.Sign{Input: "A.app", Identity: identity, Notarize: true, KeychainProfile: "p", Verbose: true}, "")
	run("app notarize rejected", flags.Sign{Input: "A.app", Identity: identity, Notarize: true, KeychainProfile: "p"}, "xcrun")
	staple = assert.AnError
	run("app staple fails", flags.Sign{Input: "A.app", Identity: identity, Notarize: true, KeychainProfile: "p"}, "")
	run("dmg staple fails", flags.Sign{Input: "a.dmg", Identity: identity, Notarize: true, KeychainProfile: "p"}, "")
	staple = nil
	run("dmg no identity", flags.Sign{Input: "a.dmg"}, "")
	run("dmg", flags.Sign{Input: "a.dmg", Identity: identity}, "")
	run("dmg codesign fails", flags.Sign{Input: "a.dmg", Identity: identity}, "codesign")
	run("dmg notarize without profile", flags.Sign{Input: "a.dmg", Identity: identity, Notarize: true}, "")
	run("dmg notarize", flags.Sign{Input: "a.dmg", Identity: identity, Notarize: true, KeychainProfile: "p"}, "")
	run("dmg notarize rejected", flags.Sign{Input: "a.dmg", Identity: identity, Notarize: true, KeychainProfile: "p"}, "xcrun")
	run("deb no key", flags.Sign{Input: "a.deb"}, "")
	run("deb key id", flags.Sign{Input: "a.deb", PGPKey: "ABCD", Verbose: true}, "")
	run("deb password and role", flags.Sign{Input: "a.deb", PGPKey: "ABCD", PGPPassword: "pw", Role: "origin"}, "")
	run("deb dpkg-sig fails", flags.Sign{Input: "a.deb", PGPKey: "ABCD"}, "dpkg-sig")
	run("rpm no key", flags.Sign{Input: "a.rpm"}, "")
	run("rpm key id", flags.Sign{Input: "a.rpm", PGPKey: "ABCD", PGPPassword: "pw", Verbose: true}, "")
	run("rpm no password", flags.Sign{Input: "a.rpm", PGPKey: "ABCD", Verbose: true}, "")
	run("rpm fails", flags.Sign{Input: "a.rpm", PGPKey: "ABCD"}, "rpmsign")
	run("windows no certificate", flags.Sign{Input: "a.exe"}, "")
	for _, input := range []string{"binary mac direct"} {
		options := flags.Sign{Input: "bin", Identity: identity, Entitlements: "e.plist", HardenedRuntime: true, Verbose: true}
		require.NoError(t, os.WriteFile(log, nil, 0o644))
		t.Setenv("CHAR_FAIL", "")
		_, err := charOutput(t, func() error { return signMacOSBinary(&options) })
		fmt.Fprintf(&transcript, "## %s\n%serror: %s\n", input, charRead(t, log), charErr(err))
		t.Setenv("CHAR_FAIL", "codesign")
		_, err = charOutput(t, func() error { return signMacOSBinary(&flags.Sign{Input: "bin", Identity: identity}) })
		assert.ErrorContains(t, err, "codesign failed")
		_, err = charOutput(t, func() error { return signMacOSBinary(&flags.Sign{Input: "bin"}) })
		assert.ErrorContains(t, err, "--identity is required")
	}
	assert.Contains(t, stapled, "a.dmg")
	charSnapshot(t, "sign_dispatch.txt", transcript.String())
}

func TestCharSignWindowsNative(t *testing.T) {
	dir, log := charTools(t)
	charStub(t, dir, "signtool.exe", `if [ -n "$CHAR_FAIL" ]; then echo "bad password hunter2"; exit 1; fi`)
	t.Chdir(t.TempDir())
	charWrite(t, "a.msi", "data")
	scrub := func() string {
		lines := strings.Split(strings.TrimSpace(charRead(t, log)), "\n")
		for index, line := range lines {
			head, _, found := strings.Cut(line, " /fd SHA256 ")
			if found {
				lines[index] = head + " /fd SHA256 <stage>"
			}
		}
		require.NoError(t, os.WriteFile(log, nil, 0o644))
		return strings.Join(lines, "\n") + "\n"
	}
	var transcript strings.Builder
	for _, options := range []flags.Sign{
		{Input: "a.msi", Certificate: "c.pfx"},
		{Input: "a.msi", Thumbprint: "AB", Timestamp: "http://ts.invalid", Output: "signed.msi"},
	} {
		_, err := charOutput(t, func() error { return signWindowsNative(t.Context(), &options, "hunter2") })
		require.NoError(t, err)
		transcript.WriteString(scrub())
	}
	assert.Equal(t, "data", charRead(t, "signed.msi"))
	charSnapshot(t, "signtool_calls.txt", transcript.String())

	t.Setenv("CHAR_FAIL", "1")
	err := signWindowsNative(t.Context(), &flags.Sign{Input: "a.msi", Certificate: "c"}, "hunter2")
	assert.ErrorContains(t, err, "signtool failed: bad password <redacted>")
	assert.EqualError(t, signWindowsNative(t.Context(), &flags.Sign{Input: "a.msi"}, ""), "either --certificate or --thumbprint is required")

	found, err := findSigntool()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "signtool.exe"), found)
	t.Setenv("PATH", t.TempDir())
	t.Setenv("ProgramFiles(x86)", t.TempDir())
	assert.ErrorContains(t, signWindowsNative(t.Context(), &flags.Sign{Input: "a.msi", Certificate: "c"}, ""), "signtool.exe not found")

	password, err := windowsSigningPassword("", nil)
	require.NoError(t, err)
	assert.Empty(t, password)
	password, err = windowsSigningPassword("CHAR_PW", []string{"CHAR_PW=" + base64.StdEncoding.EncodeToString([]byte("x"))})
	require.NoError(t, err)
	assert.NotEmpty(t, password)
	_, err = windowsSigningPassword("CHAR_UNSET_PW", nil)
	assert.EqualError(t, err, "windows signing password environment variable CHAR_UNSET_PW is empty")
}
