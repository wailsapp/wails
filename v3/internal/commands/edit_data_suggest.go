package commands

import (
	"context"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// wails3 edit data suggest, and wails_data_suggest, give what Constructor's Data tab
// offers under its New object line: the fields a new object of a name usually has,
// shaped by the project's other objects, with the settings each would get. For an
// object there is, they give the computed values its fields and related records suggest, as the Data tab
// lists them under its computed values. Nothing is written: the fields go to wails3
// edit data new, the settings to set-field, and a computed value to computed.

// suggestion is what suggest answers.
type suggestion struct {
	Object string                   `json:"object"`
	Fields []viewgen.SuggestedField `json:"fields"`
	// Line is the fields as wails3 edit data new --fields and wails_data_new read
	// them.
	Line string `json:"line"`
	// Words is the suggestion as the Data tab shows it to a person.
	Words string `json:"words"`
	// Computed, for an object there is, are the computed values its fields, and the
	// records that refer to it and it refers to, suggest.
	Computed []viewgen.ComputedPreset `json:"computed,omitempty"`
}

func suggestFor(views, name string) (suggestion, error) {
	objects, err := viewgen.Objects(views)
	if err != nil {
		return suggestion{}, err
	}
	fields := viewgen.SuggestFields(name, objects)
	made := suggestion{Object: name, Fields: append([]viewgen.SuggestedField{}, fields...), Line: viewgen.SuggestedLine(fields), Words: viewgen.SuggestedWords(fields)}
	if object, err := viewgen.LoadObject(views, name); err == nil {
		made.Computed = viewgen.ComputedPresetsIn(object, objects)
	}
	return made, nil
}

// EditDataSuggest prints what a new object named name usually has, as JSON.
func EditDataSuggest(name string) error {
	return editCodeCommand(func() error {
		suggested, err := suggestFor(viewsDirectory, name)
		if err != nil {
			return err
		}
		return printJSON(suggested.answer())
	})
}

type mcpDataSuggestInput struct {
	Path   string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string `json:"object" jsonschema:"The name of the object to make, such as member or bookings"`
}

func (s *mcpServer) addDataSuggestTool(server *mcp.Server, readOnly *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_suggest", Description: "Suggest the fields a new data object of a name usually has, as Constructor's Data tab does: a member has a name, an email and when they joined, and a booking beside members and classes holds a member and a class, with a status of Booked, Waitlisted or Cancelled. Nothing is written. Give line to wails_data_new's fields, then each field's settings to wails_data_set_field. A field's holds names the object whose record it holds: give it to wails_data_set_field as references. A name it knows nothing of, or one an object has, suggests no fields. For an object there is, computed lists the computed values its fields and related records suggest, such as the total of a quantity and a price, the days until a due date, a class's places left from its bookings, a product's stock on hand from its movements In and Out, or an invoice's amount still owed, each with a name, a label and the expr to give wails_data_set_computed.", Annotations: readOnly}, s.dataSuggest)
}

func (s *mcpServer) dataSuggest(_ context.Context, _ *mcp.CallToolRequest, in mcpDataSuggestInput) (*mcp.CallToolResult, map[string]any, error) {
	root, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	suggested, err := suggestFor(filepath.Join(root, viewsDirectory), in.Object)
	if err != nil {
		return nil, nil, err
	}
	return nil, suggested.answer(), nil
}

// answer is a suggestion as the command prints it and the tool returns it: each field
// as wails_data_new and wails_data_set_field take it.
func (s suggestion) answer() map[string]any {
	fields := make([]map[string]any, len(s.Fields))
	for i, field := range s.Fields {
		entry := map[string]any{"name": field.Spec.Name, "type": field.Spec.Type, "required": field.Spec.Required}
		if !field.Settings.Empty() {
			entry["settings"] = field.Settings
		}
		if field.Link != "" {
			entry["holds"] = field.Link + dataobject.Extension
		}
		fields[i] = entry
	}
	answer := map[string]any{"object": s.Object, "fields": fields, "line": s.Line, "words": s.Words}
	if len(s.Computed) > 0 {
		answer["computed"] = s.Computed
	}
	return answer
}
