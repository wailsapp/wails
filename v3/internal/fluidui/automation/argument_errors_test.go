package automation

import (
	"encoding/json"
	"strings"
	"testing"
)

func standardToolSchema(t *testing.T, name string) json.RawMessage {
	t.Helper()
	for _, tool := range StandardToolDefinitions() {
		if tool.Name == name {
			return tool.Schema
		}
	}
	t.Fatalf("no standard tool %s", name)
	return nil
}

func TestArgumentCheckerNamesTheArgument(t *testing.T) {
	keywords := json.RawMessage(`{"type":"object","additionalProperties":false,"required":["name"],
		"$defs":{"entry":{"type":"object","properties":{"kind":{"const":"row"},"tags":{"type":"array","maxItems":2,"items":{"type":"string","minLength":1}}}}},
		"properties":{
			"name":{"type":"string","minLength":1},
			"count":{"type":["integer","null"],"exclusiveMinimum":0,"maximum":10},
			"entries":{"type":"array","minItems":1,"items":{"$ref":"#/$defs/entry"}},
			"labels":{"type":"object","additionalProperties":{"type":"string"}}}}`)
	cases := []struct {
		name   string
		schema json.RawMessage
		args   string
		want   string
	}{
		{"required", keywords, `{}`, `"name" is required`},
		{"unknown field", keywords, `{"name":"a","nmae":"b"}`, `unknown field "nmae"; use count, entries, labels, name`},
		// A misspelt required field is reported as the misspelling, with the
		// fields to use.
		{"unknown before required", keywords, `{"nmae":"b"}`, `unknown field "nmae"; use count, entries, labels, name`},
		{"empty string", keywords, `{"name":""}`, `name: must not be empty`},
		{"type list", keywords, `{"name":"a","count":"3"}`, `count: must be an integer or null, not a string`},
		{"integer", keywords, `{"name":"a","count":1.5}`, `count: must be an integer or null, not a number`},
		{"exclusive minimum", keywords, `{"name":"a","count":0}`, `count: must be greater than 0`},
		{"maximum", keywords, `{"name":"a","count":11}`, `count: must be at most 10`},
		{"min items", keywords, `{"name":"a","entries":[]}`, `entries: needs at least 1 entry`},
		{"const through a ref", keywords, `{"name":"a","entries":[{"kind":"row"},{"kind":"col"}]}`, `entries[1].kind: must be "row"`},
		{"max items", keywords, `{"name":"a","entries":[{"tags":["a","b","c"]}]}`, `entries[0].tags: takes at most 2 entries`},
		{"array item", keywords, `{"name":"a","entries":[{"tags":["a",""]}]}`, `entries[0].tags[1]: must not be empty`},
		{"additional properties schema", keywords, `{"name":"a","labels":{"a":"x","b":2}}`, `labels.b: must be a string, not an integer`},
		// The component schema refers back to anchors and wraps pointers in
		// anyOf with null.
		{"anyOf branch", standardToolSchema(t, "add_components"), `{"widgets":[{"id":"a","kind":"button"},{"id":"b","kind":"button","flex":{"Grow":"x"}}]}`, `widgets[1].flex.Grow: must be a number, not a string`},
		{"anchor ref", standardToolSchema(t, "add_components"), `{"widgets":[{"id":"a","kind":"button","flex":{"Margin":{"Top":"1"}}}]}`, `widgets[0].flex.Margin.Top: must be a number, not a string`},
		{"input event", standardToolSchema(t, "input"), `{"events":[{"type":"move","x":1,"y":1},{"type":"wiggle"}]}`, `events[1].type: "wiggle" is not supported; use `},
	}
	for _, tc := range cases {
		checker, err := newArgumentChecker("test", tc.schema)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		var instance any
		if err := json.Unmarshal([]byte(tc.args), &instance); err != nil {
			t.Fatal(err)
		}
		if checker.resolved.Validate(instance) == nil {
			t.Errorf("%s: the SDK's check accepts %s", tc.name, tc.args)
		}
		err = checker.check(json.RawMessage(tc.args))
		if err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want it to start %q", tc.name, err, tc.want)
		}
	}
	checker, err := newArgumentChecker("test", keywords)
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range []string{`{"name":"a"}`, `{"name":"a","count":null,"entries":[{"kind":"row","tags":["x"]}],"labels":{"a":"b"}}`, `[1]`, `not json`} {
		if err := checker.check(json.RawMessage(args)); err != nil {
			t.Errorf("%s: %v; arguments the schema accepts, or that aren't an object, are left to the SDK", args, err)
		}
	}
	if got := schemaErrorReason(errString(`validating root: validating /properties/x: anyOf: did not validate`)); got != "anyOf: did not validate" {
		t.Errorf("schemaErrorReason = %q", got)
	}
}

type errString string

func (e errString) Error() string { return string(e) }
