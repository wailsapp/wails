package automation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The MCP SDK checks a tool call's arguments against the tool's input schema
// before the tool runs, and its error names the schema keyword at fault
// ("validating /$defs/condition/properties/type: enum: ...") but not which
// entry of the arguments holds it. argumentChecker runs the same check first
// and, when it fails, names the argument instead:
//
//	conditions[1].type: "greater" is not supported; use equals, notEquals, contains, truthy, platform
//
// It checks with the SDK's own schema library and options, so it refuses
// exactly the calls the SDK would refuse.

// argumentChecker checks one tool's arguments against its input schema.
type argumentChecker struct {
	uri      string // the schema's base URI for references into it
	raw      json.RawMessage
	root     any // the decoded schema, for walking
	resolved *jsonschema.Resolved
	anchors  map[string]string // $anchor name to its JSON pointer

	mu   sync.Mutex
	subs map[string]*jsonschema.Resolved // by JSON pointer
}

func newArgumentChecker(tool string, schema json.RawMessage) (*argumentChecker, error) {
	resolved, err := resolveSchema(schema, "")
	if err != nil {
		return nil, err
	}
	c := &argumentChecker{
		uri: "mcp-tool://" + url.PathEscape(tool), raw: schema, resolved: resolved,
		anchors: map[string]string{}, subs: map[string]*jsonschema.Resolved{},
	}
	if err := json.Unmarshal(schema, &c.root); err != nil {
		return nil, err
	}
	c.indexAnchors(c.root, "")
	return c, nil
}

func resolveSchema(raw json.RawMessage, base string, loader ...jsonschema.Loader) (*jsonschema.Resolved, error) {
	var schema jsonschema.Schema
	if err := json.Unmarshal(raw, &schema); err != nil {
		return nil, err
	}
	options := &jsonschema.ResolveOptions{ValidateDefaults: true, BaseURI: base}
	if len(loader) > 0 {
		options.Loader = loader[0]
	}
	return schema.Resolve(options)
}

func (c *argumentChecker) indexAnchors(node any, pointer string) {
	switch node := node.(type) {
	case map[string]any:
		if anchor, ok := node["$anchor"].(string); ok {
			c.anchors[anchor] = pointer
		}
		for key, child := range node {
			c.indexAnchors(child, pointer+"/"+escapePointer(key))
		}
	case []any:
		for i, child := range node {
			c.indexAnchors(child, pointer+"/"+strconv.Itoa(i))
		}
	}
}

func escapePointer(key string) string {
	return strings.NewReplacer("~", "~0", "/", "~1").Replace(key)
}

// check returns nil when args pass the schema, or arguments the SDK cannot
// read as an object, which it reports itself. Otherwise it returns an error
// naming the argument at fault.
func (c *argumentChecker) check(args json.RawMessage) error {
	// As the SDK does: arguments decode into an object, defaults apply.
	instance := map[string]any{}
	if len(bytes.TrimSpace(args)) > 0 {
		if err := json.Unmarshal(args, &instance); err != nil {
			return nil
		}
	}
	var value any = instance
	if err := c.resolved.ApplyDefaults(&value); err != nil {
		return nil
	}
	err := c.resolved.Validate(&value)
	if err == nil {
		return nil
	}
	path, pointer, at := c.locate("", "", value)
	message := c.explain(pointer, at)
	if message == "" {
		message = schemaErrorReason(err)
	}
	if path == "" {
		return fmt.Errorf("%s", message)
	}
	return fmt.Errorf("%s: %s", path, message)
}

// node returns the schema at pointer with its $ref followed, and the
// pointer it ends at.
func (c *argumentChecker) node(pointer string) (map[string]any, string) {
	for range 32 {
		node, _ := c.lookup(pointer).(map[string]any)
		ref, ok := node["$ref"].(string)
		if !ok {
			return node, pointer
		}
		target, ok := c.refPointer(ref)
		if !ok {
			return node, pointer
		}
		pointer = target
	}
	return nil, pointer
}

func (c *argumentChecker) refPointer(ref string) (string, bool) {
	fragment, ok := strings.CutPrefix(ref, "#")
	if !ok {
		return "", false
	}
	if fragment == "" || strings.HasPrefix(fragment, "/") {
		return fragment, true
	}
	pointer, ok := c.anchors[fragment]
	return pointer, ok
}

