package fluidui

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

func scrollerItem(id string, height float64) Element {
	return idButton(id, id).Height(Px(height)).NoShrink()
}

func scrollerFixture(t *testing.T, follow bool) (*UI, *MessageScroller) {
	t.Helper()
	ui := NewUI()
	var messages []Element
	for i := 1; i <= 6; i++ {
		messages = append(messages, scrollerItem(fmt.Sprintf("m%d", i), 50))
	}
	s, err := ui.AddMessageScroller(MessageScrollerOptions{ID: "history", Follow: follow, Messages: messages})
	if err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 180)
	return ui, s
}

func messageRelativeY(ui *UI, s *MessageScroller, id string) float64 {
	b, _ := ui.Bounds(id)
	return b.Y - ui.scrollViewport(s.viewport).Y
}

func TestMessageScrollerStartsTopAndFollowsOnlyAtTail(t *testing.T) {
	ui, s := scrollerFixture(t, false)
	if s.State().Offset.Y != 0 || s.State().Following {
		t.Fatalf("default history jumped to bottom: %+v", s.State())
	}
	for _, width := range []float64{250, 500, 280, 400} {
		layoutAt(t, ui, width, 200)
		if s.State().Offset.Y != 0 {
			t.Fatal("default resize moved the top anchor")
		}
	}
	s.SetFollow(true)
	if !s.State().AtLatest || !s.State().Following {
		t.Fatal("enabling follow did not jump to latest")
	}
	if err := s.Append(scrollerItem("m7", 70)); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 180)
	if !s.State().AtLatest || s.State().Unseen != 0 {
		t.Fatalf("following append failed: %+v", s.State())
	}
	view := ui.scrollViewport(s.viewport)
	ui.Wheel(view.X+20, view.Y+30, 0, -90)
	for range 120 {
		ui.StepScroll(1.0 / 120)
	}
	before := s.State().Offset.Y
	if s.State().Following {
		t.Fatal("user scroll did not suspend following")
	}
	if err := s.Append(scrollerItem("m8", 50)); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 180)
	if s.State().Offset.Y != before || s.State().Unseen != 1 || s.State().Following {
		t.Fatalf("append moved an active reader: %+v", s.State())
	}
	ui.Wheel(view.X+20, view.Y+30, 0, 10000)
	for range 120 {
		ui.StepScroll(1.0 / 120)
	}
	if !s.State().Following || s.State().Unseen != 0 {
		t.Fatal("returning to tail did not resume follow")
	}
	s.SetFollow(false)
	before = s.State().Offset.Y
	if err := s.Append(scrollerItem("m9", 50)); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 180)
	if s.State().Offset.Y != before || s.State().Following {
		t.Fatal("disabled follow still moved on append")
	}
	s.JumpToLatest()
	if !s.State().AtLatest || !s.State().Following || s.State().Unseen != 0 {
		t.Fatal("jump-to-latest failed")
	}
}

func TestMessageScrollerPrependPreservesReadingAndKeyboardOrder(t *testing.T) {
	ui, s := scrollerFixture(t, false)
	if err := ui.ScrollTo(s.viewport.ID, 0, 90); err != nil {
		t.Fatal(err)
	}
	before := messageRelativeY(ui, s, "m2")
	if err := s.Prepend(scrollerItem("older", 80)); err != nil {
		t.Fatal(err)
	}
	if err := s.Prepend(scrollerItem("oldest", 40)); err != nil {
		t.Fatal(err)
	}
	if err := s.Append(scrollerItem("newest", 50)); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 180)
	if got := messageRelativeY(ui, s, "m2"); got != before {
		t.Fatalf("prepend moved reading anchor: %.1f -> %.1f", before, got)
	}
	if s.State().Offset.Y != 90+92+52 {
		t.Fatalf("incorrect prepend correction: %+v", s.State())
	}
	if s.State().Unseen != 1 {
		t.Fatal("prepended history was counted as unread incoming messages")
	}
	var focus []string
	for _, w := range ui.focusOrder() {
		if w.Parent == s.content.ID {
			focus = append(focus, w.ID)
		}
	}
	want := []string{"oldest", "older", "m1", "m2", "m3", "m4", "m5", "m6", "newest"}
	if !reflect.DeepEqual(focus, want) || !reflect.DeepEqual(s.State().MessageIDs, want) {
		t.Fatalf("history/focus order %v, want %v", focus, want)
	}
	for i := 0; i < 10; i++ {
		layoutAt(t, ui, 400+float64(i%2)*100, 180+float64(i%2)*20)
		if got := messageRelativeY(ui, s, "m2"); got != before {
			t.Fatalf("repeated resizing moved anchor: %.1f", got)
		}
	}
}

