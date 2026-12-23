package fluidui

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func tagInputFixture(t *testing.T, options TagInputOptions) (*UI, *TagInput, *Renderer) {
	t.Helper()
	app := NewUI()
	tag, err := app.AddTagInput(options)
	if err != nil {
		t.Fatal(err)
	}
	r, err := newTestRenderer(420, 260, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	app.Draw(r)
	return app, tag, r
}

func TestTagInputAddRemoveValidation(t *testing.T) {
	var states []TagInputState
	app, tag, _ := tagInputFixture(t, TagInputOptions{
		ID: "tags", Tags: []string{"gpu", "ui"}, MaxTags: 4,
		Validate: func(value string) error {
			if strings.Contains(value, " ") {
				return errors.New("tags cannot contain spaces")
			}
			return nil
		},
		OnChange: func(state TagInputState) { states = append(states, state) },
	})
	if got := tag.Tags(); !reflect.DeepEqual(got, []string{"gpu", "ui"}) {
		t.Fatalf("initial tags = %#v", got)
	}
	if err := tag.AddTag("  native  "); err != nil {
		t.Fatal(err)
	}
	if got := tag.Tags(); !reflect.DeepEqual(got, []string{"gpu", "ui", "native"}) {
		t.Fatalf("tags after add = %#v", got)
	}
	if err := tag.AddTag("GPU"); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate error = %v", err)
	}
	if errors := tag.Errors(); len(errors) != 1 || errors[0].Value != "GPU" {
		t.Fatalf("errors after duplicate = %#v", tag.Errors())
	}
	if !tag.RemoveTag("ui") || tag.RemoveTag("missing") {
		t.Fatal("RemoveTag reported the wrong result")
	}
	if got := tag.Tags(); !reflect.DeepEqual(got, []string{"gpu", "native"}) {
		t.Fatalf("tags after remove = %#v", got)
	}
	if len(states) == 0 || states[len(states)-1].Tags[len(states[len(states)-1].Tags)-1] != "native" {
		t.Fatalf("OnChange states = %#v", states)
	}
	for _, bad := range []string{"bad tag", "one", "two"} {
		err := tag.AddTag(bad)
		if bad == "bad tag" && err == nil {
			t.Fatal("validation hook accepted a space")
		}
	}
	if err := tag.SetTags([]string{"x", "x"}); err == nil {
		t.Fatal("SetTags accepted duplicates")
	}
	if err := tag.SetTags([]string{"alpha", "beta"}); err != nil {
		t.Fatal(err)
	}
	if got := tag.Tags(); !reflect.DeepEqual(got, []string{"alpha", "beta"}) {
		t.Fatalf("tags after SetTags = %#v", got)
	}
	if app.byID["tags::chip:1"] == nil {
		t.Fatal("chip widgets were not regenerated")
	}
}

func TestTagInputKeyboardPreservesEditing(t *testing.T) {
	app, tag, _ := tagInputFixture(t, TagInputOptions{ID: "tags"})
	if !app.FocusWidget("tags::input") {
		t.Fatal("draft input did not accept focus")
	}
	app.TextInput("Go")
	app.KeyDown(KeyEnter, false)
	if got := tag.Tags(); !reflect.DeepEqual(got, []string{"Go"}) {
		t.Fatalf("tags after Enter = %#v", got)
	}
	app.TextInput("UI,")
	if got := tag.Tags(); !reflect.DeepEqual(got, []string{"Go", "UI"}) {
		t.Fatalf("tags after separator = %#v", got)
	}
	if app.byID["tags::input"].Text != "" {
		t.Fatalf("draft after separator = %q", app.byID["tags::input"].Text)
	}

	// Backspace at the start picks the final tag, then removes it. A second
	// press after removal continues to the preceding tag.
	app.KeyDown(KeyBackspace, false)
	if tag.picked != 1 {
		t.Fatalf("picked = %d, want 1", tag.picked)
	}
	app.KeyDown(KeyBackspace, false)
	if got := tag.Tags(); !reflect.DeepEqual(got, []string{"Go"}) {
		t.Fatalf("tags after Backspace = %#v", got)
	}
	app.KeyDown(KeyBackspace, false)
	app.KeyDown(KeyBackspace, false)
	if got := tag.Tags(); len(got) != 0 {
		t.Fatalf("tags after repeated Backspace = %#v", got)
	}

	// Ordinary caret movement and deletion still edit only the draft.
	app.TextInput("abc")
	app.KeyDown(KeyLeft, false)
	app.KeyDown(KeyBackspace, false)
	if got := app.byID["tags::input"].Text; got != "ac" {
		t.Fatalf("draft after text editing = %q", got)
	}
	tag.AddTag("keep")
	app.KeyDown(KeyLeft, false)
	if tag.picked != -1 {
		t.Fatalf("Left inside the draft picked = %d", tag.picked)
	}
	app.KeyDown(KeyHome, false)
	app.KeyDown(KeyLeft, false)
	if tag.picked != 0 {
		t.Fatalf("Left at draft start picked = %d", tag.picked)
	}
	app.KeyDown(KeyEscape, false)
	if tag.picked != -1 {
		t.Fatalf("Escape left pick = %d", tag.picked)
	}
}

