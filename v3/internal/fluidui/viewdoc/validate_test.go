package viewdoc

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func issueOn(t *testing.T, issues []Issue, property string) Issue {
	t.Helper()
	index := slices.IndexFunc(issues, func(issue Issue) bool { return issue.Property == property })
	if index < 0 {
		t.Fatalf("nothing about %q in %v", property, issues)
	}
	return issues[index]
}

// A new control, and every default the catalogue holds, must load.
func TestEveryCatalogueDefaultPassesValidation(t *testing.T) {
	for _, spec := range Components() {
		t.Run(spec.Type, func(t *testing.T) {
			node, err := NewNode(spec.Type, "n")
			if err != nil {
				t.Fatal(err)
			}
			node.Walk(func(child *Node) bool {
				if issues := ValidateNode(child); len(issues) > 0 {
					t.Errorf("%s: %v", child.Type, issues)
				}
				return true
			})
			defaults := map[string]any{}
			for _, field := range spec.Props {
				defaults[field.Key] = field.Default
			}
			if issues := ValidateNode(&Node{ID: "n", Type: spec.Type, Props: defaults}); len(issues) > 0 {
				t.Errorf("property defaults: %v", issues)
			}
			if issues := ValidateNode(&Node{ID: "n", Type: spec.Type, Props: spec.Defaults}); len(issues) > 0 {
				t.Errorf("component defaults: %v", issues)
			}
		})
	}
}

func TestNewProjectPassesValidation(t *testing.T) {
	NewProject().Windows[0].Root.Walk(func(node *Node) bool {
		if issues := ValidateNode(node); len(issues) > 0 {
			t.Errorf("%s: %v", node.ID, issues)
		}
		return true
	})
}

func TestEveryRuntimeIgnoredPropertyIsInTheCatalogue(t *testing.T) {
	for typeName, properties := range runtimeIgnored {
		spec, ok := Component(typeName)
		if !ok {
			t.Errorf("%s is not a component", typeName)
			continue
		}
		for property, reason := range properties {
			if !slices.ContainsFunc(spec.Props, func(field PropertySpec) bool { return field.Key == property }) {
				t.Errorf("%s has no property %s", typeName, property)
			}
			if reason == "" {
				t.Errorf("%s.%s gives no reason", typeName, property)
			}
		}
	}
	for typeName, properties := range runtimeIgnoredOptions {
		spec, _ := Component(typeName)
		for property, options := range properties {
			index := slices.IndexFunc(spec.Props, func(field PropertySpec) bool { return field.Key == property })
			if index < 0 {
				t.Fatalf("%s has no property %s", typeName, property)
			}
			for option := range options {
				if !slices.Contains(spec.Props[index].Options, option) {
					t.Errorf("%s.%s has no option %s", typeName, property, option)
				}
			}
		}
	}
}

// What the compiler honours is what validation accepts, so strict options break
// nothing that worked.
func TestEveryHonouredValueIsOffered(t *testing.T) {
	offered := func(typeName, key string) []string {
		spec, _ := Component(typeName)
		return spec.Props[slices.IndexFunc(spec.Props, func(field PropertySpec) bool { return field.Key == key })].Options
	}
	for _, test := range []struct {
		typeName, key string
		honoured      []string
	}{
		{"text", "size", []string{"xs", "sm", "md", "lg", "xl"}},
		{"text", "weight", []string{"normal", "medium", "semibold", "bold", "100", "900"}},
		{"row", "align", alignValues},
		{"column", "justify", justifyValues},
		{"badge", "variant", []string{"primary", "secondary", "destructive", "ghost", "link", "outline", "danger"}},
		{"button", "variant", []string{"primary", "secondary", "outline", "ghost", "danger", "destructive", "link"}},
		{"iconbutton", "variant", []string{"destructive", "link"}},
		{"image", "fit", []string{"cover", "contain", "fill", "none", "scale-down"}},
	} {
		for _, value := range test.honoured {
			if !slices.Contains(offered(test.typeName, test.key), value) {
				t.Errorf("%s.%s does not offer %s", test.typeName, test.key, value)
			}
		}
	}
}

