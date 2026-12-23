//go:build linux

package commands

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

// charDigestTree describes a generated tree: one line per file with a digest of
// its contents, line endings normalised. PNGs are identified by size only, so
// that resampling differences between architectures do not matter.
func charDigestTree(t *testing.T, root string, scrub ...string) string {
	t.Helper()
	var result strings.Builder
	replacer := strings.NewReplacer(scrub...)
	for _, name := range charTree(t, root) {
		path := filepath.Join(root, filepath.FromSlash(name))
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		switch {
		case bytes.HasPrefix(data, []byte("\x89PNG")):
			config, err := png.DecodeConfig(bytes.NewReader(data))
			require.NoError(t, err)
			fmt.Fprintf(&result, "%s png %dx%d\n", name, config.Width, config.Height)
		case utf8.Valid(data):
			text := replacer.Replace(strings.ReplaceAll(string(data), "\r\n", "\n"))
			fmt.Fprintf(&result, "%s %x\n", name, sha256.Sum256([]byte(text)))
		default:
			fmt.Fprintf(&result, "%s binary %x\n", name, sha256.Sum256(data))
		}
	}
	return result.String()
}

// charFiles renders the named generated files in full.
func charFiles(t *testing.T, root string, names []string, scrub ...string) string {
	t.Helper()
	var result strings.Builder
	replacer := strings.NewReplacer(scrub...)
	for _, name := range names {
		fmt.Fprintf(&result, "=== %s\n%s\n", name, replacer.Replace(charRead(t, filepath.Join(root, filepath.FromSlash(name)))))
	}
	return result.String()
}

func charAssetOptions(dir string) *BuildAssetsOptions {
	return &BuildAssetsOptions{
		Dir: dir, Name: "Char App", BinaryName: "char-app", ProductName: "Char Product",
		ProductDescription: "A characterised app", ProductVersion: "2.3.4", ProductCompany: "Char & Co",
		ProductCopyright: "(c) Char", ProductComments: "Comments", ProductIdentifier: "com.example.char",
		ProcessorArchitecture: "x64", Silent: true,
	}
}

func TestCharGenerateBuildAssets(t *testing.T) {
	previousFooter := DisableFooter
	t.Cleanup(func() { DisableFooter = previousFooter })
	root := t.TempDir()
	require.NoError(t, GenerateBuildAssets(charAssetOptions(root)))
	charSnapshot(t, "build_assets_digests.txt", charDigestTree(t, root, root, "<root>"))
	var inFull []string
	for _, name := range charTree(t, root) {
		base := filepath.Base(name)
		for _, wanted := range []string{"Info.plist", "Info.dev.plist", "info.json", "nfpm.yaml", "wails.exe.manifest", "app_manifest.xml", "template.xml", "desktop", "config.yml"} {
			if base == wanted && !strings.HasPrefix(name, "android/") {
				inFull = append(inFull, name)
			}
		}
	}
	charSnapshot(t, "build_assets_metadata.txt", charFiles(t, root, inFull, root, "<root>"))

	// Defaults derived from the name.
	defaults := &BuildAssetsOptions{Dir: t.TempDir(), Name: "My Thing", ProductCompany: "Acme", Silent: true}
	require.NoError(t, GenerateBuildAssets(defaults))
	binary := defaults.BinaryName
	if runtime.GOOS == "windows" {
		binary = strings.TrimSuffix(binary, ".exe")
	}
	assert.Equal(t, "my-thing", binary)
	assert.Equal(t, "com.wails.my-thing", defaults.ProductIdentifier)
	assert.Equal(t, "CN=Acme", defaults.Publisher)
	assert.Equal(t, "my-thing.msix", defaults.OutputPath)
	assert.Regexp(t, `^\(c\) \d{4} Acme$`, defaults.ProductComments)
}

