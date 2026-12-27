package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// viewFile matches the files the view tools may touch. Everything an agent can
// write here is data, and a running development application redraws from it.
var viewFile = regexp.MustCompile(`^views/(?:[a-z0-9-]+\.view|components/[a-z0-9-]+\.component|themes/[a-z0-9-]+\.theme)\.json$`)

type mcpViewFileInput struct {
	Path string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	File string `json:"file" jsonschema:"views/<name>.view.json, views/components/<name>.component.json or views/themes/<name>.theme.json"`
}

type mcpViewWriteInput struct {
	mcpAuthInput
	Path    string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	File    string `json:"file" jsonschema:"views/<name>.view.json, views/components/<name>.component.json or views/themes/<name>.theme.json"`
	Content string `json:"content" jsonschema:"The whole file as JSON"`
}

type mcpViewShotInput struct {
	Path string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	View string `json:"view,omitempty" jsonschema:"View file name; defaults to the first view"`
	Dark bool   `json:"dark,omitempty" jsonschema:"Draw in dark mode"`
}

func (s *mcpServer) addViewTools(server *mcp.Server) {
	if !features.FluidUIEnabled() {
		return
	}
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: boolPtr(false)}
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_catalog", Description: "List every component a view can use, with its properties, bindings and events, plus the theme tokens and, under motion, what a node's motion key takes: its keys, animated properties, the 97 presets, eases, springs and effects. Includes the project's own components.", Annotations: readOnly}, s.viewCatalog)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_files", Description: "List the project's view, component and theme files.", Annotations: readOnly}, s.viewFiles)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_read", Description: "Read a view, component or theme file.", Annotations: readOnly}, s.viewRead)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_write", Description: "Write a whole view, component or theme file. A running wails3 dev application redraws straight away, keeping its state, so a new component is usable as soon as a view names its type. Its events fire with no Go written; new bindable state needs Go. The file is written even if it does not validate, and the result carries what wails_view_check would say: ok and problems.", Annotations: &mcp.ToolAnnotations{OpenWorldHint: boolPtr(false), DestructiveHint: boolPtr(true)}}, s.viewWrite)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_check", Description: "Validate the project's views, components and themes, including each node's motion, and check each view's design for what a screen reader cannot name, headings that skip a level and text without enough contrast. Returns each problem with its file, node, property and severity: error, warning, or info for a note. A design problem also has an id, a code and the fixes wails_view_apply_fix can apply.", Annotations: readOnly}, s.viewCheck)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_apply_fix", Description: "Apply one of the fixes wails_view_check offers for a problem in a view, and write the view. Name the problem by its id, or by the node or window it is about when one problem there offers the fix. A fix with a value, such as set-alt, needs the words in value: what the image shows. all applies a fix that needs no value to every problem of its kind. Returns what it did and the design problems left in the view.", Annotations: &mcp.ToolAnnotations{DestructiveHint: boolPtr(false), OpenWorldHint: boolPtr(false)}}, s.viewApplyFix)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_shot", Description: "Draw a view and return it as a PNG, in a window off the screen. Bound text shows its property name; run wails3 shot in the project for real values. It draws the end of any motion, not the movement; to watch motion, use start_video on the running application.", Annotations: readOnly}, s.viewShot)
	s.addViewCodeTools(server)
	s.addDataTools(server)
}

// viewProject is projectPath for a tool that only makes sense where there are view
// files. A project of Go source with no views folder gets the reason, and what to
// use instead. A folder with no Go in it yet may be about to have its first view.
func (s *mcpServer) viewProject(project string) (string, error) {
	directory, err := s.projectPath(project)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(filepath.Join(directory, viewsDirectory)); err == nil && info.IsDir() {
		return directory, nil
	}
	if source, _ := filepath.Glob(filepath.Join(directory, "*.go")); len(source) > 0 {
		return "", fmt.Errorf("this project has no %s folder: its windows are written in Go, so it has no view files for this tool to work on. Change the Go source, use wails3 shot to see the first window, and start wails3 dev with WAILS_FLUIDUI_MCP=127.0.0.1:8765 to inspect and drive the running application at http://127.0.0.1:8765/mcp. To add JSON views to the project, run wails3 edit new view <name>", viewsDirectory)
	}
	return directory, nil
}

