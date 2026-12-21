package utilities

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/syntax"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type jsonDocument struct {
	nodes              []fluidui.TreeNode
	values             map[string]any
	formatted, compact string
}

func parseJSON(ctx context.Context, text string) (jsonDocument, error) {
	result := jsonDocument{values: map[string]any{}}
	if len(text) > previewLimit {
		return result, fmt.Errorf("JSON input must be at most 1 MiB")
	}
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return result, err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return result, fmt.Errorf("expected one JSON value; extra input at byte %d", decoder.InputOffset())
	}
	if err := result.add(ctx, "root", "", "$", value, 0); err != nil {
		return result, err
	}
	formatted, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return result, err
	}
	compact, err := json.Marshal(value)
	if err != nil {
		return result, err
	}
	result.formatted, result.compact = string(formatted), string(compact)
	return result, ctx.Err()
}

func (d *jsonDocument) add(ctx context.Context, id, parent, label string, value any, depth int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if depth > 128 || len(d.nodes) >= 20000 {
		return fmt.Errorf("JSON tree supports up to 128 levels and 20,000 values")
	}
	d.values[id] = value
	node := fluidui.TreeNode{ID: id, Parent: parent, Text: label}
	switch value := value.(type) {
	case map[string]any:
		node.Branch = true
		node.Text += fmt.Sprintf(" {%d}", len(value))
		d.nodes = append(d.nodes, node)
		keys := make([]string, 0, len(value))
		for key := range value {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		for _, key := range keys {
			escaped := strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
			if err := d.add(ctx, id+"/"+escaped, id, strconv.Quote(key), value[key], depth+1); err != nil {
				return err
			}
		}
	case []any:
		node.Branch = true
		node.Text += fmt.Sprintf(" [%d]", len(value))
		d.nodes = append(d.nodes, node)
		for i, item := range value {
			if err := d.add(ctx, id+"/"+strconv.Itoa(i), id, strconv.Itoa(i), item, depth+1); err != nil {
				return err
			}
		}
	default:
		encoded, _ := json.Marshal(value)
		summary := []rune(string(encoded))
		if len(summary) > 80 {
			summary = append(summary[:80], '…')
		}
		node.Text += " : " + string(summary)
		d.nodes = append(d.nodes, node)
	}
	return nil
}

type JSONTool struct {
	UI                           *fluidui.UI
	Tree                         *fluidui.TreeView
	Preview                      *fluidui.TextView
	input, status                *fluidui.Widget
	task                         *latestTask[jsonDocument]
	document                     jsonDocument
	pendingFormat, compactFormat bool
}

func NewJSONTool() (*JSONTool, error) {
	j := &JSONTool{UI: fluidui.NewUI(), task: newLatestTask[jsonDocument]()}
	input := fluidui.NewTextarea(fluidui.TextareaProps{Placeholder: "Paste JSON here", OnChange: func(string) { j.Parse() }}).ID("source").WithFontFamily(fluidui.MonospaceFont).WithFlex(fill())
	j.input = input.Widget
	j.input.Syntax = syntax.JSON
	source := fluidui.NewFlex(column(), fluidui.NewLabel("Input").ID("source-label"), input).ID("source-pane")
	tree := fluidui.NewFlex(column(), fluidui.NewLabel("Structure").ID("tree-label")).ID("tree-pane")
	value := fluidui.NewFlex(column(), fluidui.NewLabel("Selected value").ID("value-label")).ID("value-pane")
	split := fluidui.NewResizable(fluidui.ResizableProps{Options: fluidui.ResizableOptions{WithHandle: true}}, source, tree, value).ID("split").WithFlex(fill())
	status := fluidui.NewText("Paste a JSON document to inspect it.", fluidui.TextProps{Size: 12}).ID("status").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(24), NoShrink: true})
	j.status = status.Widget
	toolbar := fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Height: fluidui.Px(36), NoShrink: true},
		fluidui.NewButton("Validate", fluidui.ButtonProps{OnClick: j.Parse}).ID("parse"),
		fluidui.NewButton("Format", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { j.reformat(false) }}).ID("format"),
		fluidui.NewButton("Compact", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { j.reformat(true) }}).ID("compact"),
		fluidui.NewButton("Copy value", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: j.copyValue}).ID("copy"),
	).ID("toolbar")
	if err := j.UI.AddTree(utilityPage("JSON Inspector", toolbar, split, status)); err != nil {
		j.Close()
		return nil, err
	}
	var err error
	j.Tree, err = j.UI.AddTreeView(fluidui.TreeViewOptions{ID: "json-tree", Parent: "tree-pane", Flex: ptr(fill()), OnSelect: j.selectValue})
	if err != nil {
		j.Close()
		return nil, err
	}
	j.Preview, err = j.UI.AddTextView(fluidui.TextViewOptions{ID: "json-value", Parent: "value-pane", Flex: ptr(fill()), LineNumbers: true, Language: syntax.JSON})
	if err != nil {
		j.Close()
		return nil, err
	}
	return j, nil
}

func (j *JSONTool) Parse() {
	j.pendingFormat = false
	text := j.input.Text
	j.status.Text = "Validating…"
	j.task.submit(func(ctx context.Context) (jsonDocument, error) { return parseJSON(ctx, text) })
}
func (j *JSONTool) Poll() bool {
	document, err, ready := j.task.poll()
	if !ready {
		return false
	}
	if err != nil {
		j.pendingFormat = false
		j.document = jsonDocument{}
		_ = j.Tree.SetNodes(nil)
		_ = j.Preview.SetText("")
		j.status.Text = "Invalid JSON: " + err.Error()
		return true
	}
	if j.pendingFormat {
		j.input.Text = document.formatted
		if j.compactFormat {
			j.input.Text = document.compact
		}
		j.pendingFormat = false
	}
	j.document = document
	_ = j.Tree.SetNodes(document.nodes)
	_ = j.Tree.SetExpanded("root", true)
	_ = j.Preview.SetText(document.formatted)
	if selected := j.Tree.State().Selected; selected != "" {
		j.selectValue(selected)
	}
	j.status.Text = fmt.Sprintf("Valid JSON · %d values · numbers preserved exactly", len(document.nodes))
	return true
}
func (j *JSONTool) selectValue(id string) {
	value, ok := j.document.values[id]
	if !ok {
		return
	}
	text, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		j.status.Text = err.Error()
		return
	}
	_ = j.Preview.SetText(string(text))
}
func (j *JSONTool) reformat(compact bool) {
	// Parse the current source, never replace edits with a previous valid snapshot.
	text := j.input.Text
	j.task.submit(func(ctx context.Context) (jsonDocument, error) { return parseJSON(ctx, text) })
	// The requested transform is applied only after its matching result arrives.
	j.pendingFormat = true
	j.compactFormat = compact
}
func (j *JSONTool) copyValue() {
	if j.UI.Clipboard == nil {
		j.status.Text = "Clipboard unavailable"
		return
	}
	if err := j.UI.Clipboard.WriteText(j.Preview.Text()); err != nil {
		j.status.Text = err.Error()
	} else {
		j.status.Text = "Selected value copied"
	}
}
func (j *JSONTool) Close()            { j.task.cancel() }
func (j *JSONTool) View() *fluidui.UI { return j.UI }
