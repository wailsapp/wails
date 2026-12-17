package viewdoc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// Logic metadata uses the same camelCase JSON vocabulary as the Constructor
// project format. Extra fields are retained at each level so newer project
// writers can round-trip through this editor without data loss.
type ServiceReference struct {
	ID, Name, Package, Source, SourceDirectory, SourceFile string
	ImportPath, ModulePath, ProjectDirectory               string
	Methods                                                []ServiceMethod
	Extra                                                  map[string]json.RawMessage `json:"-"`
}

type ServiceMethod struct {
	Name, Doc, Signature string
	Params               []ServiceParam
	Returns              string
	Errors               bool
	Extra                map[string]json.RawMessage `json:"-"`
}

type ServiceParam struct {
	Name, Type string
	Extra      map[string]json.RawMessage `json:"-"`
}

type EventDefinition struct {
	Name, DataType, Description, Source string
	Extra                               map[string]json.RawMessage `json:"-"`
}

type LogicRule struct {
	ID, Name   string
	Enabled    bool
	Trigger    LogicTrigger
	Conditions []LogicCondition `json:"conditions,omitempty"`
	Actions    []LogicAction
	Notes      string
	Extra      map[string]json.RawMessage `json:"-"`
}

// LogicCondition is one of the small, portable predicates a rule can test.
// Extra retains fields written by newer project
// versions when an older native editor opens and saves the project.
type LogicCondition struct {
	Type  string                     `json:"type"`
	Left  string                     `json:"left,omitempty"`
	Right string                     `json:"right,omitempty"`
	Extra map[string]json.RawMessage `json:"-"`
}

func (c LogicCondition) MarshalJSON() ([]byte, error) {
	type wire struct {
		Type  string `json:"type"`
		Left  string `json:"left,omitempty"`
		Right string `json:"right,omitempty"`
	}
	return marshalExtra(wire{c.Type, c.Left, c.Right}, c.Extra, "type", "left", "right")
}

func (c *LogicCondition) UnmarshalJSON(data []byte) error {
	type wire struct {
		Type  string `json:"type"`
		Left  string `json:"left,omitempty"`
		Right string `json:"right,omitempty"`
	}
	var value wire
	extra, err := unmarshalExtra(data, &value, "type", "left", "right")
	if err == nil {
		*c = LogicCondition{Type: value.Type, Left: value.Left, Right: value.Right, Extra: extra}
	}
	return err
}

type LogicTrigger struct {
	Type   string                     `json:"type"`
	Params map[string]json.RawMessage `json:"params,omitempty"`
	Extra  map[string]json.RawMessage `json:"-"`
}

type LogicAction struct {
	ID       string                     `json:"id,omitempty"`
	Type     string                     `json:"type"`
	Params   map[string]json.RawMessage `json:"params,omitempty"`
	Then     []LogicAction              `json:"then,omitempty"`
	Else     []LogicAction              `json:"else,omitempty"`
	Disabled bool                       `json:"disabled,omitempty"`
	Extra    map[string]json.RawMessage `json:"-"`
}

func marshalExtra(value any, extra map[string]json.RawMessage, keys ...string) ([]byte, error) {
	return encodePreserved(value, extra, keys)
}
func unmarshalExtra(data []byte, target any, keys ...string) (map[string]json.RawMessage, error) {
	return decodePreserved(data, target, keys)
}