func TestValidationTeaches(t *testing.T) {
	for name, test := range map[string]struct {
		node     Node
		property string
		want     []string
	}{
		"misspelt property": {Node{Type: "button", Props: map[string]any{"lable": "Save"}}, "lable", []string{"did you mean label?"}},
		"unknown property":  {Node{Type: "button", Props: map[string]any{"zzzzzzzz": "Save"}}, "zzzzzzzz", []string{"a button has label, icon"}},
		"bad enum":          {Node{Type: "badge", Props: map[string]any{"size": "icon"}}, "size", []string{`invalid value "icon"`, "sm, md"}},
		"misspelt enum":     {Node{Type: "badge", Props: map[string]any{"variant": "secondry"}}, "variant", []string{"neutral", "did you mean secondary?"}},
		"bad icon":          {Node{Type: "button", Props: map[string]any{"icon": "sparklez"}}, "icon", []string{`unknown icon "sparklez"`, "did you mean sparkle"}},
		"alias is an icon":  {Node{Type: "button", Props: map[string]any{"icon": "rows", "disabled": "yes"}}, "disabled", []string{"true or false"}},
		"number for text":   {Node{Type: "button", Props: map[string]any{"label": 3.}}, "label", []string{"must be text", "number 3"}},
		"text for number":   {Node{Type: "heading", Props: map[string]any{"level": "2"}}, "level", []string{"must be a number"}},
		"out of range":      {Node{Type: "heading", Props: map[string]any{"level": 9.}}, "level", []string{"from 1 to 6", "not 9"}},
		"bad list":          {Node{Type: "select", Props: map[string]any{"options": []any{"a", 2.}}}, "options", []string{"entry 2 must be text"}},
		"bad rows":          {Node{Type: "table", Props: map[string]any{"rows": []any{3.}}}, "rows", []string{"row 1"}},
		"bad length":        {Node{Type: "card", Props: map[string]any{"padding": "wide"}}, "padding", []string{"16px"}},
		"percent spacing":   {Node{Type: "row", Props: map[string]any{"gap": "10%"}}, "gap", []string{"16px"}},
		"bad colour":        {Node{Type: "icon", Props: map[string]any{"color": "reddish"}}, "color", []string{"not a colour"}},
		"hidden property":   {Node{Type: "titlebar", Props: map[string]any{"macInset": true}}, "macInset", []string{"not available in view files", "platform-specific"}},
		"hidden option":     {Node{Type: "tabs", Props: map[string]any{"variant": "pills"}}, "variant", []string{"not available in view files", "segmented"}},
		"misspelt style":    {Node{Type: "button", Style: map[string]string{"colr": "red"}}, "colr", []string{"unknown style property", "did you mean color?"}},
		"bad style length":  {Node{Type: "button", Style: map[string]string{"margin-top": "lots"}}, "margin-top", []string{"16px"}},
		"other style name":  {Node{Type: "button", Style: map[string]string{"bg": "red"}}, "bg", []string{"unknown style property; did you mean background?"}},
		"tooltip in props":  {Node{Type: "button", Props: map[string]any{"tooltip": "Saves"}}, "tooltip", []string{`tooltip is a key of the node, beside props, not one of its props: {"id": "…", "type": "…", "tooltip": "Saves the note", "props": {…}}`}},
		"hidden in props":   {Node{Type: "button", Props: map[string]any{"hidden": true}}, "hidden", []string{"hidden is a key of the node"}},
		"bad style colour":  {Node{Type: "button", Style: map[string]string{"background": "linear-gradient(red, blue)"}}, "background", []string{"not a colour"}},
		"bad style choice":  {Node{Type: "row", Style: map[string]string{"align-items": "middle"}}, "align-items", []string{"use one of", "center"}},
	} {
		t.Run(name, func(t *testing.T) {
			test.node.ID = "n"
			issue := issueOn(t, ValidateNode(&test.node), test.property)
			for _, want := range test.want {
				if !strings.Contains(issue.Message, want) {
					t.Errorf("%q does not contain %q", issue.Message, want)
				}
			}
		})
	}
}

