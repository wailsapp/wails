//go:build linux

package commands

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

func charHandler(t *testing.T) *manifestHandler {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	return &manifestHandler{root: root}
}

func TestCharPipelineSpecMismatch(t *testing.T) {
	h := charHandler(t)
	var out strings.Builder
	for _, kind := range []pipeline.NodeKind{
		pipeline.ImportBinary, pipeline.InstallFrontendDependencies, pipeline.GenerateBindings,
		pipeline.BuildFrontend, pipeline.CompileApplication, pipeline.MergeUniversalBinaries,
		pipeline.GeneratePlatformAssets, pipeline.AssembleApplication, pipeline.PackageArtifact,
		pipeline.SignArtifact, pipeline.PublishArtifact, pipeline.CollectArtifacts, pipeline.RunHook, "Nope",
	} {
		_, err := h.Run(context.Background(), pipeline.Node{Kind: kind})
		out.WriteString(string(kind) + " run: " + charErr(err) + "\n")
	}
	for _, kind := range []pipeline.NodeKind{pipeline.ImportBinary, pipeline.BuildFrontend, pipeline.PackageArtifact, pipeline.RunHook} {
		_, err := h.Identity(context.Background(), pipeline.Node{Kind: kind})
		out.WriteString(string(kind) + " identity: " + charErr(err) + "\n")
	}
	charSnapshot(t, "pipeline_spec_mismatch.txt", out.String())
}

func TestCharPipelinePureHelpers(t *testing.T) {
	assert.Equal(t, "unknown", planStage("Nope"))
	assert.Equal(t, "collect", planStage(pipeline.CollectArtifacts))
	assert.Equal(t, "import", planStage(pipeline.ImportBinary))

	assert.Equal(t, "default", formatPlanOrigin(manifest.Origin{Kind: manifest.OriginDefault}))
	assert.Equal(t, "x", formatPlanOrigin(manifest.Origin{Kind: "x"}))

	config := manifest.Config{}
	config.Signing.Darwin.Credential = "a"
	config.Signing.Darwin.NotarizationCredential = "b"
	assert.Equal(t, []string{"a", "b"}, manifestCredentialNames(config))

	_, ok := planArtifact(pipeline.Node{})
	assert.False(t, ok)
	for _, spec := range []pipeline.NodeSpec{
		pipeline.SignSpec{TargetOS: "linux", TargetArch: "amd64"},
		pipeline.PackageSpec{TargetOS: "linux", TargetArch: "amd64", Format: "deb"},
		pipeline.CompileSpec{TargetOS: "linux", TargetArch: "amd64"},
		pipeline.PrebuiltSpec{Target: pipeline.Target{OS: "linux", Arch: "amd64"}},
	} {
		artifact, ok := planArtifact(pipeline.Node{Output: "out", Spec: spec})
		assert.True(t, ok)
		assert.Equal(t, "linux/amd64", artifact.Target)
		assert.Equal(t, "out", artifact.Path)
	}
	_, ok = planArtifact(pipeline.Node{Output: "out", Spec: pipeline.FrontendSpec{}})
	assert.False(t, ok)

	assert.Equal(t, []string{"docker"}, compilerToolNames(pipeline.CompileSpec{Toolchain: "docker"}))
	assert.Equal(t, []string{"go", "garble", "zig", "upx"}, compilerToolNames(pipeline.CompileSpec{Toolchain: "zig", Obfuscated: true, UPXLevel: 1}))

	for _, target := range [][2]string{{"linux", "386"}, {"plan9", "amd64"}} {
		_, _, err := dockerCompilers(target[0], target[1])
		assert.ErrorContains(t, err, "docker toolchain does not support "+target[0]+"/"+target[1])
	}

	env, err := nativeCompileEnvironment(pipeline.CompileSpec{TargetOS: "darwin", TargetArch: "arm64", MinimumVersion: "11.0"}, nil)
	require.NoError(t, err)
	assert.Contains(t, env, "CGO_ENABLED=1")
	assert.Contains(t, env, "MACOSX_DEPLOYMENT_TARGET=11.0")
	_, err = nativeCompileEnvironment(pipeline.CompileSpec{TargetOS: "darwin", TargetArch: "arm64", Toolchain: "zig"}, nil)
	assert.ErrorContains(t, err, "zig toolchain does not support darwin/arm64")

	for _, value := range []func(string, string) (string, error){existingOptionalPathInsideProject, existingOptionalArtifactPathInsideProject} {
		got, err := value(t.TempDir(), "")
		require.NoError(t, err)
		assert.Empty(t, got)
		_, err = value(t.TempDir(), "missing")
		assert.Error(t, err)
	}
}

