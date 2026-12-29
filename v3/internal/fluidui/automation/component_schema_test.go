package automation

import (
	"encoding/json"
	"image/color"
	"reflect"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func resolveComponentSchema(t *testing.T, schema map[string]any) *jsonschema.Resolved {
	t.Helper()
	data, err := json.Marshal(schema)
	if err != nil {
		t.Fatal(err)
	}
	var parsed jsonschema.Schema
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	resolved, err := parsed.Resolve(nil)
	if err != nil {
		t.Fatalf("resolve schema: %v\n%s", err, data)
	}
	return resolved
}

func componentJSON(t *testing.T, raw string) any {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestComponentSchemaAllowsSparseStylesAndRecursiveMenus(t *testing.T) {
	resolved := resolveComponentSchema(t, componentSchema())
	for _, raw := range []string{
		`{"id":"root","kind":"flex","bounds":{"w":300,"h":200},"flex":{"Direction":1,"Padding":{"Left":12},"Gap":8}}`,
		`{"id":"card","kind":"flex","surface":{"Radius":12,"Fill":{"Color":{"R":10,"B":180,"A":255}},"Shadows":[{"Y":4,"Blur":8}]}}`,
		`{"id":"menu","kind":"dropdown-menu","options":[{"Label":"File","Children":[{"Label":"New","Children":[{"Value":"file","Label":"File"}]}]}]}`,
		`{"id":"plain","kind":"button","opacity":null,"surface":null,"options":null}`,
	} {
		if err := resolved.Validate(componentJSON(t, raw)); err != nil {
			t.Fatalf("sparse definition %s: %v", raw, err)
		}
	}
}

func TestComponentSchemaRejectsUnknownFieldsAtEveryDepth(t *testing.T) {
	resolved := resolveComponentSchema(t, componentSchema())
	for _, raw := range []string{
		`{"kind":"button"}`,
		`{"id":"button","kind":""}`,
		`{"id":"button","kind":"button","lable":"typo"}`,
		`{"id":"button","kind":"button","bounds":{"width":12}}`,
		`{"id":"button","kind":"button","bounds":{"W":12}}`,
		`{"id":"root","kind":"flex","flex":{"Gapp":8}}`,
		`{"id":"card","kind":"flex","surface":{"Fill":{"Colr":{}}}}`,
		`{"id":"menu","kind":"dropdown-menu","options":[{"Children":[{"Children":[{"Lable":"typo"}]}]}]}`,
	} {
		if err := resolved.Validate(componentJSON(t, raw)); err == nil {
			t.Fatalf("invalid definition accepted: %s", raw)
		}
	}
}

func TestComponentSchemaReferencesResolveInsideToolEnvelope(t *testing.T) {
	envelope := map[string]any{"type": "object", "properties": map[string]any{
		"widgets": map[string]any{"type": "array", "items": componentSchema(), "maxItems": 256},
	}, "required": []string{"widgets"}, "additionalProperties": false}
	resolved := resolveComponentSchema(t, envelope)
	valid := `{"widgets":[{"id":"menu","kind":"select","options":[{"Label":"Parent","Children":[{"Label":"Child"}]}],"surface":{"Fill":{"Color":{"A":255}},"Border":{"Color":{"A":80}}}}]}`
	if err := resolved.Validate(componentJSON(t, valid)); err != nil {
		t.Fatal(err)
	}
	invalid := strings.Replace(valid, `"Child"`, `"Child","Typo":true`, 1)
	if err := resolved.Validate(componentJSON(t, invalid)); err == nil {
		t.Fatal("nested typo accepted through an embedded recursive reference")
	}
}

func TestComponentSchemaMatchesExportedWidgetSpecAndJSON(t *testing.T) {
	schema := componentSchema()
	properties := schema["properties"].(map[string]any)
	typ := reflect.TypeFor[WidgetSpec]()
	for i := range typ.NumField() {
		field := typ.Field(i)
		name := strings.Split(field.Tag.Get("json"), ",")[0]
		if field.IsExported() && name != "-" && properties[name] == nil {
			t.Fatalf("accepted WidgetSpec field %q is undiscoverable", name)
		}
	}
	definition := WidgetSpec{ID: "card", Kind: fluidui.FlexKind,
		Flex:    &fluidui.FlexStyle{Gap: 8, Padding: fluidui.AllEdges(12)},
		Surface: &fluidui.SurfaceStyle{Radius: 10, Fill: fluidui.Paint{Color: color.NRGBA{B: 190, A: 255}}},
		Options: []fluidui.SelectOption{{Value: "one", Label: "One", Children: []fluidui.SelectOption{{Value: "two", Label: "Two"}}}},
	}
	data, err := json.Marshal(definition)
	if err != nil {
		t.Fatal(err)
	}
	if err := resolveComponentSchema(t, schema).Validate(componentJSON(t, string(data))); err != nil {
		t.Fatalf("public WidgetSpec marshalling does not match its schema: %v\n%s", err, data)
	}
}

func TestComponentSchemaOmitsGoOnlyFields(t *testing.T) {
	type fixture struct {
		Text     string `json:"text" jsonschema:"Visible caption"`
		OnEvent  func() `json:"on_event"`
		Secret   string `json:"-"`
		internal string
	}
	builder := componentSchemaBuilder{objects: make(map[reflect.Type]string)}
	schema := builder.object(reflect.TypeFor[fixture]())
	properties := schema["properties"].(map[string]any)
	if len(properties) != 1 || properties["text"].(map[string]any)["description"] != "Visible caption" {
		t.Fatalf("Go-only fields leaked or description lost: %+v", properties)
	}
}