func (c *argumentChecker) lookup(pointer string) any {
	node := c.root
	if pointer == "" {
		return node
	}
	for _, part := range strings.Split(pointer[1:], "/") {
		part = strings.NewReplacer("~1", "/", "~0", "~").Replace(part)
		switch n := node.(type) {
		case map[string]any:
			node = n[part]
		case []any:
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= len(n) {
				return nil
			}
			node = n[i]
		default:
			return nil
		}
	}
	return node
}

// fails reports whether value breaks the schema at pointer.
func (c *argumentChecker) fails(pointer string, value any) bool {
	resolved, err := c.sub(pointer)
	if err != nil {
		return false
	}
	return resolved.Validate(&value) != nil
}

// sub resolves the schema at pointer as a schema of its own, so references
// in it still resolve against the whole tool schema.
func (c *argumentChecker) sub(pointer string) (*jsonschema.Resolved, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if resolved, ok := c.subs[pointer]; ok {
		return resolved, nil
	}
	ref, err := json.Marshal(map[string]any{"$ref": c.uri + "#" + pointer})
	if err != nil {
		return nil, err
	}
	resolved, err := resolveSchema(ref, "mcp-tool://check", func(uri *url.URL) (*jsonschema.Schema, error) {
		var schema jsonschema.Schema
		err := json.Unmarshal(c.raw, &schema)
		return &schema, err
	})
	if err != nil {
		return nil, err
	}
	c.subs[pointer] = resolved
	return resolved, nil
}

// locate walks value with the schema at pointer down to the innermost
// property or array entry that breaks the schema, and returns its path
// (rules[0].actions[2].type), its schema pointer and its value.
func (c *argumentChecker) locate(path, pointer string, value any) (string, string, any) {
	node, pointer := c.node(pointer)
	if node == nil {
		return path, pointer, value
	}
	if branch, ok := c.branch(node, pointer, value); ok {
		node, pointer = c.node(branch)
	}
	switch value := value.(type) {
	case map[string]any:
		properties, _ := node["properties"].(map[string]any)
		for _, key := range slices.Sorted(maps.Keys(value)) {
			child := ""
			if _, ok := properties[key]; ok {
				child = pointer + "/properties/" + escapePointer(key)
			} else if _, ok := node["additionalProperties"].(map[string]any); ok {
				child = pointer + "/additionalProperties"
			} else {
				continue
			}
			if c.fails(child, value[key]) {
				return c.locate(joinPath(path, key), child, value[key])
			}
		}
	case []any:
		if _, ok := node["items"].(map[string]any); ok {
			child := pointer + "/items"
			for i, item := range value {
				if c.fails(child, item) {
					return c.locate(path+"["+strconv.Itoa(i)+"]", child, item)
				}
			}
		}
	}
	return path, pointer, value
}

// branch picks the anyOf branch to look inside: the only one whose type
// fits value.
func (c *argumentChecker) branch(node map[string]any, pointer string, value any) (string, bool) {
	branches, _ := node["anyOf"].([]any)
	found := ""
	for i := range branches {
		child := pointer + "/anyOf/" + strconv.Itoa(i)
		schema, _ := c.node(child)
		if schema == nil || !typeFits(schema["type"], value) {
			continue
		}
		if found != "" {
			return "", false
		}
		found = child
	}
	return found, found != ""
}

