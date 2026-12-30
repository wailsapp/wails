//go:build linux

package commands

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/setupwizard"
)

func charUpdaterArtifacts(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	for _, name := range []string{"app-darwin-arm64.zip", "app-windows-amd64.exe", "app_linux_x86_64.tar.gz", "tool.bin", "ignored.sig", ".hidden"} {
		charWrite(t, filepath.Join("dist", name), "content of "+name)
	}
}

func TestCharUpdaterManifestAndVerify(t *testing.T) {
	charUpdaterArtifacts(t)
	charWrite(t, "notes.md", "# Notes\n")
	stamp := regexp.MustCompile(`"publishedAt": "[^"]*"`)

	output, err := charOutput(t, func() error {
		return UpdaterManifest(&UpdaterManifestOptions{Version: "v1.2.3", Channel: "beta", Name: "N", NotesFile: "notes.md", URLPrefix: "https://example.invalid/d/", Output: "-"}, []string{"dist"})
	})
	require.NoError(t, err)
	at := strings.Index(output, "{\n")
	require.GreaterOrEqual(t, at, 0)
	charSnapshot(t, "updater_manifest_unsigned.json", stamp.ReplaceAllString(output[at:], `"publishedAt": "<time>"`))

	_, err = charOutput(t, func() error { return UpdaterGenKey(&UpdaterGenKeyOptions{Out: "u.key"}) })
	require.NoError(t, err)
	_, err = charOutput(t, func() error {
		return UpdaterManifest(&UpdaterManifestOptions{Version: "1.2.3", Key: "u.key", Output: "dist/manifest.json"}, []string{"dist"})
	})
	require.NoError(t, err)
	verify := func(options UpdaterVerifyOptions) error {
		_, err := charOutput(t, func() error { return UpdaterVerify(&options) })
		return err
	}
	require.NoError(t, verify(UpdaterVerifyOptions{Manifest: "dist/manifest.json", PublicKey: "u.key.pub"}))
	assert.ErrorContains(t, verify(UpdaterVerifyOptions{Manifest: "dist/manifest.json"}), "failed verification")
	charWrite(t, "dist/tool.bin", "tampered")
	assert.EqualError(t, verify(UpdaterVerifyOptions{Manifest: "dist/manifest.json", PublicKey: "u.key.pub"}), "1 of 4 artifact(s) failed verification")

	for name, document := range map[string]string{
		"decode":               "{",
		"is newer":             `{"schemaVersion":99}`,
		"missing the required": `{}`,
		"no artifacts":         `{"version":"1"}`,
	} {
		charWrite(t, "bad.json", document)
		assert.ErrorContains(t, verify(UpdaterVerifyOptions{Manifest: "bad.json"}), name)
	}
	assert.Error(t, verify(UpdaterVerifyOptions{}))
	assert.Error(t, verify(UpdaterVerifyOptions{Manifest: "dist/manifest.json", PublicKey: "absent"}))

	for message, options := range map[string]UpdaterManifestOptions{
		"-version":                {},
		"invalid version":         {Version: "x"},
		"not both":                {Version: "1.0.0", Notes: "a", NotesFile: "notes.md"},
		"no such file":            {Version: "1.0.0", NotesFile: "absent"},
		"absent.key":              {Version: "1.0.0", Key: "absent.key"},
		"at least one artifact":   {Version: "1.0.0"},
		"no artifact files found": {Version: "1.0.0", Output: "x.json"},
	} {
		args := []string{"dist"}
		if message == "at least one artifact" {
			args = nil
		}
		if message == "no artifact files found" {
			require.NoError(t, os.MkdirAll("empty", 0o755))
			args = []string{"empty"}
		}
		err := UpdaterManifest(&options, args)
		if message == "no such file" {
			assert.Error(t, err)
			continue
		}
		assert.ErrorContains(t, err, message)
	}
}

