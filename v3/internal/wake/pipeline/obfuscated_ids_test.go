package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/report"
)

// obfuscatedIDsHandler mimics the bindings generator, which writes
// wails_obfuscated.gen.go beside the main package as well as the bindings.
type obfuscatedIDsHandler struct{ *fakeHandler }

func (h obfuscatedIDsHandler) Run(ctx context.Context, node Node) (RunResult, error) {
	result, err := h.fakeHandler.Run(ctx, node)
	if err == nil && node.Kind == GenerateBindings {
		err = os.WriteFile(filepath.Join(h.root, "wails_obfuscated.gen.go"), []byte("package main\n"), 0o644)
	}
	return result, err
}

func TestObfuscatedBindingsRegenerateWhenIDFileIsMissing(t *testing.T) {
	config := performanceConfig(t)
	plan, err := PlanBuild(config, Request{Verb: "build", TargetOS: "linux", TargetArch: "amd64", Obfuscated: true})
	require.NoError(t, err)
	handler := obfuscatedIDsHandler{&fakeHandler{root: config.Root}}
	executor := Executor{Handler: handler}
	options := ExecuteOptions{Root: config.Root, Reporter: report.Nop{}}
	run := func() (bindingsRuns int) {
		t.Helper()
		before := countNodeRuns(handler.runs, "frontend:bindings")
		_, err := executor.Execute(context.Background(), plan, options)
		require.NoError(t, err)
		return countNodeRuns(handler.runs, "frontend:bindings") - before
	}
	idFile := filepath.Join(config.Root, "wails_obfuscated.gen.go")
	require.Equal(t, 1, run())
	require.FileExists(t, idFile)

	// The new file is a Go source too, so the next build may run the
	// generator once more.
	run()
	assert.Zero(t, run(), "a warm run uses the cache")
	assert.FileExists(t, idFile, "a warm run keeps the file")

	require.NoError(t, os.Remove(idFile))
	assert.Equal(t, 1, run(), "bindings must regenerate the missing obfuscated ID file instead of restoring from cache")
	assert.FileExists(t, idFile)
	assert.Zero(t, run(), "the next run uses the cache again")
}

// serviceIDsHandler writes an ID file that depends on services.go, as the bindings
// generator does.
type serviceIDsHandler struct {
	*fakeHandler
	dir string // of the main package
}

func (h serviceIDsHandler) Run(ctx context.Context, node Node) (RunResult, error) {
	result, err := h.fakeHandler.Run(ctx, node)
	if err != nil || node.Kind != GenerateBindings {
		return result, err
	}
	source, err := os.ReadFile(filepath.Join(h.root, "services.go"))
	if err != nil {
		return result, err
	}
	ids := "package main\n"
	if strings.Contains(string(source), "service()") {
		ids += "\nfunc init() { register() }\n"
	}
	return result, os.WriteFile(filepath.Join(h.dir, "wails_obfuscated.gen.go"), []byte(ids), 0o644)
}

// The bindings of an application with services must not come back from the cache
// beside the empty ID file of the application without them.
func TestObfuscatedBindingsAreNotRestoredBesideOtherIDs(t *testing.T) {
	// The scan for Go sources leaves out folders with the name build.
	for _, mainPackage := range []string{".", "cmd/build"} {
		t.Run(mainPackage, func(t *testing.T) {
			config := performanceConfig(t)
			config.Project.Package = mainPackage
			dir := filepath.Join(config.Root, filepath.FromSlash(mainPackage))
			require.NoError(t, os.MkdirAll(dir, 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644))
			plan, err := PlanBuild(config, Request{Verb: "build", TargetOS: "linux", TargetArch: "amd64", Obfuscated: true})
			require.NoError(t, err)
			executor := Executor{Handler: serviceIDsHandler{&fakeHandler{root: config.Root}, dir}}
			build := func(body string) string {
				t.Helper()
				require.NoError(t, os.WriteFile(filepath.Join(config.Root, "services.go"), []byte("package main\n\nfunc services() { "+body+" }\n"), 0o644))
				_, err := executor.Execute(context.Background(), plan, ExecuteOptions{Root: config.Root, Reporter: report.Nop{}})
				require.NoError(t, err)
				ids, err := os.ReadFile(filepath.Join(dir, "wails_obfuscated.gen.go"))
				require.NoError(t, err)
				return string(ids)
			}
			require.NotContains(t, build("none()"), "register()")
			require.Contains(t, build("service()"), "register()")
			require.NotContains(t, build("none()"), "register()")

			require.NoError(t, os.RemoveAll(filepath.Join(config.Root, plan.Nodes["frontend:bindings"].Output)))
			assert.Contains(t, build("service()"), "register()")
		})
	}
}