func TestCharPipelineFrontendCommands(t *testing.T) {
	tools, log := charTools(t)
	for _, name := range []string{"npm", "node", "pnpm", "yarn", "bun", "weird", "custom"} {
		charStub(t, tools, name, `echo "PRODUCTION=$PRODUCTION"`)
	}
	h := charHandler(t)
	require.NoError(t, os.MkdirAll(filepath.Join(h.root, "frontend"), 0o755))
	var out strings.Builder
	run := func(label string, kind pipeline.NodeKind, spec pipeline.NodeSpec) {
		require.NoError(t, os.WriteFile(log, nil, 0o644))
		result, err := h.Run(context.Background(), pipeline.Node{Kind: kind, Spec: spec})
		require.NoError(t, err, label)
		out.WriteString("== " + label + "\n" + charRead(t, log) + result.Detail)
		if !strings.HasSuffix(out.String(), "\n") {
			out.WriteString("\n")
		}
	}
	for _, manager := range []string{"npm", "pnpm", "yarn", "bun", "weird"} {
		run("install "+manager, pipeline.InstallFrontendDependencies, pipeline.InstallSpec{Manager: manager, Directory: "frontend", Command: "install"})
		run("build "+manager, pipeline.BuildFrontend, pipeline.FrontendSpec{Manager: manager, Directory: "frontend", Command: "build", Production: true})
	}
	run("install arguments", pipeline.InstallFrontendDependencies, pipeline.InstallSpec{Directory: "frontend", Arguments: []string{"custom", "a"}})
	run("build arguments", pipeline.BuildFrontend, pipeline.FrontendSpec{Directory: "frontend", Arguments: []string{"custom", "b"}})
	// npm is run through node with the resolved script path.
	charSnapshot(t, "pipeline_frontend.txt", out.String(), tools, "$TOOLS")

	for _, kind := range []pipeline.NodeKind{pipeline.InstallFrontendDependencies, pipeline.BuildFrontend} {
		var spec pipeline.NodeSpec = pipeline.InstallSpec{Directory: "missing"}
		if kind == pipeline.BuildFrontend {
			spec = pipeline.FrontendSpec{Directory: "missing"}
		}
		_, err := h.Run(context.Background(), pipeline.Node{Kind: kind, Spec: spec})
		assert.ErrorContains(t, err, "frontend directory:")
	}

	t.Setenv("PATH", t.TempDir())
	_, err := runPackageManager(context.Background(), h.root, nil, "npm")
	assert.Error(t, err, "npm missing")
	only := t.TempDir()
	charWrite(t, filepath.Join(only, "npm"), "#!/bin/sh\n")
	require.NoError(t, os.Chmod(filepath.Join(only, "npm"), 0o755))
	t.Setenv("PATH", only)
	_, err = runPackageManager(context.Background(), h.root, nil, "npm")
	assert.Error(t, err, "node missing")
}