func (s *mcpServer) viewPath(project, file string) (string, string, error) {
	directory, err := s.viewProject(project)
	if err != nil {
		return "", "", err
	}
	if !viewFile.MatchString(file) {
		return "", "", fmt.Errorf("%q is not a view, component or theme file; use views/<name>.view.json, views/components/<name>.component.json or views/themes/<name>.theme.json", file)
	}
	path, err := s.resolveMCPPath(directory, filepath.FromSlash(file))
	return directory, path, err
}

func (s *mcpServer) viewCatalog(ctx context.Context, _ *mcp.CallToolRequest, in mcpReadPathInput) (*mcp.CallToolResult, map[string]any, error) {
	path, err := s.projectPath(in.Path)
	if err != nil {
		return nil, nil, err
	}
	result, err := s.runSync(ctx, path, "edit", "list")
	if err != nil {
		return nil, nil, fmt.Errorf("list components: %w: %s", err, result)
	}
	return nil, map[string]any{"catalog": decodeMCPJSON(result)}, nil
}

func (s *mcpServer) viewFiles(_ context.Context, _ *mcp.CallToolRequest, in mcpReadPathInput) (*mcp.CallToolResult, map[string]any, error) {
	path, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	files := []string{}
	for _, pattern := range []string{"views/*.view.json", "views/components/*.component.json", "views/themes/*.theme.json"} {
		matches, err := filepath.Glob(filepath.Join(path, filepath.FromSlash(pattern)))
		if err != nil {
			return nil, nil, err
		}
		for _, match := range matches {
			relative, err := filepath.Rel(path, match)
			if err != nil {
				return nil, nil, err
			}
			files = append(files, filepath.ToSlash(relative))
		}
	}
	sort.Strings(files)
	return nil, map[string]any{"files": files}, nil
}

func (s *mcpServer) viewRead(_ context.Context, _ *mcp.CallToolRequest, in mcpViewFileInput) (*mcp.CallToolResult, map[string]any, error) {
	_, path, err := s.viewPath(in.Path, in.File)
	if err != nil {
		return nil, nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"file": in.File, "content": string(data)}, nil
}

func (s *mcpServer) viewWrite(ctx context.Context, _ *mcp.CallToolRequest, in mcpViewWriteInput) (*mcp.CallToolResult, map[string]any, error) {
	if err := s.authorize(in.Token); err != nil {
		return nil, nil, err
	}
	directory, path, err := s.viewPath(in.Path, in.File)
	if err != nil {
		return nil, nil, err
	}
	if !json.Valid([]byte(in.Content)) {
		return nil, nil, errors.New("content is not valid JSON")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, nil, err
	}
	// Written beside the target and renamed, so a watcher never reads half a file.
	temporary, err := os.CreateTemp(filepath.Dir(path), ".view-*")
	if err != nil {
		return nil, nil, err
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.WriteString(in.Content); err != nil {
		temporary.Close()
		return nil, nil, err
	}
	if err := temporary.Close(); err != nil {
		return nil, nil, err
	}
	if err := os.Chmod(temporary.Name(), 0o644); err != nil {
		return nil, nil, err
	}
	if err := os.Rename(temporary.Name(), path); err != nil {
		return nil, nil, err
	}
	// An agent iterates through states that do not validate yet, so a problem never
	// refuses the write, but it is said here so that it cannot be missed.
	result := map[string]any{"file": in.File, "written": len(in.Content)}
	ok, problems, err := s.checkViews(ctx, directory)
	if err != nil {
		result["ok"], result["problems"], result["check_error"] = false, []any{}, err.Error()
		return nil, result, nil
	}
	result["ok"], result["problems"] = ok, problems
	return nil, result, nil
}

func (s *mcpServer) viewCheck(ctx context.Context, _ *mcp.CallToolRequest, in mcpReadPathInput) (*mcp.CallToolResult, map[string]any, error) {
	path, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	ok, problems, err := s.checkViews(ctx, path)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"ok": ok, "problems": problems}, nil
}

// checkViews validates a project's views, for wails_view_check and for what
// wails_view_write returns. The error says the check could not run.
func (s *mcpServer) checkViews(ctx context.Context, path string) (bool, any, error) {
	run := s.editCheck
	if run == nil {
		run = func(ctx context.Context, path string) (string, error) {
			return s.runSync(ctx, path, "edit", "check", "--json")
		}
	}
	result, err := run(ctx, path)
	problems := decodeMCPJSON(result)
	if _, decoded := problems.([]any); err != nil && !decoded {
		return false, nil, fmt.Errorf("check views: %w: %s", err, result)
	}
	return err == nil, problems, nil
}

