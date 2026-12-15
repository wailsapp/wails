package commands

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func noteView(t *testing.T) {
	t.Helper()
	viewProject(t)
	require.NoError(t, os.WriteFile("views/notes.view.json", []byte("{}"), 0o644))
}

func TestEditAddCreatesTheModelAndSyncs(t *testing.T) {
	noteView(t)
	output, err := captureStdout(t, func() error { return EditAddProperty("notes.Title", "string") })
	require.NoError(t, err)
	assert.Contains(t, output, "notes.title at views/notes.go")
	_, err = captureStdout(t, func() error {
		return EditAddAction(&EditAddActionOptions{Trigger: "runs when the Save button is clicked"}, "notes.Save")
	})
	require.NoError(t, err)
	source, err := os.ReadFile("views/notes.go")
	require.NoError(t, err)
	assert.Contains(t, string(source), "// Save runs when the Save button is clicked.\nfunc (m *Notes) Save() error {")
	manifest, err := os.ReadFile("views/views.manifest.json")
	require.NoError(t, err)
	assert.Contains(t, string(manifest), `"notes.title"`)
	assert.Contains(t, string(manifest), `"notes.save"`)
}

func TestEditCodeRoundTrip(t *testing.T) {
	noteView(t)
	_, err := captureStdout(t, func() error { return EditAddAction(&EditAddActionOptions{}, "notes.Save") })
	require.NoError(t, err)
	output, err := captureStdout(t, func() error { return EditCodeGet("notes.save") })
	require.NoError(t, err)
	var method struct {
		File, Source, Hash string
		Line               int
	}
	require.NoError(t, json.Unmarshal([]byte(output), &method))
	assert.Equal(t, "views/notes.go", method.File)

	read, write, err := os.Pipe()
	require.NoError(t, err)
	_, err = write.WriteString(strings.Replace(method.Source, "return nil", "return m.Save()", 1))
	require.NoError(t, err)
	require.NoError(t, write.Close())
	stdin := os.Stdin
	os.Stdin = read
	defer func() { os.Stdin = stdin }()
	_, err = captureStdout(t, func() error { return EditCodeSet(&EditCodeSetOptions{Hash: method.Hash}, "notes.save") })
	require.NoError(t, err)
	source, err := os.ReadFile("views/notes.go")
	require.NoError(t, err)
	assert.Contains(t, string(source), "return m.Save()")
}

// asStdin feeds text to the command that runs next.
func asStdin(t *testing.T, text string) {
	t.Helper()
	read, write, err := os.Pipe()
	require.NoError(t, err)
	_, err = write.WriteString(text)
	require.NoError(t, err)
	require.NoError(t, write.Close())
	stdin := os.Stdin
	os.Stdin = read
	t.Cleanup(func() { os.Stdin = stdin })
}

func TestEditCodeSetAddsTheImportsTheMethodUses(t *testing.T) {
	noteView(t)
	_, err := captureStdout(t, func() error { return EditAddAction(&EditAddActionOptions{}, "notes.Save") })
	require.NoError(t, err)
	output, err := captureStdout(t, func() error { return EditCodeGet("notes.save") })
	require.NoError(t, err)
	var method struct{ Source, Hash string }
	require.NoError(t, json.Unmarshal([]byte(output), &method))
	asStdin(t, strings.Replace(method.Source, "return nil", "_, err := os.ReadFile(\"a\")\nreturn err", 1))
	_, err = captureStdout(t, func() error { return EditCodeSet(&EditCodeSetOptions{Hash: method.Hash}, "notes.save") })
	require.NoError(t, err)
	source, err := os.ReadFile("views/notes.go")
	require.NoError(t, err)
	assert.Contains(t, string(source), "\"os\"")
}

func TestEditCodeFileOpensABrokenFileAndSavesIt(t *testing.T) {
	noteView(t)
	_, err := captureStdout(t, func() error { return EditAddAction(&EditAddActionOptions{}, "notes.Save") })
	require.NoError(t, err)
	output, err := captureStdout(t, func() error { return EditCodeGetFile("notes.save") })
	require.NoError(t, err)
	var file struct {
		File, Source, Hash, Problem string
		Line                        int
	}
	require.NoError(t, json.Unmarshal([]byte(output), &file))
	assert.Equal(t, "views/notes.go", file.File)
	assert.Greater(t, file.Line, 1)

	asStdin(t, strings.TrimRight(file.Source, "}\n"))
	output, err = captureStdout(t, func() error { return EditCodeSetFile(&EditCodeSetFileOptions{Hash: file.Hash}, "notes") })
	require.NoError(t, err, "text that does not parse is still saved")
	require.NoError(t, json.Unmarshal([]byte(output), &file))
	assert.Contains(t, file.Problem, "views/notes.go:")

	_, err = captureStdout(t, func() error { return EditCodeGet("notes.save") })
	assert.Error(t, err, "one method cannot be read from a file that does not parse")
	output, err = captureStdout(t, func() error { return EditCodeGetFile("notes") })
	require.NoError(t, err, "the whole file can")
	assert.Contains(t, output, "problem")

	_, err = captureStdout(t, func() error { return EditCodeGetFile("../../outside.go") })
	assert.Error(t, err)
}

