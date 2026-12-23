package fluidui

import "testing"

func TestInspectionNeverShowsAPassword(t *testing.T) {
	view := NewUI()
	if err := view.AddWidgets(&Widget{ID: "secret", Kind: InputKind, Text: "hunter2", Password: true}, &Widget{ID: "plain", Kind: InputKind, Text: "visible"}); err != nil {
		t.Fatal(err)
	}
	for _, info := range view.Inspect() {
		if info.ID == "secret" && info.Text != "" {
			t.Fatalf("inspection showed %q", info.Text)
		}
		if info.ID == "plain" && info.Text != "visible" {
			t.Fatalf("plain text = %q", info.Text)
		}
	}
}
