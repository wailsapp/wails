package constructor

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// AgentLink is the host's MCP server, which opens when someone asks for an agent. It is
// the one Constructor's -mcp flag starts, bound to loopback. All of it runs on the UI
// goroutine except that Client may be asked from anywhere.
type AgentLink interface {
	// Start opens the server if it is not open, and returns its URL.
	Start() (string, error)
	// Token is what a client has to send to it.
	Token() string
	// Stop closes what Start opened. A server the host was started with stays open.
	Stop()
	// Client names the agent connected now, or "" if there is none.
	Client() string
}

// agentState is what the editor knows of the link.
type agentState struct {
	url     string
	token   string
	problem string
	client  string
	shown   string // what the connect step last showed
}

const (
	connectCommand = "wizard:connect-command"
	connectConfig  = "wizard:connect-config"
	connectPrompt  = "wizard:connect-prompt"
	connectState   = "wizard:connect-state"
	connectIntro   = "wizard:connect-intro"
	connectCopy    = 72.
)

var zeroTime time.Time

func (e *Editor) mutedInk() color.NRGBA       { return e.Theme.MutedForeground }
func (e *Editor) destructiveInk() color.NRGBA { return e.Theme.Destructive }

func (e *Editor) connectWidgets() []*fluidui.Widget {
	const parent = "wizard:connect"
	copyButton := func(field string, y float64) *fluidui.Widget {
		id := field + ":copy"
		return &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.ButtonKind, Text: "Copy", Variant: fluidui.Outline, Flex: absolute(wizardWidth-connectCopy, y, connectCopy, 34), OnEvent: func(ev fluidui.Event) {
			if ev.Type != fluidui.Click {
				return
			}
			if e.UI.Clipboard == nil {
				e.Status = "There is no clipboard here: select the text and copy it"
				return
			}
			if err := e.UI.Clipboard.WriteText(e.widgets[field].Text); err != nil {
				e.Status = "Clipboard: " + err.Error()
				return
			}
			e.Status = "Copied"
			e.widgets[id].Text = "Copied"
		}}
	}
	label := func(id, text string, y float64) *fluidui.Widget {
		return &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.TextKind, Text: text, Size: 12, Weight: 500, Flex: absolute(0, y, wizardWidth, 18)}
	}
	code := func(id string, kind fluidui.Kind, y, height float64) *fluidui.Widget {
		return &fluidui.Widget{ID: id, Parent: parent, Kind: kind, ReadOnly: true, FontFamily: fluidui.MonospaceFont, Size: 12, Flex: absolute(0, y, wizardWidth-connectCopy-8, height)}
	}
	intro := &fluidui.Widget{ID: connectIntro, Parent: parent, Kind: fluidui.CustomKind, Flex: absolute(0, 0, wizardWidth, 40)}
	intro.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { e.paragraph(intro.Text, 12, 400, e.mutedInk)(r, b) }
	return []*fluidui.Widget{
		intro,
		label("wizard:connect-step1", "1. In "+terminalName(runtime.GOOS)+", add Constructor to Claude Code", 44),
		code(connectCommand, fluidui.InputKind, 66, 34), copyButton(connectCommand, 66),
		label("wizard:connect-other", "Another agent? Give it this MCP server", 110),
		code(connectConfig, fluidui.InputKind, 132, 34), copyButton(connectConfig, 132),
		label("wizard:connect-step2", "2. Start the agent there and give it this", 176),
		code(connectPrompt, fluidui.TextareaKind, 198, 170), copyButton(connectPrompt, 198),
		{ID: connectState, Parent: parent, Kind: fluidui.CustomKind, Flex: absolute(0, 382, wizardWidth, 60), Paint: e.paintConnectState},
	}
}

// agentName is the component an agent is being asked to build.
func (wz *componentWizard) agentName() string {
	e := wz.e
	if wz.help && e.component != nil {
		return e.component.name
	}
	return wz.componentName()
}

// projectFolder is where an agent should be started: above views, where AGENTS.md is.
func (e *Editor) projectFolder() string {
	folder := filepath.Dir(e.Path)
	if absolute, err := filepath.Abs(folder); err == nil {
		folder = absolute // a host may have been given a relative path, and a terminal is elsewhere
	}
	if filepath.Base(folder) == "views" {
		return filepath.Dir(folder)
	}
	return folder
}

