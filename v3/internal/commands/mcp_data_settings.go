package commands

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

const dataLogicHelp = " The change is checked first by the code the application runs, and nothing is written when it is refused: the error says why. The check runs in the project, so the first one compiles for a minute."

type mcpDataSetFieldInput struct {
	mcpAuthInput
	Path     string  `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object   string  `json:"object" jsonschema:"The data file's name, such as note"`
	Field    string  `json:"field" jsonschema:"The field's name or ID"`
	Label    *string `json:"label,omitempty" jsonschema:"The heading it has in a table and the label a form gives it. Empty shows its name"`
	Type     *string `json:"type,omitempty" jsonschema:"One of string, text, bool, int, float64, money, time, timeOfDay and []string. Records keep the values they have. money is an amount kept to its currency's minor unit and shown with its symbol; timeOfDay is HH:MM"`
	Currency *string `json:"currency,omitempty" jsonschema:"A money field's currency, as an ISO 4217 code such as GBP, EUR or JPY. Left out, a field that becomes money takes the project's currency, and GBP when it has none"`
	Key      bool    `json:"key,omitempty" jsonschema:"Make it the object's key, in place of the key now. A key is a string or an int"`
	Required *bool   `json:"required,omitempty" jsonschema:"Whether a form can be submitted without it"`

	Choices      *[]string `json:"choices,omitempty" jsonschema:"A string or text field's only values, in order. A select binds them as <rows>.choices.<field id>. An empty list takes them away"`
	Default      *string   `json:"default,omitempty" jsonschema:"What a new record starts with: now, today, or a value of the field's type such as 0 or Open. Empty takes it away"`
	OnUpdate     *string   `json:"onUpdate,omitempty" jsonschema:"now stamps a time, string or text field each time a record is saved again. Empty takes it away"`
	Unique       *bool     `json:"unique,omitempty" jsonschema:"Whether each record must hold a value no other record holds: true refuses a second record with the same value, false lets records share one"`
	Min          *float64  `json:"min,omitempty" jsonschema:"The lowest an int or float64 may be"`
	Max          *float64  `json:"max,omitempty" jsonschema:"The highest an int or float64 may be"`
	ExclusiveMin *float64  `json:"exclusiveMin,omitempty" jsonschema:"What an int or float64 must be more than"`
	ExclusiveMax *float64  `json:"exclusiveMax,omitempty" jsonschema:"What an int or float64 must be less than"`
	MaxLength    *int      `json:"maxLength,omitempty" jsonschema:"The most characters a string or text may hold"`
	References   *string   `json:"references,omitempty" jsonschema:"Make it point at a record of another object, by the object's data file name, such as customer. The field holds that record's key, so it takes the type of the object's key. Empty takes the reference away"`
	Display      *string   `json:"display,omitempty" jsonschema:"The field of the referenced object that shows for its record, by name or ID, such as name. Left out, it is the object's first text field"`
	Clear        []string  `json:"clear,omitempty" jsonschema:"Settings to take away, by key: label, choices, default, onUpdate, unique, min, max, exclusiveMin, exclusiveMax, maxLength, currency, references and display"`
}

type mcpDataComputedInput struct {
	mcpAuthInput
	Path   string  `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string  `json:"object" jsonschema:"The data file's name, such as product"`
	Name   string  `json:"name" jsonschema:"The value's name, such as Total. One the object has is changed; another is added"`
	Expr   string  `json:"expr" jsonschema:"Worked out from the record's fields by ID, such as round(qty * price, 2)"`
	Label  *string `json:"label,omitempty" jsonschema:"The heading it has in a table, if not its name"`
}

type mcpDataRenameComputedInput struct {
	mcpAuthInput
	Path     string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object   string `json:"object" jsonschema:"The data file's name, such as product"`
	Computed string `json:"computed" jsonschema:"The computed value's name now"`
	Name     string `json:"name" jsonschema:"Its new name"`
}

type mcpDataRemoveComputedInput struct {
	mcpAuthInput
	Path   string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string `json:"object" jsonschema:"The data file's name, such as product"`
	Name   string `json:"name" jsonschema:"The computed value's name"`
	Force  bool   `json:"force,omitempty" jsonschema:"Remove it although a view shows it. A data-source's order still refuses it. Only with the person's say-so"`
}

