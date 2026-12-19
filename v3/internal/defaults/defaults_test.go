package defaults

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func isolate(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	return dir
}

func TestDefaultValues(t *testing.T) {
	data, err := yaml.Marshal(Default())
	require.NoError(t, err)
	assert.Equal(t, `author:
    name: ""
    company: ""
project:
    productIdentifierPrefix: com.example
    defaultTemplate: vanilla
    copyrightTemplate: © {year}, {company}
    descriptionTemplate: A {name} application
    defaultVersion: 0.1.0
    useInterfaces: true
`, strings.ReplaceAll(string(data), "\r\n", "\n"))
}

func TestConfigPaths(t *testing.T) {
	dir := isolate(t)
	got, err := GetDefaultsPath()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "wails", "defaults.yaml"), got)

	t.Setenv("XDG_CONFIG_HOME", "")
	got, err = GetConfigDir()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, ".config", "wails"), got)
}

func TestConfigPathsWithoutHome(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Setenv("home", "")
	if _, err := os.UserHomeDir(); err == nil {
		t.Skip("home directory still resolvable")
	}
	_, err := GetConfigDir()
	assert.Error(t, err)
	_, err = GetDefaultsPath()
	assert.Error(t, err)
	got, err := Load()
	assert.Error(t, err)
	assert.Equal(t, Default(), got)
	assert.Error(t, Save(Default()))
}

func TestSaveAndLoad(t *testing.T) {
	isolate(t)
	got, err := Load()
	require.NoError(t, err)
	assert.Equal(t, Default(), got)

	want := Default()
	want.Author = AuthorDefaults{Name: "n", Company: "c"}
	want.Signing.Darwin.TeamID = "T"
	want.Signing.Windows.Thumbprint = "W"
	want.Signing.Linux.SignRole = "L"
	require.NoError(t, Save(want))
	got, err = Load()
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestLoadPartialAndBroken(t *testing.T) {
	isolate(t)
	path, err := GetDefaultsPath()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))

	// Unspecified fields keep their defaults.
	require.NoError(t, os.WriteFile(path, []byte("author:\r\n  company: Acme\r\n"), 0o644))
	got, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "Acme", got.Author.Company)
	assert.Equal(t, "com.example", got.Project.ProductIdentifierPrefix)

	require.NoError(t, os.WriteFile(path, []byte("author: [\n"), 0o644))
	got, err = Load()
	assert.Error(t, err)
	assert.Equal(t, Default(), got)

	require.NoError(t, os.Remove(path))
	require.NoError(t, os.Mkdir(path, 0o755))
	_, err = Load()
	assert.Error(t, err)
	assert.Error(t, Save(Default()))
}

func TestSaveUnderRegularFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "f")
	require.NoError(t, os.WriteFile(file, nil, 0o644))
	t.Setenv("XDG_CONFIG_HOME", file)
	assert.Error(t, Save(Default()))
}

func TestGenerators(t *testing.T) {
	year := strconv.Itoa(time.Now().Year())
	empty := &GlobalDefaults{}
	assert.Equal(t, "© "+year+", My Company", empty.GenerateCopyright())
	assert.Equal(t, "com.example.myapp2", empty.GenerateProductIdentifier("My App-2"))
	assert.Equal(t, "com.example.app", empty.GenerateProductIdentifier("é !"))
	assert.Equal(t, "A Demo application", empty.GenerateDescription("Demo"))
	assert.Equal(t, "0.1.0", empty.GetDefaultVersion())

	custom := &GlobalDefaults{
		Author: AuthorDefaults{Company: "Acme"},
		Project: ProjectDefaults{
			ProductIdentifierPrefix: "org.acme",
			CopyrightTemplate:       "{company} {company} {year}",
			DescriptionTemplate:     "{name}/{name}",
			DefaultVersion:          "2.0.0",
		},
	}
	assert.Equal(t, "Acme Acme "+year, custom.GenerateCopyright())
	assert.Equal(t, "org.acme.x", custom.GenerateProductIdentifier("X"))
	assert.Equal(t, "p/p", custom.GenerateDescription("p"))
	assert.Equal(t, "2.0.0", custom.GetDefaultVersion())
	// A replacement equal to its placeholder terminates. (A replacement that
	// merely contains the placeholder never terminates, so is not exercised.)
	assert.Equal(t, "{name}/{name}", custom.GenerateDescription("{name}"))
}

func TestTemplateSelection(t *testing.T) {
	for _, test := range []struct {
		framework, language, fallback, want string
	}{
		{"", "", "", "vanilla"},
		{"", "", "custom", "custom"},
		{"react", "", "custom", "react"},
		{"react", "TypeScript", "", "react"},
		{"react", "JavaScript", "", "react-js"},
		{"vue", "JavaScript", "", "vue-js"},
		{"svelte", "JavaScript", "", "svelte-js"},
		{"vanilla", "JavaScript", "", "vanilla-js"},
		{"ios", "JavaScript", "", "ios"},
		{"angular", "JavaScript", "custom", "custom"},
	} {
		d := &GlobalDefaults{Project: ProjectDefaults{Framework: test.framework, Language: test.language, DefaultTemplate: test.fallback}}
		assert.Equal(t, test.want, d.GetTemplateName(), "%+v", test)
	}
	assert.Equal(t, []string{"vanilla", "react", "vue", "svelte", "ios"}, Frameworks)
	assert.Equal(t, []string{"JavaScript", "TypeScript"}, Languages)
}
