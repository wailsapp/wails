package stage

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type textareaTypographyStep struct {
	viewport, width, size, textScale float64
}

type textareaTypographyFixture struct {
	app     *fluidui.UI
	editor  *fluidui.Widget
	render  *fluidui.Renderer
	backend *gpudraw.Backend
	density float64
}

type textareaTypographyInput struct {
	Anchor, Caret int
	Selected      string
	Context       fluidui.TextInputContext
	Text          fluidui.AccessibilityTextSnapshot
}

func TestTextareaTypographyMatchesFreshNative(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for line-numbered textarea pixels")
	}
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, density := range []float64{1, 1.25, 2} {
			t.Run(fmt.Sprintf("dark-%t/%gx", theme.Dark, density), func(t *testing.T) {
				steps := []textareaTypographyStep{{640, 260, 14, 1}, {480, 148, 18, 1},
					{480, 92, 18, 1.25}, {640, 320, 14, 1}}
				reused := newTextareaTypographyFixture(t, theme, density, steps[0])
				for index, step := range steps {
					t.Run(fmt.Sprintf("step-%d", index), func(t *testing.T) {
						reused.apply(t, step)
						fresh := newTextareaTypographyFixture(t, theme, density, step)
						assertTextareaTypographyStep(t, reused, fresh, index)
					})
				}
			})
		}
	}
}

func newTextareaTypographyFixture(t *testing.T, theme fluidui.Theme, density float64, step textareaTypographyStep) *textareaTypographyFixture {
	t.Helper()
	w, h := int(math.Ceil(step.viewport*density)), int(260*density)
	b, err := gpudraw.New(w, h, density, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, w, h, density, theme, b)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	app := fluidui.NewUI()
	editor := &fluidui.Widget{ID: "editor", Kind: fluidui.TextareaKind, LineNumbers: true,
		Bounds: fluidui.Rect{X: 20, Y: 20, W: step.width, H: 180},
		Text:   strings.Repeat("Wide WWW iii words, café e\u0301 and Ω.\n", 12)}
	if err := app.Add(editor); err != nil {
		t.Fatal(err)
	}
	app.SetRendererMeasurer(r)
	f := &textareaTypographyFixture{app: app, editor: editor, render: r, backend: b, density: density}
	f.apply(t, step)
	f.selectOriginal(t)
	return f
}

func (f *textareaTypographyFixture) apply(t *testing.T, step textareaTypographyStep) {
	t.Helper()
	f.editor.Bounds.W, f.editor.Size = step.width, step.size
	f.app.Viewport = fluidui.Rect{W: step.viewport, H: 260}
	if err := f.render.Resize(int(math.Ceil(step.viewport*f.density)), int(260*f.density)); err != nil {
		t.Fatal(err)
	}
	if err := f.app.SetTextScale(step.textScale); err != nil {
		t.Fatal(err)
	}
	if err := f.render.SetTextScale(step.textScale); err != nil {
		t.Fatal(err)
	}
	f.app.PointerMove(-100, -100)
	if err := f.app.Focus(f.editor.ID); err != nil {
		t.Fatal(err)
	}
}

func (f *textareaTypographyFixture) selectOriginal(t *testing.T) {
	t.Helper()
	if err := f.app.SetSelection(f.editor.ID, 10, 2); err != nil {
		t.Fatal(err)
	}
}

func (f *textareaTypographyFixture) frame(t *testing.T) *image.RGBA {
	t.Helper()
	f.backend.BeginFrame()
	f.render.Clear()
	f.app.DrawPrepared(f.render)
	f.backend.EndFrame()
	if x, y, changed, _ := f.backend.VerifyFrame(); changed != 0 {
		t.Fatalf("retained/full verifier differs in %d bytes at %d,%d", changed, x, y)
	}
	record, _ := f.backend.Retained()
	if record == nil || len(record.Entries) == 0 {
		t.Fatal("textarea produced no retained drawing")
	}
	frame := image.NewRGBA(f.backend.Image().Bounds())
	f.backend.Image().ReadPixels(frame.Pix)
	return frame
}

func (f *textareaTypographyFixture) input(t *testing.T) textareaTypographyInput {
	t.Helper()
	a, c, ok := f.app.Selection(f.editor.ID)
	if !ok {
		t.Fatal("textarea selection unavailable")
	}
	session := f.app.BeginTextInput()
	if session == nil {
		t.Fatal("focused textarea has no input session")
	}
	context, ok := session.Context()
	if !ok {
		t.Fatal("textarea input context unavailable")
	}
	for _, node := range f.app.AccessibilityTree() {
		if node.WidgetID == f.editor.ID && node.Text != nil {
			return textareaTypographyInput{a, c, f.app.SelectedText(f.editor.ID), context, node.Text.Clone()}
		}
	}
	t.Fatal("textarea has no accessible text geometry")
	return textareaTypographyInput{}
}

func assertTextareaTypographyStep(t *testing.T, reused, fresh *textareaTypographyFixture, index int) {
	t.Helper()
	// Input geometry reads can repair the old gutter state. Compare the first
	// prepared pixels before invoking any Context or AccessibilityTree accessor.
	actual, reference := reused.frame(t), fresh.frame(t)
	if actual.Bounds() != reference.Bounds() || !bytes.Equal(actual.Pix, reference.Pix) {
		t.Fatal("first prepared reused textarea differs from same-position fresh pixels")
	}
	got, want := reused.input(t), fresh.input(t)
	if got.Anchor != 10 || got.Caret != 2 || !reflect.DeepEqual(got, want) {
		t.Fatalf("reused selection/caret/text boxes differ from fresh: got=%+v want=%+v", got, want)
	}
	if !reflect.DeepEqual(reused.input(t), got) || !reflect.DeepEqual(fresh.input(t), want) {
		t.Fatal("repeated input reads changed textarea geometry or selection")
	}
	if !bytes.Equal(actual.Pix, reused.frame(t).Pix) || !bytes.Equal(reference.Pix, fresh.frame(t).Pix) {
		t.Fatal("input reads changed already prepared textarea pixels")
	}
	for _, f := range []*textareaTypographyFixture{reused, fresh} {
		caret := want.Context.CaretBounds
		f.app.AnimationTime += 1
		f.app.PointerDown(caret.X+.01, caret.Y+caret.H/2)
		f.app.PointerUp(caret.X+.01, caret.Y+caret.H/2)
	}
	hit, expectedHit := reused.input(t), fresh.input(t)
	if hit.Anchor != 2 || hit.Caret != 2 || !reflect.DeepEqual(hit, expectedHit) {
		t.Fatalf("internal pointer caret hit differs: got=%+v want=%+v", hit, expectedHit)
	}
	reused.selectOriginal(t)
	fresh.selectOriginal(t)
	if !bytes.Equal(reused.frame(t).Pix, fresh.frame(t).Pix) {
		t.Fatal("restored selection renders different reused/fresh pixels")
	}
	t.Logf("frame %d density=%g SHA256=%x", index, reused.density, sha256.Sum256(actual.Pix))
}