func TestMessageScrollerWrappedReflowAndStreamingKeepAnchor(t *testing.T) {
	ui := NewUI()
	var messages []Element
	for i := 0; i < 6; i++ {
		messages = append(messages, idNewTypography(fmt.Sprintf("text%d", i), strings.Repeat("A real paragraph wraps and changes height. ", 5), TypographyProps{}))
	}
	s, err := ui.AddMessageScroller(MessageScrollerOptions{ID: "history", Messages: messages})
	if err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 180)
	if err := s.ScrollToMessage("text2"); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 180)
	if err := ui.ScrollTo(s.viewport.ID, 0, s.viewport.ScrollY+9); err != nil {
		t.Fatal(err)
	}
	before := messageRelativeY(ui, s, "text2")
	for _, width := range []float64{220, 420, 250, 400} {
		layoutAt(t, ui, width, 180)
		if got := messageRelativeY(ui, s, "text2"); math.Abs(got-before) > .001 {
			t.Fatalf("wrapped reflow moved anchor %.3f -> %.3f", before, got)
		}
	}
	messages[0].Widget.Text += strings.Repeat(" New streaming tokens.", 40)
	layoutAt(t, ui, 400, 180)
	if got := messageRelativeY(ui, s, "text2"); math.Abs(got-before) > .001 {
		t.Fatal("growth above reader moved reading position")
	}
	s.JumpToLatest()
	messages[5].Widget.Text += strings.Repeat(" New streaming tokens.", 40)
	layoutAt(t, ui, 400, 180)
	if !s.State().Following || !s.State().AtLatest {
		t.Fatal("streaming last message escaped follow-end")
	}
}

func TestMessageScrollerRequestsSnapshotsAndFailedBatches(t *testing.T) {
	ui, s := scrollerFixture(t, true)
	callbacks := 0
	s.onChange = func(state MessageScrollerState) {
		callbacks++
		if len(state.MessageIDs) > 0 {
			state.MessageIDs[0] = "tampered"
		}
	}
	if err := s.Append(scrollerItem("future", 80)); err != nil {
		t.Fatal(err)
	}
	if err := s.ScrollToMessage("future"); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 180)
	if !s.State().AtLatest {
		t.Fatal("new-message scroll request used stale bounds")
	}
	beforeCallbacks := callbacks
	layoutAt(t, ui, 400, 180)
	if callbacks != beforeCallbacks {
		t.Fatal("unchanged layout emitted duplicate state callbacks")
	}
	state := s.State()
	state.MessageIDs[0] = "changed"
	if s.State().MessageIDs[0] != "m1" {
		t.Fatal("state snapshot aliases message IDs")
	}
	before, count := s.State(), len(ui.widgets)
	candidate := scrollerItem("candidate", 50)
	oldStyle := candidate.Widget.Flex
	if err := s.Append(candidate, scrollerItem("m1", 50)); err == nil {
		t.Fatal("accepted duplicate message ID")
	}
	if candidate.Widget.Parent != "" || candidate.Widget.Flex != oldStyle || len(ui.widgets) != count || !reflect.DeepEqual(before, s.State()) {
		t.Fatal("failed append mutated UI, caller elements, or history")
	}
	if err := s.ScrollToMessage("missing"); err == nil {
		t.Fatal("accepted unknown message")
	}
	if err := ui.Remove("future"); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 180)
	if len(s.State().MessageIDs) != 6 {
		t.Fatal("externally removed message remained in state")
	}
	if err := ui.Remove(s.Root().ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Append(scrollerItem("orphan", 50)); err == nil {
		t.Fatal("appended into removed scroller")
	}
}