// agentCommand is the terminal command that adds this Constructor to Claude Code, in the
// shell the platform opens by default. Windows' is PowerShell, whose 5.1 has no &&, and
// quotes a path with a single quote doubled.
func agentCommand(goos, folder, url, token string) string {
	then := " &&"
	if goos == "windows" {
		then = ";"
		if strings.ContainsAny(folder, " '\"$`&();,{}@#") {
			folder = "'" + strings.ReplaceAll(folder, "'", "''") + "'"
		}
	} else if strings.ContainsAny(folder, " '\"") {
		folder = `"` + folder + `"`
	}
	return fmt.Sprintf(`cd %s%s claude mcp add --transport http constructor %s --header "Authorization: Bearer %s"`, folder, then, url, token)
}

// terminalName is what to call the shell agentCommand is written for.
func terminalName(goos string) string {
	if goos == "windows" {
		return "PowerShell"
	}
	return "a terminal"
}

// agentConfig is the same server, for any agent that reads the usual JSON.
func agentConfig(url, token string) string {
	return fmt.Sprintf(`{"mcpServers":{"constructor":{"type":"http","url":"%s","headers":{"Authorization":"Bearer %s"}}}}`, url, token)
}

// agentPrompt asks an agent for this component in this project, in words that name the
// tools, so that it needs nothing else to get started.
func agentPrompt(name, folder, description string) string {
	want := "Build it"
	if text := strings.TrimSpace(description); text != "" {
		want = "It is for: " + text
	}
	return fmt.Sprintf("Use the constructor MCP server to build the FluidUI component %s, in the project at %s. %s.\n\nCall component_get first, and component_create if it says none is open. component_catalog lists what it can be built from. Change it with component_set_tree and component_set_node, use component_expose for what each use should be able to set, and look at it with component_preview, which shows every state in light and dark. Then call component_save. The project's AGENTS.md says more under Component files.", name, folder, strings.TrimSuffix(want, "."))
}

func (e *Editor) startAgents() {
	a := &e.agents
	if e.Agents == nil {
		a.problem = "This Constructor cannot take an agent: it was started without its MCP server."
		return
	}
	url, err := e.Agents.Start()
	if err != nil {
		a.url, a.problem = "", "Constructor could not open a port for an agent: "+err.Error()
		return
	}
	a.url, a.token, a.problem = url, e.Agents.Token(), ""
}

// stopAgentsIfUnused closes the port when nothing is left for an agent to work on.
func (e *Editor) stopAgentsIfUnused() {
	if e.component != nil || e.Agents == nil || e.agents.url == "" {
		return
	}
	e.Agents.Stop()
	e.agents = agentState{}
}

// showAgentHelp is the Component Editor's way back to the instructions.
func (e *Editor) showAgentHelp() {
	if e.component == nil {
		return
	}
	details, _ := e.component.doc.component()
	e.wizard = componentWizard{e: e, step: stepConnect, help: true, start: startAgent, category: viewdoc.ProjectCategory}
	if details != nil {
		e.wizard.description = details.Description
	}
	e.openWizard()
}

// syncConnect fills in the real values, and follows the connection as it happens. It
// reports whether anything on the step changed.
func (e *Editor) syncConnect() bool {
	a := &e.agents
	if a.url == "" && a.problem == "" {
		e.startAgents()
	}
	if e.Agents != nil {
		a.client = e.Agents.Client()
	}
	name, folder := e.wizard.agentName(), e.projectFolder()
	key := fmt.Sprint(a.url, a.problem, a.client, name, folder, e.wizard.description)
	if key == a.shown {
		return false
	}
	a.shown = key
	e.widgets[connectIntro].Text = "A coding agent on this computer can build " + name + " in this window while you watch, and you can undo what it does. Constructor listens only on this computer, and only while this is open."
	command, config := "", ""
	if a.url != "" {
		command, config = agentCommand(runtime.GOOS, folder, a.url, a.token), agentConfig(a.url, a.token)
	}
	e.widgets[connectCommand].Text, e.widgets[connectConfig].Text = command, config
	e.widgets[connectPrompt].Text = agentPrompt(name, folder, e.wizard.description)
	for _, field := range []string{connectCommand, connectConfig, connectPrompt} {
		e.widgets[field+":copy"].Text = "Copy"
		e.widgets[field+":copy"].Disabled = field != connectPrompt && a.url == ""
	}
	return true
}