// A link whose file is gone is a missing file: the build cannot read it.
func TestObfuscatedIDFileLinkToMissingFileIsMissing(t *testing.T) {
	root := t.TempDir()
	node := Node{RequiredFiles: []string{"wails_obfuscated.gen.go"}}
	target := filepath.Join(root, "target.go")
	if err := os.Symlink(target, filepath.Join(root, "wails_obfuscated.gen.go")); err != nil {
		t.Skip("cannot create a link: ", err)
	}
	present, err := requiredFilesPresent(root, node)
	require.NoError(t, err)
	assert.False(t, present)

	require.NoError(t, os.WriteFile(target, []byte("package main\n"), 0o644))
	present, err = requiredFilesPresent(root, node)
	require.NoError(t, err)
	assert.True(t, present)
}

// A path that cannot be checked is an error, not a missing file.
func TestRequiredFileCheckReturnsFilesystemErrors(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows reports a file in place of a folder as a missing path")
	}
	config := performanceConfig(t)
	plan, err := PlanBuild(config, Request{Verb: "build", TargetOS: "linux", TargetArch: "amd64", Obfuscated: true})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(config.Root, "plain"), nil, 0o644))
	node, ok := plan.Nodes["frontend:bindings"]
	require.True(t, ok)
	node.RequiredFiles = []string{"plain/wails_obfuscated.gen.go"}
	plan.Nodes["frontend:bindings"] = node
	executor := Executor{Handler: obfuscatedIDsHandler{&fakeHandler{root: config.Root}}}

	_, err = executor.Inspect(context.Background(), plan, config.Root)
	assert.ErrorIs(t, err, syscall.ENOTDIR)
	_, err = executor.Execute(context.Background(), plan, ExecuteOptions{Root: config.Root, Reporter: report.Nop{}})
	assert.ErrorContains(t, err, "check generated file")
	assert.NoFileExists(t, filepath.Join(config.Root, "wails_obfuscated.gen.go"), "the generator must not run")
}

// The build shows the reason when a file cannot be checked. No system allows
// the name in this test.
func TestRequiredFileCheckErrorIsReported(t *testing.T) {
	config := performanceConfig(t)
	plan, err := PlanBuild(config, Request{Verb: "build", TargetOS: "linux", TargetArch: "amd64", Obfuscated: true})
	require.NoError(t, err)
	node := plan.Nodes["frontend:bindings"]
	node.RequiredFiles = []string{"wails\x00.gen.go"}
	plan.Nodes["frontend:bindings"] = node
	handler := obfuscatedIDsHandler{&fakeHandler{root: config.Root}}
	reporter := &failureReporter{}

	_, err = (Executor{Handler: handler}).Execute(context.Background(), plan, ExecuteOptions{Root: config.Root, Reporter: reporter})
	require.ErrorContains(t, err, "check generated file")
	assert.Equal(t, "frontend:bindings", reporter.failure.Task)
	assert.ErrorContains(t, reporter.failure.Err, "check generated file")
	assert.Zero(t, countNodeRuns(handler.runs, "frontend:bindings"))
}