func joinPath(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

// explain says why value breaks the schema at pointer, for the keywords the
// tool schemas use. It returns "" for anything else.
func (c *argumentChecker) explain(pointer string, value any) string {
	node, _ := c.node(pointer)
	if node == nil {
		return ""
	}
	if want, ok := node["type"]; ok && !typeFits(want, value) {
		return fmt.Sprintf("must be %s, not %s", typeNames(want), article(jsonType(value)))
	}
	if want, ok := node["const"]; ok && !reflect.DeepEqual(want, value) {
		return "must be " + formatValue(want)
	}
	if values, ok := node["enum"].([]any); ok && !slices.ContainsFunc(values, func(v any) bool { return reflect.DeepEqual(v, value) }) {
		options := make([]string, len(values))
		for i, v := range values {
			if s, ok := v.(string); ok && s != "" {
				options[i] = s
			} else {
				options[i] = formatValue(v)
			}
		}
		return formatValue(value) + " is not supported; use " + strings.Join(options, ", ")
	}
	switch value := value.(type) {
	case map[string]any:
		if extra, ok := node["additionalProperties"].(bool); ok && !extra {
			properties, _ := node["properties"].(map[string]any)
			for _, key := range slices.Sorted(maps.Keys(value)) {
				if _, ok := properties[key]; !ok {
					if len(properties) == 0 {
						return fmt.Sprintf("unknown field %q; this takes no fields", key)
					}
					return fmt.Sprintf("unknown field %q; use %s", key, strings.Join(slices.Sorted(maps.Keys(properties)), ", "))
				}
			}
		}
		required, _ := node["required"].([]any)
		for _, key := range required {
			if name, _ := key.(string); name != "" {
				if _, ok := value[name]; !ok {
					return strconv.Quote(name) + " is required"
				}
			}
		}
	case []any:
		if n, ok := number(node["minItems"]); ok && float64(len(value)) < n {
			return fmt.Sprintf("needs at least %s %s", formatNumber(n), plural(n, "entry", "entries"))
		}
		if n, ok := number(node["maxItems"]); ok && float64(len(value)) > n {
			return fmt.Sprintf("takes at most %s %s", formatNumber(n), plural(n, "entry", "entries"))
		}
	case string:
		length := float64(len([]rune(value)))
		if n, ok := number(node["minLength"]); ok && length < n {
			if n == 1 {
				return "must not be empty"
			}
			return fmt.Sprintf("must be at least %s characters", formatNumber(n))
		}
		if n, ok := number(node["maxLength"]); ok && length > n {
			return fmt.Sprintf("must be at most %s characters", formatNumber(n))
		}
	case float64:
		if n, ok := number(node["minimum"]); ok && value < n {
			return "must be at least " + formatNumber(n)
		}
		if n, ok := number(node["maximum"]); ok && value > n {
			return "must be at most " + formatNumber(n)
		}
		if n, ok := number(node["exclusiveMinimum"]); ok && value <= n {
			return "must be greater than " + formatNumber(n)
		}
		if n, ok := number(node["exclusiveMaximum"]); ok && value >= n {
			return "must be less than " + formatNumber(n)
		}
	}
	return ""
}

func number(v any) (float64, bool) {
	n, ok := v.(float64)
	return n, ok
}

func formatNumber(n float64) string { return strconv.FormatFloat(n, 'f', -1, 64) }

func plural(n float64, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func formatValue(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(data)
}

func jsonType(v any) string {
	switch v := v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		if v == math.Trunc(v) && !math.IsInf(v, 0) {
			return "integer"
		}
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return fmt.Sprintf("%T", v)
}

// typeFits reports whether value has one of the JSON types want names.
func typeFits(want, value any) bool {
	got := jsonType(value)
	fits := func(name any) bool {
		return name == got || (name == "number" && got == "integer")
	}
	switch want := want.(type) {
	case nil:
		return true
	case string:
		return fits(want)
	case []any:
		return slices.ContainsFunc(want, fits)
	}
	return true
}

func typeNames(want any) string {
	var names []string
	switch want := want.(type) {
	case string:
		names = []string{want}
	case []any:
		for _, name := range want {
			if s, ok := name.(string); ok {
				names = append(names, s)
			}
		}
	}
	for i, name := range names {
		names[i] = article(name)
	}
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}

func article(typ string) string {
	switch typ {
	case "null":
		return "null"
	case "array", "object", "integer":
		return "an " + typ
	}
	return "a " + typ
}

// schemaErrorReason drops the schema library's "validating <location>: "
// prefixes, leaving the reason itself.
func schemaErrorReason(err error) string {
	text := err.Error()
	for {
		rest, ok := strings.CutPrefix(text, "validating ")
		if !ok {
			return text
		}
		_, after, ok := strings.Cut(rest, ": ")
		if !ok {
			return text
		}
		text = after
	}
}

// argumentErrorsMiddleware answers a call whose arguments break its tool's
// schema with an error that names the argument, before the SDK's own check.
func argumentErrorsMiddleware(checkers map[string]*argumentChecker) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if call, ok := req.(*mcp.CallToolRequest); ok && call.Params != nil {
				if checker := checkers[call.Params.Name]; checker != nil {
					if err := checker.check(call.Params.Arguments); err != nil {
						return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil
					}
				}
			}
			return next(ctx, method, req)
		}
	}
}
