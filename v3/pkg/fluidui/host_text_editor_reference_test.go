//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import (
	"bytes"
	"testing"
	"time"
)

// The host's controls draw the caret and the selection, and the toolkit the line under
// a composition that the host keeps as text.
func TestHostTextEditorDrawing(t *testing.T) {
	w := &Widget{ID: "name", Kind: InputKind, Text: "hello"}
	u := hostEditorUI(t, w)
	draw := func() []byte {
		// What is drawn goes over what was there, so each is drawn afresh.
		r, err := NewRenderer(300, 100, 1, NeutralLight())
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		u.Draw(r)
		return bytes.Clone(r.Image().Pix)
	}
	// The focus ring arrives first.
	for i := range 60 {
		u.Update(time.Duration(i) * 50 * time.Millisecond)
		draw()
	}
	plain := draw()
	if !bytes.Equal(plain, draw()) {
		t.Fatal("the field is still changing")
	}
	e, _ := u.HostTextEditor(hostKey)
	u.HostSelectText(hostKey, e.ID, 0, 5)
	if !bytes.Equal(plain, draw()) {
		t.Fatal("the toolkit drew the host's selection")
	}
	u.HostSelectText(hostKey, e.ID, 5, 5)
	if !u.HostMarkText(hostKey, e.ID, 1, 4) || bytes.Equal(plain, draw()) {
		t.Fatal("a composition has no line")
	}
	u.HostMarkText(hostKey, e.ID, 0, 0)
	if !bytes.Equal(plain, draw()) {
		t.Fatal("a composition that ended has its line")
	}
	if u.HostMarkText(hostKey, e.ID+1, 1, 4) {
		t.Fatal("another field's composition")
	}
	u.SetHostTextEditing(hostKey, false)
	if bytes.Equal(plain, draw()) {
		t.Fatal("the toolkit's own editing has no caret")
	}
}
