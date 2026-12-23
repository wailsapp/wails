package automation

import (
	"reflect"
	"strconv"
	"strings"
	"time"
)

// componentSchema follows the wire DTO rather than requiring agents to know
// undocumented Go fields. Nested fields are optional: their zero values select
// the component defaults. Anchors keep recursive menu options strict even when
// this schema is embedded inside a tool's widgets array.
func componentSchema() map[string]any {
	builder := componentSchemaBuilder{objects: make(map[reflect.Type]string)}
	schema := builder.object(reflect.TypeFor[WidgetSpec]())
	schema["required"] = []string{"id", "kind"}
	schema["description"] = "Component definition. Use inspect for supported kinds. Parent selects a container; specify parents before children. Bounds use logical app pixels. Nested styles use the displayed Go field names; omitted fields use component defaults."
	properties := schema["properties"].(map[string]any)
	for _, name := range []string{"id", "kind"} {
		properties[name].(map[string]any)["minLength"] = 1
	}
	return schema
}

type componentSchemaBuilder struct {
	objects map[reflect.Type]string
}

func (b *componentSchemaBuilder) value(t reflect.Type) map[string]any {
	if t == reflect.TypeFor[time.Time]() {
		return map[string]any{"type": "string", "format": "date-time"}
	}
	switch t.Kind() {
	case reflect.Pointer:
		if inner := b.value(t.Elem()); inner != nil {
			return map[string]any{"anyOf": []any{inner, map[string]any{"type": "null"}}}
		}
	case reflect.Struct:
		return b.object(t)
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Slice, reflect.Array:
		return b.sequence(t)
	case reflect.Map:
		if t.Key().Kind() == reflect.String {
			if item := b.value(t.Elem()); item != nil {
				return map[string]any{"type": []string{"object", "null"}, "additionalProperties": item}
			}
		}
	case reflect.Interface:
		if t.NumMethod() == 0 {
			return map[string]any{}
		}
		// encoding/json cannot construct a concrete implementation of interfaces
		// such as color.Color. Null is their only supported wire value.
		return map[string]any{"type": "null"}
	}
	// Function callbacks, channels and other non-JSON values stay in Go.
	return nil
}

func (b *componentSchemaBuilder) sequence(t reflect.Type) map[string]any {
	item := b.value(t.Elem())
	if item == nil {
		return nil
	}
	schema := map[string]any{"items": item}
	if t.Kind() == reflect.Slice {
		schema["type"] = []string{"array", "null"}
	} else {
		schema["type"] = "array"
		schema["minItems"], schema["maxItems"] = t.Len(), t.Len()
	}
	return schema
}

func (b *componentSchemaBuilder) object(t reflect.Type) map[string]any {
	if anchor, exists := b.objects[t]; exists {
		return map[string]any{"$ref": "#" + anchor}
	}
	anchor := "component-" + strconv.Itoa(len(b.objects))
	b.objects[t] = anchor
	properties := make(map[string]any)
	for i := range t.NumField() {
		field := t.Field(i)
		name := strings.Split(field.Tag.Get("json"), ",")[0]
		if !field.IsExported() || name == "-" {
			continue
		}
		property := b.value(field.Type)
		if property == nil {
			continue
		}
		if name == "" {
			name = field.Name
		}
		if description := field.Tag.Get("jsonschema"); description != "" {
			property["description"] = description
		}
		properties[name] = property
	}
	return map[string]any{"$anchor": anchor, "type": "object", "properties": properties, "additionalProperties": false}
}
