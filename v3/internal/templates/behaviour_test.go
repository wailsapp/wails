package templates

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/flags"
)

// Snapshots live in snapshots_test.go rather than testdata/, because this
// package embeds "*" and a testdata directory would ship inside the CLI.
// UPDATE_GOLDEN=1 go test ./internal/templates rewrites that file.
func compareSnapshot(t *testing.T, name, got string) {
	t.Helper()
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		require.NotContains(t, got, "`")
		snapshots[name] = got
		return
	}
	assert.Equal(t, strings.ReplaceAll(snapshots[name], "\r\n", "\n"), got, "snapshot %s", name)
}

func TestMain(m *testing.M) {
	// Resolved before any test changes directory.
	path, err := filepath.Abs("snapshots_test.go")
	if err != nil {
		panic(err)
	}
	code := m.Run()
	if code == 0 && os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := writeSnapshots(path); err != nil {
			panic(err)
		}
	}
	os.Exit(code)
}

func writeSnapshots(path string) error {
	var b strings.Builder
	b.WriteString("package templates\n\n// Recorded output of the current implementation; see compareSnapshot.\nvar snapshots = map[string]string{\n")
	for _, name := range slices.Sorted(maps.Keys(snapshots)) {
		fmt.Fprintf(&b, "\t%q: `%s`,\n", name, snapshots[name])
	}
	b.WriteString("}\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func unsetWake(t *testing.T) {
	t.Helper()
	t.Setenv(features.WakeEnv, "")
	require.NoError(t, os.Unsetenv(features.WakeEnv))
}

func pinDevBuild(t *testing.T) {
	t.Helper()
	original := debug.LocalModulePath
	t.Cleanup(func() { debug.LocalModulePath = original })
	debug.LocalModulePath = t.TempDir()
}

// manifest lists every file with a hash of its CRLF-normalised content.
// go.mod and go.sum depend on the checkout location and dependency versions.
func manifest(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	require.NoError(t, filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		if name == "go.mod" || name == "go.sum" {
			b.WriteString(name + " -\n")
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
		sum := sha256.Sum256(data)
		fmt.Fprintf(&b, "%s %x\n", name, sum[:8])
		return nil
	}))
	return b.String()
}

func installOptions(template, dir string) *flags.Init {
	return &flags.Init{
		TemplateName: template, ProjectName: "My App", ProjectDir: dir, ModulePath: "example.com/myapp",
		PackageName: "main", ProductName: "Product", ProductDescription: "Description", ProductVersion: "1.2.3",
		ProductCompany: "Company", ProductCopyright: "Copyright", ProductComments: "Comments",
		ProductIdentifier: "com.example.product", SkipGoModTidy: true,
	}
}

func TestBuiltInTemplateCatalogue(t *testing.T) {
	// The web templates, as a user with FluidUI off sees them.
	t.Setenv(features.FluidUIEnv, "0")
	var b strings.Builder
	for _, template := range GetDefaultTemplates() {
		assert.True(t, ValidTemplateName(template.Name))
		fmt.Fprintf(&b, "%s typescript=%v %q\n", template.Name, IsTypescript(template.Name), template.Description)
	}
	assert.False(t, ValidTemplateName("_common"))
	assert.False(t, ValidTemplateName("nope"))
	compareSnapshot(t, "catalogue", b.String())

	// Unknown templates fall back to the historical suffix convention.
	assert.True(t, IsTypescript("community-ts"))
	assert.False(t, IsTypescript("community"))
}

func TestInstallEveryBuiltInTemplate(t *testing.T) {
	// The web templates, as a user with FluidUI off sees them.
	t.Setenv(features.FluidUIEnv, "0")
	unsetWake(t)
	pinDevBuild(t)
	for _, template := range GetDefaultTemplates() {
		t.Run(template.Name, func(t *testing.T) {
			golden := "install_" + template.Name
			root := t.TempDir()
			t.Chdir(root)
			options := installOptions(template.Name, root)
			options.UseInterfaces = true
			_, err := Install(options)
			require.NoError(t, err)
			project := filepath.Join(root, "My App")
			assert.Equal(t, project, options.ProjectDir)
			compareSnapshot(t, golden, manifest(t, project))
		})
	}
}

func TestInstallWithWakeOmitsLegacyTaskfile(t *testing.T) {
	t.Setenv(features.WakeEnv, "1")
	pinDevBuild(t)
	root := t.TempDir()
	t.Chdir(root)
	options := installOptions("vanilla", ".")
	options.TemplateFromDefaults, options.UseInterfacesFromDefaults = true, true
	_, err := Install(options)
	require.NoError(t, err)
	assert.NoFileExists(t, filepath.Join(root, "My App", "Taskfile.yml"))
}

