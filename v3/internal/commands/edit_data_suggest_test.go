package commands

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// An agent is offered the fields the Data tab offers a person, and making the object
// from them through wails_data_new and wails_data_set_field writes what the Data tab
// writes.
func TestAnAgentIsSuggestedTheFieldsTheDataTabSuggests(t *testing.T) {
	inProcessDataLogic(t)
	server, root := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	_, err := newObject(root, "member", []viewgen.FieldSpec{{Name: "Name", Type: "string"}})
	require.NoError(t, err)

	_, answer, err := server.dataSuggest(ctx, nil, mcpDataSuggestInput{Object: "bookings"})
	require.NoError(t, err)
	views := filepath.Join(root, viewsDirectory)
	objects, err := viewgen.Objects(views)
	require.NoError(t, err)
	want := viewgen.SuggestFields("bookings", objects)
	require.Equal(t, viewgen.SuggestedLine(want), answer["line"])
	fields := answer["fields"].([]map[string]any)
	require.Equal(t, "Member", fields[0]["name"])
	require.Equal(t, "member.data.json", fields[0]["holds"])

	_, _, err = server.dataNew(ctx, nil, mcpDataNewInput{mcpAuthInput: auth, Object: "booking", Fields: answer["line"].(string)})
	require.NoError(t, err)
	for _, field := range fields {
		settings, given := field["settings"].(viewgen.FieldSettings)
		if !given {
			continue
		}
		_, err := viewgen.UpdateObject(views, "booking", func(object *dataobject.Object) error {
			return viewgen.ApplyFieldSettings(object, field["name"].(string), settings)
		})
		require.NoError(t, err, field["name"])
	}
	booking, err := viewgen.LoadObject(views, "booking")
	require.NoError(t, err)
	status, _ := booking.Field("status")
	require.Equal(t, []string{"Booked", "Waitlisted", "Cancelled"}, status.Choices)
	require.Equal(t, "Booked", status.Default)

	_, none, err := server.dataSuggest(ctx, nil, mcpDataSuggestInput{Object: "member"})
	require.NoError(t, err)
	require.Empty(t, none["fields"], "a name an object has suggests nothing")

	_, err = newObject(root, "line", []viewgen.FieldSpec{{Name: "Qty", Type: "int"}, {Name: "Price", Type: "float64"}})
	require.NoError(t, err)
	_, presets, err := server.dataSuggest(ctx, nil, mcpDataSuggestInput{Object: "line"})
	require.NoError(t, err)
	computed := presets["computed"].([]viewgen.ComputedPreset)
	require.Equal(t, "round(qty * price, 2)", computed[0].Expression, "an object there is gets its computed presets")
}

// wails_data_suggest is read-only and asks only for the name, and what an agent
// receives through the protocol goes unchanged to wails_data_new and
// wails_data_set_field.
func TestTheSuggestToolIsReadOnly(t *testing.T) {
	inProcessDataLogic(t)
	_, root := dataMCPProject(t)
	_, err := newObject(root, "member", []viewgen.FieldSpec{{Name: "Name", Type: "string"}})
	require.NoError(t, err)
	serverSide, clientSide := mcp.NewInMemoryTransports()
	serving, err := (&mcpServer{root: root, token: "secret"}).protocolServer().Connect(t.Context(), serverSide, nil)
	require.NoError(t, err)
	defer serving.Close()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), clientSide, nil)
	require.NoError(t, err)
	defer client.Close()
	tools, err := client.ListTools(t.Context(), nil)
	require.NoError(t, err)
	var tool *mcp.Tool
	for _, listed := range tools.Tools {
		if listed.Name == "wails_data_suggest" {
			tool = listed
		}
	}
	require.NotNil(t, tool, "wails3 mcp has no wails_data_suggest")
	require.True(t, tool.Annotations.ReadOnlyHint)
	schema, err := json.Marshal(tool.InputSchema)
	require.NoError(t, err)
	var shape struct {
		Required []string `json:"required"`
	}
	require.NoError(t, json.Unmarshal(schema, &shape))
	require.Equal(t, []string{"object"}, shape.Required)

	call := func(name string, args map[string]any) map[string]any {
		t.Helper()
		result, err := client.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
		require.NoError(t, err)
		require.False(t, result.IsError, "%s: %v", name, result.Content)
		answer, _ := json.Marshal(result.StructuredContent)
		var decoded map[string]any
		require.NoError(t, json.Unmarshal(answer, &decoded))
		return decoded
	}
	suggested := call("wails_data_suggest", map[string]any{"object": "bookings"})
	call("wails_data_new", map[string]any{"token": "secret", "object": "booking", "fields": suggested["line"]})
	for _, entry := range suggested["fields"].([]any) {
		field := entry.(map[string]any)
		settings, given := field["settings"].(map[string]any)
		if !given {
			continue
		}
		args := map[string]any{"token": "secret", "object": "booking", "field": field["name"]}
		for key, value := range settings {
			args[key] = value
		}
		call("wails_data_set_field", args)
	}
	booking, err := viewgen.LoadObject(filepath.Join(root, viewsDirectory), "booking")
	require.NoError(t, err)
	status, _ := booking.Field("status")
	require.Equal(t, []string{"Booked", "Waitlisted", "Cancelled"}, status.Choices)
	require.Equal(t, "Booked", status.Default)
	member, _ := booking.Field("member")
	require.NotNil(t, member, "the field that holds a member")
}
