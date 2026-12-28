package fluidui

import (
	"image/color"
	"math"
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
)

func TestAttachmentValidationUpdatesAndRealActions(t *testing.T) {
	for _, props := range []AttachmentProps{{Status: "bogus"}, {Progress: -.1}, {Progress: 1.1}, {Progress: math.NaN()}} {
		ui := NewUI()
		if err := ui.AddTree(idNewAttachment("bad", "file.txt", props)); err == nil {
			t.Fatalf("accepted invalid attachment %+v", props)
		}
		if len(ui.widgets) != 0 {
			t.Fatal("invalid attachment left widgets")
		}
	}
	ui := NewUI()
	r, gpu := gpuRoutingRenderer(t, 600, 400, 1, NeutralDark())
	ui.MeasureWidget = r.MeasureWidget
	opens, removes := 0, 0
	if err := ui.AddTree(idNewAttachment("file", "report.pdf", AttachmentProps{Description: "PDF document", OnOpen: func() { opens++ }, OnRemove: func() { removes++ }})); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 600, 400)
	if ui.byID["file::status"].Text != "Ready" {
		t.Fatal("zero attachment status was not normalised")
	}
	clickElement(t, ui, "file::action:0")
	clickElement(t, ui, "file::action:1")
	if opens != 1 || removes != 1 {
		t.Fatal("attachment actions did not invoke callbacks")
	}
	if err := ui.SetAttachmentState("file", AttachmentUploading, .35, "Sending"); err != nil {
		t.Fatal(err)
	}
	state := *ui.byID["file"].component.state.(*attachmentState)
	if ui.byID["file::status"].Text != "Uploading 35%" || ui.byID["file::description"].Text != "Sending" {
		t.Fatal("attachment progress was not visible")
	}
	if err := ui.SetAttachmentState("file", AttachmentDone, math.Inf(1), "bad"); err == nil {
		t.Fatal("accepted nonfinite update")
	}
	if got := *ui.byID["file"].component.state.(*attachmentState); got != state || ui.byID["file::description"].Text != "Sending" {
		t.Fatal("invalid update partially changed attachment")
	}
	for _, update := range []struct {
		status AttachmentStatus
		text   string
	}{{AttachmentProcessing, "Processing"}, {AttachmentError, "Failed"}, {AttachmentDone, "Complete"}} {
		if err := ui.SetAttachmentState("file", update.status, 1, update.text); err != nil {
			t.Fatal(err)
		}
		if ui.byID["file::status"].Text != update.text {
			t.Fatalf("status %s not visible", update.status)
		}
	}
	ui.Draw(r)
	assertOnlyGPUStorage(t, r)
	if gpu.texts < 4 || gpu.fills == 0 || gpu.bitmaps != 0 {
		t.Fatal("attachment used no native text/surfaces")
	}
}

func TestBubbleReactionsAreRetainedAndValidateProps(t *testing.T) {
	ui := NewUI()
	r, _ := gpuRoutingRenderer(t, 400, 240, 1, NeutralDark())
	ui.MeasureWidget = r.MeasureWidget
	var values []bool
	props := BubbleProps{Reactions: []BubbleReaction{{Label: "Helpful", Count: 2, OnChange: func(value bool) { values = append(values, value) }}}}
	if err := ui.AddTree(idNewBubble("bubble", "Native bubble", props)); err != nil {
		t.Fatal(err)
	}
	props.Reactions[0].Label = "mutated input"
	layoutAt(t, ui, 400, 240)
	clickElement(t, ui, "bubble::reaction:0")
	if w := ui.byID["bubble::reaction:0"]; !w.Checked || w.Text != "Helpful 3" {
		t.Fatalf("reaction state/count did not update: %+v", w)
	}
	if err := ui.Focus("bubble::reaction:0"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeySpace, false)
	if w := ui.byID["bubble::reaction:0"]; w.Checked || w.Text != "Helpful 2" {
		t.Fatal("keyboard reaction did not restore count")
	}
	if !reflect.DeepEqual(values, []bool{true, false}) {
		t.Fatalf("reaction callbacks %v", values)
	}
	for _, element := range []Element{
		idNewBubble("bad", "", BubbleProps{Variant: "bogus"}),
		idNewBubble("bad", "", BubbleProps{Reactions: []BubbleReaction{{Label: "", Count: 1}}}),
		idNewBubble("bad", "", BubbleProps{Reactions: []BubbleReaction{{Label: "Oops", Count: -1}}}),
		idNewMessage("bad", "", MessageProps{Role: "bogus"}),
		idNewAttachment("bad", "", AttachmentProps{}),
	} {
		if err := NewUI().AddTree(element); err == nil {
			t.Fatal("accepted invalid conversational props")
		}
	}
}

