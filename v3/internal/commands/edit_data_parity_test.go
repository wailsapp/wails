package commands

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// dataToolCommand is what wails3 edit data takes for a wails_data_* tool: the tool's
// keys it gives as arguments, in order, and its flags, from which each flag's key is
// its name in camel case unless keys says otherwise. A flag keyed "" is one only the
// command has, for what a tool does another way.
type dataToolCommand struct {
	command string
	args    []string
	options any
	keys    map[string]string
}

// dataToolCommands are every wails_data_* tool, with its command.
var dataToolCommands = map[string]dataToolCommand{
	"wails_data_list":            {command: "list"},
	"wails_data_read":            {command: "show", args: []string{"object"}},
	"wails_data_new":             {command: "new", args: []string{"object"}, options: EditDataNewOptions{}},
	"wails_data_add_link":        {command: "link", args: []string{"from", "to"}, options: EditDataLinkOptions{}},
	"wails_data_add_field":       {command: "add-field", args: []string{"object", "field"}, options: EditDataAddFieldOptions{}},
	"wails_data_rename_field":    {command: "rename-field", args: []string{"object", "field", "name"}},
	"wails_data_remove_field":    {command: "remove-field", args: []string{"object", "field"}, options: EditDataRemoveFieldOptions{}},
	"wails_data_scaffold":        {command: "scaffold", args: []string{"object"}, options: EditDataScaffoldOptions{}},
	"wails_data_add_hook":        {command: "hook", args: []string{"object", "hook"}},
	"wails_data_set_field":       {command: "set-field", args: []string{"object", "field"}, options: EditDataSetFieldOptions{}, keys: map[string]string{"no-label": "label", "optional": "required", "not-unique": "unique"}},
	"wails_data_set_object":      {command: "set-object", args: []string{"object"}, options: EditDataSetObjectOptions{}, keys: map[string]string{"no-locale": "locale"}},
	"wails_data_set_computed":    {command: "computed", args: []string{"object", "name", "expr"}, options: EditDataComputedOptions{}, keys: map[string]string{"no-label": "label"}},
	"wails_data_rename_computed": {command: "rename-computed", args: []string{"object", "computed", "name"}},
	"wails_data_remove_computed": {command: "remove-computed", args: []string{"object", "name"}, options: EditDataRemoveComputedOptions{}},
	// --suggest is wails_data_suggest_samples.
	"wails_data_set_samples":     {command: "samples", args: []string{"object", "samples"}, options: EditDataSamplesOptions{}, keys: map[string]string{"no-seed": "seed", "suggest": ""}},
	"wails_data_suggest_samples": {command: "samples --suggest", args: []string{"count", "object"}, options: EditDataSamplesOptions{}, keys: map[string]string{"no-seed": "seed", "suggest": "count"}},
	"wails_data_set_rule":        {command: "rule", args: []string{"object", "rule"}},
	"wails_data_remove_rule":     {command: "remove-rule", args: []string{"object", "name"}},
	"wails_data_set_schedule":    {command: "schedule", args: []string{"object", "schedule"}},
	"wails_data_remove_schedule": {command: "remove-schedule", args: []string{"object", "id"}},
	"wails_data_preview":         {command: "preview", args: []string{"object"}, options: EditDataPreviewOptions{}},
	"wails_data_simulate":        {command: "simulate", args: []string{"object"}, options: EditDataSimulateOptions{}},
	"wails_data_suggest":         {command: "suggest", args: []string{"object"}},
	// --out writes a file, where the tool gives the text.
	"wails_data_export_csv": {command: "export-csv", args: []string{"object"}, options: EditDataExportCSVOptions{}, keys: map[string]string{"out": ""}},
	"wails_data_import_csv": {command: "import-csv", args: []string{"object", "csv"}, options: EditDataImportCSVOptions{}},
}

// camel is a flag's name as a tool's key: on-update is onUpdate.
func camel(flag string) string {
	parts := strings.Split(flag, "-")
	for i := 1; i < len(parts); i++ {
		parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
	}
	return strings.Join(parts, "")
}