func TestValidationAcceptsWhatTheRendererDoes(t *testing.T) {
	for name, node := range map[string]Node{
		"alias icon":       {Type: "button", Props: map[string]any{"icon": "edit"}},
		"numeric weight":   {Type: "text", Props: map[string]any{"weight": 700.}},
		"list as text":     {Type: "select", Props: map[string]any{"options": "a\nb"}},
		"pipe option":      {Type: "select", Props: map[string]any{"options": []any{"a|Apple"}}},
		"null":             {Type: "image", Props: map[string]any{"src": nil}},
		"theme colour":     {Type: "icon", Props: map[string]any{"color": "var(--w-accent)"}},
		"four edges":       {Type: "card", Props: map[string]any{"padding": "1px 2px 3px 4rem"}},
		"percent width":    {Type: "image", Props: map[string]any{"width": "50%", "height": "auto"}},
		"default hidden":   {Type: "titlebar", Props: map[string]any{"macInset": false, "bordered": true}},
		"auto margin":      {Type: "row", Style: map[string]string{"margin": "0 auto"}},
		"plain border":     {Type: "card", Style: map[string]string{"border": "1px solid #ccc", "box-shadow": "0 2px 4px #00000022"}},
		"scroll overflow":  {Type: "scroll", Style: map[string]string{"overflow": "hidden"}},
		"clipped card":     {Type: "card", Style: map[string]string{"overflow": "hidden"}},
		"clipped column":   {Type: "column", Style: map[string]string{"overflow": "clip"}},
		"every text align": {Type: "text", Style: map[string]string{"text-align": "right", "font-weight": "600", "flex": "1 1 auto"}},
	} {
		t.Run(name, func(t *testing.T) {
			node.ID = "n"
			if issues := ValidateNode(&node); len(issues) > 0 {
				t.Fatal(issues)
			}
		})
	}
}

// Each name is a promise to anyone reading wails3 edit list, so each must change
// what is built.
func TestEveryListedStyleHasAnEffect(t *testing.T) {
	samples := map[string]string{"width": "10px", "height": "10px", "min-width": "10px", "min-height": "10px", "max-width": "10px", "max-height": "10px", "flex-basis": "10px",
		"padding": "3px", "padding-top": "3px", "padding-right": "3px", "padding-bottom": "3px", "padding-left": "3px",
		"margin": "3px", "margin-top": "3px", "margin-right": "3px", "margin-bottom": "3px", "margin-left": "3px",
		"gap": "3px", "row-gap": "3px", "column-gap": "3px",
		"align-self": "end", "align-items": "end", "justify-content": "end", "flex-direction": "row", "flex-wrap": "wrap", "flex": "2", "flex-grow": "2", "flex-shrink": "2",
		"opacity": "0.5", "font-size": "30px", "font-weight": "bold", "background": "#123456", "background-color": "#123456", "background-size": "cover", "background-repeat": "no-repeat", "background-position": "center", "color": "#123456",
		"border": "2px solid #123456", "border-color": "#123456", "border-width": "2px", "border-radius": "9px", "box-shadow": "0 2px 8px #123456", "overflow": "hidden"}
	build := func(style map[string]string) string {
		window := &Window{ID: "w", Width: 300, Height: 200, Root: &Node{ID: "page", Type: "page", Children: []*Node{{ID: "n", Type: "text", Props: map[string]any{"text": "x"}, Style: style}}}}
		widgets, _, err := BuildWidgets(window, "", false)
		if err != nil {
			t.Fatal(err)
		}
		index := slices.IndexFunc(widgets, func(w *fluidui.Widget) bool { return w.ID == WidgetID("n") })
		w := widgets[index]
		data, err := json.Marshal([]any{w.Flex, w.Size, w.Weight, w.Opacity, w.Surface, w.Theme, w.Recolor, w.ClipContent})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	plain := build(nil)
	for _, key := range StyleProperties() {
		if key == "text-align" {
			continue // It is held inside a paint function, so it cannot be compared.
		}
		sample, ok := samples[key]
		if !ok {
			t.Errorf("%s has no sample", key)
			continue
		}
		style := map[string]string{key: sample}
		if key == "border-color" {
			style["border-width"] = "2px"
		}
		if key == "border-color" && build(style) == build(map[string]string{"border-width": "2px"}) || key != "border-color" && build(style) == plain {
			t.Errorf("%s changes nothing", key)
		}
	}
}

func TestOverflowProblems(t *testing.T) {
	for name, test := range map[string]struct{ typeName, value, want string }{
		"scrolling":   {"card", "auto", "Scroll area"},
		"scroll":      {"column", "scroll", "Scroll area"},
		"no children": {"button", "hidden", "only a component with children"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := styleProblem(test.typeName, "overflow", test.value); !strings.Contains(got, test.want) {
				t.Fatalf("%q", got)
			}
		})
	}
	if got := styleProblem("button", "overflow", "visible"); got != "" {
		t.Fatal(got)
	}
}