func TestCharPipelineIdentity(t *testing.T) {
	tools, _ := charTools(t)
	for _, name := range []string{"npm", "node", "docker", "go"} {
		charStub(t, tools, name, "exit 0")
	}
	t.Setenv("GOENV", "off")
	h := charHandler(t)
	ctx := context.Background()
	install := pipeline.Node{Kind: pipeline.InstallFrontendDependencies, Spec: pipeline.InstallSpec{Manager: "npm"}}
	identity, err := h.Identity(ctx, install)
	require.NoError(t, err)
	assert.Contains(t, identity, filepath.Join(tools, "node")+":")

	install.Spec = pipeline.InstallSpec{Arguments: []string{"./absent"}, Directory: "frontend"}
	_, err = h.Identity(ctx, install)
	assert.ErrorContains(t, err, "./absent not found")

	compile := pipeline.Node{Kind: pipeline.CompileApplication, Spec: pipeline.CompileSpec{Toolchain: "docker"}}
	previous := manifestDockerImageIdentity
	t.Cleanup(func() { manifestDockerImageIdentity = previous })
	var images []string
	manifestDockerImageIdentity = func(_ context.Context, runtime, image string) (string, error) {
		images = append(images, runtime+" "+image)
		return "sha", nil
	}
	identity, err = h.Identity(ctx, compile)
	require.NoError(t, err)
	assert.Contains(t, identity, "|external:sha|")
	assert.Equal(t, []string{"docker wails-cross"}, images)
	manifestDockerImageIdentity = func(context.Context, string, string) (string, error) { return "", os.ErrNotExist }
	_, err = h.Identity(ctx, compile)
	assert.ErrorContains(t, err, "inspect wails-cross image identity")
	manifestDockerImageIdentity = previous

	charStub(t, tools, "docker", "echo ' sha256:abc '")
	got, err := previous(ctx, "docker", "img")
	require.NoError(t, err)
	assert.Equal(t, "sha256:abc", got)
	charStub(t, tools, "docker", "exit 1")
	_, err = previous(ctx, "docker", "img")
	assert.Error(t, err)

	// A missing hook script fails identity.
	_, err = h.Identity(ctx, pipeline.Node{Kind: pipeline.RunHook, Spec: pipeline.HookSpec{Script: "missing.sh"}})
	assert.Error(t, err)

	t.Setenv("PATH", t.TempDir())
	_, err = h.Identity(ctx, pipeline.Node{Kind: pipeline.GenerateBindings})
	assert.ErrorContains(t, err, "go not found")
	_, err = h.Identity(ctx, pipeline.Node{Kind: pipeline.PackageArtifact, Spec: pipeline.PackageSpec{Format: "nsis"}})
	assert.ErrorContains(t, err, "nsis packaging requires makensis")

	_, err = toolIdentity(filepath.Join(t.TempDir(), "absent"))
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestCharPipelineGoEnvironmentFile(t *testing.T) {
	got, err := goEnvironmentFileIdentity([]string{"GOENV=off"})
	require.NoError(t, err)
	assert.Equal(t, "goenv:off", got)
	_, err = goEnvironmentFileIdentity([]string{"GOENV=" + t.TempDir()})
	assert.ErrorContains(t, err, "read Go environment configuration")
	got, err = goEnvironmentFileIdentity([]string{"GOENV=" + filepath.Join(t.TempDir(), "absent")})
	require.NoError(t, err)
	assert.Equal(t, "goenv:missing", got)
	t.Setenv("GOENV", "")
	t.Setenv("HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	_, err = goEnvironmentFileIdentity(nil)
	assert.Error(t, err)
}

// charGoStub writes a go (or other compiler) stub that creates the -o file.
const charGoStub = `while [ $# -gt 0 ]; do if [ "$1" = -o ]; then echo built > "$2"; fi; shift; done`

func TestCharPipelineCrossCompile(t *testing.T) {
	tools, log := charTools(t)
	charStub(t, tools, "go", charGoStub)
	charStub(t, tools, "docker", charGoStub)
	charStub(t, tools, "xcrun", `case "$*" in *--show-sdk-path) echo /sdk;; *) echo /clang;; esac`)
	previous := manifestHostOS
	t.Cleanup(func() { manifestHostOS = previous })
	h := charHandler(t)
	ctx := context.Background()
	compile := func(spec pipeline.CompileSpec) error {
		_, err := h.compile(ctx, spec)
		return err
	}

	ios := pipeline.CompileSpec{TargetOS: "ios", TargetArch: "arm64", Output: "bin/lib.a", Assets: "assets"}
	manifestHostOS = "linux"
	assert.ErrorContains(t, compile(ios), "iOS builds require macOS and Xcode")
	manifestHostOS = "darwin"
	require.NoError(t, compile(ios))
	ios.Destination, ios.MinimumVersion = "device", "16.0"
	require.NoError(t, compile(ios))
	assert.FileExists(t, filepath.Join(h.root, "bin", "lib.a"))
	calls := charRead(t, log)
	assert.Contains(t, calls, "xcrun --sdk iphonesimulator --show-sdk-path")
	assert.Contains(t, calls, "xcrun --sdk iphoneos --find clang")
	assert.Contains(t, calls, "-buildmode=c-archive")
	charStub(t, tools, "xcrun", `case "$*" in *--find*) echo no-clang; exit 1;; *) echo /sdk;; esac`)
	assert.ErrorContains(t, compile(ios), "xcrun: no-clang")
	charStub(t, tools, "xcrun", `echo no-sdk; exit 1`)
	assert.ErrorContains(t, compile(ios), "xcrun: no-sdk")

	docker := pipeline.CompileSpec{Toolchain: "docker", TargetOS: "darwin", TargetArch: "arm64", Output: "bin/app", MinimumVersion: "12.0", CGOEnabled: "0", Environment: map[string]string{"B": "2", "A": "1"}}
	manifestHostOS = "windows"
	assert.ErrorContains(t, compile(docker), "from Windows is not yet supported")
	manifestHostOS = "linux"
	require.NoError(t, os.WriteFile(log, nil, 0o644))
	require.NoError(t, compile(docker))
	line := charRead(t, log)
	assert.Contains(t, line, "-e A=1 -e B=2 -e CGO_ENABLED=0 -e MACOSX_DEPLOYMENT_TARGET=12.0 --entrypoint go wails-cross build")
	docker.TargetArch = "386"
	assert.ErrorContains(t, compile(docker), "docker toolchain does not support darwin/386")
	docker.TargetArch = "amd64"
	charStub(t, tools, "docker", `echo "updates to go.mod needed"; exit 1`)
	assert.ErrorContains(t, compile(docker), "run `go mod tidy` manually")
}

func TestCharPipelineWindowsResourceOverlayGuards(t *testing.T) {
	// Never reach a real toolchain if a guard moves.
	tools, _ := charTools(t)
	charStub(t, tools, "go", "exit 1")
	charStub(t, tools, "docker", "exit 1")
	h := charHandler(t)
	spec := pipeline.CompileSpec{TargetOS: "windows", TargetArch: "amd64", Output: "bin/app.exe", Package: ".", Toolchain: "docker"}
	_, err := h.windowsResourceOverlay(spec)
	assert.ErrorIs(t, err, os.ErrNotExist)
	_, err = h.compile(context.Background(), spec)
	assert.ErrorIs(t, err, os.ErrNotExist)
	spec.Toolchain = ""
	_, err = h.compile(context.Background(), spec)
	assert.ErrorIs(t, err, os.ErrNotExist)
	charWrite(t, filepath.Join(h.root, "go.mod"), "go 1.22\n")
	_, err = h.windowsResourceOverlay(spec)
	assert.ErrorContains(t, err, "require a module path")
	charWrite(t, filepath.Join(h.root, "go.mod"), "module app\n")
	charWrite(t, filepath.Join(h.root, "wails_windows_resources.go"), "package main\n")
	_, err = h.windowsResourceOverlay(spec)
	assert.ErrorContains(t, err, "would replace project file")
	require.NoError(t, os.Remove(filepath.Join(h.root, "wails_windows_resources.go")))
	_, err = h.windowsResourceOverlay(spec)
	assert.Error(t, err, "no Windows assets to build resources from")

	h.root = filepath.Join(h.root, "absent")
	_, err = h.windowsResourceOverlay(spec)
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestCharPipelineAssociationIcons(t *testing.T) {
	h := charHandler(t)
	for _, name := range []string{"a.ico", "a.icns", "a.png"} {
		charWrite(t, filepath.Join(h.root, name), "not an image")
	}
	out := t.TempDir()
	var got strings.Builder
	for _, c := range []struct{ os, icon string }{
		{"windows", "a.ico"}, {"darwin", "a.icns"}, {"ios", "a.png"}, {"linux", "a.png"}, {"android", "a.png"},
		{"plan9", "a.png"}, {"linux", "absent.png"}, {"windows", "a.png"}, {"darwin", "a.png"},
	} {
		result, err := h.stageAssociationIcons(out, c.os, []manifest.Association{{Name: "doc", Icon: c.icon}, {Name: "none"}})
		if err != nil {
			prefix, _, _ := strings.Cut(err.Error(), ".icon: ")
			got.WriteString(c.os + " " + c.icon + ": error " + prefix + "\n")
			continue
		}
		got.WriteString(c.os + " " + c.icon + ": " + result[0].Icon + "\n")
	}
	got.WriteString(strings.Join(charTree(t, out), "\n") + "\n")
	charSnapshot(t, "pipeline_association_icons.txt", got.String())
}

func TestCharPipelineUserInputs(t *testing.T) {
	h := charHandler(t)
	staged := t.TempDir()
	assert.ErrorContains(t, h.applyUserSigningInputs(staged, "plan9"), `unsupported signing assets "plan9"`)
	assert.ErrorContains(t, h.applyUserPlatformInputs(staged, "plan9", "app"), `unsupported platform assets "plan9"`)
	h.config.Signing.Darwin.Entitlements = "absent.plist"
	assert.ErrorContains(t, h.applyUserSigningInputs(staged, "darwin"), "signing.darwin.entitlements:")
	h.config.Targets.Darwin.Icon = "absent.icns"
	assert.ErrorContains(t, h.applyUserPlatformInputs(staged, "darwin", "app"), "darwin.icon:")

	gradle := filepath.Join(t.TempDir(), "build.gradle")
	require.NoError(t, prepareUnsignedAndroidRelease(gradle))
	charWrite(t, gradle, "android {}\n")
	assert.ErrorContains(t, prepareUnsignedAndroidRelease(gradle), "not recognised")
	assert.Error(t, prepareUnsignedAndroidRelease(t.TempDir()))

	overlay := filepath.Join(staged, "overlay.json")
	assert.ErrorIs(t, rebaseGeneratedOverlay(overlay, staged, staged), os.ErrNotExist)
	charWrite(t, overlay, "{")
	assert.ErrorContains(t, rebaseGeneratedOverlay(overlay, staged, staged), "parse generated Go overlay")
}

func TestCharPipelineHookOutputGuards(t *testing.T) {
	h := charHandler(t)
	got, err := hookScopeOutputPath(h.root, ".wails/a/b")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(h.root, ".wails", "a", "b"), got)
	_, err = hookScopeOutputPath(filepath.Join(h.root, "absent"), ".wails/a")
	assert.ErrorIs(t, err, os.ErrNotExist)
	require.NoError(t, os.Symlink(t.TempDir(), filepath.Join(h.root, ".wails")))
	_, err = hookScopeOutputPath(h.root, ".wails/a")
	assert.ErrorContains(t, err, "resolves outside the project")
	_, err = existingArtifactPathInsideProject(h.root, ".wails/")
	assert.Error(t, err)
	require.NoError(t, os.Remove(filepath.Join(h.root, ".wails")))
	charWrite(t, filepath.Join(h.root, ".wails"), "file")
	_, err = hookScopeOutputPath(h.root, ".wails/a")
	assert.Error(t, err)

	assert.Error(t, rejectHookOutputSymlinks("/abs", "relative", "before"))
	assert.ErrorIs(t, rejectHookOutputSymlinks(h.root, filepath.Join(h.root, "absent"), "before"), os.ErrNotExist)
	require.NoError(t, os.Symlink(".wails", filepath.Join(h.root, "link")))
	assert.ErrorContains(t, rejectHookOutputSymlinks(h.root, filepath.Join(h.root, "link"), "before"), "unsupported symlink")

	for _, spec := range []pipeline.HookSpec{
		{Script: "absent.sh"},
		{Script: ".wails", Directory: "absent"},
		{Script: ".wails", ScopeOutput: "../outside"},
	} {
		_, err := h.runHook(context.Background(), spec)
		assert.Error(t, err)
	}
}

func TestCharPipelineNSIS(t *testing.T) {
	tools, log := charTools(t)
	charStub(t, tools, "makensis", "echo compiled; exit 3")
	h := charHandler(t)
	charWrite(t, filepath.Join(h.root, "assets", "windows", "nsis", "project.nsi"), "; script\n")
	charWrite(t, filepath.Join(h.root, "app.exe"), "MZ")
	spec := pipeline.PackageSpec{TargetOS: "windows", TargetArch: "amd64", Format: "nsis", Assets: "assets", Binary: "app.exe", Output: "out/setup.exe",
		Companions: []pipeline.NamedBinary{{Name: "helper.exe", Path: "app.exe"}},
		Project:    manifest.Project{BinaryName: "app", Version: "1.2.3"}}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	_, err := h.packageNSIS(ctx, spec)
	assert.Error(t, err)
	assert.NoFileExists(t, filepath.Join(h.root, "out", "setup.exe"))
	assert.Contains(t, charRead(t, log), "makensis ")

	spec.Project.Version = "not a version"
	_, err = h.packageNSIS(ctx, spec)
	assert.Error(t, err)
	spec.Assets = "absent"
	_, err = h.packageNSIS(ctx, spec)
	assert.ErrorIs(t, err, os.ErrNotExist)
}