func TestTagInputChipKeyboardAndClick(t *testing.T) {
	app, tag, _ := tagInputFixture(t, TagInputOptions{ID: "tags", Tags: []string{"one", "two"}})
	chip := "tags::chip:0"
	if !app.FocusWidget(chip) {
		t.Fatal("chip did not accept focus")
	}
	app.KeyDown(KeyRight, false)
	if app.Focused() != "tags::chip:1" {
		t.Fatalf("Right focused %q", app.Focused())
	}
	app.KeyDown(KeyDelete, false)
	if got := tag.Tags(); !reflect.DeepEqual(got, []string{"one"}) {
		t.Fatalf("Delete on chip = %#v", got)
	}
	if app.Focused() != "tags::input" {
		t.Fatalf("removal did not return focus to draft: %q", app.Focused())
	}

	// Locate the remaining chip and click its centre.
	b, ok := app.Bounds("tags::chip:0")
	if !ok {
		t.Fatal("missing remaining chip")
	}
	app.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	app.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	if got := tag.Tags(); len(got) != 0 {
		t.Fatalf("pointer removal = %#v", got)
	}
}

func TestTagInputSeparatorsPasteAndAccessibility(t *testing.T) {
	app, tag, _ := tagInputFixture(t, TagInputOptions{
		ID: "tags", Separators: []rune{';'}, Label: "Skills", Description: "Up to three skills",
		Validate: func(value string) error {
			if strings.Contains(value, " ") {
				return errors.New("tags cannot contain spaces")
			}
			return nil
		},
	})
	if !app.FocusWidget("tags::input") {
		t.Fatal("draft input did not accept focus")
	}
	app.TextInput("Alpha;Beta;")
	if got := tag.Tags(); !reflect.DeepEqual(got, []string{"Alpha", "Beta"}) {
		t.Fatalf("custom separator tags = %#v", got)
	}
	app.Clipboard = &testTextClipboard{text: "Gamma;Delta"}
	app.KeyDownWithModifiers(KeyV, Modifiers{Control: true})
	if got := tag.Tags(); !reflect.DeepEqual(got, []string{"Alpha", "Beta", "Gamma", "Delta"}) {
		t.Fatalf("pasted tags = %#v", got)
	}
	tag.AddTag("Bad tag")
	if err := tag.Error(); err == nil {
		t.Fatal("missing validation error state")
	}

	tree := app.AccessibilityTree()
	byID := make(map[string]AccessibilityNode, len(tree))
	for _, node := range tree {
		byID[node.WidgetID] = node
	}
	input, ok := byID["tags::input"]
	if !ok || input.Name != "Skills" || input.Role != AccessibilityText {
		t.Fatalf("draft accessibility node = %#v", input)
	}
	if !strings.Contains(input.Description, "Up to three skills") {
		t.Fatalf("draft description = %q", input.Description)
	}
	chip, ok := byID["tags::chip:0"]
	if !ok || chip.Role != AccessibilityButton || chip.Name != "Remove tag Alpha" {
		t.Fatalf("chip accessibility node = %#v", chip)
	}
	errorNode, ok := byID["tags::error"]
	if !ok || errorNode.Role != AccessibilityText || errorNode.Name == "" {
		t.Fatalf("error accessibility node = %#v", errorNode)
	}
	group := byID["tags"]
	if group.Description == "" || !strings.Contains(group.Description, "Alpha") {
		t.Fatalf("group description = %q", group.Description)
	}
}

func TestTagInputDisabledAndPaint(t *testing.T) {
	app, _, _ := tagInputFixture(t, TagInputOptions{ID: "tags", Tags: []string{"locked"}, Disabled: true})
	if app.FocusWidget("tags::input") {
		t.Fatal("disabled draft accepted focus")
	}
	if app.FocusWidget("tags::chip:0") {
		t.Fatal("disabled chip accepted focus")
	}
	app, _, r := tagInputFixture(t, TagInputOptions{ID: "tags", Tags: []string{"render", "me"}})
	if !app.FocusWidget("tags::input") {
		t.Fatal("draft input did not accept focus")
	}
	app.Draw(r)
	if field := app.byID["tags::field"]; field == nil || field.Bounds.H < 30 {
		t.Fatalf("field bounds = %#v", field)
	}
}