func (s ServiceReference) MarshalJSON() ([]byte, error) {
	type wire struct {
		ID               string          `json:"id,omitempty"`
		Name             string          `json:"name,omitempty"`
		Package          string          `json:"package,omitempty"`
		Source           string          `json:"source,omitempty"`
		SourceDirectory  string          `json:"sourceDirectory,omitempty"`
		SourceFile       string          `json:"sourceFile,omitempty"`
		ImportPath       string          `json:"importPath,omitempty"`
		ModulePath       string          `json:"modulePath,omitempty"`
		ProjectDirectory string          `json:"projectDirectory,omitempty"`
		Methods          []ServiceMethod `json:"methods,omitempty"`
	}
	return marshalExtra(wire{s.ID, s.Name, s.Package, s.Source, s.SourceDirectory, s.SourceFile, s.ImportPath, s.ModulePath, s.ProjectDirectory, s.Methods}, s.Extra, "id", "name", "package", "source", "sourceDirectory", "sourceFile", "importPath", "modulePath", "projectDirectory", "methods")
}
func (s *ServiceReference) UnmarshalJSON(data []byte) error {
	type wire struct {
		ID               string          `json:"id,omitempty"`
		Name             string          `json:"name,omitempty"`
		Package          string          `json:"package,omitempty"`
		Source           string          `json:"source,omitempty"`
		SourceDirectory  string          `json:"sourceDirectory,omitempty"`
		SourceFile       string          `json:"sourceFile,omitempty"`
		ImportPath       string          `json:"importPath,omitempty"`
		ModulePath       string          `json:"modulePath,omitempty"`
		ProjectDirectory string          `json:"projectDirectory,omitempty"`
		Methods          []ServiceMethod `json:"methods,omitempty"`
	}
	var v wire
	extra, err := unmarshalExtra(data, &v, "id", "name", "package", "source", "sourceDirectory", "sourceFile", "importPath", "modulePath", "projectDirectory", "methods")
	if err == nil {
		*s = ServiceReference{ID: v.ID, Name: v.Name, Package: v.Package, Source: v.Source, SourceDirectory: v.SourceDirectory, SourceFile: v.SourceFile, ImportPath: v.ImportPath, ModulePath: v.ModulePath, ProjectDirectory: v.ProjectDirectory, Methods: v.Methods, Extra: extra}
	}
	return err
}
func (m ServiceMethod) MarshalJSON() ([]byte, error) {
	type wire struct {
		Name      string         `json:"name"`
		Doc       string         `json:"doc,omitempty"`
		Signature string         `json:"signature,omitempty"`
		Params    []ServiceParam `json:"params,omitempty"`
		Returns   string         `json:"returns,omitempty"`
		Errors    bool           `json:"errors,omitempty"`
	}
	return marshalExtra(wire{m.Name, m.Doc, m.Signature, m.Params, m.Returns, m.Errors}, m.Extra, "name", "doc", "signature", "params", "returns", "errors")
}
func (m *ServiceMethod) UnmarshalJSON(data []byte) error {
	type wire struct {
		Name      string         `json:"name"`
		Doc       string         `json:"doc,omitempty"`
		Signature string         `json:"signature,omitempty"`
		Params    []ServiceParam `json:"params,omitempty"`
		Returns   string         `json:"returns,omitempty"`
		Errors    bool           `json:"errors,omitempty"`
	}
	var v wire
	extra, err := unmarshalExtra(data, &v, "name", "doc", "signature", "params", "returns", "errors")
	if err == nil {
		*m = ServiceMethod{Name: v.Name, Doc: v.Doc, Signature: v.Signature, Params: v.Params, Returns: v.Returns, Errors: v.Errors, Extra: extra}
	}
	return err
}
func (p ServiceParam) MarshalJSON() ([]byte, error) {
	type wire struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	return marshalExtra(wire{p.Name, p.Type}, p.Extra, "name", "type")
}
func (p *ServiceParam) UnmarshalJSON(data []byte) error {
	type wire struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	var v wire
	extra, err := unmarshalExtra(data, &v, "name", "type")
	if err == nil {
		*p = ServiceParam{Name: v.Name, Type: v.Type, Extra: extra}
	}
	return err
}
func (e EventDefinition) MarshalJSON() ([]byte, error) {
	type wire struct {
		Name        string `json:"name"`
		DataType    string `json:"dataType,omitempty"`
		Description string `json:"description,omitempty"`
		Source      string `json:"source,omitempty"`
	}
	return marshalExtra(wire{e.Name, e.DataType, e.Description, e.Source}, e.Extra, "name", "dataType", "description", "source")
}
func (e *EventDefinition) UnmarshalJSON(data []byte) error {
	type wire struct {
		Name        string `json:"name"`
		DataType    string `json:"dataType,omitempty"`
		Description string `json:"description,omitempty"`
		Source      string `json:"source,omitempty"`
	}
	var v wire
	extra, err := unmarshalExtra(data, &v, "name", "dataType", "description", "source")
	if err == nil {
		*e = EventDefinition{Name: v.Name, DataType: v.DataType, Description: v.Description, Source: v.Source, Extra: extra}
	}
	return err
}
func (r LogicRule) MarshalJSON() ([]byte, error) {
	type wire struct {
		ID         string           `json:"id"`
		Name       string           `json:"name"`
		Enabled    bool             `json:"enabled"`
		Trigger    LogicTrigger     `json:"trigger"`
		Conditions []LogicCondition `json:"conditions,omitempty"`
		Actions    []LogicAction    `json:"actions"`
		Notes      string           `json:"notes,omitempty"`
	}
	return marshalExtra(wire{r.ID, r.Name, r.Enabled, r.Trigger, r.Conditions, r.Actions, r.Notes}, r.Extra, "id", "name", "enabled", "trigger", "conditions", "actions", "notes")
}
func (r *LogicRule) UnmarshalJSON(data []byte) error {
	type wire struct {
		ID         string           `json:"id"`
		Name       string           `json:"name"`
		Enabled    bool             `json:"enabled"`
		Trigger    LogicTrigger     `json:"trigger"`
		Conditions []LogicCondition `json:"conditions,omitempty"`
		Actions    []LogicAction    `json:"actions"`
		Notes      string           `json:"notes,omitempty"`
	}
	var v wire
	extra, err := unmarshalExtra(data, &v, "id", "name", "enabled", "trigger", "conditions", "actions", "notes")
	if err == nil {
		*r = LogicRule{ID: v.ID, Name: v.Name, Enabled: v.Enabled, Trigger: v.Trigger, Conditions: v.Conditions, Actions: v.Actions, Notes: v.Notes, Extra: extra}
	}
	return err
}
func (t LogicTrigger) MarshalJSON() ([]byte, error) {
	type wire struct {
		Type   string                     `json:"type"`
		Params map[string]json.RawMessage `json:"params,omitempty"`
	}
	return marshalExtra(wire{t.Type, t.Params}, t.Extra, "type", "params")
}
func (t *LogicTrigger) UnmarshalJSON(data []byte) error {
	type wire struct {
		Type   string                     `json:"type"`
		Params map[string]json.RawMessage `json:"params,omitempty"`
	}
	var v wire
	extra, err := unmarshalExtra(data, &v, "type", "params")
	if err == nil {
		*t = LogicTrigger{Type: v.Type, Params: v.Params, Extra: extra}
	}
	return err
}
func (a LogicAction) MarshalJSON() ([]byte, error) {
	type wire struct {
		ID       string                     `json:"id,omitempty"`
		Type     string                     `json:"type"`
		Params   map[string]json.RawMessage `json:"params,omitempty"`
		Then     []LogicAction              `json:"then,omitempty"`
		Else     []LogicAction              `json:"else,omitempty"`
		Disabled bool                       `json:"disabled,omitempty"`
	}
	return marshalExtra(wire{a.ID, a.Type, a.Params, a.Then, a.Else, a.Disabled}, a.Extra, "id", "type", "params", "then", "else", "disabled")
}
func (a *LogicAction) UnmarshalJSON(data []byte) error {
	type wire struct {
		ID       string                     `json:"id,omitempty"`
		Type     string                     `json:"type"`
		Params   map[string]json.RawMessage `json:"params,omitempty"`
		Then     []LogicAction              `json:"then,omitempty"`
		Else     []LogicAction              `json:"else,omitempty"`
		Disabled bool                       `json:"disabled,omitempty"`
	}
	var v wire
	extra, err := unmarshalExtra(data, &v, "id", "type", "params", "then", "else", "disabled")
	if err == nil {
		*a = LogicAction{ID: v.ID, Type: v.Type, Params: v.Params, Then: v.Then, Else: v.Else, Disabled: v.Disabled, Extra: extra}
	}
	return err
}

