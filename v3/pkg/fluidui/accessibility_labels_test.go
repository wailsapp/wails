package fluidui

import "testing"

func TestAccessibilityReferencesComposeCurrentText(t *testing.T) {
	app := NewUI()
	explicit := "Literal override"
	addWidget(t, app, &Widget{ID: "amount", Kind: TextKind, Text: "  Volume\n  level "})
	addWidget(t, app, &Widget{ID: "unit", Kind: LabelKind, Text: "percent", Hidden: true})
	addWidget(t, app, &Widget{ID: "help", Kind: TextKind, Text: "Use arrow keys", Accessibility: &AccessibilityOptions{Hidden: true}})
	w := &Widget{ID: "control", Kind: SliderKind, Text: "Fallback", Max: 100, Step: 5, Value: 50, Accessibility: &AccessibilityOptions{
		Label: &explicit, Description: "Literal help", LabelledBy: []string{"amount", "missing", "unit", "amount"}, DescribedBy: []string{"help"},
	}}
	addWidget(t, app, w)
	before := accessibleNode(t, app, w.ID)
	if before.Name != "Volume level percent" || before.Description != "Use arrow keys" {
		t.Fatalf("reference composition: %+v", before)
	}
	if len(app.AccessibilityTree()) != 2 {
		t.Fatal("referencing hidden text exposed source nodes")
	}
	app.byID["amount"].Text = "Loudness"
	if after := accessibleNode(t, app, w.ID); after.Name != "Loudness percent" || after.ID != before.ID {
		t.Fatalf("live label update: %+v", after)
	}
	if before.Name != "Volume level percent" {
		t.Fatal("snapshot name changed after mutation")
	}
	if err := app.Remove("unit"); err != nil {
		t.Fatal(err)
	}
	if accessibleNode(t, app, w.ID).Name != "Loudness" {
		t.Fatal("removed label retained stale text")
	}
	if err := app.Replace("amount", &Widget{Kind: TextKind, Text: "Gain"}); err != nil {
		t.Fatal(err)
	}
	if accessibleNode(t, app, w.ID).Name != "Gain" {
		t.Fatal("replacement label was not resolved")
	}
}

func TestAccessibilityReferenceFallbackAndEmpty(t *testing.T) {
	cases := []struct {
		name string
		ids  []string
		want string
	}{
		{"no references", nil, "Literal"},
		{"only missing", []string{"gone"}, "Literal"},
		{"existing empty", []string{"empty", "gone"}, ""},
		{"self and other", []string{"control", "text", "control"}, "Literal More"},
		{"nonrecursive cycle", []string{"cycle"}, "Cycle text"},
		{"source override", []string{"override"}, "Source name"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := NewUI()
			label, source := "Literal", "Source name"
			addWidget(t, app, &Widget{ID: "empty", Kind: TextKind})
			addWidget(t, app, &Widget{ID: "text", Kind: TextKind, Text: "More"})
			addWidget(t, app, &Widget{ID: "cycle", Kind: TextKind, Text: "Cycle text", Accessibility: &AccessibilityOptions{LabelledBy: []string{"control"}}})
			addWidget(t, app, &Widget{ID: "override", Kind: TextKind, Text: "Unused", Accessibility: &AccessibilityOptions{Label: &source}})
			addWidget(t, app, &Widget{ID: "control", Kind: ButtonKind, Text: "Fallback", Accessibility: &AccessibilityOptions{Label: &label, Description: label, LabelledBy: tc.ids, DescribedBy: tc.ids}})
			n := accessibleNode(t, app, "control")
			if n.Name != tc.want || n.Description != tc.want {
				t.Fatalf("got %q/%q, want %q", n.Name, n.Description, tc.want)
			}
		})
	}
}

func TestAccessibilityReferencesNeverReadEditableValues(t *testing.T) {
	for _, kind := range []Kind{InputKind, TextareaKind, InputOTPKind} {
		t.Run(string(kind), func(t *testing.T) {
			app := NewUI()
			addWidget(t, app, &Widget{ID: "private", Kind: kind, Text: "SECRET", InputOTP: &InputOTPOptions{MaxLength: 6}})
			addWidget(t, app, &Widget{ID: "control", Kind: ButtonKind, Text: "Fallback", Accessibility: &AccessibilityOptions{LabelledBy: []string{"private"}, DescribedBy: []string{"private"}}})
			n := accessibleNode(t, app, "control")
			if n.Name != "" || n.Description != "" {
				t.Fatal("editable contents leaked via references")
			}
		})
	}
}

func TestAccessibilityTreeEditOwnsReferenceSlices(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "control", Kind: ButtonKind, Accessibility: &AccessibilityOptions{LabelledBy: []string{"label"}, DescribedBy: []string{"help"}}}
	if err := app.AddWidgets(&Widget{ID: "label", Kind: TextKind, Text: "Label"}, &Widget{ID: "help", Kind: TextKind, Text: "Help"}, w); err != nil {
		t.Fatal(err)
	}
	w.Accessibility.LabelledBy[0] = "help"
	w.Accessibility.DescribedBy[0] = "label"
	if n := accessibleNode(t, app, w.ID); n.Name != "Label" || n.Description != "Help" {
		t.Fatalf("tree edit aliases reference slices: %+v", n)
	}
}