type mcpDataNamedInput struct {
	mcpAuthInput
	Path   string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string `json:"object" jsonschema:"The data file's name, such as product"`
	Name   string `json:"name" jsonschema:"The computed value's name, or the rule's ID"`
}

type mcpDataSamplesInput struct {
	mcpAuthInput
	Path    string           `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object  string           `json:"object" jsonschema:"The data file's name, such as product"`
	Samples []map[string]any `json:"samples" jsonschema:"Records by field name or ID, such as [{\"name\": \"Cable\", \"qty\": 12}]. These replace the samples there are; an empty list takes them all out"`
	Seed    *bool            `json:"seed,omitempty" jsonschema:"Whether the application puts the samples in its table when it makes it. Left out, it stays as it is"`
}

type mcpDataSuggestSamplesInput struct {
	mcpAuthInput
	Path   string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string `json:"object" jsonschema:"The data file's name, such as product"`
	Count  int    `json:"count" jsonschema:"How many sample records to add, from 1 to 50"`
	Seed   *bool  `json:"seed,omitempty" jsonschema:"Whether the application puts the samples in its table when it makes it. Left out, it stays as it is"`
}

type mcpDataRule struct {
	ID         string   `json:"id,omitempty" jsonschema:"The rule's ID. One the object has is replaced; left out, the rule is new and gets an ID from its name"`
	Name       string   `json:"name,omitempty" jsonschema:"What the rule is for, in words"`
	On         []string `json:"on" jsonschema:"The writes it follows: create, update and delete"`
	Conditions []any    `json:"conditions,omitempty" jsonschema:"Conditions on the record, as a project's logic writes them. ${event.<field id>} reads the record"`
	Actions    []any    `json:"actions" jsonschema:"What happens, such as {\"type\": \"notification.send\", \"params\": {\"title\": \"Added\", \"body\": \"Added ${event.name}.\"}}"`
}

type mcpDataRuleInput struct {
	mcpAuthInput
	Path   string      `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string      `json:"object" jsonschema:"The data file's name, such as product"`
	Rule   mcpDataRule `json:"rule"`
}

type mcpDataPreviewInput struct {
	Path   string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string `json:"object" jsonschema:"The data file's name, such as product"`
	Name   string `json:"name,omitempty" jsonschema:"A computed value to try without writing it, new or one the object has"`
	Expr   string `json:"expr,omitempty" jsonschema:"The expression to try it with"`
}

func (s *mcpServer) addDataSettingTools(server *mcp.Server, readOnly, changing *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_set_field", Description: "Change a field's label, type, required, or make it the key, make it reference another object's records with what shows for one, and say what its values may be: choices, a default, onUpdate, unique, min, max and maxLength. The application checks every write against these, and a setting no record could meet is refused. Its ID, column and values stay. A new type or reference is checked first by the code the application runs, against this object's computed values, rules and schedules and those of others that read it through a reference: the check runs in the project, so the first one compiles for a minute." + dataResultHelp, Annotations: changing}, s.dataSetField)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_set_computed", Description: "Add a computed value to a data object, or change one's expression. It is worked out from a record as the application runs, and nothing stores it, so it needs no build." + dataLogicHelp, Annotations: changing}, s.dataSetComputed)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_rename_computed", Description: "Rename a computed value and keep its ID. The views that name it are changed to match: columns, sorting, filters, stats, charts and expressions." + dataChangeHelp, Annotations: changing}, s.dataRenameComputed)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_remove_computed", Description: "Take a computed value out of a data object. Refused while a view names it, and the refusal lists every place that does, or while a rule or a schedule of the object reads it. That is checked by the code the application runs, in the project, so the first check compiles for a minute." + dataResultHelp, Annotations: changing}, s.dataRemoveComputed)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_set_samples", Description: "Replace a data object's samples: the records Constructor shows before there are any, and that the application can seed its table with." + dataChangeHelp, Annotations: changing}, s.dataSetSamples)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_suggest_samples", Description: "Add sample records made to fit a data object to the ones it has: recent dates, names and amounts that suit each field, statuses that follow a record's age, records that agree with the ones they refer to, and none the application would refuse. They are made by the code the application runs, so the first call compiles for a minute." + dataResultHelp, Annotations: changing}, s.dataSuggestSamples)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_set_rule", Description: "Add a rule to a data object, or replace one by its ID: what happens when a record is created, updated or deleted." + dataLogicHelp, Annotations: changing}, s.dataSetRule)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_remove_rule", Description: "Take a rule out of a data object, by its ID." + dataChangeHelp, Annotations: changing}, s.dataRemoveRule)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_preview", Description: "Work a data object's computed values out over its samples, as Constructor's canvas shows them, by the code the application runs. With name and expr, try a computed value without writing it. The check runs in the project, so the first one compiles for a minute.", Annotations: readOnly}, s.dataPreview)
}

