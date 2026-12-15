//go:build linux || darwin || windows

package fluidui

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

type editorResizeState struct {
	Value                                          string
	Rows                                           []textRow
	Insets                                         Edges
	FontSize, LineHeight, Gutter, ScrollX, ScrollY float64
	Caret                                          Rect
	Anchor, Offset, Hit                            int
	Selected                                       string
}

func editorResizeSnapshot(ui *UI, w *Widget) editorResizeState {
	display := ui.textRenderDisplay(w)
	p := display.textPresentation
	return editorResizeState{Value: p.value, Rows: p.rows, Insets: p.insets, FontSize: p.fontSize, LineHeight: p.lineHeight, Gutter: p.gutterWidth, ScrollX: p.scrollX, ScrollY: p.scrollY, Caret: textCaretBounds(display, p), Anchor: display.selectionAnchor, Offset: display.cursor, Selected: ui.SelectedText(w.ID), Hit: ui.textCaretAt(display, display.Bounds.X+p.insets.Left+17, display.Bounds.Y+p.insets.Top+p.lineHeight/2)}
}

func TestEditorResizePreparationMatchesFresh(t *testing.T) {
	if err := RegisterFont("../../internal/fluidui/assets/Inter.ttf"); err != nil {
		t.Fatal(err)
	}
	for _, theme := range []struct {
		name  string
		value Theme
	}{{"light", NeutralLight()}, {"dark", NeutralDark()}} {
		for _, kind := range []Kind{InputKind, TextareaKind} {
			t.Run(theme.name+"/"+string(kind), func(t *testing.T) {
				r, err := NewRenderer(640, 300, 1, theme.value)
				if err != nil {
					t.Fatal(err)
				}
				defer r.Close()
				ui := NewUI()
				w := &Widget{ID: "editor", Kind: kind, Bounds: Rect{20, 20, 300, 84}}
				addWidget(t, ui, w)
				text := "Wide WWW and narrow iii words wrap together; cafe\u0301 and 日本語."
				if kind == TextareaKind {
					text += "\nAnother line with words to wrap.\nLast line."
				}
				steps := []struct {
					width, size, scale float64
					family             FontFamily
					direction          Direction
					padding            Edges
					lines              bool
					text               string
				}{
					{width: 300, scale: 1, text: text},
					{width: 86, scale: 1, text: text},
					{width: 460, scale: 1, text: text},
					// Keep the gutter active while typography and wrapping change.
					{width: 148, scale: 1, padding: Edges{Top: 7, Right: 11, Bottom: 5, Left: 19}, lines: true, text: text},
					{width: 148, size: 18, scale: 1, family: MonospaceFont, direction: RightToLeft, padding: Edges{Top: 7, Right: 11, Bottom: 5, Left: 19}, lines: true, text: "שלום mixed WWW iii and العربية " + text},
					{width: 92, size: 18, scale: 1.25, family: MonospaceFont, direction: RightToLeft, padding: Edges{Top: 7, Right: 11, Bottom: 5, Left: 19}, lines: true, text: "שלום mixed WWW iii and العربية " + text},
					{width: 320, scale: 1, family: SansFont, direction: LeftToRight, text: "Edited text with fresh glyphs ΩΩ iii. " + text},
				}
				for i, step := range steps {
					apply := func(app *UI, editor *Widget) {
						editor.Bounds.W, editor.Text, editor.Size = step.width, step.text, step.size
						editor.FontFamily, editor.Direction, editor.LineNumbers = step.family, step.direction, step.lines
						editor.Flex = &FlexStyle{Padding: step.padding}
						if err := app.SetTextScale(step.scale); err != nil {
							t.Fatal(err)
						}
					}
					apply(ui, w)
					if err := r.SetTextScale(step.scale); err != nil {
						t.Fatal(err)
					}
					ui.prepareTextPresentation(r, step.width)
					fresh := NewUI()
					other := &Widget{ID: w.ID, Kind: kind, Bounds: Rect{20, 20, step.width, 84}}
					addWidget(t, fresh, other)
					apply(fresh, other)
					fresh.prepareTextPresentation(r, step.width)
					for _, pair := range []struct {
						app    *UI
						editor *Widget
					}{{ui, w}, {fresh, other}} {
						p := pair.editor.textPresentation
						p.scrollX, p.scrollY = 45, 37
						p.clampScroll(pair.editor)
						if err := pair.app.SetSelection(pair.editor.ID, utf8.RuneCountInString(step.text)-2, 2); err != nil {
							t.Fatal(err)
						}
					}
					got, want := editorResizeSnapshot(ui, w), editorResizeSnapshot(fresh, other)
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("step %d width %g resized state differs from fresh:\ngot=%+v\nwant=%+v", i, step.width, got, want)
					}
					if !w.textPresentation.measured {
						t.Fatalf("step %d input read discarded measured rows", i)
					}
				}
			})
		}
	}
}