func TestCharVerifyUpdaterArtifactSignatures(t *testing.T) {
	t.Chdir(t.TempDir())
	charWrite(t, "a", "data")
	digest := sha256.Sum256([]byte("data"))
	b64 := base64.StdEncoding.EncodeToString
	edPublic, edPrivate, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	ecPrivate, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	p384, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)
	r, s, err := ecdsa.Sign(rand.Reader, ecPrivate, digest[:])
	require.NoError(t, err)
	der, err := asn1.Marshal(struct{ R, S *big.Int }{r, s})
	require.NoError(t, err)
	raw := make([]byte, 64)
	r.FillBytes(raw[:32])
	s.FillBytes(raw[32:])

	entry := func(algo, signature string) *updaterManifestArtifact {
		return &updaterManifestArtifact{DigestAlgo: "sha256", Digest: b64(digest[:]), SignatureAlgo: algo, Signature: signature}
	}
	check := func(a *updaterManifestArtifact, pub any) string {
		// The ASN.1 detail after this prefix comes from the Go toolchain.
		message, _, _ := strings.Cut(charErr(verifyUpdaterArtifact("a", a, pub)), "unrecognised: ")
		return message
	}
	var transcript strings.Builder
	for _, c := range []struct {
		label string
		a     *updaterManifestArtifact
		pub   any
	}{
		{"nothing", &updaterManifestArtifact{}, nil},
		{"bad algorithm", &updaterManifestArtifact{DigestAlgo: "md5", Digest: "x"}, nil},
		{"size", &updaterManifestArtifact{Size: 9, DigestAlgo: "sha256", Digest: b64(digest[:])}, nil},
		{"digest encoding", &updaterManifestArtifact{DigestAlgo: "sha256", Digest: "!"}, nil},
		{"digest mismatch", &updaterManifestArtifact{DigestAlgo: "sha256", Digest: b64([]byte("no"))}, nil},
		{"digest only", entry("", ""), nil},
		{"signature without key", entry("ed25519", b64(raw)), nil},
		{"signature encoding", entry("ed25519", "!"), edPublic},
		{"ed25519 ok", entry("ed25519", b64(ed25519.Sign(edPrivate, digest[:]))), edPublic},
		{"ed25519 bad", entry("ed25519", b64(raw)), edPublic},
		{"ed25519 wrong key", entry("ed25519", b64(raw)), &ecPrivate.PublicKey},
		{"ed25519ph wrong key", entry("ed25519ph", b64(raw)), &ecPrivate.PublicKey},
		{"ed25519ph sha256", entry("ed25519ph", b64(raw)), edPublic},
		{"ecdsa raw", entry("ecdsa-p256", b64(raw)), &ecPrivate.PublicKey},
		{"ecdsa der", entry("ECDSA-P256", b64(der)), &ecPrivate.PublicKey},
		{"ecdsa wrong key", entry("ecdsa-p256", b64(der)), edPublic},
		{"ecdsa curve", entry("ecdsa-p256", b64(der)), &p384.PublicKey},
		{"ecdsa junk", entry("ecdsa-p256", b64([]byte("junk"))), &ecPrivate.PublicKey},
		{"ecdsa trailing", entry("ecdsa-p256", b64(append(append([]byte{}, der...), 0))), &ecPrivate.PublicKey},
		{"ecdsa mismatch", entry("ecdsa-p256", b64(make([]byte, 64))), &ecPrivate.PublicKey},
		{"unknown", entry("rsa", b64(raw)), edPublic},
	} {
		transcript.WriteString(c.label + ": " + check(c.a, c.pub) + "\n")
	}
	charSnapshot(t, "updater_verify_results.txt", transcript.String())

	for _, key := range []any{edPublic, &ecPrivate.PublicKey} {
		der, err := x509.MarshalPKIXPublicKey(key)
		require.NoError(t, err)
		charWrite(t, "k.pub", string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})))
		loaded, err := loadUpdaterPublicKey("k.pub")
		require.NoError(t, err)
		assert.Equal(t, key, loaded)
	}
	loaded, err := loadUpdaterPublicKey(b64(edPublic))
	require.NoError(t, err)
	assert.Equal(t, edPublic, loaded)
	for _, bad := range []string{"", "!!", b64([]byte("short"))} {
		_, err := loadUpdaterPublicKey(bad)
		assert.Error(t, err, bad)
	}
}

