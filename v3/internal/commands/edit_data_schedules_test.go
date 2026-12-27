package commands

import (
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// An agent adds a schedule through wails3 mcp, is refused one at a loose time with
// the time it meant and nothing written, and takes it out again.
func TestScheduleTools(t *testing.T) {
	inProcessDataLogic(t)
	_, root := dataMCPProject(t)
	_, err := newObject(root, "appointment", []viewgen.FieldSpec{{Name: "Patient", Type: "string"}, {Name: "StartsAt", Type: "time"}})
	require.NoError(t, err)
	serverSide, clientSide := mcp.NewInMemoryTransports()
	serving, err := (&mcpServer{root: root, token: "secret"}).protocolServer().Connect(t.Context(), serverSide, nil)
	require.NoError(t, err)
	defer serving.Close()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), clientSide, nil)
	require.NoError(t, err)
	defer client.Close()
	call := func(name string, args map[string]any) *mcp.CallToolResult {
		result, err := client.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
		require.NoError(t, err)
		return result
	}
	reminder := map[string]any{"name": "Remind the day before", "at": "08:00", "where": "days(now.date, starts_at) = 1", "show": "patient, time(starts_at)",
		"actions": []any{map[string]any{"type": "notification.send", "params": map[string]any{"title": "Reminders", "body": "${event.counted} tomorrow: ${event.list}"}}}}
	set := call("wails_data_set_schedule", map[string]any{"token": "secret", "object": "appointment", "schedule": reminder})
	require.False(t, set.IsError, "%v", mcpText(set))
	object, err := viewgen.LoadObject(filepath.Join(root, viewsDirectory), "appointment")
	require.NoError(t, err)
	require.Len(t, object.Schedules, 1)
	require.Equal(t, "remind-the-day-before", object.Schedules[0].ID)
	require.JSONEq(t, `"08:00"`, string(object.Schedules[0].At))
	// A field only the schedule reads is not removed, and the refusal says a schedule
	// may be what uses it.
	err = removeFieldLogic(root, "appointment", "StartsAt")
	require.ErrorContains(t, err, "a computed value, a rule or a schedule uses StartsAt")

	before := viewFiles(t, root)
	reminder["id"], reminder["at"] = "remind-the-day-before", "8am"
	loose := call("wails_data_set_schedule", map[string]any{"token": "secret", "object": "appointment", "schedule": reminder})
	require.True(t, loose.IsError, "a loose time is refused")
	require.Contains(t, mcpText(loose), `"8am" is not a 24-hour time of day; use "08:00"`)
	require.Equal(t, before, viewFiles(t, root), "nothing is written for a refused schedule")
	require.True(t, call("wails_data_set_schedule", map[string]any{"token": "wrong", "object": "appointment", "schedule": reminder}).IsError, "a wrong token is refused")

	removed := call("wails_data_remove_schedule", map[string]any{"token": "secret", "object": "appointment", "id": "remind-the-day-before"})
	require.False(t, removed.IsError, "%v", mcpText(removed))
	object, err = viewgen.LoadObject(filepath.Join(root, viewsDirectory), "appointment")
	require.NoError(t, err)
	require.Empty(t, object.Schedules)
}
