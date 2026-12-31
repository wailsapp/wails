package manifest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var snapshotProject = Project{Name: "demo", ProductName: "Demo", Identifier: "com.example.demo", Version: "1.2.3", BinaryName: "demo"}

func readText(t *testing.T, filename string) string {
	t.Helper()
	data, err := os.ReadFile(filename)
	require.NoError(t, err)
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

func errorLine(root, name string, err error) string {
	message := "<nil>"
	if err != nil {
		message = filepath.ToSlash(strings.ReplaceAll(err.Error(), root, "$ROOT"))
	}
	return fmt.Sprintf("%s: %s\n", name, message)
}

func setupState(kind string, pureGo bool, targets ...ProfileTarget) SetupState {
	return SetupState{Kind: kind, PureGo: pureGo, Profile: Profile{Name: "setup", Targets: targets}}
}

func TestSetupWriteSnapshot(t *testing.T) {
	root := t.TempDir()
	initial := &InitialState{Project: snapshotProject, TypeScript: true}
	first := setupState("gui", true, ProfileTarget{Target: "linux/amd64", Formats: []string{"deb"}}, ProfileTarget{Target: "windows/amd64"})
	config, err := PreviewSetup(root, initial, first)
	require.NoError(t, err)
	assert.Equal(t, "gui", config.Project.Kind)
	assert.NoFileExists(t, filepath.Join(root, Filename), "preview writes nothing")
	require.NoError(t, WriteSetup(root, initial, first))
	path := filepath.Join(root, Filename)
	assertGolden(t, "setup-initial.yaml", readText(t, path))
	assert.ErrorContains(t, WriteSetup(root, initial, first), "already exists; setup will not replace it")

	require.NoError(t, os.Chmod(path, 0o600))
	info, err := os.Stat(path)
	require.NoError(t, err)
	mode := info.Mode().Perm()
	second := setupState("cli", false, ProfileTarget{Target: "linux/amd64", Sign: true})
	second.FrontendDisabled = true
	second.Signing = map[string]SigningPlatform{"linux": {Enabled: true, Identity: "me"}, "darwin": {}}
	require.NoError(t, WriteSetup(root, nil, second))
	assertGolden(t, "setup-updated.yaml", readText(t, path))
	info, err = os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, mode, info.Mode().Perm())
}

func TestSetupRejectionSnapshot(t *testing.T) {
	root := t.TempDir()
	initial := &InitialState{Project: snapshotProject}
	var out strings.Builder
	record := func(name string, initial *InitialState, state SetupState) {
		_, err := PreviewSetup(root, initial, state)
		out.WriteString(errorLine(root, name, err))
		out.WriteString(errorLine(root, name+" (write)", WriteSetup(root, initial, state)))
		require.Error(t, err, name)
		require.NoFileExists(t, filepath.Join(root, Filename))
	}
	record("no manifest", nil, setupState("gui", false))
	record("kind", initial, setupState("tui", false))
	other := setupState("gui", false)
	other.Profile.Name = "release"
	record("profile", initial, other)
	record("duplicate target", initial, setupState("gui", false, ProfileTarget{Target: "linux/amd64"}, ProfileTarget{Target: "linux/amd64"}))
	record("bad target", initial, setupState("gui", false, ProfileTarget{Target: "plan9/amd64"}))
	record("bad format", initial, setupState("gui", false, ProfileTarget{Target: "linux/amd64", Formats: []string{"msi"}}))
	assertGolden(t, "setup-rejections.txt", out.String())
}