func TestEditRemove(t *testing.T) {
	noteView(t)
	_, err := captureStdout(t, func() error { return EditAddProperty("notes.Title", "string") })
	require.NoError(t, err)
	_, err = captureStdout(t, func() error { return EditAddAction(&EditAddActionOptions{}, "notes.Save") })
	require.NoError(t, err)
	_, err = captureStdout(t, func() error { return EditRemoveProperty(&EditRemovePropertyOptions{Type: "string"}, "notes.Title") })
	require.NoError(t, err)
	_, err = captureStdout(t, func() error { return EditRemoveAction("notes.save") })
	require.NoError(t, err)
	manifest, err := os.ReadFile("views/views.manifest.json")
	require.NoError(t, err)
	assert.NotContains(t, string(manifest), "notes.")
	_, err = captureStdout(t, func() error { return EditRemoveProperty(&EditRemovePropertyOptions{}, "notes.Title") })
	code, ok := ApplicationExitCode(err)
	assert.True(t, ok)
	assert.Equal(t, 1, code)
}

func TestEditCodeRefusalIsAnExitNotAReport(t *testing.T) {
	noteView(t)
	_, err := captureStdout(t, func() error { return EditCodeGet("notes.missing") })
	code, ok := ApplicationExitCode(err)
	assert.True(t, ok)
	assert.Equal(t, 1, code)
}

func TestMCPViewCodeTools(t *testing.T) {
	noteView(t)
	root, err := os.Getwd()
	require.NoError(t, err)
	server := &mcpServer{root: root, token: "secret"}
	auth := mcpAuthInput{Token: "secret"}

	_, _, err = server.viewAddAction(t.Context(), nil, mcpViewAddActionInput{Name: "notes.Save"})
	assert.Error(t, err, "writes need the token")

	_, added, err := server.viewAddProperty(t.Context(), nil, mcpViewAddPropertyInput{mcpAuthInput: auth, Name: "notes.Title", Type: "string"})
	require.NoError(t, err)
	assert.Equal(t, "views/notes.go", added["file"])
	_, _, err = server.viewAddAction(t.Context(), nil, mcpViewAddActionInput{mcpAuthInput: auth, Name: "notes.Save", Trigger: "runs on save"})
	require.NoError(t, err)

	_, method, err := server.viewMethodRead(t.Context(), nil, mcpViewMethodInput{Name: "notes.save"})
	require.NoError(t, err)
	assert.Equal(t, "views/notes.go", method["file"])
	source := strings.Replace(method["source"].(string), "return nil", "m.Title.Set(\"saved\")\n\treturn nil", 1)
	_, _, err = server.viewMethodWrite(t.Context(), nil, mcpViewMethodWriteInput{mcpAuthInput: auth, Name: "notes.save", Source: source, Hash: "stale"})
	assert.ErrorContains(t, err, "changed since it was read")
	_, _, err = server.viewMethodWrite(t.Context(), nil, mcpViewMethodWriteInput{mcpAuthInput: auth, Name: "notes.save", Source: source, Hash: method["hash"].(string)})
	require.NoError(t, err)
	data, err := os.ReadFile("views/notes.go")
	require.NoError(t, err)
	assert.Contains(t, string(data), `m.Title.Set("saved")`)

	_, method, err = server.viewMethodRead(t.Context(), nil, mcpViewMethodInput{Name: "notes.save"})
	require.NoError(t, err)
	source = strings.Replace(method["source"].(string), "return nil", "_, err := os.ReadFile(\"a\")\n\treturn err", 1)
	_, _, err = server.viewMethodWrite(t.Context(), nil, mcpViewMethodWriteInput{mcpAuthInput: auth, Name: "notes.save", Source: source, Hash: method["hash"].(string)})
	require.NoError(t, err)
	data, err = os.ReadFile("views/notes.go")
	require.NoError(t, err)
	assert.Contains(t, string(data), "\"os\"", "the MCP write gets imports too")

	_, file, err := server.viewFileRead(t.Context(), nil, mcpViewGoFileInput{File: "notes"})
	require.NoError(t, err)
	assert.Equal(t, "views/notes.go", file["file"])
	_, _, err = server.viewFileWrite(t.Context(), nil, mcpViewGoFileWriteInput{File: "notes", Source: "package views\n", Hash: file["hash"].(string)})
	assert.Error(t, err, "writes need the token")
	broken := strings.TrimRight(file["source"].(string), "}\n")
	_, saved, err := server.viewFileWrite(t.Context(), nil, mcpViewGoFileWriteInput{mcpAuthInput: auth, File: "notes", Source: broken, Hash: file["hash"].(string)})
	require.NoError(t, err)
	assert.Contains(t, saved["problem"], "views/notes.go:")
	_, _, err = server.viewFileWrite(t.Context(), nil, mcpViewGoFileWriteInput{mcpAuthInput: auth, File: "../outside.go", Source: "package x\n", Hash: "any"})
	assert.Error(t, err)
	_, _, err = server.viewFileWrite(t.Context(), nil, mcpViewGoFileWriteInput{mcpAuthInput: auth, File: "notes", Source: file["source"].(string), Hash: saved["hash"].(string)})
	require.NoError(t, err)

	_, _, err = server.viewRemoveProperty(t.Context(), nil, mcpViewRemoveInput{Name: "notes.Title"})
	assert.Error(t, err, "writes need the token")
	_, _, err = server.viewRemoveProperty(t.Context(), nil, mcpViewRemoveInput{mcpAuthInput: auth, Name: "notes.Title"})
	assert.ErrorContains(t, err, "uses Title", "Save still sets it")
	_, _, err = server.viewRemoveAction(t.Context(), nil, mcpViewRemoveInput{mcpAuthInput: auth, Name: "notes.Save"})
	assert.ErrorContains(t, err, "kept", "Save has been written")
}
