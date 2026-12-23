package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/leaanthony/dmg/dmg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/dmgdesign"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

// Without a design, and from a Taskfile, a disk image is what it was before there
// were designs: every option, and not only the ones a design can set.
func TestBuildDMGOptionsWithoutADesignAreUnchanged(t *testing.T) {
	opts, err := buildDMGOptions(&flags.ToolPackage{ExecutableName: "Example"}, "Example.app", "Example.dmg")
	require.NoError(t, err)
	assert.Equal(t, dmg.Options{
		VolumeName: "Example", OutputPath: "Example.dmg",
		Files:                  map[string]string{"Example.app": "Example.app"},
		AddApplicationsSymlink: true,
		IconPositions:          map[string]dmg.IconPosition{"Example.app": {X: 151, Y: 164}, "Applications": {X: 388, Y: 164}},
		Window:                 dmg.WindowConfig{X: 100, Y: 100, Width: 540, Height: 380},
		Icon:                   dmg.IconConfig{Size: 96, TextSize: 12, GridSpace: 100},
		Format:                 dmg.FormatUDZO, Filesystem: dmg.FSHFSPlus,
	}, opts)
}

func TestBuildDMGOptionsTakeADesign(t *testing.T) {
	opts, err := buildDMGOptions(&flags.ToolPackage{ExecutableName: "Example", DmgWindowWidth: 640, DmgWindowHeight: 420, DmgIconSize: 128, DmgTextSize: 14,
		DmgAppPosition: "170,190", DmgApplicationsPosition: "470, 200", DmgBackgroundColor: "#336699"}, "Example.app", "Example.dmg")
	require.NoError(t, err)
	assert.Equal(t, dmg.IconConfig{Size: 128, TextSize: 14, GridSpace: 100}, opts.Icon)
	assert.Equal(t, map[string]dmg.IconPosition{"Example.app": {X: 170, Y: 190}, "Applications": {X: 470, Y: 200}}, opts.IconPositions)
	require.NotNil(t, opts.Background)
	assert.Empty(t, opts.Background.File)
	assert.InDelta(t, 0.2, opts.Background.Color.R, 0.001)
	assert.InDelta(t, 0.4, opts.Background.Color.G, 0.001)
	assert.InDelta(t, 0.6, opts.Background.Color.B, 0.001)

	// A picture is what shows, so the colour under it is left out.
	opts, err = buildDMGOptions(&flags.ToolPackage{ExecutableName: "Example", BackgroundImage: "back.png", DmgBackgroundColor: "#336699"}, "Example.app", "Example.dmg")
	require.NoError(t, err)
	assert.Equal(t, &dmg.BackgroundConfig{File: "back.png"}, opts.Background)

	for _, bad := range []flags.ToolPackage{{DmgAppPosition: "170"}, {DmgApplicationsPosition: "a,b"}, {DmgBackgroundColor: "blue"}} {
		_, err = buildDMGOptions(&bad, "Example.app", "Example.dmg")
		require.Error(t, err)
	}
}

// A design written by the designer reaches the disk image through the manifest's
// template, as the numbers it was drawn from.
func TestADesignFileReachesTheDiskImage(t *testing.T) {
	root := t.TempDir()
	design := dmgdesign.Default()
	design.WindowWidth, design.WindowHeight, design.IconSize, design.TextSize = 640, 420, 128, 14
	design.App, design.Applications = dmgdesign.Point{X: 170, Y: 190}, dmgdesign.Point{X: 470, Y: 200}
	design.Look = dmgdesign.Look{Type: dmgdesign.Gradient, From: "#102030", To: "#f0e0d0", Direction: dmgdesign.Across}
	require.NoError(t, design.Save(root, dmgdesign.File))

	spec := packageTestSpec("darwin", "arm64", "dmg")
	spec.Config = manifest.PackageFormat{Template: dmgdesign.File}
	handler := &manifestHandler{root: root}
	options, err := handler.dmgOptions(spec)
	require.NoError(t, err)
	opts, err := buildDMGOptions(options, "Example.app", "Example.dmg")
	require.NoError(t, err)
	assert.Equal(t, dmg.WindowConfig{X: 100, Y: 100, Width: 640, Height: 420}, opts.Window)
	assert.Equal(t, dmg.IconConfig{Size: 128, TextSize: 14, GridSpace: 100}, opts.Icon)
	assert.Equal(t, map[string]dmg.IconPosition{"Example.app": {X: 170, Y: 190}, "Applications": {X: 470, Y: 200}}, opts.IconPositions)
	require.NotNil(t, opts.Background)
	written, err := os.ReadFile(filepath.Join(root, dmgdesign.GradientPicture))
	require.NoError(t, err)
	assert.True(t, string(written) == string(readTestFile(t, opts.Background.File)), "the picture packaged is the one the design drew")

	design.Look.Type, design.Look.Color = dmgdesign.Solid, "#336699"
	require.NoError(t, design.Save(root, dmgdesign.File))
	options, err = handler.dmgOptions(spec)
	require.NoError(t, err)
	assert.Empty(t, options.BackgroundImage)
	assert.Equal(t, "#336699", options.DmgBackgroundColor)
}

// The manifest cannot name a template and anything else, so what is beside a template
// is the person's defaults. They do not change a window the project has designed, and
// still give it an icon it does not name.
func TestDefaultsDoNotChangeADesignedWindow(t *testing.T) {
	root := t.TempDir()
	elsewhere := t.TempDir()
	for _, name := range []string{"back.png", "volume.icns"} {
		require.NoError(t, os.WriteFile(filepath.Join(elsewhere, name), []byte(name), 0o644))
	}
	require.NoError(t, os.WriteFile(filepath.Join(root, "dmg.json"), []byte(`{"window_width": 640, "background_color": "#336699"}`), 0o644))
	spec := packageTestSpec("darwin", "arm64", "dmg")
	back, volume := filepath.Join(elsewhere, "back.png"), filepath.Join(elsewhere, "volume.icns")
	spec.Config = manifest.PackageFormat{Template: "dmg.json", WindowWidth: 900, WindowHeight: 700, Background: back, VolumeIcon: volume, GlobalPaths: []string{back, volume}}
	options, err := (&manifestHandler{root: root}).dmgOptions(spec)
	require.NoError(t, err)
	assert.Equal(t, 640, options.DmgWindowWidth)
	assert.Equal(t, 380, options.DmgWindowHeight)
	assert.Empty(t, options.BackgroundImage)
	assert.Equal(t, "#336699", options.DmgBackgroundColor)
	assert.Equal(t, "volume.icns", string(readTestFile(t, options.DmgVolumeIcon)))
	// A design that leaves the icons where they always were says nothing of them.
	assert.Empty(t, options.DmgAppPosition)

	// Without a template they apply as they did.
	spec.Config.Template = ""
	options, err = (&manifestHandler{root: root}).dmgOptions(spec)
	require.NoError(t, err)
	assert.Equal(t, 900, options.DmgWindowWidth)
	assert.Equal(t, "back.png", string(readTestFile(t, options.BackgroundImage)))
}
