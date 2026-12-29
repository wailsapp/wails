package stage

import (
	"fmt"
	"image/color"
	"os"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	components "github.com/wailsapp/wails/v3/internal/templates/fluid-components/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestRichTextNativeEditingAndRetainedFrames(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) {
				app := fluidui.NewUI()
				app.SetSkin(borealis.Skin())
				editor, err := app.AddRichTextEditor(fluidui.RichTextEditorOptions{ID: "document", Bounds: fluidui.Rect{X: 24, Y: 24, W: 672, H: 500}, Document: components.RichTextSample()})
				if err != nil {
					t.Fatal(err)
				}
				b, err := gpudraw.New(int(720*scale), int(548*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				theme := borealis.Light()
				if dark {
					theme = borealis.Dark()
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, int(720*scale), int(548*scale), scale, theme, b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				app.MeasureWidget, app.MeasureTextBaseline = r.MeasureWidget, r.MeasureTextBaseline
				var composition *fluidui.TextInputSession
				for frame := 0; frame < 60; frame++ {
					app.Update(time.Duration(frame) * time.Second / 60)
					if err := app.Layout(fluidui.Rect{W: 720, H: 548}); err != nil {
						t.Fatal(err)
					}
					switch frame {
					case 3:
						if err := editor.Focus(); err != nil {
							t.Fatal(err)
						}
						_ = editor.SetSelection(0, 23)
						editor.ToggleMark(fluidui.RichTextUnderline)
					case 7:
						editor.Format(func(a *fluidui.RichTextAttributes) { a.Color = color.NRGBA{R: 64, G: 148, B: 192, A: 255} })
					case 10:
						_ = editor.SetSelection(0, 0)
						composition = app.BeginTextInput()
						if composition == nil {
							t.Fatal("rich IME unavailable")
						}
						composition.Update(fluidui.TextComposition{Text: "新しい ", SelectionStart: 4, SelectionEnd: 4})
					case 14:
						context, ok := composition.Context()
						if !ok {
							t.Fatal("IME context unavailable")
						}
						if !composition.Commit(fluidui.TextInputCommit{Before: context.Before, Text: "新しい ", After: context.After}) {
							t.Fatal("IME commit failed")
						}
					case 18:
						editor.Undo()
					case 24:
						editor.ToggleTask(5)
					case 30:
						editor.Root().Bounds.W = 396
					case 36:
						n := utf8.RuneCountInString(editor.PlainText())
						_ = editor.SetSelection(n, n)
						editor.ReplaceSelection("\nReviewed and ready to share.")
					case 44:
						editor.Undo()
					case 50:
						editor.Redo()
					}
					if err := app.Layout(fluidui.Rect{W: 720, H: 548}); err != nil {
						t.Fatal(err)
					}
					b.BeginFrame()
					r.Clear()
					app.DrawPrepared(r)
					b.EndFrame()
					if x, y, n, _ := b.VerifyFrame(); n != 0 {
						t.Fatalf("frame %d mismatch %d bytes at %d,%d", frame, n, x, y)
					}
					if frame == 1 || frame == 12 || frame == 59 {
						saveEffectFrame(t, b, fmt.Sprintf("rich-text-dark-%t-%gx-%d.png", dark, scale, frame))
					}
				}
			})
		}
	}
}
