package fluidui

import "testing"

type memoryClipboard struct{ text string }

func (c *memoryClipboard) ReadText() (string, error) { return c.text, nil }
func (c *memoryClipboard) WriteText(text string) error {
	c.text = text
	return nil
}

func TestReadOnlyFieldSelectsAndCopiesButNeverEdits(t *testing.T) {
	for _, kind := range []Kind{InputKind, TextareaKind} {
		t.Run(string(kind), func(t *testing.T) {
			app := NewUI()
			clipboard := &memoryClipboard{text: "pasted"}
			app.Clipboard = clipboard
			changes := 0
			field := &Widget{ID: "field", Kind: kind, Text: "fixed", ReadOnly: true, Bounds: Rect{W: 200, H: 80}, OnEvent: func(e Event) {
				if e.Type == Change {
					changes++
				}
			}}
			addWidget(t, app, field)
			if err := app.Focus(field.ID); err != nil {
				t.Fatal(err)
			}
			if err := app.SetSelection(field.ID, 0, 5); err != nil {
				t.Fatal(err)
			}
			app.TextInput("typed")
			app.KeyDown(KeyBackspace, false)
			if err := app.Paste(field.ID); err != nil {
				t.Fatal(err)
			}
			if err := app.Cut(field.ID); err != nil {
				t.Fatal(err)
			}
			if field.Text != "fixed" || changes != 0 {
				t.Fatalf("text %q after %d changes", field.Text, changes)
			}
			if clipboard.text != "fixed" {
				t.Fatalf("cut copied %q", clipboard.text)
			}
		})
	}
}