func decodeLogic[T any](raw json.RawMessage, name string) ([]T, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return []T{}, nil
	}
	var result []T
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("%s must be a JSON array: %w", name, err)
	}
	if result == nil {
		result = []T{}
	}
	return result, nil
}

func (p *Project) Logic() ([]ServiceReference, []EventDefinition, []LogicRule, error) {
	if p == nil {
		return nil, nil, nil, fmt.Errorf("project is required")
	}
	services, err := decodeLogic[ServiceReference](p.Extra["services"], "services")
	if err != nil {
		return nil, nil, nil, err
	}
	events, err := decodeLogic[EventDefinition](p.Extra["events"], "events")
	if err != nil {
		return nil, nil, nil, err
	}
	rules, err := decodeLogic[LogicRule](p.Extra["rules"], "rules")
	if err != nil {
		return nil, nil, nil, err
	}
	return services, events, rules, nil
}

// ValidateLogic checks references without rejecting unknown rule/action types,
// which may belong to a newer Constructor catalogue.
func (p *Project) ValidateLogic() []Issue {
	services, events, rules, err := p.Logic()
	if err != nil {
		return []Issue{{Message: err.Error()}}
	}
	serviceMethods := map[string]map[string]bool{}
	for _, s := range services {
		id := FirstNonEmpty(s.ID, s.Name)
		if id == "" {
			continue
		}
		methods := map[string]bool{}
		for _, m := range s.Methods {
			if m.Name != "" {
				methods[m.Name] = true
			}
		}
		serviceMethods[id] = methods
	}
	eventNames := map[string]bool{}
	for _, e := range events {
		if e.Name != "" {
			eventNames[e.Name] = true
		}
	}
	fileAssociations := map[string]bool{}
	urlSchemes := map[string]bool{}
	if settings, err := p.Settings(); err == nil {
		for _, extension := range settings.FileAssociationExtensions() {
			fileAssociations[extension] = true
		}
		for _, scheme := range settings.URLSchemeNames() {
			urlSchemes[scheme] = true
		}
	}
	nodeIDs := map[string]bool{}
	for _, w := range p.Windows {
		if w.Root != nil {
			w.Root.Walk(func(n *Node) bool { nodeIDs[n.ID] = true; return true })
		}
	}
	menuIDs := map[string]bool{}
	if menus, err := p.Menus(); err == nil {
		var collect func([]MenuItem)
		collect = func(items []MenuItem) {
			for _, item := range items {
				if item.ID != "" {
					menuIDs[item.ID] = true
				}
				collect(item.Items)
			}
		}
		for _, menu := range menus {
			collect(menu.Items)
		}
	}
	var issues []Issue
	for _, r := range rules {
		for i, condition := range r.Conditions {
			if !supportedLogicCondition(condition.Type) {
				issues = append(issues, Issue{Message: fmt.Sprintf("Rule %q condition %d uses unsupported operator %q; supported operators are equals, notEquals, contains, truthy, and platform.", r.Name, i+1, condition.Type)})
			}
			if strings.TrimSpace(condition.Left) == "" {
				issues = append(issues, Issue{Message: fmt.Sprintf("Rule %q condition %d needs a value to check.", r.Name, i+1)})
			}
			if (condition.Type == "equals" || condition.Type == "notEquals" || condition.Type == "contains") && strings.TrimSpace(condition.Right) == "" {
				issues = append(issues, Issue{Message: fmt.Sprintf("Rule %q condition %d needs a comparison value.", r.Name, i+1)})
			}
			if condition.Type == "platform" && !SupportedLogicPlatform(strings.ToLower(strings.TrimSpace(condition.Left))) {
				issues = append(issues, Issue{Message: fmt.Sprintf("Rule %q condition %d has unsupported platform %q; use macos, windows, linux, ios, or android.", r.Name, i+1, condition.Left)})
			}
		}
		trigger := r.Trigger
		if trigger.Type == "event" {
			name := StringParam(trigger.Params, "name")
			if name == "" || !eventNames[name] {
				issues = append(issues, Issue{Message: fmt.Sprintf("Rule %q listens to missing event %q", r.Name, name)})
			}
		}
		if trigger.Type == "menu" {
			item := StringParam(trigger.Params, "item")
			if item == "" || !menuIDs[item] {
				issues = append(issues, Issue{Message: fmt.Sprintf("Rule %q targets missing menu item %q", r.Name, item)})
			}
		}
		if trigger.Type == "file" {
			extension := NormalizeFileExtension(StringParam(trigger.Params, "extension"))
			if validateFileExtension(extension) != nil {
				issues = append(issues, Issue{Message: fmt.Sprintf("Rule %q has a malformed file extension %q; use a value such as .txt", r.Name, StringParam(trigger.Params, "extension"))})
			} else if !fileAssociations[extension] {
				issues = append(issues, Issue{Message: fmt.Sprintf("Rule %q references undeclared file association %q; add it to the project settings", r.Name, extension)})
			}
		}
		if trigger.Type == "url" {
			scheme := NormalizeURLScheme(StringParam(trigger.Params, "scheme"))
			if validateURLScheme(scheme) != nil {
				issues = append(issues, Issue{Message: fmt.Sprintf("Rule %q has a malformed URL scheme %q; use a value such as myapp", r.Name, StringParam(trigger.Params, "scheme"))})
			} else if !urlSchemes[scheme] {
				issues = append(issues, Issue{Message: fmt.Sprintf("Rule %q references undeclared URL scheme %q; add it to the project settings", r.Name, scheme)})
			}
		}
		node := StringParam(trigger.Params, "node")
		if trigger.Type == "element" && (node == "" || !nodeIDs[node]) {
			issues = append(issues, Issue{NodeID: node, Message: fmt.Sprintf("Rule %q targets missing element %q", r.Name, node)})
		}
		for _, a := range r.Actions {
			validateLogicAction(a, r.Name, node, serviceMethods, eventNames, &issues)
		}
	}
	return issues
}