func TestEditorResizeCompositionMatchesFresh(t *testing.T) {
	if err := RegisterFont("../../internal/fluidui/assets/Inter.ttf"); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []Kind{InputKind, TextareaKind} {
		t.Run(string(kind), func(t *testing.T) {
			r, err := NewRenderer(640, 200, 1, NeutralLight())
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			ui, w := compositionFixture(t, kind)
			session := ui.BeginTextInput()
			preedit := TextComposition{Text: "日本語 long preedit with wrapping words", SelectionStart: 5, SelectionEnd: 12}
			if session == nil || !session.Update(preedit) {
				t.Fatal("could not start composition")
			}
			for _, width := range []float64{280, 76, 340, 112} {
				w.Bounds.W = width
				ui.prepareTextPresentation(r, width)
				fresh, other := compositionFixture(t, kind)
				other.Bounds.W = width
				reference := fresh.BeginTextInput()
				if reference == nil || !reference.Update(preedit) {
					t.Fatal("could not start reference composition")
				}
				fresh.prepareTextPresentation(r, width)
				for _, pair := range []struct {
					app    *UI
					editor *Widget
				}{{ui, w}, {fresh, other}} {
					display := pair.app.textDisplay(pair.editor)
					display.textPresentation.scrollX, display.textPresentation.scrollY = 0, 0
					display.textPresentation.revealCaret(display)
				}
				got, ok := session.Context()
				want, otherOK := reference.Context()
				if !ok || !otherOK || got != want {
					t.Fatalf("width %g composition context: got=%+v/%v want=%+v/%v", width, got, ok, want, otherOK)
				}
				if gotState, wantState := editorResizeSnapshot(ui, w), editorResizeSnapshot(fresh, other); !reflect.DeepEqual(gotState, wantState) {
					t.Fatalf("width %g composition layout differs:\ngot=%+v\nwant=%+v", width, gotState, wantState)
				}
				if w.Text != "hello world" || ui.SelectedText(w.ID) != "world" {
					t.Fatal("resize committed or changed the composition selection")
				}
			}
		})
	}
}

func TestEditorResizeFallbackAfterRendererClose(t *testing.T) {
	if err := RegisterFont("../../internal/fluidui/assets/Inter.ttf"); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []Kind{InputKind, TextareaKind} {
		t.Run(string(kind), func(t *testing.T) {
			r, err := NewRenderer(640, 200, 1, NeutralDark())
			if err != nil {
				t.Fatal(err)
			}
			ui := NewUI()
			w := &Widget{ID: "editor", Kind: kind, Bounds: Rect{20, 20, 320, 84}, Text: "Wide WWW and narrow iii words wrap together."}
			addWidget(t, ui, w)
			ui.prepareTextPresentation(r, 320)
			r.Close()
			for _, width := range []float64{92, 240, 110} {
				w.Bounds.W = width
				w.Text += " Ω"
				p := ui.textPresentationFor(w)
				if p.value != w.Text || p.width != width || len(p.rows) == 0 {
					t.Fatalf("width %g fallback is stale: %+v", width, p)
				}
				x, y := w.Bounds.X+p.insets.Left, w.Bounds.Y+p.insets.Top+p.lineHeight/2
				// Separate presses in time so this checks single-click placement.
				ui.AnimationTime += 1
				ui.PointerDown(x, y)
				ui.PointerUp(x, y)
				if anchor, caret, ok := ui.Selection(w.ID); !ok || anchor != 0 || caret != 0 {
					t.Fatalf("fallback pointer selection=%d/%d/%v", anchor, caret, ok)
				}
				before := w.Text
				ui.TextInput("!")
				if w.Text != "!"+before {
					t.Fatalf("edit after renderer close = %q", w.Text)
				}
			}
			if !strings.HasPrefix(w.Text, "!!!") {
				t.Fatalf("lost fallback edits: %q", w.Text)
			}
		})
	}
}