type mcpViewFixInput struct {
	mcpAuthInput
	Path    string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	File    string `json:"file" jsonschema:"views/<name>.view.json"`
	Fix     string `json:"fix" jsonschema:"The fix's id from the problem's fixes, such as set-alt"`
	Problem string `json:"problem,omitempty" jsonschema:"The problem's id from wails_view_check"`
	Node    string `json:"node,omitempty" jsonschema:"The node the problem is about, instead of its id"`
	Window  string `json:"window,omitempty" jsonschema:"The window the problem is about, for a problem with no node"`
	Value   string `json:"value,omitempty" jsonschema:"The words a fix with a value needs"`
	All     bool   `json:"all,omitempty" jsonschema:"Apply a fix that needs no value to every problem of its kind"`
}

// viewFixFile matches the files a fix can change: views, not components or themes.
var viewFixFile = regexp.MustCompile(`^views/[a-z0-9-]+\.view\.json$`)

func (s *mcpServer) viewApplyFix(ctx context.Context, _ *mcp.CallToolRequest, in mcpViewFixInput) (*mcp.CallToolResult, map[string]any, error) {
	if err := s.authorize(in.Token); err != nil {
		return nil, nil, err
	}
	if in.Fix == "" {
		return nil, nil, errors.New("name the fix to apply, from the problem's fixes in wails_view_check")
	}
	if !viewFixFile.MatchString(in.File) {
		return nil, nil, fmt.Errorf("%q is not a view file; a fix changes views/<name>.view.json", in.File)
	}
	directory, _, err := s.viewPath(in.Path, in.File)
	if err != nil {
		return nil, nil, err
	}
	args := []string{"edit", "fix", "--view", filepath.Base(in.File), "--fix", in.Fix}
	for _, pair := range [][2]string{{"--problem", in.Problem}, {"--node", in.Node}, {"--window", in.Window}, {"--value", in.Value}} {
		if pair[1] != "" {
			args = append(args, pair[0], pair[1])
		}
	}
	if in.All {
		args = append(args, "--all")
	}
	output, err := s.runSync(ctx, directory, args...)
	if err != nil {
		return nil, nil, fmt.Errorf("apply fix: %w: %s", err, strings.TrimSpace(output))
	}
	result, decoded := decodeMCPJSON(output).(map[string]any)
	if !decoded {
		return nil, nil, fmt.Errorf("apply fix: wails3 edit fix did not say what it did: %s", strings.TrimSpace(output))
	}
	return nil, result, nil
}

// viewShotFailure is the reason a view could not be drawn. Everything that ends a
// run says why last, after whatever the run logged on the way there.
func viewShotFailure(output string, err error) error {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if reason := strings.TrimSpace(lines[len(lines)-1]); reason != "" {
		return errors.New(reason)
	}
	return fmt.Errorf("draw view: %w", err)
}

func (s *mcpServer) viewShot(ctx context.Context, _ *mcp.CallToolRequest, in mcpViewShotInput) (*mcp.CallToolResult, map[string]any, error) {
	path, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	file, err := os.CreateTemp("", "view-*.png")
	if err != nil {
		return nil, nil, err
	}
	file.Close()
	defer os.Remove(file.Name())
	view := in.View
	if view == "" {
		first, err := viewgen.FirstView(path)
		if err != nil {
			return nil, nil, err
		}
		view = filepath.Base(first)
	}
	args := []string{"shot", "--view", view, "--out", file.Name()}
	if in.Dark {
		args = append(args, "--dark")
	}
	if result, err := s.runSync(ctx, path, args...); err != nil {
		return nil, nil, viewShotFailure(result, err)
	}
	image, err := os.ReadFile(file.Name())
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.ImageContent{Data: image, MIMEType: "image/png"}}}, nil, nil
}

type mcpViewAddPropertyInput struct {
	mcpAuthInput
	Path string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Name string `json:"name" jsonschema:"<model>.<Name>, such as notes.Title; the model pairs with views/<model>.view.json"`
	Type string `json:"type" jsonschema:"string, bool, float64, []string, or a struct beside the views such as Note or []Note, which is written with an ID and a Title if there is none"`
}