func supportedLogicCondition(operator string) bool {
	switch operator {
	case "equals", "notEquals", "contains", "truthy", "platform":
		return true
	default:
		return false
	}
}

func SupportedLogicPlatform(platform string) bool {
	switch platform {
	case "macos", "windows", "linux", "ios", "android":
		return true
	default:
		return false
	}
}

func validateLogicAction(a LogicAction, rule, node string, services map[string]map[string]bool, events map[string]bool, issues *[]Issue) {
	switch a.Type {
	case "service.call":
		service, method := StringParam(a.Params, "service"), StringParam(a.Params, "method")
		if service == "" || services[service] == nil {
			*issues = append(*issues, Issue{NodeID: node, Message: fmt.Sprintf("Rule %q calls missing service %q", rule, service)})
		} else if method == "" || !services[service][method] {
			*issues = append(*issues, Issue{NodeID: node, Message: fmt.Sprintf("Rule %q calls missing method %q on %s", rule, method, service)})
		}
	case "event.emit":
		name := StringParam(a.Params, "name")
		if name == "" || !events[name] {
			*issues = append(*issues, Issue{NodeID: node, Message: fmt.Sprintf("Rule %q emits missing event %q", rule, name)})
		}
	}
	for _, child := range a.Then {
		validateLogicAction(child, rule, node, services, events, issues)
	}
	for _, child := range a.Else {
		validateLogicAction(child, rule, node, services, events, issues)
	}
}

func StringParam(params map[string]json.RawMessage, key string) string {
	var value string
	_ = json.Unmarshal(params[key], &value)
	return strings.TrimSpace(value)
}
func RawParams(values map[string]any) map[string]json.RawMessage {
	result := make(map[string]json.RawMessage, len(values))
	for key, value := range values {
		data, err := json.Marshal(value)
		if err == nil {
			result[key] = data
		}
	}
	return result
}
func FirstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
func (p *Project) SetLogic(services []ServiceReference, events []EventDefinition, rules []LogicRule) error {
	if p == nil {
		return fmt.Errorf("project is required")
	}
	next := make(map[string]json.RawMessage, len(p.Extra)+3)
	for k, v := range p.Extra {
		next[k] = v
	}
	for key, value := range map[string]any{"services": services, "events": events, "rules": rules} {
		b, err := json.Marshal(value)
		if err != nil {
			return err
		}
		next[key] = b
	}
	p.Extra = next
	return nil
}

func FormatLogic(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "[]"
	}
	var formatted bytes.Buffer
	if err := json.Indent(&formatted, raw, "", "  "); err != nil {
		return "[]"
	}
	return formatted.String()
}