func TestCharUpdateBuildAssets(t *testing.T) {
	previousFooter := DisableFooter
	t.Cleanup(func() { DisableFooter = previousFooter })
	work := t.TempDir()
	t.Chdir(work)
	require.NoError(t, GenerateBuildAssets(charAssetOptions("build")))
	charWrite(t, "build/darwin/Assets.car", "car")
	// A user key that the update has to keep.
	plistPath := "build/darwin/Info.plist"
	plist := charRead(t, plistPath)
	charWrite(t, plistPath, strings.Replace(plist, "<dict>", "<dict>\n\t<key>CharUserKey</key>\n\t<string>kept</string>", 1))
	charWrite(t, "build/config.yml", charMSIXConfig)
	require.NoError(t, UpdateBuildAssets(&UpdateBuildAssetsOptions{Dir: "build", Config: "build/config.yml", BinaryName: "char-app", Silent: true}))
	var names []string
	for _, name := range charTree(t, "build") {
		if strings.HasSuffix(name, "Info.plist") || strings.HasSuffix(name, "info.json") || strings.HasSuffix(name, "nfpm.yaml") || strings.HasSuffix(name, "wails.exe.manifest") {
			names = append(names, name)
		}
	}
	charSnapshot(t, "update_build_assets.txt", charFiles(t, "build", names, work, "<work>"))
	charSnapshot(t, "update_build_assets_digests.txt", charDigestTree(t, "build", work, "<work>"))

	assert.Error(t, UpdateBuildAssets(&UpdateBuildAssetsOptions{Dir: "build", Config: "absent.yml"}))
	charWrite(t, "bad.yml", "{")
	assert.Error(t, UpdateBuildAssets(&UpdateBuildAssetsOptions{Dir: "build", Config: "bad.yml"}))
}

func TestCharIOSXcodeGenAndOverlays(t *testing.T) {
	work, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	t.Chdir(work)
	charWrite(t, "build/config.yml", "info:\n  productName: Char Product\n  productIdentifier: com.example.char\n  version: 2.3.4\n  companyName: Char Co\n  comments: c\n  copyright: (c)\n  description: d\nios:\n  bundleID: com.example.char.ios\n  minIOSVersion: \"16.0\"\n  backgroundModes: [audio, fetch]\n")
	require.NoError(t, IOSXcodeGenCmd())
	// wails-path.env names folders of this machine (see
	// TestIOSXcodeGenToolPath): it is not in the snapshot.
	require.NoError(t, os.Remove("build/ios/xcode/wails-path.env"))
	charSnapshot(t, "ios_xcode_digests.txt", charDigestTree(t, "build/ios/xcode", work, "<work>"))
	charSnapshot(t, "ios_xcode_files.txt", charFiles(t, "build/ios/xcode", []string{"main/Info.plist", "main.xcodeproj/project.pbxproj"}, work, "<work>"))

	require.NoError(t, IOSOverlayGenCmd())
	require.NoError(t, AndroidOverlayGen(&AndroidOverlayGenOptions{Out: "build/android/overlay.json"}))
	var overlays strings.Builder
	for _, path := range []string{"build/ios/xcode/overlay.json", "build/android/overlay.json"} {
		var overlay struct{ Replace map[string]string }
		require.NoError(t, json.Unmarshal([]byte(charRead(t, path)), &overlay))
		for virtual, generated := range overlay.Replace {
			relativeVirtual, err := filepath.Rel(work, virtual)
			require.NoError(t, err)
			relative, err := filepath.Rel(work, generated)
			require.NoError(t, err)
			fmt.Fprintf(&overlays, "%s -> %s\n%s\n", filepath.ToSlash(relativeVirtual), filepath.ToSlash(relative), charRead(t, generated))
		}
	}
	charSnapshot(t, "mobile_overlays.txt", overlays.String())
	assert.Error(t, IOSOverlayGen(&IOSOverlayGenOptions{}))
	assert.Error(t, AndroidOverlayGen(&AndroidOverlayGenOptions{}))

	charWrite(t, "file", "x")
	for _, out := range []string{"file/o.json", "file"} {
		assert.Error(t, IOSXcodeGen(&IOSXcodeGenOptions{OutDir: out}), out)
	}
	assert.Error(t, IOSOverlayGen(&IOSOverlayGenOptions{Out: "file/o.json"}))
	assert.Error(t, AndroidOverlayGen(&AndroidOverlayGenOptions{Out: "file/o.json"}))
	charWrite(t, "bad.yml", "{")
	assert.ErrorContains(t, IOSXcodeGen(&IOSXcodeGenOptions{OutDir: "x", Config: "bad.yml"}), "parse config")
	assert.ErrorContains(t, IOSXcodeGen(&IOSXcodeGenOptions{OutDir: "y", Icon: "absent.png"}), "generate iOS icons")
}