type mcpViewAddActionInput struct {
	mcpAuthInput
	Path    string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Name    string `json:"name" jsonschema:"<model>.<Name>, such as notes.Save; the model pairs with views/<model>.view.json"`
	Trigger string `json:"trigger,omitempty" jsonschema:"Finishes the sentence of the method's comment, such as: writes the note to disk"`
	Takes   string `json:"takes,omitempty" jsonschema:"A struct beside the views the action is given, such as Note: func(row Note) error, which a list's row calls with that row"`
}

type mcpViewMethodInput struct {
	Path string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Name string `json:"name" jsonschema:"<model>.<Name> or the manifest's name, such as notes.save"`
}

type mcpViewMethodWriteInput struct {
	mcpAuthInput
	Path   string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Name   string `json:"name" jsonschema:"<model>.<Name> or the manifest's name, such as notes.save"`
	Source string `json:"source" jsonschema:"The whole method, from its doc comment to its closing brace"`
	Hash   string `json:"hash" jsonschema:"The hash wails_view_method_read returned"`
}

type mcpViewGoFileInput struct {
	Path string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	File string `json:"file" jsonschema:"A .go file, by name in views or by path from the project, or <model> or <model>.<Name> for the file that declares it"`
}

type mcpViewGoFileWriteInput struct {
	mcpAuthInput
	Path   string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	File   string `json:"file" jsonschema:"A .go file, by name in views or by path from the project, or <model> or <model>.<Name> for the file that declares it"`
	Source string `json:"source" jsonschema:"The whole file"`
	Hash   string `json:"hash" jsonschema:"The hash wails_view_file_read returned"`
}

type mcpViewRemoveInput struct {
	mcpAuthInput
	Path string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Name string `json:"name" jsonschema:"<model>.<Name> or the manifest's name, such as notes.save"`
}

func (s *mcpServer) addViewCodeTools(server *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: boolPtr(false)}
	additive := &mcp.ToolAnnotations{OpenWorldHint: boolPtr(false), DestructiveHint: boolPtr(false)}
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_add_property", Description: "Add bindable state to a view's Go model, creating views/<model>.go if needed, then sync. Comments and layout are kept; a file that does not parse or a name already taken is refused and nothing is written.", Annotations: additive}, s.viewAddProperty)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_add_action", Description: "Add a func() error action to a view's Go model, or func(row T) error with takes, creating views/<model>.go if needed, then sync. Comments and layout are kept; a file that does not parse or a name already taken is refused and nothing is written.", Annotations: additive}, s.viewAddAction)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_method_read", Description: "Read one action's Go source, with its file, line and the file's hash.", Annotations: readOnly}, s.viewMethodRead)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_method_write", Description: "Replace one action's Go source. Beyond the method only the imports change, to match what the file now uses. Refused if it does not parse, changes the action's signature, or the file changed since it was read.", Annotations: &mcp.ToolAnnotations{OpenWorldHint: boolPtr(false), DestructiveHint: boolPtr(true)}}, s.viewMethodWrite)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_file_read", Description: "Read a whole Go file of the project with its hash, even one with a syntax error, which is named in problem. Line is where the model or member asked for is declared.", Annotations: readOnly}, s.viewFileRead)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_file_write", Description: "Replace a whole Go file of the project. Text that parses is formatted, gets its imports and is synced. Text that does not is written as it stands and named in problem. Refused if the file changed since it was read, is generated, or is outside the project.", Annotations: &mcp.ToolAnnotations{OpenWorldHint: boolPtr(false), DestructiveHint: boolPtr(true)}}, s.viewFileWrite)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_remove_property", Description: "Remove a property from a view's Go model, then sync. Refused, with nothing written, if it has a comment or code or a view still uses it.", Annotations: &mcp.ToolAnnotations{OpenWorldHint: boolPtr(false), DestructiveHint: boolPtr(true)}}, s.viewRemoveProperty)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_view_remove_action", Description: "Remove an action from a view's Go model, then sync. Refused, with nothing written, unless it is still the stub wails_view_add_action wrote and nothing uses it.", Annotations: &mcp.ToolAnnotations{OpenWorldHint: boolPtr(false), DestructiveHint: boolPtr(true)}}, s.viewRemoveAction)
}