func TestInitialStateAndSigningUpdateSnapshot(t *testing.T) {
	root := t.TempDir()
	var out strings.Builder
	out.WriteString(errorLine(root, "minimal invalid", WriteMinimal(root, Project{})))
	out.WriteString(errorLine(root, "initial invalid", WriteInitial(root, InitialState{})))
	out.WriteString(errorLine(root, "metadata invalid", UpdateProjectMetadata(root, Project{})))
	out.WriteString(errorLine(root, "metadata without manifest", UpdateProjectMetadata(root, snapshotProject)))
	out.WriteString(errorLine(root, "platform", UpdateSigningPlatform(root, "plan9", SigningPlatform{})))
	require.NoError(t, WriteMinimal(root, snapshotProject))
	path := filepath.Join(root, Filename)
	assert.Equal(t, string(Minimal(snapshotProject)), strings.ReplaceAll(readText(t, path), "\r\n", "\n"))

	renamed := snapshotProject
	renamed.Name, renamed.CompanyName, renamed.Description, renamed.Copyright, renamed.Comments = "renamed", "Co", "About", "(c)", "note"
	require.NoError(t, UpdateInitialState(root, InitialState{Project: renamed, Interfaces: true}))
	assertGolden(t, "update-initial-state.yaml", readText(t, path))
	require.NoError(t, UpdateProjectMetadata(root, snapshotProject))
	assertGolden(t, "update-metadata.yaml", readText(t, path))

	require.NoError(t, UpdateSigningPlatform(root, "darwin", SigningPlatform{Enabled: true, Identity: "Developer ID", Notarize: true, NotarizationCredential: "profile"}))
	assertGolden(t, "signing-added.yaml", readText(t, path))
	require.NoError(t, UpdateSigningPlatform(root, "darwin", SigningPlatform{}))
	assertGolden(t, "signing-removed.yaml", readText(t, path))
	// The timestamp server is not validated here.
	out.WriteString(errorLine(root, "unparseable timestamp server", UpdateSigningPlatform(root, "windows", SigningPlatform{Enabled: true, TimestampServer: "not a url"})))
	assertGolden(t, "update-errors.txt", out.String())
}

func TestMigrationDraftAndEjectRules(t *testing.T) {
	root := t.TempDir()
	document := NewDocument(snapshotProject)
	var out strings.Builder
	for _, output := range []string{Filename, "WAILS.YAML", EjectedFilename, ".", ".wails/x.yaml", "draft.txt", "../outside.yaml"} {
		out.WriteString(errorLine(root, output, WriteMigrationDraftAt(root, output, document, nil)))
	}
	require.NoError(t, WriteMigrationDraftAt(root, "drafts/a.yml", document, []string{"one\ntwo", "three"}))
	assert.True(t, strings.HasPrefix(readText(t, filepath.Join(root, "drafts/a.yml")), "# one\n# two\n# three\n\n"))
	require.NoError(t, WriteMigrationDraft(root, document))
	// The wrapped OS error names a random temporary file, so only the prefix is stable.
	err := WriteMigrationDraft(root, document)
	assert.ErrorIs(t, err, os.ErrExist)
	assert.ErrorContains(t, err, "already exists; refusing to overwrite it")

	out.WriteString(errorLine(root, "eject profile", Eject(root, "setup", "v3", false)))
	out.WriteString(errorLine(root, "eject without manifest", Eject(root, "", "v3", false)))
	require.NoError(t, WriteMinimal(root, snapshotProject))
	require.NoError(t, Eject(root, "", "v3.0.0", false))
	out.WriteString(errorLine(root, "eject again", Eject(root, "", "v3.0.0", false)))
	require.NoError(t, Eject(root, "", "v3.0.0", true))
	assertGolden(t, "draft-eject-errors.txt", out.String())
}

// A cgo build of a GUI on Linux or macOS must drop an inherited CGO_ENABLED=0,
// while other targets and application kinds keep it.
func TestSetupResetsDisabledCgoForNativeGUI(t *testing.T) {
	for _, tc := range []struct {
		kind, target string
		reset        bool
	}{
		{"gui", "linux/amd64", true},
		{"gui", "darwin/arm64", true},
		{"gui", "windows/amd64", false},
		{"cli", "linux/amd64", false},
	} {
		root := t.TempDir()
		source := string(Minimal(snapshotProject)) + "build:\n  environment:\n    CGO_ENABLED: \"0\"\n"
		if strings.Contains(string(Minimal(snapshotProject)), "\nbuild:\n") {
			source = strings.Replace(string(Minimal(snapshotProject)), "\nbuild:\n", "\nbuild:\n  environment:\n    CGO_ENABLED: \"0\"\n", 1)
		}
		require.NoError(t, os.WriteFile(filepath.Join(root, Filename), []byte(source), 0o644))
		config, err := PreviewSetup(root, nil, setupState(tc.kind, false, ProfileTarget{Target: tc.target}))
		require.NoError(t, err)
		_, kept := config.Build.Environment["CGO_ENABLED"]
		assert.Equal(t, !tc.reset, kept, "%s %s", tc.kind, tc.target)
	}
}