func (e *Editor) paintConnectState(r *fluidui.Renderer, b fluidui.Rect) {
	a := &e.agents
	dot, words := color.NRGBA{R: 225, G: 165, B: 40, A: 255}, "Waiting for an agent to connect. You can go on without one: the editor opens either way."
	switch {
	case a.problem != "":
		dot, words = e.Theme.Destructive, a.problem
	case a.client != "":
		dot, words = color.NRGBA{R: 40, G: 180, B: 100, A: 255}, "Connected: "+a.client+". It will open the component when it starts work."
	}
	r.Fill(fluidui.Rect{X: b.X, Y: b.Y + 5, W: 9, H: 9}, 4.5, dot)
	e.paragraph(words, 12, 500, func() color.NRGBA { return e.Theme.Foreground })(r, fluidui.Rect{X: b.X + 18, Y: b.Y, W: b.W - 18, H: b.H})
}

// The tools an agent builds a component with, on the MCP server automation serves. Every
// change goes through the document, so it shows as it happens and is one step of Undo.
const (
	toolCatalog  = "component_catalog"
	toolCreate   = "component_create"
	toolOpen     = "component_open"
	toolGet      = "component_get"
	toolSetTree  = "component_set_tree"
	toolSetNode  = "component_set_node"
	toolSetProps = "component_set_props"
	toolExpose   = "component_expose"
	toolPreview  = "component_preview"
	toolSave     = "component_save"
	toolDelete   = "component_delete"
)

// ComponentTools describes the tools for the MCP server.
func ComponentTools() []automation.ToolDefinition {
	empty := json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`)
	node := `{"type":"object","description":"A view node: id, type, props, style, children, and optionally events. A slot node marks where a use's children go. Write {name} in a value to read one of the component's properties."}`
	return []automation.ToolDefinition{
		{Name: toolCatalog, ReadOnly: true, Description: "List what a component can be built from. With type, say that component's properties, what they accept and its events.",
			Schema: json.RawMessage(`{"type":"object","properties":{"type":{"type":"string"}},"additionalProperties":false}`)},
		{Name: toolCreate, Description: "Start a new component in the Component Editor. Nothing reaches the project until component_save. Clone copies a project component or starts from a built-in widget.",
			Schema: json.RawMessage(`{"type":"object","properties":{"name":{"type":"string","description":"Lowercase words joined by hyphens, such as stat-tile"},"label":{"type":"string"},"description":{"type":"string"},"category":{"type":"string","enum":["project","layout","text","inputs","display"]},"clone":{"type":"string","description":"The type to start from"}},"required":["name"],"additionalProperties":false}`)},
		{Name: toolOpen, Description: "Open one of the project's components in the Component Editor.",
			Schema: json.RawMessage(`{"type":"object","properties":{"name":{"type":"string"}},"required":["name"],"additionalProperties":false}`)},
		{Name: toolGet, ReadOnly: true, Description: "Read the open component: its name, file, whether it is saved, details, properties, events, tree and problems.", Schema: empty},
		{Name: toolSetTree, Description: "Replace the component's whole tree. A node with no id gets one. It is not refused for not validating yet: the result carries ok and problems.",
			Schema: json.RawMessage(`{"type":"object","properties":{"root":` + node + `},"required":["root"],"additionalProperties":false}`)},
		{Name: toolSetNode, Description: "Change one node. Properties and styles named are set, and null removes one. Children, if given, replace its children.",
			Schema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"string","minLength":1},"props":{"type":"object"},"style":{"type":"object"},"children":{"type":"array","items":` + node + `}},"required":["id"],"additionalProperties":false}`)},
		{Name: toolSetProps, Description: "Replace what is given of the component's details, its list of properties and its events.",
			Schema: json.RawMessage(`{"type":"object","properties":{"label":{"type":"string"},"description":{"type":"string"},"category":{"type":"string"},"props":{"type":"array","items":{"type":"object","properties":{"name":{"type":"string"},"label":{"type":"string"},"type":{"type":"string"},"default":{},"help":{"type":"string"}},"required":["name"],"additionalProperties":false}},"events":{"type":"array","items":{"type":"string"}}},"additionalProperties":false}`)},
		{Name: toolExpose, Description: "Let each use set a property of an inner node, keeping its value as the default. With event instead of property, have that node's event raise a component event of this name, which fires with no Go written.",
			Schema: json.RawMessage(`{"type":"object","properties":{"node":{"type":"string","minLength":1},"property":{"type":"string"},"event":{"type":"string"},"name":{"type":"string"},"label":{"type":"string"}},"required":["node"],"additionalProperties":false}`)},
		{Name: toolPreview, ReadOnly: true, Description: "Look at the component: a PNG of the canvas and of each state, light and dark, as they are now.", Schema: empty},
		{Name: toolSave, Description: "Write views/components/<name>.component.json, once it would load. It is then in the Library, and a running application has it with no rebuild.", Schema: empty},
		{Name: toolDelete, Description: "Delete one of the project's components: its file leaves views/components and the Library. Refused while anything uses it, naming each file and how many, unless inline_uses replaces each use with a copy of its controls, so that views look the same. A built-in cannot be deleted. The person can undo it in Design until they close Constructor.",
			Schema: json.RawMessage(`{"type":"object","properties":{"name":{"type":"string","minLength":1},"inline_uses":{"type":"boolean"}},"required":["name"],"additionalProperties":false}`)},
	}
}