func (s *mcpServer) viewAddProperty(_ context.Context, _ *mcp.CallToolRequest, in mcpViewAddPropertyInput) (*mcp.CallToolResult, map[string]any, error) {
	if err := s.authorize(in.Token); err != nil {
		return nil, nil, err
	}
	project, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	location, err := viewgen.AddProperty(filepath.Join(project, viewsDirectory), in.Name, in.Type)
	if err != nil {
		return nil, nil, err
	}
	return nil, locationResult(project, location), nil
}

func (s *mcpServer) viewAddAction(_ context.Context, _ *mcp.CallToolRequest, in mcpViewAddActionInput) (*mcp.CallToolResult, map[string]any, error) {
	if err := s.authorize(in.Token); err != nil {
		return nil, nil, err
	}
	project, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	location, err := viewgen.AddActionTaking(filepath.Join(project, viewsDirectory), in.Name, in.Trigger, in.Takes)
	if err != nil {
		return nil, nil, err
	}
	return nil, locationResult(project, location), nil
}

func (s *mcpServer) viewMethodRead(_ context.Context, _ *mcp.CallToolRequest, in mcpViewMethodInput) (*mcp.CallToolResult, map[string]any, error) {
	project, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	method, err := viewgen.ReadMethod(filepath.Join(project, viewsDirectory), in.Name)
	if err != nil {
		return nil, nil, err
	}
	return nil, methodResult(project, method), nil
}

func (s *mcpServer) viewMethodWrite(_ context.Context, _ *mcp.CallToolRequest, in mcpViewMethodWriteInput) (*mcp.CallToolResult, map[string]any, error) {
	if err := s.authorize(in.Token); err != nil {
		return nil, nil, err
	}
	project, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	method, err := viewgen.WriteMethod(filepath.Join(project, viewsDirectory), in.Name, in.Source, in.Hash)
	if err != nil {
		return nil, nil, err
	}
	return nil, methodResult(project, method), nil
}

func (s *mcpServer) viewFileRead(_ context.Context, _ *mcp.CallToolRequest, in mcpViewGoFileInput) (*mcp.CallToolResult, map[string]any, error) {
	project, err := s.projectPath(in.Path)
	if err != nil {
		return nil, nil, err
	}
	file, err := viewgen.ReadFile(filepath.Join(project, viewsDirectory), in.File)
	if err != nil {
		return nil, nil, err
	}
	return nil, fileResult(project, file), nil
}

func (s *mcpServer) viewFileWrite(_ context.Context, _ *mcp.CallToolRequest, in mcpViewGoFileWriteInput) (*mcp.CallToolResult, map[string]any, error) {
	if err := s.authorize(in.Token); err != nil {
		return nil, nil, err
	}
	project, err := s.projectPath(in.Path)
	if err != nil {
		return nil, nil, err
	}
	file, err := viewgen.WriteFile(filepath.Join(project, viewsDirectory), in.File, in.Source, in.Hash)
	if err != nil {
		return nil, nil, err
	}
	return nil, fileResult(project, file), nil
}

func (s *mcpServer) viewRemoveProperty(_ context.Context, _ *mcp.CallToolRequest, in mcpViewRemoveInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.viewRemove(in, func(dir, ref string) error { return viewgen.RemoveProperty(dir, ref, "") })
}

func (s *mcpServer) viewRemoveAction(_ context.Context, _ *mcp.CallToolRequest, in mcpViewRemoveInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.viewRemove(in, viewgen.RemoveAction)
}

func (s *mcpServer) viewRemove(in mcpViewRemoveInput, remove func(dir, ref string) error) (*mcp.CallToolResult, map[string]any, error) {
	if err := s.authorize(in.Token); err != nil {
		return nil, nil, err
	}
	project, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	if err := remove(filepath.Join(project, viewsDirectory), in.Name); err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"removed": in.Name}, nil
}

func locationResult(project string, location viewgen.MemberLocation) map[string]any {
	file, err := filepath.Rel(project, location.File)
	if err != nil {
		file = location.File
	}
	return map[string]any{"name": location.Name, "file": filepath.ToSlash(file), "line": location.Line}
}

func methodResult(project string, method viewgen.Method) map[string]any {
	result := locationResult(project, method.MemberLocation)
	result["source"], result["hash"] = method.Source, method.Hash
	return result
}

func fileResult(project string, file viewgen.FileSource) map[string]any {
	result := locationResult(project, file.MemberLocation)
	result["source"], result["hash"] = file.Source, file.Hash
	if file.Problem != "" {
		result["problem"] = file.Problem
	}
	return result
}
