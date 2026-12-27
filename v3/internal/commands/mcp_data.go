package commands

import (
	"context"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

const dataChangeHelp = " It compiles nothing." + dataResultHelp

// dataResultHelp is dataChangeHelp for a tool that may compile, to check what it does.
const dataResultHelp = " The result says in rebuild and why whether a running wails3 dev can show it straight away, and lists in problems what it left wrong elsewhere, such as Go that uses an old name."

type mcpDataNewInput struct {
	mcpAuthInput
	Path   string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string `json:"object" jsonschema:"The data file's name: lowercase words joined by hyphens, such as note or order-line"`
	Fields string `json:"fields,omitempty" jsonschema:"Fields with commas, such as title!,body:text,done:bool. A ! makes one required. Types are string, text, bool, int, float64, time, []string, money and timeOfDay. ID is added for you"`
}

type mcpDataObjectInput struct {
	Path   string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string `json:"object" jsonschema:"The data file's name, such as note"`
}

type mcpDataAddFieldInput struct {
	mcpAuthInput
	Path     string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object   string `json:"object" jsonschema:"The data file's name, such as note"`
	Field    string `json:"field" jsonschema:"name or name:type, such as mood or made:time"`
	Required bool   `json:"required,omitempty" jsonschema:"A form cannot be submitted without it"`
}

type mcpDataRenameFieldInput struct {
	mcpAuthInput
	Path   string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string `json:"object" jsonschema:"The data file's name, such as note"`
	Field  string `json:"field" jsonschema:"The field's name now"`
	Name   string `json:"name" jsonschema:"Its new name"`
}

type mcpDataRemoveFieldInput struct {
	mcpAuthInput
	Path   string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string `json:"object" jsonschema:"The data file's name, such as note"`
	Field  string `json:"field" jsonschema:"The field's name"`
	Force  bool   `json:"force,omitempty" jsonschema:"Remove it although a view uses it or records hold a value. Only with the person's say-so"`
}

type mcpDataScaffoldInput struct {
	mcpAuthInput
	Path    string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object  string `json:"object" jsonschema:"The data file's name, such as note"`
	View    string `json:"view,omitempty" jsonschema:"The view to write, one lowercase word. Defaults to the object's plural"`
	Replace bool   `json:"replace,omitempty" jsonschema:"Write over a view that exists"`
}

type mcpDataHookInput struct {
	mcpAuthInput
	Path   string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string `json:"object" jsonschema:"The data file's name, such as note"`
	Hook   string `json:"hook" jsonschema:"BeforeSave or BeforeDelete"`
}

func (s *mcpServer) addDataTools(server *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: boolPtr(false)}
	additive := &mcp.ToolAnnotations{OpenWorldHint: boolPtr(false), DestructiveHint: boolPtr(false)}
	changing := &mcp.ToolAnnotations{OpenWorldHint: boolPtr(false), DestructiveHint: boolPtr(true)}
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_list", Description: "List the project's data objects, with each one's data file, generated Go and fields.", Annotations: readOnly}, s.dataList)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_read", Description: "Read one data object's file: its fields with their stable IDs, the names each has had and the fields retired from it, its computed values, rules and samples, and whether it seeds its table.", Annotations: readOnly}, s.dataRead)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_new", Description: "Make a data object: views/data/<object>.data.json and the plain Go struct generated from it, with a string key called ID. A data-source node in a view connects it, with no Go." + dataChangeHelp, Annotations: additive}, s.dataNew)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_add_field", Description: "Add a field to a data object. The name of a field that was removed, with its type, brings it back with its values." + dataChangeHelp, Annotations: additive}, s.dataAddField)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_rename_field", Description: "Rename a field and keep its ID, so its column and values stay. Views that use it are changed to match." + dataChangeHelp, Annotations: changing}, s.dataRenameField)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_remove_field", Description: "Remove a field from a data object. Refused while a view uses it, a computed value, a rule or a schedule reads it, or records hold a value. Its column and values stay in the database, and its ID is kept so that nothing reuses it. The records and the object's logic are asked in the project, so the first such check compiles for a minute." + dataResultHelp, Annotations: changing}, s.dataRemoveField)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_scaffold", Description: "Write a view for a data object: a list of records beside a form, with New, Save and Delete and no Go. The form chooses a reference from the records it can point at, and picks many records through each link of the object with a multiple toggle-group. It is plain view JSON, to change with wails_view_write." + dataChangeHelp, Annotations: changing}, s.dataScaffold)
	s.addDataSettingTools(server, readOnly, changing)
	s.addDataLinkTool(server, additive)
	s.addDataScheduleTools(server, changing)
	s.addDataObjectTools(server, changing)
	s.addDataCSVTools(server, readOnly, changing)
	s.addDataSimulateTool(server, readOnly)
	s.addDataSuggestTool(server, readOnly)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_add_hook", Description: "Add a stub for BeforeSave or BeforeDelete in handwritten Go beside the generated struct. Fill it in with wails_view_file_write. A hook is Go, so this one does need a build.", Annotations: additive}, s.dataAddHook)
}

