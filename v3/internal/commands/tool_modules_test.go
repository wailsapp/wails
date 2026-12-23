package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A toolkit command run in a project has to leave go.mod and go.sum as they were, with
// the project's relative replace lines still choosing the toolkit.
func TestToolkitCommandsLeaveTheProjectsModulesAlone(t *testing.T) {
	root := t.TempDir()
	write := func(path, text string) {
		t.Helper()
		path = filepath.Join(root, filepath.FromSlash(path))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	}
	write("toolkit/go.mod", "module example.com/toolkit\n\ngo 1.24\n")
	write("toolkit/tool/main.go", "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"from the toolkit\") }\n")
	const modules = "module example.com/app\n\ngo 1.24\n\nrequire example.com/toolkit v0.0.0\n\nreplace example.com/toolkit => ../toolkit\n"
	const sums = "example.com/kept v1.0.0 h1:abc=\n"
	write("app/go.mod", modules)
	write("app/go.sum", sums)
	project := filepath.Join(root, "app")

	flags, err := toolModuleFlags(project)
	require.NoError(t, err)
	command := exec.Command("go", append(append([]string{"run"}, flags...), "example.com/toolkit/tool")...)
	command.Dir = project
	command.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")
	output, err := command.CombinedOutput()
	require.NoError(t, err, string(output))
	assert.Contains(t, string(output), "from the toolkit")

	for name, want := range map[string]string{"go.mod": modules, "go.sum": sums} {
		got, err := os.ReadFile(filepath.Join(project, name))
		require.NoError(t, err)
		assert.Equal(t, want, string(got), name)
	}
}

func TestToolModuleSumsKeepWhatWasFetched(t *testing.T) {
	project := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(project, "go.mod"), []byte("module example.com/app\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(project, "go.sum"), []byte("b v1 h1:b=\n"), 0o644))
	_, err := toolModuleFlags(project)
	require.NoError(t, err)
	sum := filepath.Join(project, filepath.FromSlash(toolModules), "tool.sum")
	require.NoError(t, os.WriteFile(sum, []byte("a v1 h1:a=\nb v1 h1:b=\n"), 0o644))
	_, err = toolModuleFlags(project)
	require.NoError(t, err)
	got, err := os.ReadFile(sum)
	require.NoError(t, err)
	assert.Equal(t, "a v1 h1:a=\nb v1 h1:b=\n", string(got))
}

func TestAToolkitCommandsErrorsAreNotLostInGosOwnOutput(t *testing.T) {
	for line, noise := range map[string]bool{
		"go: downloading modernc.org/sqlite v1.44.3":                   true,
		"# github.com/wailsapp/wails/v3/pkg/fluidui":                   true,
		"ld: warning: object file was built for newer 'macOS' version": true,
		"exit status 1": true,
		"views/main.view.json: no component stat-tiles": false,
		"go: go.mod requires go >= 1.27":                false,
	} {
		if toolNoise(line) != noise {
			t.Errorf("%q: want %v", line, noise)
		}
	}
}

func TestThePlaceholderCommentIsNotShownToAnyone(t *testing.T) {
	if got := writtenComments(true, "This is a comment"); got != "" {
		t.Fatalf("got %q", got)
	}
	if got := writtenComments(true, "A real note"); got != "A real note" {
		t.Fatalf("got %q", got)
	}
}