func TestStyleListIsACopy(t *testing.T) {
	StyleProperties()[0] = "changed"
	if styleProperties[0] == "changed" {
		t.Fatal("the caller reached the shared list")
	}
}

func TestIconMessagesAlwaysGiveAWayForward(t *testing.T) {
	for name, want := range map[string]string{
		"chevron-rigth": "did you mean chevron-right?",
		"circle-plsu":   "did you mean circle-plus?",
		"qqqqqq":        "wails3 edit list shows every icon",
	} {
		if got := iconProblem(name); !strings.Contains(got, want) {
			t.Errorf("%s: %q lacks %q", name, got, want)
		}
	}
	// A name Lucide retired draws as the icon it became, and the render check
	// notes it with a fix (TestARetiredIconGetsAUseIconFix).
	if got := iconProblem("plus-circle"); got != "" {
		t.Errorf("plus-circle: %q; want it to draw as circle-plus", got)
	}
	names := IconNames()
	if !slices.IsSorted(names) || !slices.Contains(names, "circle-plus") {
		t.Fatalf("%d icons, sorted %v", len(names), slices.IsSorted(names))
	}
}

func TestUnknownNodeKeysAreReportedWithTheNearestKey(t *testing.T) {
	var node Node
	if err := json.Unmarshal([]byte(`{"id": "n", "type": "button", "prop": {"label": "x"}, "Style": {}, "zzzzzz": 1,
	  "bindings": {}, "events": {}, "emits": {}}`), &node); err != nil {
		t.Fatal(err)
	}
	messages := []string{}
	for _, issue := range ValidateNode(&node) {
		if issue.Note || issue.NodeID != "n" {
			t.Errorf("%+v", issue)
		}
		messages = append(messages, issue.Message)
	}
	want := []string{`"Style" is not a node key; did you mean style?`, `"prop" is not a node key; did you mean props?`}
	if len(messages) != 3 || !slices.Equal(messages[:2], want) || !strings.Contains(messages[2], `"zzzzzz" is not a node key; use id, type,`) {
		t.Fatalf("%q", messages)
	}
}

func TestUnknownKeysAreKeptWhenSaved(t *testing.T) {
	var node Node
	if err := json.Unmarshal([]byte(`{"id": "n", "type": "button", "prop": {"label": "x"}}`), &node); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(node)
	if err != nil || !strings.Contains(string(data), `"prop":{"label":"x"}`) {
		t.Fatalf("%s, %v", data, err)
	}
}

func TestProjectAndWindowKeysAreNotesThatLeaveTheFileWorking(t *testing.T) {
	var project Project
	if err := json.Unmarshal([]byte(`{"version": 1, "name": "T", "require": [], "theme": {}, "requires": [],
	  "windows": [{"id": "main", "titel": "x", "resizable": true}]}`), &project); err != nil {
		t.Fatal(err)
	}
	issues := ValidateProject(&project)
	if len(issues) != 2 || !issues[0].Note || !issues[1].Note {
		t.Fatalf("%+v", issues)
	}
	if got := issues[0].Message; got != `"require" is not a project key; did you mean requires?` {
		t.Fatal(got)
	}
	if got := issues[1].Message; got != `window "main": "titel" is not a window key; did you mean title?` {
		t.Fatal(got)
	}
}