func TestCharLinuxIcons(t *testing.T) {
	icon, err := fs.ReadFile(buildAssets, "build_assets/appicon.png")
	require.NoError(t, err)
	t.Chdir(t.TempDir())
	require.NoError(t, generateLinuxIcons(icon, []int{16, 64}, "out"))
	require.NoError(t, generateLinuxIcons(icon, []int{32}, "out"))
	charSnapshot(t, "linux_icons.txt", charDigestTree(t, "out"))
	assert.Error(t, generateLinuxIcons([]byte("no"), []int{16}, "out2"))
	charWrite(t, "foreign/keep.txt", "x")
	assert.Error(t, generateLinuxIcons(icon, []int{16}, "foreign"))
	assert.Equal(t, "x", charRead(t, "foreign/keep.txt"))
}

// TestCharManifestBuildPlans records the whole build graph (nodes, ordering,
// outputs and specifications) planned for each target and format.
func TestCharManifestBuildPlans(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, manifest.WriteMinimal(root, manifest.Project{Name: "char", ProductName: "Char", Identifier: "com.example.char", Version: "1.2.3"}))
	charWrite(t, filepath.Join(root, "go.mod"), "module example.invalid/char\n\ngo 1.25\n")
	loaded, err := manifest.Load(root, "")
	require.NoError(t, err)
	for _, c := range []struct {
		name    string
		request pipeline.Request
	}{
		{"linux", pipeline.Request{Verb: "package", TargetOS: "linux", TargetArch: "amd64", Formats: []string{"appimage", "deb", "rpm", "archlinux", "void"}}},
		{"windows", pipeline.Request{Verb: "package", TargetOS: "windows", TargetArch: "amd64", Formats: []string{"nsis", "msix"}}},
		{"darwin", pipeline.Request{Verb: "package", TargetOS: "darwin", TargetArch: "universal", Formats: []string{"dmg"}}},
		{"android", pipeline.Request{Verb: "package", TargetOS: "android", TargetArch: "arm64", Formats: []string{"aab"}}},
		{"ios", pipeline.Request{Verb: "package", TargetOS: "ios", TargetArch: "arm64", Formats: []string{"ipa"}}},
		{"android_dev", pipeline.Request{Verb: "build", TargetOS: "android", TargetArch: "arm64", Formats: []string{"apk"}, Development: true}},
		{"linux_dev", pipeline.Request{Verb: "build", TargetOS: "linux", TargetArch: "arm64", Development: true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			plan, err := pipeline.PlanBuild(loaded.Config, c.request)
			if err != nil {
				charSnapshot(t, "plan_"+c.name+".txt", "error: "+strings.ReplaceAll(err.Error(), root, "<root>")+"\n")
				return
			}
			keys := make([]string, 0, len(plan.Nodes))
			for key := range plan.Nodes {
				keys = append(keys, string(key))
			}
			sort.Strings(keys)
			var result strings.Builder
			for _, key := range keys {
				node := plan.Nodes[pipeline.NodeKey(key)]
				spec, err := json.Marshal(node.Spec)
				require.NoError(t, err)
				fmt.Fprintf(&result, "%s kind=%v deps=%v output=%q\n  %s\n", key, node.Kind, node.Dependencies, node.Output, spec)
			}
			fmt.Fprintf(&result, "artifacts=%v\n", plan.Artifacts)
			// The planner resolves symlinks and records host paths.
			charSnapshot(t, "plan_"+c.name+".txt", result.String(), filepath.ToSlash(root), "<root>", root, "<root>")
		})
	}
}