func TestMessageWrappedTextFitsBubbleAtFinalWidth(t *testing.T) {
	for _, width := range []int{280, 640, 924} {
		for _, role := range []MessageRole{MessageAssistant, MessageUser} {
			ui := NewUI()
			r, _ := gpuRoutingRenderer(t, width, 800, 1, NeutralDark())
			ui.MeasureWidget = r.MeasureWidget
			text := "Message 7. Scroll upward, then append or prepend history: your reading position stays stable."
			if err := ui.AddTree(idNewMessage("message", text, MessageProps{Role: role, Initials: "GO"})); err != nil {
				t.Fatal(err)
			}
			layoutAt(t, ui, float64(width), 800)
			bubble, _ := ui.Bounds("message::bubble")
			body, _ := ui.Bounds("message::bubble::text")
			height := float64(len(r.WrapText(text, body.W, markdownBodySize, 400))) * markdownBodyLine
			if body.H < height || body.Y+height > bubble.Y+bubble.H-12+.001 {
				t.Fatalf("width=%d role=%s wraps outside bubble: body %+v bubble %+v required height %.0f", width, role, body, bubble, height)
			}
		}
	}
}

// A person's message and a rendered reply read at the same size, and a short
// message gets a bubble that fits it rather than most of the row.
func TestBubbleMatchesReplyTextAndFitsShortText(t *testing.T) {
	ui := NewUI()
	r, _ := gpuRoutingRenderer(t, 800, 600, 1, NeutralDark())
	ui.MeasureWidget = r.MeasureWidget
	long := "A longer message that wraps: it keeps going well past the width of the row, so that it has to break onto a second line."
	if err := ui.AddTree(idFlexColumn("root",
		idNewMessage("short", "hi", MessageProps{Role: MessageUser}),
		idNewMessage("long", long, MessageProps{Role: MessageUser}),
	).Fill()); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 800, 600)
	text, _ := ui.Lookup("short::bubble::text")
	if b := text.Baseline; b == nil || b.Size != markdownBodySize || b.LineHeight != markdownBodyLine {
		t.Fatalf("bubble text metrics %+v, want the markdown body's %.0f/%.0f", b, markdownBodySize, markdownBodyLine)
	}
	short, _ := ui.Bounds("short::bubble")
	if short.W > 100 || short.X+short.W != 800 {
		t.Fatalf("a two-letter message got bubble %+v; want it to hug its text at the end of the row", short)
	}
	wide, _ := ui.Bounds("long::bubble")
	if math.Abs(wide.W-640) > .5 {
		t.Fatalf("a long message's bubble is %.0f wide; want 80%% of the row (640)", wide.W)
	}
}

type bubblePaintSample struct {
	bounds Rect
	color  color.Color
}
type bubblePaintGPU struct {
	recordingGPU
	painted    []bubblePaintSample
	textColors map[string]color.Color
}

func (g *bubblePaintGPU) Fill(b Rect, radius float64, c color.Color) {
	g.recordingGPU.Fill(b, radius, c)
	if paintcolor.Alpha(c) == 1 {
		g.painted = append(g.painted, bubblePaintSample{b, c})
	}
}
func (g *bubblePaintGPU) Text(_ Rect, label string, _ float64, _ int, c color.Color, _ bool, _ float64) {
	g.textColors[label] = c
}

func TestBubbleReactionContrastOnPrimarySurface(t *testing.T) {
	luminance := func(ink color.Color) float64 {
		c := color.NRGBAModel.Convert(ink).(color.NRGBA)
		channel := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= .04045 {
				return x / 12.92
			}
			return math.Pow((x+.055)/1.055, 2.4)
		}
		return .2126*channel(c.R) + .7152*channel(c.G) + .0722*channel(c.B)
	}
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		for _, selected := range []bool{false, true} {
			backend := &bubblePaintGPU{textColors: map[string]color.Color{}}
			r, err := newGPURenderer(400, 240, 1, theme, backend)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(r.Close)
			ui := NewUI()
			ui.MeasureWidget = r.MeasureWidget
			if err := ui.AddTree(idNewBubble("bubble", "Primary bubble", BubbleProps{Reactions: []BubbleReaction{{Label: "Helpful", Count: 1, Selected: selected}}})); err != nil {
				t.Fatal(err)
			}
			layoutAt(t, ui, 400, 240)
			ui.Draw(r)
			bounds, _ := ui.Bounds("bubble::reaction:0")
			var background color.Color = theme.Primary
			for _, sample := range backend.painted {
				if sample.bounds == bounds {
					background = sample.color
				}
			}
			foreground := backend.textColors["Helpful 1"]
			a, b := luminance(background), luminance(foreground)
			if ratio := (math.Max(a, b) + .05) / (math.Min(a, b) + .05); ratio < 4.5 {
				t.Fatalf("dark=%v selected=%v reaction contrast %.2f", theme.Dark, selected, ratio)
			}
		}
	}
}