// Constructor writes more than a hand-written view uses, and must not be told off
// for its own files.
func TestKeysConstructorWritesAreKnown(t *testing.T) {
	data, err := os.ReadFile("../constructor/testdata/settings-hub.json")
	if err != nil {
		t.Fatal(err)
	}
	var loaded Project
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatal(err)
	}
	created := NewProject()
	if err := created.SetLogic(nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := created.SetDatabase(DatabaseSchema{}); err != nil {
		t.Fatal(err)
	}
	for _, project := range []*Project{&loaded, created} {
		if issues := ValidateProject(project); len(issues) > 0 {
			t.Errorf("%+v", issues)
		}
		for _, window := range project.Windows {
			window.Root.Walk(func(node *Node) bool {
				if issues := nodeKeyIssues(node); len(issues) > 0 {
					t.Errorf("%+v", issues)
				}
				return true
			})
		}
	}
}

func TestEveryStyleNameIsUnderstood(t *testing.T) {
	for _, key := range styleProperties {
		if strings.HasPrefix(styleProblem("button", key, "x"), "unknown") {
			t.Errorf("%s is listed but unknown", key)
		}
	}
}

func TestRuntimePropsOmitWhatIsIgnored(t *testing.T) {
	spec, _ := Component("titlebar")
	offered := RuntimeProps(spec)
	if slices.ContainsFunc(offered, func(field PropertySpec) bool { return field.Key == "macInset" }) {
		t.Fatal("macInset is offered")
	}
	if !slices.ContainsFunc(spec.Props, func(field PropertySpec) bool { return field.Key == "macInset" }) {
		t.Fatal("a constructor.json project lost macInset")
	}
	spec, _ = Component("tabs")
	index := slices.IndexFunc(RuntimeProps(spec), func(field PropertySpec) bool { return field.Key == "variant" })
	if slices.Contains(RuntimeProps(spec)[index].Options, "pills") {
		t.Fatal("pills is offered")
	}
	if original := spec.Props[slices.IndexFunc(spec.Props, func(field PropertySpec) bool { return field.Key == "variant" })]; !slices.Contains(original.Options, "pills") {
		t.Fatal("hiding an option changed the catalogue")
	}
}

