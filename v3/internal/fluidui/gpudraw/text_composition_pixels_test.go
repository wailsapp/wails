//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/textinput"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestCompositionGPUPreviewAndCancellation(t *testing.T) {
	for _, scale := range []float64{1, 2} {
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			for _, kind := range []fluidui.Kind{fluidui.InputKind, fluidui.TextareaKind, fluidui.InputOTPKind} {
				t.Run(fmt.Sprintf("%s/%gx/dark=%t", kind, scale, theme.Dark), func(t *testing.T) {
					width, height := int(420*scale), int(144*scale)
					b, err := NewWithOptions(width, height, scale, fallbackTestOptions())
					if err != nil {
						t.Fatal(err)
					}
					r, err := fluidui.NewGPURenderer(uihost.Key{}, width, height, scale, theme, b)
					if err != nil {
						b.Close()
						t.Fatal(err)
					}
					defer r.Close()
					app := fluidui.NewUI()
					w := &fluidui.Widget{ID: "text", Kind: kind, Text: "hello world", Bounds: fluidui.Rect{X: 16, Y: 20, W: 388, H: 36}}
					if kind == fluidui.TextareaKind {
						w.Bounds.H = 100
						w.Bounds.W = 210
					}
					caret := 6
					if kind == fluidui.InputOTPKind {
						w.Text = "12"
						w.Bounds.W = 216
						w.InputOTP = &fluidui.InputOTPOptions{MaxLength: 6}
						caret = 2
					}
					original := w.Text
					if err := app.Add(w); err != nil {
						t.Fatal(err)
					}
					if err := app.Focus(w.ID); err != nil {
						t.Fatal(err)
					}
					if err := app.SetSelection(w.ID, caret, caret); err != nil {
						t.Fatal(err)
					}
					paint := func() []byte { r.Clear(); app.Draw(r); return textImagePixels(b.Image()) }
					before := paint()
					session := app.BeginTextInput()
					context, ok := session.Context()
					if !ok {
						t.Fatal("no session")
					}
					if !session.Update(fluidui.TextComposition{Text: "日本語の入力", SelectionStart: 3, SelectionEnd: 6}) {
						t.Fatal("preedit ignored")
					}
					preview := paint()
					if bytes.Equal(before, preview) || w.Text != original {
						t.Fatal("preview missing or committed prematurely")
					}
					uploads := b.Stats().TextureUploads
					if !bytes.Equal(preview, paint()) || b.Stats().TextureUploads != uploads {
						t.Fatal("stable composition frame changed or reuploaded glyphs")
					}
					if dir := os.Getenv("FLUIDUI_COMPOSITION_CAPTURE_DIR"); dir != "" {
						if err := os.MkdirAll(dir, 0755); err != nil {
							t.Fatal(err)
						}
						file, err := os.Create(filepath.Join(dir, fmt.Sprintf("composition-%s-%gx-%t.png", kind, scale, theme.Dark)))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(file, &image.RGBA{Pix: preview, Stride: width * 4, Rect: image.Rect(0, 0, width, height)})
						file.Close()
						if err != nil {
							t.Fatal(err)
						}
					}
					session.Cancel()
					if !bytes.Equal(before, paint()) {
						t.Fatal("cancel at a caret failed to restore the original frame")
					}
					session = app.BeginTextInput()
					session.Update(fluidui.TextComposition{Text: "日本語", SelectionStart: 3, SelectionEnd: 3})
					if !session.Commit(fluidui.TextInputCommit{Before: context.Before, Text: "日本語", After: context.After}) {
						t.Fatal("commit ignored")
					}
					committed := paint()
					if bytes.Equal(before, committed) || w.Text != context.Before+"日本語"+context.After {
						t.Fatal("committed pixels/value missing")
					}
					if !app.Undo(w.ID) || !bytes.Equal(before, paint()) {
						t.Fatal("undo failed to restore value, selection and rendered frame")
					}
				})
			}
		}
	}
}

// This runs only inside TestMain's verified software window. It exercises real
// native session startup/anchor updates without injecting desktop input.
func TestNativeComposerStartsAndMovesAnchor(t *testing.T) {
	starts := 0
	c := &textinput.Composer{OnNewSession: func() *textinput.SessionOptions {
		starts++
		return &textinput.SessionOptions{CaretBounds: image.Rect(20, 20, 21, 36), TextBeforeCaret: "hello ", TextAfterCaret: "world"}
	}}
	defer c.Cancel()
	if _, err := c.Update(); err != nil {
		t.Fatal(err)
	}
	if err := c.UpdateCaretBounds(image.Rect(40, 40, 41, 56)); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Update(); err != nil {
		t.Fatal(err)
	}
	if starts != 1 {
		t.Fatalf("moving candidate anchor restarted %d sessions", starts)
	}
}
