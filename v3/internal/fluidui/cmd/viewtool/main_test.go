package main

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

func viewFile(nodes string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(`{"version": 1, "name": "T", "windows": [{"id": "main", "name": "M", "title": "T", "width": 300, "height": 200,
	  "root": {"id": "page", "type": "page", "children": [` + nodes + `]}}]}`)}
}

func TestCheckFailsOnlyOnErrors(t *testing.T) {
	warned := fstest.MapFS{"a.view.json": viewFile(`{"id": "send", "type": "button", "props": {"buttonType": "submit"}}`)}
	if err := runCheck(warned, false); err != nil {
		t.Fatalf("a warning failed the check: %v", err)
	}
	wrong := fstest.MapFS{"a.view.json": viewFile(`{"id": "send", "type": "button", "props": {"buttonType": "submit", "lable": "x"}}`)}
	err := runCheck(wrong, false)
	if err == nil {
		t.Fatal("an error passed the check")
	}
	for _, want := range []string{"a.view.json node send property lable: unknown property; did you mean label?", "warning: a.view.json node send property buttonType:"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%q lacks %q", err, want)
		}
	}
}

func TestCheckReadsComponentsNoViewUses(t *testing.T) {
	files := fstest.MapFS{"a.view.json": viewFile(``), "components/tile.component.json": {Data: []byte(`{"version": 1,
	  "root": {"id": "box", "type": "button", "props": {"lable": "x"}}}`)}}
	err := runCheck(files, false)
	if err == nil || !strings.Contains(err.Error(), "components/tile.component.json node box property lable") {
		t.Fatalf("err = %v", err)
	}
}

func TestCheckGivesLineAndColumnForEveryKindOfFile(t *testing.T) {
	broken := []byte("{\n  \"version\": 1,\n  }\n")
	files := fstest.MapFS{"a.view.json": {Data: broken}, "components/tile.component.json": {Data: broken}, "themes/brand.theme.json": {Data: broken}}
	err := runCheck(files, false)
	if err == nil {
		t.Fatal("broken files passed")
	}
	if got := strings.Count(err.Error(), "line 3, column 3"); got < 3 {
		t.Fatalf("%d positions in %v", got, err)
	}
}

func TestCheckReportsUnknownKeysOnNodes(t *testing.T) {
	files := fstest.MapFS{
		"a.view.json":                    viewFile(`{"id": "go", "type": "button", "prop": {"label": "x"}}`),
		"components/tile.component.json": {Data: []byte(`{"version": 1, "root": {"id": "box", "type": "row", "childern": []}}`)},
	}
	err := runCheck(files, false)
	if err == nil {
		t.Fatal("a misspelt node key passed")
	}
	for _, want := range []string{`a.view.json node go: "prop" is not a node key; did you mean props?`, `components/tile.component.json node box: "childern" is not a node key; did you mean children?`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%q lacks %q", err, want)
		}
	}
}

func TestCheckWarnsAboutFileKeysWithoutFailing(t *testing.T) {
	data := `{"version": 1, "name": "T", "require": [], "windows": [{"id": "main", "name": "M", "title": "T", "width": 300, "height": 200, "titel": "x",
	  "root": {"id": "page", "type": "page"}}]}`
	if err := runCheck(fstest.MapFS{"a.view.json": {Data: []byte(data)}}, false); err != nil {
		t.Fatal(err)
	}
	page, err := view.LoadView(fstest.MapFS{"a.view.json": {Data: []byte(data)}}, "a.view.json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, warning := range page.Warnings() {
		lines = append(lines, warning.String())
	}
	got := strings.Join(lines, "\n")
	for _, want := range []string{"did you mean requires?", `window "main": "titel" is not a window key; did you mean title?`} {
		if !strings.Contains(got, want) {
			t.Errorf("%q lacks %q", got, want)
		}
	}
}

func TestCheckNamesTheComponentOfAnUnknownBinding(t *testing.T) {
	files := fstest.MapFS{
		"a.view.json":         viewFile(`{"id": "use", "type": "tile", "bindings": {"foo": {"source": "a.b", "mode": "oneWay"}}}`),
		"views.manifest.json": {Data: []byte(`{"version": 1, "properties": [{"name": "a.b", "type": "string"}]}`)},
		"components/tile.component.json": {Data: []byte(`{"version": 1, "props": [{"name": "caption"}],
		  "root": {"id": "box", "type": "row", "children": [{"id": "c", "type": "text", "props": {"text": "{caption}"}}]}}`)},
	}
	err := runCheck(files, false)
	want := `a.view.json node use property foo: component "tile" cannot bind this property; use one of caption, visible`
	if err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "a row cannot bind") {
		t.Fatalf("err = %v", err)
	}
}

func TestCheckListsProjectThemesForAnUnknownFamily(t *testing.T) {
	files := fstest.MapFS{
		"a.view.json": {Data: []byte(`{"version": 1, "name": "T", "theme": {"family": "ocen"}, "windows": [{"id": "main", "name": "M", "title": "T", "width": 300, "height": 200,
		  "root": {"id": "page", "type": "page"}}]}`)},
		"themes/ocean.theme.json": {Data: []byte(`{"extends": "borealis"}`)},
	}
	err := runCheck(files, false)
	if err == nil || !strings.Contains(err.Error(), "borealis, australis, ocean") || !strings.Contains(err.Error(), "did you mean ocean?") {
		t.Fatalf("err = %v", err)
	}
}

func TestListGivesEveryNameAToolNeeds(t *testing.T) {
	listed, err := listing(fstest.MapFS{"themes/ocean.theme.json": {Data: []byte(`{}`)},
		"components/tile.component.json": {Data: []byte(`{"version": 1, "props": [{"name": "enabled"}],
		  "root": {"id": "go", "type": "button", "props": {"label": "x", "enabled": "{enabled}"}}}`)}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { viewdoc.UseProjectComponents(nil) })
	icons, _ := listed["icons"].([]string)
	if len(icons) < 1000 || !slices.Contains(icons, "circle-plus") || !slices.Equal(icons, viewdoc.IconNames()) {
		t.Fatalf("%d icons", len(icons))
	}
	styles, _ := listed["styles"].([]string)
	if !slices.Equal(styles, viewdoc.StyleProperties()) || !slices.Contains(styles, "box-shadow") || !slices.Contains(styles, "overflow") {
		t.Fatalf("%v", styles)
	}
	if values, _ := listed["styleValues"].(map[string][]string); !slices.Contains(values["overflow"], "hidden") {
		t.Fatalf("%v", values)
	}
	if tokens, _ := listed["colorTokens"].([]viewdoc.ColorToken); !slices.ContainsFunc(tokens, func(token viewdoc.ColorToken) bool {
		return token.Token == "var(--w-surface-2)" && token.Theme == "muted"
	}) {
		t.Fatalf("%v", tokens)
	}
	if families, _ := listed["families"].([]string); !slices.Contains(families, "ocean") {
		t.Fatalf("%v", families)
	}
	components, _ := listed["components"].([]listedComponent)
	index := slices.IndexFunc(components, func(component listedComponent) bool { return component.Type == "tile" })
	if index < 0 {
		t.Fatal("tile is not listed")
	}
	tile := components[index]
	if tile.Props[0].Type != "bool" || tile.Bindings[0].Kind != "bool" {
		t.Fatalf("property %+v, binding %+v", tile.Props[0], tile.Bindings[0])
	}
}