func TestCharRunApplicationFallback(t *testing.T) {
	dir, log := charTools(t)
	charStub(t, dir, "go", `exit ${CHAR_GO_EXIT:-0}`)
	previousFooter := DisableFooter
	t.Cleanup(func() { DisableFooter = previousFooter })
	root := t.TempDir()
	t.Chdir(root)
	root, err := os.Getwd()
	require.NoError(t, err)

	output, err := charOutput(t, func() error { return RunApplication(&RunOptions{Plan: true, Tags: "a"}, []string{"x"}) })
	require.NoError(t, err)
	var plan map[string]any
	require.NoError(t, json.Unmarshal([]byte(output), &plan))
	assert.Equal(t, root, plan["directory"])
	assert.Equal(t, []any{"go", "run", "-tags", "a", ".", "x"}, plan["command"])

	require.NoError(t, RunApplication(&RunOptions{Target: runtime.GOOS + "/" + runtime.GOARCH}, []string{"y"}))
	assert.Equal(t, "go run . y\n", charRead(t, log))
	t.Setenv("CHAR_GO_EXIT", "7")
	code, ok := ApplicationExitCode(RunApplication(&RunOptions{}, nil))
	assert.True(t, ok)
	assert.Equal(t, 7, code)
	_, ok = ApplicationExitCode(assert.AnError)
	assert.False(t, ok)

	assert.EqualError(t, RunApplication(&RunOptions{SkipBuild: true}, nil), "--skip-build requires an active YAML project")
	assert.EqualError(t, RunApplication(&RunOptions{Device: "d"}, nil), "mobile launch options require wails.yaml")
	assert.EqualError(t, RunApplication(&RunOptions{Target: "plan9/386"}, nil), "go run fallback only supports the host target")

	charWrite(t, "wails.yaml", "version: 3\nproject:\n  name: r\n  product_name: R\n  identifier: com.example.r\n  version: 1.0.0\n  supported_platforms: [linux, windows, darwin]\n")
	t.Setenv("WAILS_EXP_USE_WAKE", "")
	require.NoError(t, os.Unsetenv("WAILS_EXP_USE_WAKE"))
	assert.ErrorContains(t, RunApplication(&RunOptions{}, nil), "enable the experimental build system")
	t.Setenv("WAILS_EXP_USE_WAKE", "1")
	assert.EqualError(t, RunApplication(&RunOptions{Target: "linux"}, nil), "run target must be platform/architecture")
	assert.ErrorContains(t, RunApplication(&RunOptions{Target: "ios/arm64"}, nil), "does not support ios")
	other := "arm64"
	if runtime.GOARCH == other {
		other = "amd64"
	}
	assert.ErrorContains(t, RunApplication(&RunOptions{Target: runtime.GOOS + "/" + other}, nil), "cannot run desktop target")
}

func TestCharInitArguments(t *testing.T) {
	charHome(t)
	_, err := charOutput(t, func() error { return Init(&flags.Init{List: true}) })
	require.NoError(t, err)
	assert.EqualError(t, initWithWizard(&flags.Init{UI: true}, func(*flags.Init) (*setupwizard.WakeSetupConfig, error) {
		return nil, assert.AnError
	}), assert.AnError.Error())
	assert.NoError(t, initWithWizard(&flags.Init{UI: true}, func(*flags.Init) (*setupwizard.WakeSetupConfig, error) { return nil, nil }))
	assert.EqualError(t, Init(&flags.Init{}), "please use the -n flag to specify a project name")

	require.NoError(t, initGitRepository(t.TempDir(), "https://example.invalid/r.git"))
	assert.Error(t, initGitRepository(filepath.Join(t.TempDir(), "file\x00"), "x"))
}

func TestCharVoidLifecycleScript(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	charWrite(t, filepath.Join(root, "pre.sh"), "echo pre")
	charWrite(t, filepath.Join(root, "post.sh"), "echo post")
	handler := &manifestHandler{root: root}
	var result strings.Builder
	for _, c := range [][2]string{{"", ""}, {"pre.sh", ""}, {"", "post.sh"}, {"pre.sh", "post.sh"}} {
		script, err := handler.voidLifecycleScript(c[0], c[1])
		require.NoError(t, err)
		result.WriteString("== " + c[0] + " " + c[1] + "\n" + string(script))
	}
	charSnapshot(t, "void_lifecycle.sh.txt", result.String())
	for _, bad := range []string{"absent.sh", "../x.sh"} {
		_, err := handler.voidLifecycleScript(bad, "")
		assert.Error(t, err, bad)
	}
}