// IsComponentTool reports whether a method is one of ComponentTools.
func IsComponentTool(method string) bool {
	return slices.ContainsFunc(ComponentTools(), func(tool automation.ToolDefinition) bool { return tool.Name == method })
}

func decodeTool(args json.RawMessage, target any) error {
	if len(args) == 0 {
		return nil
	}
	decoder := json.NewDecoder(strings.NewReader(string(args)))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

// InvokeComponentTool runs a tool. It belongs on the UI goroutine.
func (e *Editor) InvokeComponentTool(method string, args json.RawMessage) (automation.Reply, error) {
	if !e.componentsAvailable() {
		return automation.Reply{}, errors.New("this project has no view files, so it cannot hold components: open a .view.json in Constructor")
	}
	if method == toolCatalog {
		return componentCatalog(args)
	}
	e.wizard.acceptAgent()
	if method == toolDelete {
		return e.toolDeleteComponent(args)
	}
	var reply automation.Reply
	var err error
	switch method {
	case toolCreate:
		err = e.toolCreateComponent(args)
	case toolOpen:
		err = e.toolOpenComponent(args)
	}
	if err != nil {
		return reply, err
	}
	c := e.component
	if c == nil {
		return reply, errors.New("no component is open: call component_create, or component_open for one in the project")
	}
	switch method {
	case toolSetTree:
		err = toolSetTreeOn(c.doc, args)
	case toolSetNode:
		err = toolSetNodeOn(c.doc, args)
	case toolSetProps:
		err = toolSetDetailsOn(c.doc, args)
	case toolExpose:
		err = toolExposeOn(c.doc, args)
	case toolSave:
		err = e.saveComponent()
		e.refresh()
	case toolPreview:
		return e.previewReply()
	case toolCreate, toolOpen, toolGet:
	default:
		return reply, fmt.Errorf("unknown tool %q", method)
	}
	if err != nil {
		return reply, err
	}
	if method != toolGet {
		e.inspectorDirty = true
	}
	return automation.Reply{Data: e.componentState()}, nil
}

// acceptAgent carries on from the wizard's last step: the agent's first call is the
// person's answer to it, and the component has to exist for that call to work on.
func (wz *componentWizard) acceptAgent() {
	if wz.open && wz.step == stepConnect && !wz.help {
		wz.finish()
	}
}

func (e *Editor) toolCreateComponent(args json.RawMessage) error {
	var in struct{ Name, Label, Description, Category, Clone string }
	if err := decodeTool(args, &in); err != nil {
		return err
	}
	if c := e.component; c != nil && c.name == in.Name {
		e.ShowStage(stageComponent)
		return nil
	}
	if problem := e.componentNameProblem(in.Name); problem != "" {
		return errors.New(problem)
	}
	component := blankComponent(in.Name)
	if in.Clone != "" {
		var err error
		if component, err = cloneComponent(in.Clone, in.Name); err != nil {
			return err
		}
	}
	component.Label = cmp.Or(in.Label, component.Label)
	component.Description = cmp.Or(in.Description, component.Description)
	if slices.Contains(viewdoc.ComponentCategories, in.Category) && in.Category != viewdoc.ProjectCategory {
		component.Category = in.Category
	}
	return e.openComponent(component, nil)
}

func (e *Editor) toolDeleteComponent(args json.RawMessage) (automation.Reply, error) {
	var in struct {
		Name       string `json:"name"`
		InlineUses bool   `json:"inline_uses"`
	}
	if err := decodeTool(args, &in); err != nil {
		return automation.Reply{}, err
	}
	if err := e.deleteComponent(in.Name, in.InlineUses); err != nil {
		return automation.Reply{}, err
	}
	return automation.Reply{Data: map[string]any{"deleted": in.Name}}, nil
}

func (e *Editor) toolOpenComponent(args json.RawMessage) error {
	var in struct{ Name string }
	if err := decodeTool(args, &in); err != nil {
		return err
	}
	if _, known := viewdoc.CurrentProjectComponents()[in.Name]; !known {
		return fmt.Errorf("this project has no component %q", in.Name)
	}
	e.editComponentFile(in.Name)
	if c := e.component; c == nil || c.name != in.Name {
		return errors.New(e.Status)
	}
	return nil
}

func toolSetTreeOn(doc *Document, args json.RawMessage) error {
	var in struct {
		Root *viewdoc.Node `json:"root"`
	}
	if err := decodeTool(args, &in); err != nil {
		return err
	}
	if in.Root == nil || in.Root.Type == "" {
		return errors.New("root must be a node with a type")
	}
	return doc.SetComponentTree("Agent: replace the tree", in.Root)
}

func toolSetNodeOn(doc *Document, args json.RawMessage) error {
	var in struct {
		ID       string          `json:"id"`
		Props    map[string]any  `json:"props"`
		Style    map[string]any  `json:"style"`
		Children []*viewdoc.Node `json:"children"`
	}
	if err := decodeTool(args, &in); err != nil {
		return err
	}
	return doc.edit("Agent: change "+in.ID, func(next *Document) error {
		node := next.Node(in.ID)
		if node == nil || node.ID == componentStageID {
			return fmt.Errorf("there is no node %q in this component", in.ID)
		}
		if node.Props == nil && len(in.Props) > 0 {
			node.Props = map[string]any{}
		}
		for key, value := range in.Props {
			if value == nil {
				delete(node.Props, key)
			} else {
				node.Props[key] = value
			}
		}
		if node.Style == nil && len(in.Style) > 0 {
			node.Style = map[string]string{}
		}
		for key, value := range in.Style {
			if value == nil {
				delete(node.Style, key)
			} else {
				node.Style[key] = fmt.Sprint(value)
			}
		}
		if in.Children != nil {
			node.Children = in.Children
			root := next.componentStage().Children[0]
			nameNodes(root)
		}
		return nil
	})
}

func toolSetDetailsOn(doc *Document, args json.RawMessage) error {
	var in struct {
		Label, Description, Category *string
		Props                        *[]viewdoc.ProjectProperty
		Events                       *[]string
	}
	if err := decodeTool(args, &in); err != nil {
		return err
	}
	return doc.editDetails("Agent: change the details", func(d *viewdoc.ProjectComponent) error {
		if in.Label != nil {
			d.Label = *in.Label
		}
		if in.Description != nil {
			d.Description = *in.Description
		}
		if in.Category != nil {
			d.Category = strings.TrimPrefix(*in.Category, viewdoc.ProjectCategory)
		}
		if in.Props != nil {
			d.Props = *in.Props
		}
		if in.Events != nil {
			d.Events = *in.Events
		}
		return nil
	})
}

func toolExposeOn(doc *Document, args json.RawMessage) error {
	var in struct{ Node, Property, Event, Name, Label string }
	if err := decodeTool(args, &in); err != nil {
		return err
	}
	switch {
	case in.Event != "":
		return doc.RaiseEvent(in.Node, in.Event, cmp.Or(in.Name, in.Event))
	case in.Property != "":
		return doc.ExposeProperty(in.Node, in.Property, cmp.Or(in.Name, in.Property), in.Label)
	}
	return errors.New("say which property or event to expose")
}

// componentState is what every tool answers with, so that an agent always has the
// tree and what is wrong with it.
func (e *Editor) componentState() map[string]any {
	c := e.component
	component, err := c.doc.component()
	if err != nil {
		return map[string]any{"name": c.name, "problems": []string{err.Error()}, "ok": false}
	}
	file := filepath.ToSlash(filepath.Join(viewdoc.ComponentsDir, c.name+viewdoc.ComponentExtension))
	problems := e.componentProblems()
	state := map[string]any{
		"name": c.name, "file": "views/" + file, "saved": c.disk != nil && !c.doc.Dirty(), "showing": e.stage == stageComponent,
		"label": component.Label, "description": component.Description, "category": cmp.Or(component.Category, viewdoc.ProjectCategory),
		"props": component.Props, "events": component.Events, "root": component.Root, "ok": len(problems) == 0, "problems": problems,
	}
	return state
}

// componentProblem is one thing wrong, in the shape wails_view_check gives it.
type componentProblem struct {
	Node     string `json:"node,omitempty"`
	Property string `json:"property,omitempty"`
	Message  string `json:"message"`
}

// componentProblems is what saving would refuse, then what a use would trip over.
func (e *Editor) componentProblems() []componentProblem {
	c := e.component
	problems := []componentProblem{}
	data, err := c.doc.componentFile()
	if err == nil {
		err = e.checkComponentLoads(c, data)
	}
	if err != nil {
		problems = append(problems, componentProblem{Message: err.Error()})
	}
	for _, issue := range e.componentIssues() {
		problems = append(problems, componentProblem{issue.NodeID, issue.Property, issue.Message})
	}
	return problems
}

// previewReply answers with the part of the window that shows the component, and the host
// takes the picture of it, because only the host has the frame.
func (e *Editor) previewReply() (automation.Reply, error) {
	if e.stage != stageComponent {
		return automation.Reply{}, errors.New("the person has gone to another part of Constructor, so the preview is not on screen: ask them to press the Component tab")
	}
	canvas, ok := e.Workspace.ContentBounds("canvas")
	panel, shown := e.Workspace.ContentBounds(componentPanelID)
	if !ok || !shown {
		return automation.Reply{}, errors.New("the Component panel is closed: ask the person to press Reset layout")
	}
	left, top := min(canvas.X, panel.X), min(canvas.Y, panel.Y)
	right, bottom := max(canvas.X+canvas.W, panel.X+panel.W), max(canvas.Y+canvas.H, panel.Y+panel.H)
	data := e.componentState()
	return automation.Reply{Data: data, Crop: &fluidui.Rect{X: left, Y: top, W: right - left, H: bottom - top}}, nil
}

type catalogEntry struct {
	Type        string `json:"type"`
	Label       string `json:"label"`
	Category    string `json:"category"`
	Description string `json:"description,omitempty"`
	Container   bool   `json:"container,omitempty"`
}

type catalogProperty struct {
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	Default any      `json:"default,omitempty"`
	Options []string `json:"options,omitempty"`
	Help    string   `json:"help,omitempty"`
}

func componentCatalog(args json.RawMessage) (automation.Reply, error) {
	var in struct{ Type string }
	if err := decodeTool(args, &in); err != nil {
		return automation.Reply{}, err
	}
	if in.Type == "" {
		entries := []catalogEntry{}
		for _, spec := range viewdoc.Components() {
			if clonable(spec) {
				entries = append(entries, catalogEntry{spec.Type, spec.Label, spec.Category, spec.Description, spec.Container})
			}
		}
		return automation.Reply{Data: map[string]any{"components": entries, "more": "Pass type for what one accepts. A slot node marks where a use's children go."}}, nil
	}
	spec, known := viewdoc.Component(in.Type)
	if !known {
		return automation.Reply{}, fmt.Errorf("there is no component %q", in.Type)
	}
	props := []catalogProperty{}
	for _, field := range viewdoc.RuntimeProps(spec) {
		props = append(props, catalogProperty{field.Key, field.Type, field.Default, field.Options, field.Help})
	}
	events := []string{}
	for _, event := range viewdoc.EventTargetsFor(spec.Type) {
		events = append(events, event.Name)
	}
	return automation.Reply{Data: map[string]any{"type": spec.Type, "label": spec.Label, "container": spec.Container, "children": spec.AllowedChildren, "props": props, "events": events}}, nil
}
