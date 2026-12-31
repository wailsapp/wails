package signingconfig

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/defaults"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

func absolute(t *testing.T, path string) string {
	t.Helper()
	value, err := filepath.Abs(path)
	require.NoError(t, err)
	return value
}

func TestApplyRules(t *testing.T) {
	var global defaults.SigningDefaults
	global.Darwin.Identity, global.Darwin.P12Path, global.Darwin.Entitlements = "id", "cert.p12", "ent.plist"
	global.Darwin.APIKeyPath, global.Darwin.APIKeyID, global.Darwin.APIIssuerID = "key.p8", "KID", "ISS"
	global.Windows.Thumbprint, global.Windows.TimestampServer = "thumb", "http://ts"
	global.Linux.GPGKeyPath, global.Linux.SignRole = "gpg.asc", "builder"
	all := map[string]bool{"darwin": true, "windows": true, "linux": true}

	config := manifest.Config{}
	config.Selected.Targets = []manifest.ProfileTarget{{Target: "darwin/arm64", Notarize: true}}
	got, err := apply(config, all, global)
	require.NoError(t, err)
	darwin := got.Signing.Darwin
	assert.True(t, darwin.Enabled)
	assert.Equal(t, "id", darwin.Identity)
	assert.Equal(t, absolute(t, "cert.p12"), darwin.Certificate)
	assert.Equal(t, darwin.Certificate, darwin.GlobalPaths.Certificate)
	assert.Equal(t, absolute(t, "ent.plist"), darwin.GlobalPaths.Entitlements)
	assert.Equal(t, absolute(t, "key.p8"), darwin.NotarizationKey)
	assert.Equal(t, "KID", darwin.NotarizationKeyID)
	assert.Equal(t, "ISS", darwin.NotarizationIssuerID)
	assert.Equal(t, "thumb", got.Signing.Windows.Thumbprint)
	assert.Empty(t, got.Signing.Windows.Certificate)
	assert.Equal(t, "http://ts", got.Signing.Windows.TimestampServer)
	assert.Equal(t, "builder", got.Signing.Linux.Identity)
	assert.Equal(t, absolute(t, "gpg.asc"), got.Signing.Linux.Certificate)

	global.Darwin.KeychainProfile = "profile"
	global.Windows.CertificatePath = "w.pfx"
	config.Signing.Darwin.Certificate = "mine.p12"
	config.Signing.Linux.Identity = "me"
	got, err = apply(config, all, global)
	require.NoError(t, err)
	assert.Empty(t, got.Signing.Darwin.Identity, "an explicit certificate suppresses the global identity")
	assert.Equal(t, "mine.p12", got.Signing.Darwin.Certificate)
	assert.Empty(t, got.Signing.Darwin.GlobalPaths.Certificate)
	assert.Equal(t, "profile", got.Signing.Darwin.NotarizationCredential)
	assert.Empty(t, got.Signing.Darwin.NotarizationKey)
	assert.Equal(t, absolute(t, "w.pfx"), got.Signing.Windows.Certificate)
	assert.Empty(t, got.Signing.Windows.Thumbprint)
	assert.Equal(t, "me", got.Signing.Linux.Identity)
}

func TestApplyDefaultsLoadsOnlyForSignedPlatforms(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	require.NoError(t, os.MkdirAll(filepath.Join(home, "wails"), 0o755))
	path := filepath.Join(home, "wails", "defaults.yaml")
	require.NoError(t, os.WriteFile(path, []byte(":\tnot yaml"), 0o644))

	config := manifest.Config{}
	config.Selected.Targets = []manifest.ProfileTarget{{Target: "linux/amd64"}, {Target: "ios/arm64", Sign: true}}
	got, err := ApplyDefaults(config)
	require.NoError(t, err, "unsigned desktop targets never read global defaults")
	assert.False(t, got.Signing.Linux.Enabled)
	_, err = ApplyDefaults(config, "windows")
	assert.ErrorContains(t, err, "load global signing defaults: ")
	require.NoError(t, os.Remove(path))
	config.Selected.Targets[0].Sign = true
	got, err = ApplyDefaults(config)
	require.NoError(t, err)
	assert.True(t, got.Signing.Linux.Enabled)
	assert.False(t, got.Signing.Darwin.Enabled)
}

func TestResolvePathContainment(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	outside := filepath.Join(t.TempDir(), "cert")
	require.NoError(t, os.WriteFile(outside, []byte("x"), 0o600))
	outside, err = filepath.EvalSymlinks(outside)
	require.NoError(t, err)
	inside := filepath.Join(root, "cert")
	require.NoError(t, os.WriteFile(inside, []byte("x"), 0o600))
	require.NoError(t, os.Mkdir(filepath.Join(root, "dir"), 0o755))

	resolve := func(config manifest.SigningPlatform, field, value string) (string, error) {
		return ResolvePath(root, config, field, value)
	}
	for _, value := range []string{"cert", inside} {
		got, err := resolve(manifest.SigningPlatform{}, "certificate", value)
		require.NoError(t, err)
		assert.Equal(t, inside, got)
	}
	got, err := resolve(manifest.SigningPlatform{}, "certificate", "")
	require.NoError(t, err)
	assert.Empty(t, got)
	_, err = resolve(manifest.SigningPlatform{}, "certificate", outside)
	assert.Error(t, err)
	_, err = resolve(manifest.SigningPlatform{}, "certificate", "dir")
	assert.EqualError(t, err, "signing certificate must be a regular file")
	_, err = resolve(manifest.SigningPlatform{}, "certificate", "absent")
	assert.Error(t, err)

	trusted := manifest.SigningPlatform{GlobalPaths: manifest.GlobalSigningPaths{Certificate: outside, Entitlements: outside, NotarizationKey: outside}}
	for _, field := range []string{"certificate", "entitlements", "notarization_key"} {
		assert.True(t, IsGlobalPath(trusted, field, outside), field)
		got, err = resolve(trusted, field, outside)
		require.NoError(t, err, fmt.Sprint(field, runtime.GOOS))
		assert.Equal(t, outside, got)
	}
	assert.False(t, IsGlobalPath(trusted, "other", outside))
	assert.False(t, IsGlobalPath(trusted, "certificate", inside))
	assert.False(t, IsGlobalPath(trusted, "certificate", ""))
}