func TestMessageScrollerRealMessagesPaintOnGPU(t *testing.T) {
	ui := NewUI()
	s, err := ui.AddMessageScroller(MessageScrollerOptions{ID: "conversation", Messages: []Element{
		idNewMarker("date", "Today", MarkerProps{}),
		idNewMessage("assistant", "Native text, a real card and a real action.", MessageProps{Role: MessageAssistant, Author: "Assistant", Initials: "AI", Actions: []MessageAction{{Label: "Copy"}}}),
		idNewMessage("user", "Show the attachment.", MessageProps{Role: MessageUser}, idNewAttachment("attachment", "capture.png", AttachmentProps{Description: "PNG image", Status: AttachmentDone})),
	}})
	if err != nil {
		t.Fatal(err)
	}
	r, gpu := gpuRoutingRenderer(t, 640, 480, 1, NeutralDark())
	ui.MeasureWidget = r.MeasureWidget
	layoutAt(t, ui, 640, 480)
	ui.Draw(r)
	assertOnlyGPUStorage(t, r)
	if gpu.texts < 7 || gpu.fills == 0 || gpu.bitmaps != 0 {
		t.Fatalf("messages did not paint native text and surfaces: %+v", gpu)
	}
	if s.State().Offset.Y != 0 {
		t.Fatal("first GPU draw moved the top anchor")
	}
}

func TestMessageScrollerStaleFollowCannotMutateReplacement(t *testing.T) {
	ui, old := scrollerFixture(t, false)
	if err := ui.Remove(old.Root().ID); err != nil {
		t.Fatal(err)
	}
	replacement, err := ui.AddMessageScroller(MessageScrollerOptions{ID: "history", Messages: []Element{scrollerItem("new", 50)}})
	if err != nil {
		t.Fatal(err)
	}
	old.SetFollow(true)
	old.JumpToLatest()
	if old.State().Following || replacement.State().Following {
		t.Fatal("removed scroller changed follow state")
	}
}

// MaxWidth centres a capped column in a wider scroller, and following still
// keeps the newest message in view.
func TestMessageScrollerMaxWidthCentresAndFollows(t *testing.T) {
	ui := NewUI()
	var messages []Element
	for i := 1; i <= 6; i++ {
		messages = append(messages, scrollerItem(fmt.Sprintf("m%d", i), 50))
	}
	s, err := ui.AddMessageScroller(MessageScrollerOptions{ID: "history", Follow: true, MaxWidth: 300, Padding: Edges{Left: 10, Right: 10}, Messages: messages})
	if err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 800, 180)
	content, _ := ui.Bounds("history::content")
	if content.W != 300 || content.X != 250 {
		t.Fatalf("content %+v, want 300 wide and centred at x=250", content)
	}
	if b, _ := ui.Bounds("m1"); b.X != 260 || b.W != 280 {
		t.Fatalf("message %+v, want inside the column's padding", b)
	}
	viewport, _ := ui.Bounds("history::viewport")
	if viewport.W != 800 {
		t.Fatalf("viewport %+v, want the full width", viewport)
	}
	if err := s.Append(scrollerItem("m7", 50)); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 800, 180)
	if st := s.State(); !st.AtLatest || !st.Following {
		t.Fatalf("lost the end after an append: %+v", st)
	}
	layoutAt(t, ui, 200, 180)
	if content, _ := ui.Bounds("history::content"); content.W != 200 || content.X != 0 {
		t.Fatalf("narrow content %+v, want the full 200", content)
	}
}
