package commands

import (
	"maps"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
	"github.com/wailsapp/wails/v3/internal/winsetup"
)

// The Go installer takes in the icons that were staged for the file associations,
// under the names the staging gave them.
func TestGoInstallerFindsTheStagedAssociationIcons(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	png, err := buildAssets.ReadFile("build_assets/appicon.png")
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll("icons", 0o755))
	require.NoError(t, os.WriteFile("icons/note.png", png, 0o644))
	require.NoError(t, GenerateIcons(&IconsOptions{Input: "icons/note.png", WindowsFilename: "icons/sketch.ico"}))
	require.NoError(t, os.WriteFile(manifest.Filename, []byte(`version: 3
project:
  name: associations
  product_name: Associations
  identifier: com.example.associations
  version: 1.0.0
  native: true
file_associations:
  a-elsewhere:
    extensions: [elsewhere]
    icon: icons/note.png
    platforms: [darwin]
  b-plain:
    extensions: [plain]
  c-note:
    extensions: [note, notes]
    icon: icons/note.png
  d-sketch:
    extensions: [sketch]
    icon: icons/sketch.ico
    platforms: [windows]
  e-shared:
    extensions: [shared]
    icon: icons/note.png
`), 0o644))
	loaded, err := manifest.Load(root, "")
	require.NoError(t, err)
	plan, err := pipeline.PlanBuild(loaded.Config, pipeline.Request{Verb: "package", Targets: []pipeline.Target{{OS: "windows", Arch: "amd64"}}, Formats: []string{"nsis"}})
	require.NoError(t, err)
	h := &manifestHandler{root: root, config: loaded.Config}
	_, err = h.Run(t.Context(), plan.Nodes[pipeline.NodeKey("target:windows/amd64:assets")])
	require.NoError(t, err)

	options, cleanup, err := h.setupOptions(plan.Nodes[pipeline.NodeKey("package:windows/amd64:nsis")].Spec.(pipeline.PackageSpec))
	defer cleanup()
	require.NoError(t, err)
	require.NoError(t, options.Config.Validate())

	installed := map[string]string{}
	for _, file := range options.Files {
		assert.FileExists(t, file.Path)
		installed[file.Name] = file.Path
	}
	icons := map[string]string{}
	for _, association := range options.Config.Associations {
		icons[association.Ext] = association.Icon
	}
	assert.Len(t, installed, 3, "one icon for each association that has one, also when two share a picture")
	assert.Equal(t, []string{"note", "notes", "plain", "shared", "sketch"}, slices.Sorted(maps.Keys(icons)), "the macOS association is left out")
	assert.Empty(t, icons["plain"], "the application's own icon")
	assert.Equal(t, icons["note"], icons["notes"])
	assert.NotEqual(t, icons["note"], icons["sketch"])
	assert.NotEqual(t, icons["note"], icons["shared"])
	for _, ext := range []string{"note", "sketch", "shared"} {
		assert.Contains(t, installed, icons[ext])
		_, ok := winsetup.PayloadTarget(`C:\app`, icons[ext])
		assert.True(t, ok, "%q goes in the install folder", icons[ext])
	}
	sketch, err := os.ReadFile("icons/sketch.ico")
	require.NoError(t, err)
	assert.Equal(t, string(sketch), readTestFile(t, installed[icons["sketch"]]), "an .ico is used as it is")
}
