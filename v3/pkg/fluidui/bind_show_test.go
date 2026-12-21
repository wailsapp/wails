package fluidui

import (
	"strings"
	"testing"
)

func TestShowChangesTheControlAndNotTheRef(t *testing.T) {
	view := NewUI()
	label := NewProperty("")
	if err := view.AddTree(idText("label", "")); err != nil {
		t.Fatal(err)
	}
	if _, err := Bind[string](view, "label", label, Target[string]{Name: "text", Show: func(value string) string {
		if value == "" {
			return "Nothing yet"
		}
		return value
	}}); err != nil {
		t.Fatal(err)
	}
	if w, _ := view.Lookup("label"); w.Text != "Nothing yet" {
		t.Fatalf("shows %q", w.Text)
	}
	label.Set("Done")
	view.Flush()
	if w, _ := view.Lookup("label"); w.Text != "Done" || label.Get() != "Done" {
		t.Fatalf("shows %q, holds %q", w.Text, label.Get())
	}
}

func TestBindErrorShowsOnItsField(t *testing.T) {
	view := NewUI()
	problem := NewProperty("Taken")
	if err := view.AddTree(idInput("name").BindError(problem), idNewFieldError("name-error", "")); err != nil {
		t.Fatal(err)
	}
	// A field joins Forms after the tree exists, as a view's compiler does; the
	// message is shown from then on.
	forms := NewForms(view)
	w, _ := view.Lookup("name")
	forms.Field(nil, w, "name-error", FieldRules{})
	problem.Set("Still taken")
	view.Flush()
	if message, _ := view.Lookup("name-error"); message.Text != "Still taken" {
		t.Fatalf("shows %q", message.Text)
	}
}

func TestDisablingACollapsibleLeavesItsContentAlone(t *testing.T) {
	view := NewUI()
	enabled := NewProperty(false)
	collapsible := idNewCollapsible("more", CollapsibleProps{}, idButton("trigger", "More").Trigger("more"), idInput("inside")).BindEnabled(enabled)
	if err := view.AddTree(collapsible); err != nil {
		t.Fatal(err)
	}
	if w, _ := view.Lookup("trigger"); !w.Disabled {
		t.Fatal("the trigger still works")
	}
	if w, _ := view.Lookup("more"); w.Disabled {
		t.Fatal("what it holds is the application's")
	}
}

func TestBindTitleAndDescriptionFollowTheirRefs(t *testing.T) {
	title, note := NewProperty("Remove studio-mac?"), NewProperty("It cannot be undone.")
	view := mountTree(t,
		idAlertDialog("remove").BindTitle(title).BindDescription(note),
		idDialog("dialog").BindTitle(title),
		idSheet("sheet").BindDescription(note),
		idPopover("popover").BindTitle(title).BindDescription(note),
	)
	if w := widget(t, view, "remove"); w.Text != "Remove studio-mac?" || w.Content != "It cannot be undone." {
		t.Fatalf("alert dialog shows %q and %q", w.Text, w.Content)
	}
	title.Set("Remove gaming-pc?")
	note.Set("Gone for good.")
	view.Flush()
	for id, want := range map[string]string{"remove": "Remove gaming-pc?", "dialog": "Remove gaming-pc?", "popover": "Remove gaming-pc?"} {
		if w := widget(t, view, id); w.Text != want {
			t.Errorf("%s title %q, want %q", id, w.Text, want)
		}
	}
	for _, id := range []string{"remove", "sheet", "popover"} {
		if w := widget(t, view, id); w.Content != "Gone for good." {
			t.Errorf("%s description %q", id, w.Content)
		}
	}
}

func TestBindTitleNeedsAnOverlay(t *testing.T) {
	err := NewUI().AddTree(idText("text", "").BindTitle(NewProperty("x")))
	if err == nil || !strings.Contains(err.Error(), "cannot bind title") {
		t.Fatalf("got %v", err)
	}
	err = NewUI().AddTree(idButton("b", "").BindDescription(NewProperty("x")))
	if err == nil || !strings.Contains(err.Error(), "cannot bind description") {
		t.Fatalf("got %v", err)
	}
}