func TestExpandAllReportsEveryMisuse(t *testing.T) {
	components := ProjectComponents{}
	component, err := ParseProjectComponent("stat-tile", []byte(`{"version": 1, "events": ["press"], "props": [{"name": "caption"}],
	  "root": {"id": "box", "type": "column", "children": [{"id": "t", "type": "text", "props": {"text": "{caption}"}}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	components["stat-tile"] = component
	root := &Node{ID: "page", Type: "page", Children: []*Node{
		{ID: "a", Type: "stat-tile", Props: map[string]any{"captoin": "x", "other": "y"}},
		{ID: "b", Type: "stat-tile", Props: map[string]any{"captoin": "x"}},
	}}
	expanded, issues, err := components.ExpandAll(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 3 {
		t.Fatalf("issues = %v", issues)
	}
	if issues[0].NodeID != "a" || issues[0].Property != "captoin" || !strings.Contains(issues[0].Message, "did you mean caption?") {
		t.Fatalf("issue = %+v", issues[0])
	}
	if len(expanded.Children) != 2 || expanded.Children[0].Type != "column" {
		t.Fatalf("expansion stopped: %+v", expanded)
	}
	if _, err := components.Expand(root); err == nil {
		t.Fatal("Expand accepted an unknown property")
	}
}

func TestWholeReferenceFitsATextProperty(t *testing.T) {
	component, err := ParseProjectComponent("counter", []byte(`{"version": 1, "props": [{"name": "count", "type": "number", "default": 3}],
	  "root": {"id": "box", "type": "text", "props": {"text": "{count}"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	expanded, err := ProjectComponents{"counter": component}.Expand(&Node{ID: "c", Type: "counter"})
	if err != nil {
		t.Fatal(err)
	}
	if issues := ValidateNode(expanded); len(issues) > 0 {
		t.Fatal(issues)
	}
	if expanded.Props["text"] != "3" {
		t.Fatalf("text = %#v", expanded.Props["text"])
	}
}

func TestCheckComponentFindsMistakesNoViewUses(t *testing.T) {
	component, err := ParseProjectComponent("tile", []byte(`{"version": 1, "props": [{"name": "tone"}],
	  "root": {"id": "box", "type": "column", "children": [
	    {"id": "fine", "type": "badge", "props": {"variant": "{tone}"}},
	    {"id": "typo", "type": "badge", "props": {"lable": "x"}},
	    {"id": "odd", "type": "buton"},
	    {"id": "there", "type": "slot"},
	    {"id": "dropped", "type": "dropzone"},
	    {"id": "bad", "type": "text", "props": {"text": "ok"}, "style": {"colr": "red"}}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	issues := ProjectComponents{"tile": component}.CheckComponent(component)
	if len(issues) != 4 {
		t.Fatalf("issues = %v", issues)
	}
	for property, want := range map[string]string{"lable": "a badge has text", "type": "did you mean button?", "colr": "did you mean color?", "": "not supported at runtime"} {
		if issue := issueOn(t, issues, property); !strings.Contains(issue.Message, want) {
			t.Errorf("%s: %q", property, issue.Message)
		}
	}
}

func TestBoundPropertyKeepsTheComponentDefault(t *testing.T) {
	component, err := ParseProjectComponent("tile", []byte(`{"version": 1, "props": [{"name": "value", "default": "--"}, {"name": "caption"}],
	  "root": {"id": "box", "type": "column", "children": [
	    {"id": "value", "type": "text", "props": {"text": "{value}"}},
	    {"id": "caption", "type": "text", "props": {"text": "{caption}"}}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	var use Node
	source := `{"id": "t", "type": "tile", "bindings": {"value": {"source": "a", "mode": "oneWay"}, "caption": {"source": "b", "mode": "oneWay"}}}`
	if err := json.Unmarshal([]byte(source), &use); err != nil {
		t.Fatal(err)
	}
	expanded, err := ProjectComponents{"tile": component}.Expand(&use)
	if err != nil {
		t.Fatal(err)
	}
	value, caption := expanded.Children[0], expanded.Children[1]
	if value.Props["text"] != "--" || value.Extra["bindings"] == nil {
		t.Fatalf("value = %+v", value)
	}
	// With no default of its own, the inner component's default shows in a design.
	if _, set := caption.Props["text"]; set {
		t.Fatalf("an empty default hid the inner one: %+v", caption.Props)
	}
}

func TestNotesAreClassified(t *testing.T) {
	window := &Window{Width: 300, Height: 300, Root: &Node{ID: "page", Type: "page", Children: []*Node{
		{ID: "send", Type: "button", Props: map[string]any{"buttonType": "submit"}},
		{ID: "range", Type: "slider", Props: map[string]any{"min": 5., "max": 1.}},
	}}}
	_, issues, err := BuildWidgets(window, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if !issueOn(t, issues, "buttonType").Note {
		t.Fatalf("a button with nothing to submit is not a note: %+v", issues)
	}
	if issueOn(t, issues, "max").Note {
		t.Fatal("a slider that cannot work is a note")
	}
}

// Each name another toolkit gives a component, or a style property, leads to one this
// toolkit has, and none is a name it has already.
func TestComponentTypeAliasesNameRealTypes(t *testing.T) {
	types := ComponentTypes()
	for alias, target := range componentTypeAliases {
		if !slices.Contains(types, target) {
			t.Errorf("%s leads to %s, which is not a component", alias, target)
		}
		if slices.Contains(types, alias) {
			t.Errorf("%s is a component of its own", alias)
		}
	}
	for alias, target := range styleAliases {
		if !slices.Contains(StyleProperties(), target) || slices.Contains(StyleProperties(), alias) {
			t.Errorf("style %s leads to %s", alias, target)
		}
	}
}