func (s *mcpServer) dataSetField(_ context.Context, _ *mcp.CallToolRequest, in mcpDataSetFieldInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		return setField(root, in.Object, in.Field, viewgen.FieldSettings{Label: in.Label, Type: in.Type, Key: in.Key, Required: in.Required,
			Choices: in.Choices, Default: in.Default, OnUpdate: in.OnUpdate, Unique: in.Unique, Min: in.Min, Max: in.Max,
			ExclusiveMin: in.ExclusiveMin, ExclusiveMax: in.ExclusiveMax, MaxLength: in.MaxLength, Currency: in.Currency,
			References: in.References, Display: in.Display, Clear: in.Clear})
	})
}

func (s *mcpServer) dataSetComputed(_ context.Context, _ *mcp.CallToolRequest, in mcpDataComputedInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		return setComputed(root, in.Object, in.Name, in.Expr, in.Label)
	})
}

func (s *mcpServer) dataRenameComputed(_ context.Context, _ *mcp.CallToolRequest, in mcpDataRenameComputedInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		return renameComputed(root, in.Object, in.Computed, in.Name)
	})
}

func (s *mcpServer) dataRemoveComputed(_ context.Context, _ *mcp.CallToolRequest, in mcpDataRemoveComputedInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		return removeComputed(root, in.Object, in.Name, in.Force)
	})
}

func (s *mcpServer) dataSetSamples(_ context.Context, _ *mcp.CallToolRequest, in mcpDataSamplesInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		return setSamples(root, in.Object, in.Samples, in.Seed)
	})
}

func (s *mcpServer) dataSuggestSamples(_ context.Context, _ *mcp.CallToolRequest, in mcpDataSuggestSamplesInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		return suggestSamples(root, in.Object, in.Count, in.Seed)
	})
}

func (s *mcpServer) dataSetRule(_ context.Context, _ *mcp.CallToolRequest, in mcpDataRuleInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		rule := dataobject.Rule{ID: in.Rule.ID, Name: in.Rule.Name, On: in.Rule.On}
		for _, list := range []struct {
			from []any
			to   *[]json.RawMessage
			what string
		}{{in.Rule.Conditions, &rule.Conditions, "condition"}, {in.Rule.Actions, &rule.Actions, "action"}} {
			for index, item := range list.from {
				raw, err := json.Marshal(item)
				if err != nil {
					return viewgen.Change{}, fmt.Errorf("%s %d: %w", list.what, index+1, err)
				}
				*list.to = append(*list.to, raw)
			}
		}
		return setRule(root, in.Object, rule)
	})
}

func (s *mcpServer) dataRemoveRule(_ context.Context, _ *mcp.CallToolRequest, in mcpDataNamedInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		return removeRule(root, in.Object, in.Name)
	})
}

func (s *mcpServer) dataPreview(_ context.Context, _ *mcp.CallToolRequest, in mcpDataPreviewInput) (*mcp.CallToolResult, map[string]any, error) {
	root, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	preview, err := previewData(root, in.Object, in.Name, in.Expr)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"object": preview.Object, "computed": preview.Computed, "samples": preview.Samples}, nil
}
