package manifest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const nativeYAML = `version: 3
project:
  name: app
  product_name: App
  identifier: com.example.app
  version: 1.0.0
  native: true
frontend:
  disabled: true
`

func TestPlatformFormatsAreWhatPackagingMakes(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, nativeYAML+`darwin:
  formats: []
linux:
  formats: [deb, appimage]
`)
	loaded, err := Load(root, "")
	require.NoError(t, err)
	assert.Empty(t, loaded.Config.Package.Darwin.Formats, "an empty list is a choice: the application alone")
	assert.Equal(t, []string{"deb", "appimage"}, loaded.Config.Package.Linux.Formats)
	assert.Equal(t, []string{"nsis"}, loaded.Config.Package.Windows.Formats, "a platform with no list keeps its default")
}

func TestPlatformFormatsSurviveEjection(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, nativeYAML+"linux:\n  formats: [rpm]\n")
	loaded, err := Load(root, "")
	require.NoError(t, err)
	encoded, err := EncodeConfig(loaded.Config)
	require.NoError(t, err)
	again, err := decodeYAML(root, "round-trip.yaml", encoded, "")
	require.NoError(t, err)
	assert.Equal(t, []string{"rpm"}, again.Config.Package.Linux.Formats)
	assert.True(t, again.Config.Project.Native)
}

func TestAFormatMustBelongToItsPlatform(t *testing.T) {
	for _, tt := range []struct{ platform, format string }{{"darwin", "nsis"}, {"linux", "dmg"}, {"windows", "exe"}} {
		root := t.TempDir()
		writeManifest(t, root, nativeYAML+tt.platform+":\n  formats: ["+tt.format+"]\n")
		_, err := Load(root, "")
		require.Error(t, err, tt.format)
		assert.Contains(t, err.Error(), tt.platform+".formats")
	}
}

func TestNativeProjectIsWhatItsManifestSays(t *testing.T) {
	native := t.TempDir()
	writeManifest(t, native, nativeYAML)
	assert.True(t, NativeProject(native))
	inside := filepath.Join(native, "views", "data")
	require.NoError(t, os.MkdirAll(inside, 0o755))
	assert.True(t, NativeProject(inside), "from anywhere in the project")

	web := t.TempDir()
	writeManifest(t, web, strings.Replace(nativeYAML, "  native: true\n", "", 1))
	assert.False(t, NativeProject(web))

	broken := t.TempDir()
	writeManifest(t, broken, "project: [not, a, map\n")
	assert.False(t, NativeProject(broken), "Load reports what is wrong with it, and this is only a question")

	assert.False(t, NativeProject(t.TempDir()))
}

func TestANewNativeManifestLoadsAsWritten(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "build", "darwin"), 0o755))
	state := InitialState{Project: Project{Name: "My App", ProductName: "My App", Identifier: "com.example.app", Version: "1.0.0", Native: true, CompanyName: "Acme"}, Maintainer: "Ada <ada@example.org>"}
	require.NoError(t, WriteInitial(root, state))
	loaded, err := Load(root, "")
	require.NoError(t, err)
	config := loaded.Config
	assert.True(t, config.Project.Native)
	assert.True(t, config.Frontend.Disabled)
	assert.Equal(t, "my-app", config.Project.BinaryName)
	assert.Equal(t, "Ada <ada@example.org>", config.Package.Linux.Deb.Maintainer)
	assert.Equal(t, "Ada <ada@example.org>", config.Package.Linux.ArchLinux.Maintainer)
	assert.Equal(t, "13.0", config.Targets.Darwin.MinimumVersion)
	assert.Contains(t, config.Dev.Watch, "go.mod")
}
