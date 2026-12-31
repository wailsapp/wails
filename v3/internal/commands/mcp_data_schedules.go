package commands

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

type mcpDataSchedule struct {
	ID      string   `json:"id,omitempty" jsonschema:"The schedule's ID. One the object has is replaced; left out, the schedule is new and gets an ID from its name"`
	Name    string   `json:"name,omitempty" jsonschema:"What the schedule is for, in words"`
	At      any      `json:"at" jsonschema:"The time of day it runs, on a 24-hour clock, such as \"08:00\", or a list of them"`
	Every   string   `json:"every,omitempty" jsonschema:"day, the default, week or month"`
	On      any      `json:"on,omitempty" jsonschema:"A weekly schedule's weekday, such as \"monday\", or a monthly one's day of the month, 1 to 31 or \"last\""`
	CatchUp string   `json:"catchUp,omitempty" jsonschema:"week runs a weekly time the application was closed for on its next launch that week. A monthly schedule always catches up within its month"`
	Where   string   `json:"where,omitempty" jsonschema:"Which of the object's records it is about, as an expression over their fields and now, such as days(now.date, starts_at) = 1. Left out, the actions run once each time"`
	Order   []string `json:"order,omitempty" jsonschema:"The order of the records found, by field names, each with a leading - to reverse it"`
	Each    bool     `json:"each,omitempty" jsonschema:"Run the actions once for each record found, reading its fields as ${event.<field id>}; every record's creations are kept or none"`
	Show    string   `json:"show,omitempty" jsonschema:"How each record found is listed in ${event.list}: expressions joined by commas, such as patient, time(starts_at)"`
	Actions []any    `json:"actions" jsonschema:"What happens: notification.send, log and record.create, as a rule's actions. ${event.date} and ${event.at} read the day and time it runs for, and without each ${event.count}, ${event.counted} and ${event.list} what where found"`
}

type mcpDataScheduleInput struct {
	mcpAuthInput
	Path     string          `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object   string          `json:"object" jsonschema:"The data file's name, such as appointment"`
	Schedule mcpDataSchedule `json:"schedule"`
}

type mcpDataScheduleIDInput struct {
	mcpAuthInput
	Path   string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string `json:"object" jsonschema:"The data file's name, such as appointment"`
	ID     string `json:"id" jsonschema:"The schedule's ID"`
}

func (s *mcpServer) addDataScheduleTools(server *mcp.Server, changing *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_set_schedule", Description: "Add a schedule to a data object, or replace one by its ID: what happens at a time each day, week or month while the application is open, such as a reminder of tomorrow's appointments. A launch after its time runs it that day, once." + dataLogicHelp, Annotations: changing}, s.dataSetSchedule)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_remove_schedule", Description: "Take a schedule out of a data object, by its ID." + dataChangeHelp, Annotations: changing}, s.dataRemoveSchedule)
}

func (s *mcpServer) dataSetSchedule(_ context.Context, _ *mcp.CallToolRequest, in mcpDataScheduleInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		given := in.Schedule
		schedule := dataobject.Schedule{ID: given.ID, Name: given.Name, Every: given.Every, CatchUp: given.CatchUp, Where: given.Where, Order: given.Order, Each: given.Each, Show: given.Show}
		for _, value := range []struct {
			from any
			to   *json.RawMessage
			what string
		}{{given.At, &schedule.At, "at"}, {given.On, &schedule.On, "on"}} {
			if value.from == nil {
				continue
			}
			raw, err := json.Marshal(value.from)
			if err != nil {
				return viewgen.Change{}, fmt.Errorf("%s: %w", value.what, err)
			}
			*value.to = raw
		}
		for index, item := range given.Actions {
			raw, err := json.Marshal(item)
			if err != nil {
				return viewgen.Change{}, fmt.Errorf("action %d: %w", index+1, err)
			}
			schedule.Actions = append(schedule.Actions, raw)
		}
		return setSchedule(root, in.Object, schedule)
	})
}

func (s *mcpServer) dataRemoveSchedule(_ context.Context, _ *mcp.CallToolRequest, in mcpDataScheduleIDInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		return removeSchedule(root, in.Object, in.ID)
	})
}