func TestInstallErrors(t *testing.T) {
	pinDevBuild(t)
	root := t.TempDir()
	t.Chdir(root)

	require.NoError(t, os.MkdirAll(filepath.Join(root, "My App"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "My App", "keep"), nil, 0o644))
	install := func(options *flags.Init) error {
		_, err := Install(options)
		return err
	}
	assert.ErrorContains(t, install(installOptions("vanilla", root)), "already exists and is not empty")

	// A broken local template.
	require.NoError(t, os.MkdirAll("broken", 0o755))
	assert.ErrorContains(t, install(installOptions("broken", t.TempDir())), "no template.yaml or template.json")

	// Neither built in, nor local, nor an acceptable remote URL.
	assert.ErrorContains(t, install(installOptions("-rejected", t.TempDir())), "must not start with '-'")
}

func TestLocalTemplateWithoutFrontend(t *testing.T) {
	unsetWake(t)
	pinDevBuild(t)
	source := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(source, "template.yaml"), []byte("name: x\nwailsVersion: 3\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(source, "info.txt.tmpl"), []byte("{{.Name}} {{.BinaryName}} {{.Publisher}} {{.OutputPath}} {{.Silent}} {{.Typescript}} {{.ProcessorArchitecture}} {{.RuntimeVersion}}"), 0o644))
	root := t.TempDir()
	t.Chdir(root)
	options := installOptions(source, root)
	_, err := Install(options)
	require.NoError(t, err)
	project := filepath.Join(root, "My App")
	data, err := os.ReadFile(filepath.Join(project, "info.txt"))
	require.NoError(t, err)
	assert.Equal(t, "My App my-app CN=Company My App.msix true false x64 latest", string(data))
	assert.NoFileExists(t, filepath.Join(project, "template.yaml"))
	assert.FileExists(t, filepath.Join(project, "Taskfile.yml"))
}

func TestGenerateTemplateOptions(t *testing.T) {
	unsetWake(t)
	assert.EqualError(t, GenerateTemplate(&BaseTemplate{}), "please provide a template name using the -name flag")
	dir := t.TempDir()
	err := GenerateTemplate(&BaseTemplate{Name: "t", Dir: dir, Frontend: filepath.Join(dir, "missing")})
	assert.ErrorContains(t, err, "failed to copy frontend")

	frontend := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(frontend, "index.html"), []byte("mine"), 0o644))
	require.NoError(t, GenerateTemplate(&BaseTemplate{Name: "u", Dir: dir, Frontend: frontend, Author: "A"}))
	data, err := os.ReadFile(filepath.Join(dir, "u", "frontend", "index.html"))
	require.NoError(t, err)
	assert.Equal(t, "mine", string(data))
	meta, err := os.ReadFile(filepath.Join(dir, "u", "template.yaml"))
	require.NoError(t, err)
	compareSnapshot(t, "generated_template_yaml", strings.ReplaceAll(string(meta), "\r\n", "\n"))
}

func TestNormalizeBinaryName(t *testing.T) {
	for in, want := range map[string]string{
		"My App": "my-app", "  --A__b  ": "a-b", "é1": "1", "": "", "!!!": "", "a..b": "a-b",
		"a - b": "a-b",
	} {
		assert.Equal(t, want, NormalizeBinaryName(in), "%q", in)
	}
}

func TestParseTemplateErrors(t *testing.T) {
	for name, test := range map[string]struct {
		fs   fstest.MapFS
		want string
	}{
		"bad yaml":            {fstest.MapFS{"template.yaml": {Data: []byte("a: [")}}, "error parsing template.yaml"},
		"bad json":            {fstest.MapFS{"template.json": {Data: []byte("{")}}, "error parsing template.json"},
		"unreadable yaml dir": {fstest.MapFS{"template.yaml/x": {}}, "error reading template.yaml"},
	} {
		_, err := parseTemplate(test.fs, "")
		assert.ErrorContains(t, err, test.want, name)
	}
}

func TestSplitAndCloneRejects(t *testing.T) {
	url, tag := splitTemplateURI("repo@")
	assert.Equal(t, []string{"repo@", ""}, []string{url, tag})
	t.Setenv("TMPDIR", t.TempDir())
	_, err := gitclone("-x")
	assert.Error(t, err)
	_, err = getRemoteTemplate("-x")
	assert.Error(t, err)
	missing, err := getInternalTemplate("nope")
	assert.NoError(t, err)
	assert.Nil(t, missing)
	local, err := getLocalTemplate(filepath.Join(t.TempDir(), "nope"))
	assert.NoError(t, err)
	assert.Nil(t, local)
}

func TestGoModTidyFailure(t *testing.T) {
	dir := t.TempDir()
	// An invalid go.mod stops the go tool searching parent directories.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("not a go.mod\n"), 0o644))
	assert.ErrorContains(t, goModTidy(dir), "failed to run go mod tidy")
}