func (s *mcpServer) dataChange(token, project string, change func(root string) (viewgen.Change, error)) (*mcp.CallToolResult, map[string]any, error) {
	if err := s.authorize(token); err != nil {
		return nil, nil, err
	}
	root, err := s.viewProject(project)
	if err != nil {
		return nil, nil, err
	}
	made, err := change(root)
	if err != nil {
		return nil, nil, err
	}
	result := map[string]any{"object": made.Object, "files": made.Files, "rebuild": made.Rebuild, "why": made.Why, "problems": append([]string{}, made.Problems...)}
	if made.Restored {
		result["restored"] = true
	}
	return nil, result, nil
}

func (s *mcpServer) dataList(_ context.Context, _ *mcp.CallToolRequest, in mcpReadPathInput) (*mcp.CallToolResult, map[string]any, error) {
	root, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	objects, err := listObjects(filepath.Join(root, viewsDirectory))
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"objects": objects}, nil
}

func (s *mcpServer) dataRead(_ context.Context, _ *mcp.CallToolRequest, in mcpDataObjectInput) (*mcp.CallToolResult, map[string]any, error) {
	root, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	object, err := viewgen.LoadObject(filepath.Join(root, viewsDirectory), in.Object)
	if err != nil {
		return nil, nil, err
	}
	content, err := dataobject.Marshal(object)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"object": in.Object, "content": string(content)}, nil
}

func (s *mcpServer) dataNew(_ context.Context, _ *mcp.CallToolRequest, in mcpDataNewInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		fields, err := parseFieldSpecs(in.Fields)
		if err != nil {
			return viewgen.Change{}, err
		}
		return newObject(root, in.Object, fields)
	})
}

func (s *mcpServer) dataAddField(_ context.Context, _ *mcp.CallToolRequest, in mcpDataAddFieldInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		spec, err := viewgen.ParseFieldSpec(in.Field)
		if err != nil {
			return viewgen.Change{}, err
		}
		spec.Required = spec.Required || in.Required
		return viewgen.AddField(filepath.Join(root, viewsDirectory), in.Object, spec)
	})
}

func (s *mcpServer) dataRenameField(_ context.Context, _ *mcp.CallToolRequest, in mcpDataRenameFieldInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		return viewgen.RenameField(filepath.Join(root, viewsDirectory), in.Object, in.Field, dataobject.GoName(in.Name))
	})
}

func (s *mcpServer) dataRemoveField(_ context.Context, _ *mcp.CallToolRequest, in mcpDataRemoveFieldInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		return removeField(root, in.Object, in.Field, in.Force)
	})
}

func (s *mcpServer) dataScaffold(_ context.Context, _ *mcp.CallToolRequest, in mcpDataScaffoldInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		return viewgen.Scaffold(filepath.Join(root, viewsDirectory), in.Object, in.View, in.Replace)
	})
}

func (s *mcpServer) dataAddHook(_ context.Context, _ *mcp.CallToolRequest, in mcpDataHookInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		return viewgen.AddHook(filepath.Join(root, viewsDirectory), in.Object, in.Hook)
	})
}
