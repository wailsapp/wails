package pipeline

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

func nativePlan(t *testing.T, native, views bool, request Request) Plan {
	t.Helper()
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/app\n\ngo 1.26\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644))
	if views {
		require.NoError(t, os.Mkdir(filepath.Join(root, "views"), 0o755))
	}
	marker := ""
	if native {
		marker = "  native: true\n"
	}
	require.NoError(t, os.WriteFile(filepath.Join(root, manifest.Filename), []byte(`version: 3
project:
  name: app
  product_name: App
  identifier: com.example.app
  version: 1.0.0
`+marker+`frontend:
  disabled: true
`), 0o644))
	loaded, err := manifest.Load(root, "")
	require.NoError(t, err)
	plan, err := PlanBuild(loaded.Config, request)
	require.NoError(t, err)
	return plan
}

// dependsOn follows the graph, which is what the order of a build comes from.
func dependsOn(plan Plan, key, on NodeKey) bool {
	for _, dependency := range plan.Nodes[key].Dependencies {
		if dependency == on || dependsOn(plan, dependency, on) {
			return true
		}
	}
	return false
}

func TestViewsAreGeneratedBeforeTheCompilerRuns(t *testing.T) {
	plan := nativePlan(t, true, true, Request{Verb: "build", TargetOS: "linux", TargetArch: "amd64"})
	require.Contains(t, plan.Nodes, NodeKey("project:views"))
	assert.Equal(t, ViewsSpec{Directory: "views"}, plan.Nodes["project:views"].Spec)
	assert.True(t, dependsOn(plan, "target:linux/amd64:compile", "project:views"))
}

func TestDevelopmentGeneratesViewsToo(t *testing.T) {
	plan := nativePlan(t, true, true, Request{Verb: "build", TargetOS: "linux", TargetArch: "amd64", Development: true})
	assert.True(t, dependsOn(plan, "target:linux/amd64:compile", "project:views"))
}

func TestAProjectWrittenInGoHasNoViewStep(t *testing.T) {
	plan := nativePlan(t, true, false, Request{Verb: "build", TargetOS: "linux", TargetArch: "amd64"})
	assert.NotContains(t, plan.Nodes, NodeKey("project:views"))
}

func TestAWebProjectGetsNoneOfThis(t *testing.T) {
	plan := nativePlan(t, false, true, Request{Verb: "package", TargetOS: "darwin", TargetArch: "arm64", Formats: []string{"dmg"}})
	assert.NotContains(t, plan.Nodes, NodeKey("project:views"), "a folder called views means nothing to a web project")
	assert.NotContains(t, plan.Nodes, NodeKey("assemble:darwin/arm64:seal"))
	for _, node := range plan.Nodes {
		assert.NotEqual(t, SignArtifact, node.Kind)
		if spec, ok := node.Spec.(PublishSpec); ok {
			assert.False(t, strings.HasSuffix(spec.Destination, ".app"), "it publishes the formats it asked for")
		}
	}
}

func TestANativeAppIsSealedBeforeItIsPackaged(t *testing.T) {
	plan := nativePlan(t, true, true, Request{Verb: "package", TargetOS: "darwin", TargetArch: "arm64", Formats: []string{"dmg"}})
	const seal NodeKey = "assemble:darwin/arm64:seal"
	require.Contains(t, plan.Nodes, seal)
	node := plan.Nodes[seal]
	assert.Equal(t, SignArtifact, node.Kind)
	spec := node.Spec.(SignSpec)
	assert.Equal(t, "-", spec.Config.Identity)
	assert.Equal(t, "App.app", filepath.Base(spec.Output), "an app's name is part of what it is")

	dmg := plan.Nodes["package:darwin/arm64:dmg"].Spec.(PackageSpec)
	assert.Equal(t, node.Output, dmg.Binary, "the disk image holds the sealed app")
	assert.True(t, dependsOn(plan, "package:darwin/arm64:dmg", seal))
}

func TestWhatPackagesAreMadeFromIsPublishedBesideThem(t *testing.T) {
	for _, tt := range []struct {
		request Request
		want    []string
	}{
		{Request{Verb: "package", TargetOS: "darwin", TargetArch: "arm64", Formats: []string{"dmg"}}, []string{"bin/App.app", "bin/App.dmg"}},
		{Request{Verb: "package", TargetOS: "windows", TargetArch: "amd64", Formats: []string{"nsis"}}, []string{"bin/app-installer.exe", "bin/app.exe"}},
	} {
		plan := nativePlan(t, true, true, tt.request)
		var published []string
		for _, key := range plan.Artifacts {
			published = append(published, plan.Nodes[key].Output)
		}
		slices.Sort(published)
		assert.Equal(t, tt.want, published)
	}
}

func TestAPlatformWithNoFormatsStillGetsItsApplication(t *testing.T) {
	plan := nativePlan(t, true, true, Request{Verb: "package", TargetOS: "darwin", TargetArch: "arm64"})
	assert.Contains(t, plan.Nodes, NodeKey("publish:assemble:darwin/arm64:seal"), "dmg is the default, and the app is always made: %v", planKeys(plan))
}

// wails3 sign has a real identity to use, and seals nothing first.
func TestSigningForOtherMacsIsLeftToSigning(t *testing.T) {
	plan := nativePlan(t, true, true, Request{Verb: "sign", TargetOS: "darwin", TargetArch: "arm64", Formats: []string{"dmg"}})
	assert.NotContains(t, plan.Nodes, NodeKey("assemble:darwin/arm64:seal"))
}

func TestNSISMissingDoesNotStopANativePlan(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/app\n\ngo 1.26\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644))
	// The stock installer is made in Go, so no one needs NSIS for it; one in Welsh is
	// NSIS's, which a native project goes without and a web project is told about.
	const welsh = "packages:\n  nsis:\n    language: Welsh\n"
	for _, tt := range []struct {
		marker, packages string
		fails            bool
	}{{"  native: true\n", "", false}, {"", "", false}, {"  native: true\n", welsh, false}, {"", welsh, true}} {
		require.NoError(t, os.WriteFile(filepath.Join(root, manifest.Filename), []byte("version: 3\nproject:\n  name: app\n  product_name: App\n  identifier: com.example.app\n  version: 1.0.0\n"+tt.marker+"frontend:\n  disabled: true\n"+tt.packages), 0o644))
		loaded, err := manifest.Load(root, "")
		require.NoError(t, err)
		host := HostCapabilities{os: "windows", arch: "amd64", tools: []string{"go"}}
		_, err = PlanBuildForHost(loaded.Config, Request{Verb: "package", TargetOS: "windows", TargetArch: "amd64", Formats: []string{"nsis"}}, host)
		if tt.fails {
			assert.Error(t, err, "a web project is told at once, as it always was")
		} else {
			assert.NoError(t, err)
		}
	}
}