// Each wails_data_* tool takes what its command takes, no more and no less: every key
// of its schema is an argument or a flag of the command, besides the project's path
// and a change's token, and every flag is a key of the tool's, or says why not. A tool
// that changes the project needs the token, and one that only reads does not.
func TestEachDataToolTakesWhatItsCommandTakes(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	serverSide, clientSide := mcp.NewInMemoryTransports()
	serving, err := (&mcpServer{root: t.TempDir(), token: "secret"}).protocolServer().Connect(t.Context(), serverSide, nil)
	require.NoError(t, err)
	defer serving.Close()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), clientSide, nil)
	require.NoError(t, err)
	defer client.Close()
	tools, err := client.ListTools(t.Context(), nil)
	require.NoError(t, err)
	seen := 0
	for _, tool := range tools.Tools {
		if !strings.HasPrefix(tool.Name, "wails_data_") {
			continue
		}
		seen++
		command, known := dataToolCommands[tool.Name]
		require.True(t, known, "%s has no command listed beside it here", tool.Name)
		schema, err := json.Marshal(tool.InputSchema)
		require.NoError(t, err)
		var shape struct {
			Required   []string                   `json:"required"`
			Properties map[string]json.RawMessage `json:"properties"`
		}
		require.NoError(t, json.Unmarshal(schema, &shape))
		want := []string{"path"}
		if !tool.Annotations.ReadOnlyHint {
			want = append(want, "token")
		}
		want = append(want, command.args...)
		if command.options != nil {
			options := reflect.TypeOf(command.options)
			for i := range options.NumField() {
				flag := options.Field(i).Tag.Get("name")
				key, renamed := command.keys[flag]
				if !renamed {
					key = camel(flag)
				}
				if key == "" {
					continue
				}
				require.Contains(t, shape.Properties, key, "wails3 edit data %s --%s is not a key of %s", command.command, flag, tool.Name)
				if !slices.Contains(want, key) {
					want = append(want, key)
				}
			}
		}
		var have []string
		for key := range shape.Properties {
			have = append(have, key)
		}
		require.ElementsMatch(t, want, have, "%s takes other keys than wails3 edit data %s", tool.Name, command.command)
		require.Equal(t, !tool.Annotations.ReadOnlyHint, slices.Contains(shape.Required, "token"), "%s and its token", tool.Name)
		for _, arg := range command.args {
			require.Contains(t, shape.Required, arg, "wails3 edit data %s needs %s, and %s does not", command.command, arg, tool.Name)
		}
	}
	require.Equal(t, len(dataToolCommands), seen, "a tool listed here is not served")
}

// The first data tools and the schedule tools write what their commands write: two
// projects given the same changes, one through the tools and one through the CLI,
// hold the same bytes after every step.
func TestTheFirstDataToolsWriteWhatTheirCommandsWrite(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	inProcessDataLogic(t)
	server, agent := dataMCPProject(t)
	_, cli := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	working, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(working) })
	steps := []struct {
		name  string
		agent func() error
		cli   func() error
	}{
		{"new", func() error {
			_, _, err := server.dataNew(ctx, nil, mcpDataNewInput{mcpAuthInput: auth, Object: "visit", Fields: "patient!,starts:time,notes:text"})
			return err
		}, func() error {
			return EditDataNew(&EditDataNewOptions{Fields: "patient!,starts:time,notes:text"}, "visit")
		}},
		{"add field", func() error {
			_, _, err := server.dataAddField(ctx, nil, mcpDataAddFieldInput{mcpAuthInput: auth, Object: "visit", Field: "room:int", Required: true})
			return err
		}, func() error { return EditDataAddField(&EditDataAddFieldOptions{Required: true}, "visit", "room:int") }},
		{"rename field", func() error {
			_, _, err := server.dataRenameField(ctx, nil, mcpDataRenameFieldInput{mcpAuthInput: auth, Object: "visit", Field: "notes", Name: "remarks"})
			return err
		}, func() error { return EditDataRenameField("visit", "notes", "remarks") }},
		{"remove field", func() error {
			_, _, err := server.dataRemoveField(ctx, nil, mcpDataRemoveFieldInput{mcpAuthInput: auth, Object: "visit", Field: "remarks"})
			return err
		}, func() error { return EditDataRemoveField(&EditDataRemoveFieldOptions{}, "visit", "remarks") }},
		{"scaffold", func() error {
			_, _, err := server.dataScaffold(ctx, nil, mcpDataScaffoldInput{mcpAuthInput: auth, Object: "visit", View: "visits"})
			return err
		}, func() error { return EditDataScaffold(&EditDataScaffoldOptions{View: "visits"}, "visit") }},
		{"hook", func() error {
			_, _, err := server.dataAddHook(ctx, nil, mcpDataHookInput{mcpAuthInput: auth, Object: "visit", Hook: "BeforeSave"})
			return err
		}, func() error { return EditDataHook("visit", "BeforeSave") }},
		{"schedule", func() error {
			_, _, err := server.dataSetSchedule(ctx, nil, mcpDataScheduleInput{mcpAuthInput: auth, Object: "visit", Schedule: mcpDataSchedule{Name: "Morning list", At: "08:00",
				Actions: []any{map[string]any{"type": "log", "params": map[string]any{"message": "Good morning"}}}}})
			return err
		}, func() error {
			return EditDataSchedule("visit", `{"name": "Morning list", "at": "08:00", "actions": [{"type": "log", "params": {"message": "Good morning"}}]}`)
		}},
		{"schedule removed", func() error {
			_, _, err := server.dataRemoveSchedule(ctx, nil, mcpDataScheduleIDInput{mcpAuthInput: auth, Object: "visit", ID: "morning-list"})
			return err
		}, func() error { return EditDataRemoveSchedule("visit", "morning-list") }},
	}
	for _, step := range steps {
		require.NoError(t, step.agent(), step.name)
		require.NoError(t, os.Chdir(cli))
		err := step.cli()
		require.NoError(t, os.Chdir(working))
		require.NoError(t, err, step.name)
		require.Equal(t, viewFiles(t, cli), viewFiles(t, agent), "after %s, the tool and the CLI wrote different files", step.name)
	}
	object, err := viewgen.LoadObject(agent+"/"+viewsDirectory, "visit")
	require.NoError(t, err)
	require.Empty(t, object.Schedules)
	require.Len(t, object.Fields, 4, "ID, patient, starts and room")
}
