package fluidui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

func wheelRoutingFixture(t *testing.T, requireFocus bool) (*UI, *Widget) {
	t.Helper()
	u, outer := scrollFixture(t, &ScrollAreaOptions{Behavior: ScrollInstant, RequireChildScrollFocus: requireFocus})
	u.Viewport = outer.Bounds
	return u, outer
}

func TestWheelBurstKeepsPageWhenContentMovesUnderPointer(t *testing.T) {
	for _, control := range []bool{false, true} {
		t.Run(fmt.Sprint(control), func(t *testing.T) {
			u, outer := wheelRoutingFixture(t, false)
			calls := 0
			child := &Widget{ID: "child", Kind: ScrollAreaKind, Parent: outer.ID, Bounds: Rect{10, 50, 180, 100}, ContentHeight: 400, ScrollArea: &ScrollAreaOptions{Behavior: ScrollInstant}}
			if control {
				child = idNewEmbeddedSurface("child", EmbeddedSurfaceProps{Wheel: func(_, _, _, _ float64) bool { calls++; return true }}).Widget
				child.Parent, child.Bounds = outer.ID, Rect{10, 50, 180, 100}
			}
			addWidget(t, u, child)
			u.PointerMove(20, 20)
			u.Wheel(20, 20, 0, 40)
			u.Wheel(20, 20, 0, 10)
			if outer.ScrollY != 50 || child.ScrollY != 0 || calls != 0 {
				t.Fatalf("stationary pointer changed owner: page=%g child=%g calls=%d", outer.ScrollY, child.ScrollY, calls)
			}
			u.StepScroll(.15)
			u.Wheel(20, 20, 0, 10)
			if outer.ScrollY != 50 || control && calls != 1 || !control && child.ScrollY != 10 {
				t.Fatal("idle did not permit a new wheel target")
			}
		})
	}
}

func TestWheelBurstRetargetsAfterPointerMovement(t *testing.T) {
	u, outer := wheelRoutingFixture(t, false)
	inner := &Widget{ID: "inner", Kind: ScrollAreaKind, Parent: outer.ID, Bounds: Rect{10, 50, 180, 100}, ContentHeight: 400, ScrollArea: &ScrollAreaOptions{Behavior: ScrollInstant}}
	addWidget(t, u, inner)
	u.PointerMove(20, 20)
	u.Wheel(20, 20, 0, 40)
	// Returning to the original coordinates is still a deliberate movement.
	u.PointerMove(21, 20)
	u.PointerMove(20, 20)
	u.Wheel(20, 20, 0, 10)
	if outer.ScrollY != 40 || inner.ScrollY != 10 {
		t.Fatalf("pointer movement retained old owner: page=%g child=%g", outer.ScrollY, inner.ScrollY)
	}
}

func TestWheelBurstHandsUpWithoutDescendingOnReversal(t *testing.T) {
	u, outer := wheelRoutingFixture(t, false)
	inner := &Widget{ID: "inner", Kind: ScrollAreaKind, Parent: outer.ID, Bounds: Rect{10, 10, 180, 100}, ContentHeight: 400, ScrollArea: &ScrollAreaOptions{Behavior: ScrollInstant}}
	addWidget(t, u, inner)
	_ = u.ScrollTo(inner.ID, 0, 280)
	u.Wheel(20, 20, 0, 40)
	u.Wheel(20, 20, 0, 40)
	u.Wheel(20, 20, 0, -20)
	if inner.ScrollY != 300 || outer.ScrollY != 20 {
		t.Fatalf("burst descended after handoff: page=%g child=%g", outer.ScrollY, inner.ScrollY)
	}
}

func TestChildScrollFocusPolicyAndActivation(t *testing.T) {
	for _, activation := range []string{"focus", "click"} {
		t.Run(activation, func(t *testing.T) {
			u, outer := wheelRoutingFixture(t, true)
			inner := &Widget{ID: "inner", Kind: ScrollAreaKind, Parent: outer.ID, Bounds: Rect{10, 10, 180, 100}, ContentHeight: 400, ScrollArea: &ScrollAreaOptions{Behavior: ScrollInstant}}
			addWidget(t, u, inner)
			_ = u.Focus(outer.ID)
			u.Wheel(20, 20, 0, 10)
			if outer.ScrollY != 10 || inner.ScrollY != 0 {
				t.Fatal("focusing page unlocked a nested scroller")
			}
			if activation == "focus" {
				if err := u.Focus(inner.ID); err != nil {
					t.Fatal(err)
				}
			} else {
				u.PointerDown(20, 20)
				u.PointerUp(20, 20)
			}
			before := outer.ScrollY
			u.Wheel(20, 20, 0, 10)
			if inner.ScrollY != 10 || outer.ScrollY != before {
				t.Fatalf("activation did not interrupt page burst: focus=%s page=%g child=%g", u.Focused(), outer.ScrollY, inner.ScrollY)
			}
		})
	}
}

func TestChildScrollFocusProtectsTimePickerAndEmbeddedSurface(t *testing.T) {
	for _, kind := range []string{"time", "surface"} {
		t.Run(kind, func(t *testing.T) {
			u, outer := wheelRoutingFixture(t, true)
			changes := 0
			w := &Widget{ID: "child", Kind: TimePickerKind, TimePicker: &TimePickerOptions{Value: TimeOfDay{Hour: 9}}}
			w.OnEvent = func(e Event) {
				if e.Type == Change {
					changes++
				}
			}
			if kind == "surface" {
				w = idNewEmbeddedSurface("child", EmbeddedSurfaceProps{Wheel: func(_, _, _, _ float64) bool { changes++; return true }}).Widget
			}
			w.Parent, w.Bounds = outer.ID, Rect{10, 10, 180, 40}
			addWidget(t, u, w)
			u.Wheel(20, 20, 0, 10)
			if changes != 0 || outer.ScrollY != 10 {
				t.Fatal("unfocused control consumed the page wheel")
			}
			if err := u.Focus(w.ID); err != nil {
				t.Fatal(err)
			}
			b, _ := u.Bounds(w.ID)
			before := outer.ScrollY
			u.Wheel(b.X+10, b.Y+10, 0, 10)
			if changes != 1 || outer.ScrollY != before {
				t.Fatal("focused control did not consume the wheel")
			}
		})
	}
}

func TestChildScrollFocusRecognizesCommandInput(t *testing.T) {
	u, outer := wheelRoutingFixture(t, true)
	w := &Widget{ID: "command", Kind: CommandKind, Parent: outer.ID, Bounds: Rect{10, 10, 200, 120}, Command: &CommandOptions{}}
	for i := range 20 {
		w.Command.Items = append(w.Command.Items, CommandItem{ID: fmt.Sprint(i), Text: "Command"})
	}
	addWidget(t, u, w)
	u.Wheel(20, 80, 0, 10)
	if outer.ScrollY != 10 || w.Command.scrollY != 0 {
		t.Fatal("unfocused command consumed wheel")
	}
	if err := u.Focus(w.ID + "::input"); err != nil {
		t.Fatal(err)
	}
	b, _ := u.Bounds(w.ID)
	before := outer.ScrollY
	u.Wheel(b.X+10, b.Y+80, 0, 20)
	if w.Command.scrollY != 20 || outer.ScrollY != before {
		t.Fatal("focused command input did not activate its list")
	}
}

func TestChildScrollFocusRecognizesTerminalRoot(t *testing.T) {
	for _, mode := range []string{"scrollback", "mouse", "alternate"} {
		t.Run(mode, func(t *testing.T) {
			u, outer := wheelRoutingFixture(t, true)
			var input []string
			term, err := u.AddTerminal(TerminalOptions{ID: "term", Parent: outer.ID, Bounds: Rect{10, 10, 200, 100}, Columns: 20, Rows: 4,
				OnInput: func(value string) { input = append(input, value) }})
			if err != nil {
				t.Fatal(err)
			}
			if err := u.Layout(u.Viewport); err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "scrollback":
				_, err = term.Write([]byte(strings.Repeat("line\r\n", 30)))
			case "mouse":
				_, err = term.Write([]byte("\x1b[?1000h\x1b[?1006h"))
			case "alternate":
				_, err = term.Write([]byte("\x1b[?1007h\x1b[?1049h"))
			}
			if err != nil {
				t.Fatal(err)
			}
			_ = u.ScrollTo(term.root.ID, 0, 0)
			u.Wheel(30, 30, 0, 10)
			if outer.ScrollY != 10 || len(input) != 0 || term.root.ScrollY != 0 {
				t.Fatal("unfocused terminal consumed wheel")
			}
			if err := u.Focus(term.root.ID); err != nil {
				t.Fatal(err)
			}
			b, _ := u.Bounds(term.root.ID)
			before := outer.ScrollY
			input = nil
			u.Wheel(b.X+20, b.Y+20, 0, 10)
			u.StepScroll(.05)
			if outer.ScrollY != before || mode == "scrollback" && term.root.ScrollY <= 0 || mode != "scrollback" && len(input) != 1 {
				t.Fatalf("terminal focus did not route %s: page=%g terminal=%g input=%q hit=%s", mode, outer.ScrollY, term.root.ScrollY, input, u.hit(b.X+20, b.Y+20).ID)
			}
		})
	}
}

func TestExplicitWheelControlRetainsIdentityAcrossLayout(t *testing.T) {
	u, outer := wheelRoutingFixture(t, false)
	calls, replacement := 0, 0
	w := idNewEmbeddedSurface("surface", EmbeddedSurfaceProps{Wheel: func(_, _, _, _ float64) bool { calls++; return true }}).Widget
	w.Parent, w.Bounds = outer.ID, Rect{10, 10, 150, 80}
	addWidget(t, u, w)
	u.HandleScroll(ScrollInput{X: 20, Y: 20, DeltaY: 10, Phase: ScrollBegin, Precise: true})
	w.Bounds.Y = 200
	other := idNewEmbeddedSurface("other", EmbeddedSurfaceProps{Wheel: func(_, _, _, _ float64) bool { replacement++; return true }}).Widget
	other.Parent, other.Bounds = outer.ID, Rect{10, 10, 150, 80}
	addWidget(t, u, other)
	u.HandleScroll(ScrollInput{X: 100, Y: 100, DeltaY: 10, Phase: ScrollUpdate, Precise: true})
	if calls != 2 || replacement != 0 || outer.ScrollY != 0 {
		t.Fatal("explicit gesture was retargeted after layout")
	}
}

func TestOwnedWheelCancellationDoesNotLeakToReplacement(t *testing.T) {
	for _, phase := range []ScrollPhase{ScrollDelta, ScrollBegin} {
		for _, mutation := range []string{"hidden", "disabled", "replace", "cancel"} {
			t.Run(fmt.Sprintf("%d/%s", phase, mutation), func(t *testing.T) {
				u, outer := wheelRoutingFixture(t, false)
				calls := 0
				makeControl := func() *Widget {
					w := idNewEmbeddedSurface("surface", EmbeddedSurfaceProps{Wheel: func(_, _, _, _ float64) bool { calls++; return true }}).Widget
					w.Parent, w.Bounds = outer.ID, Rect{10, 10, 150, 80}
					addWidget(t, u, w)
					return w
				}
				w := makeControl()
				u.HandleScroll(ScrollInput{X: 20, Y: 20, DeltaY: 10, Phase: phase, Precise: true})
				switch mutation {
				case "hidden":
					w.Hidden = true
				case "disabled":
					w.Disabled = true
				case "replace":
					if err := u.Remove(w.ID); err != nil {
						t.Fatal(err)
					}
					makeControl()
				case "cancel":
					u.CancelScroll()
				}
				next := ScrollDelta
				if phase == ScrollBegin {
					next = ScrollUpdate
				}
				u.HandleScroll(ScrollInput{X: 20, Y: 20, DeltaY: 20, Phase: next, Precise: true})
				if phase == ScrollBegin {
					u.HandleScroll(ScrollInput{X: 20, Y: 20, DeltaY: 20, Phase: ScrollBegin, Precise: true, Momentum: true})
				}
				if calls != 1 || outer.ScrollY != 0 {
					t.Fatalf("cancelled owner leaked input: calls=%d page=%g", calls, outer.ScrollY)
				}
			})
		}
	}
}

func TestWheelCallbackCancellationAndIdle(t *testing.T) {
	u, outer := wheelRoutingFixture(t, false)
	calls := 0
	w := idNewEmbeddedSurface("surface", EmbeddedSurfaceProps{Wheel: func(_, _, _, _ float64) bool {
		calls++
		if calls == 2 {
			u.CancelPointer()
			return false
		}
		return true
	}}).Widget
	w.Parent, w.Bounds = outer.ID, Rect{10, 10, 150, 80}
	addWidget(t, u, w)
	u.Wheel(20, 20, 0, 10)
	if !u.HasPendingTimers() {
		t.Fatal("control-only burst cannot expire while idle")
	}
	u.Wheel(20, 20, 0, 10)
	u.Wheel(20, 20, 0, 10)
	if calls != 2 || outer.ScrollY != 0 {
		t.Fatal("cancel callback rerouted wheel")
	}
	u.StepScroll(.15)
	if u.HasPendingTimers() {
		t.Fatal("completed wheel burst kept polling")
	}
	u.Wheel(20, 20, 0, 10)
	if calls != 3 {
		t.Fatal("idle did not release cancelled burst")
	}
}

func TestInitialNativeScrollUpdateStillSupported(t *testing.T) {
	u, outer := wheelRoutingFixture(t, false)
	u.HandleScroll(ScrollInput{X: 20, Y: 20, DeltaY: 10, Phase: ScrollUpdate, Precise: true})
	if outer.ScrollY != 10 {
		t.Fatal("host joining a native stream could not scroll")
	}
}

func TestWheelPopupContainmentAndClosedTail(t *testing.T) {
	for _, kind := range []string{"context", "combobox"} {
		t.Run(kind, func(t *testing.T) {
			u, outer := wheelRoutingFixture(t, true)
			u.Viewport = Rect{W: 400, H: 300}
			_ = u.Focus(outer.ID)
			var bounds func() Rect
			var offset func() float64
			var closePopup func()
			if kind == "context" {
				w := &Widget{ID: "context", Kind: ContextMenuKind, Parent: outer.ID, Bounds: Rect{10, 10, 180, 100}, PopupBounds: Rect{W: 180, H: 100}}
				for i := range 20 {
					w.Options = append(w.Options, SelectOption{Value: fmt.Sprint(i), Label: "Action"})
				}
				addWidget(t, u, w)
				if err := u.OpenContextMenu(w.ID, 20, 20); err != nil {
					t.Fatal(err)
				}
				if u.Focused() != outer.ID {
					t.Fatal("context menu unexpectedly changed focus")
				}
				bounds = func() Rect { return u.menuPanelBounds(0) }
				offset = func() float64 { return u.selectMenu.scroll }
				closePopup = u.CloseSelect
			} else {
				w := &Widget{ID: "combo", Kind: ComboboxKind, Parent: outer.ID, Bounds: Rect{10, 10, 180, 36}, Combobox: &ComboboxOptions{MaxHeight: 100}}
				for i := range 20 {
					w.Combobox.Options = append(w.Combobox.Options, ComboboxOption{Value: fmt.Sprint(i), Text: "Choice"})
				}
				addWidget(t, u, w)
				if err := u.OpenCombobox(w.ID); err != nil {
					t.Fatal(err)
				}
				bounds = func() Rect { return u.worldBounds(u.byID[w.ID+"::popover"]) }
				offset = func() float64 { return w.Combobox.model.Command.scrollY }
				closePopup = func() {
					if err := u.CloseCombobox(w.ID); err != nil {
						t.Fatal(err)
					}
				}
			}
			b := bounds()
			x, y := b.X+20, b.Y+20
			u.Wheel(x, y, 0, 20)
			if offset() != 20 || outer.ScrollY != 0 {
				t.Fatal("popup did not contain wheel under focus policy")
			}
			u.Wheel(x, y, 0, 10000)
			u.Wheel(x, y, 0, 20)
			if outer.ScrollY != 0 {
				t.Fatal("popup boundary scrolled its page")
			}
			closePopup()
			u.Wheel(x, y, 0, 20)
			if outer.ScrollY != 0 {
				t.Fatal("closed popup tail scrolled its page")
			}
		})
	}
}

func TestExplicitWheelPopupReopenDoesNotInheritGesture(t *testing.T) {
	u, outer := wheelRoutingFixture(t, true)
	u.Viewport = Rect{W: 400, H: 300}
	w := &Widget{ID: "menu", Kind: ContextMenuKind, Parent: outer.ID, Bounds: Rect{10, 10, 180, 100}, PopupBounds: Rect{W: 180, H: 100}}
	for i := range 20 {
		w.Options = append(w.Options, SelectOption{Value: fmt.Sprint(i), Label: "Action"})
	}
	addWidget(t, u, w)
	if err := u.OpenContextMenu(w.ID, 20, 20); err != nil {
		t.Fatal(err)
	}
	b := u.menuPanelBounds(0)
	in := ScrollInput{X: b.X + 20, Y: b.Y + 20, DeltaY: 20, Phase: ScrollBegin, Precise: true}
	u.HandleScroll(in)
	if u.selectMenu.scroll != 20 {
		t.Fatal("initial popup scroll failed")
	}
	u.CloseSelect()
	if err := u.OpenContextMenu(w.ID, 20, 20); err != nil {
		t.Fatal(err)
	}
	in.Phase = ScrollUpdate
	u.HandleScroll(in)
	in.Phase, in.Momentum = ScrollBegin, true
	u.HandleScroll(in)
	if u.selectMenu.scroll != 0 || outer.ScrollY != 0 {
		t.Fatal("reopened popup inherited prior gesture")
	}
}

func TestWheelBoundaryReleaseCallbackCanCancelHandoff(t *testing.T) {
	u, outer := wheelRoutingFixture(t, false)
	outer.ContentWidth = 600
	armed, cancelled := false, false
	inner := &Widget{ID: "inner", Kind: ScrollAreaKind, Parent: outer.ID, Bounds: Rect{10, 10, 180, 100}, ContentHeight: 400,
		ScrollArea: &ScrollAreaOptions{Behavior: ScrollInstant, PullToRefresh: true},
		OnEvent: func(e Event) {
			if e.Type != Pull {
				return
			}
			pull := e.Value.(PullState)
			if armed && !pull.Armed {
				cancelled = true
				u.CancelScroll()
			}
			armed = pull.Armed
		}}
	addWidget(t, u, inner)
	u.Wheel(20, 20, 0, -240)
	u.Wheel(20, 20, 40, 0)
	if !cancelled || outer.ScrollX != 0 {
		t.Fatal("release callback cancellation did not stop ancestor handoff")
	}
}

func TestWheelBurstSurvivesPointerCatchupInSameFrame(t *testing.T) {
	u, outer := wheelRoutingFixture(t, false)
	inner := &Widget{ID: "inner", Kind: ScrollAreaKind, Parent: outer.ID, Bounds: Rect{10, 50, 180, 100}, ContentHeight: 400, ScrollArea: &ScrollAreaOptions{Behavior: ScrollInstant}}
	addWidget(t, u, inner)
	u.PointerMove(5, 5)
	// Native adapters can deliver wheel input before synchronising the pointer
	// position in the same frame. This is one move, not a second interaction.
	u.Wheel(20, 20, 0, 40)
	u.PointerMove(20, 20)
	u.Wheel(20, 20, 0, 10)
	if outer.ScrollY != 50 || inner.ScrollY != 0 {
		t.Fatalf("pointer catchup released new wheel owner: page=%g child=%g", outer.ScrollY, inner.ScrollY)
	}
}

// A touchpad moves the content with every event, which needs no layout. What the
// application hears of it does, as it may change any control.
func TestATouchpadScrollKeepsTheLayout(t *testing.T) {
	fixed := &FlexStyle{Width: Percent(100), Height: Px(100), NoShrink: true}
	area := func(children ...Element) Element {
		return idScrollArea("area", idFlexColumn("content", append(children, idFlexColumn("tall").Height(Px(900)).NoShrink())...).Width(Percent(100))).Size(400, 200)
	}
	messages := func(changed func(MessageScrollerState)) Element {
		return idNewMessageScroller("chat", MessageScrollerOptions{Messages: []Element{scrollerItem("message", 900)}, OnChange: changed}).Size(400, 200)
	}
	list := func(hovered func(int)) Element {
		return idNewVirtualList("list", VirtualListOptions{Flex: fixed, RowHeight: 20, Count: 5, Paint: func(*Renderer, int, Rect, VirtualRowState) {}, OnHover: hovered})
	}
	pixels := func() Element {
		return idNewPixelGrid("pixels", PixelGridOptions{Flex: fixed, Rows: 5, Cols: 50, OnInspect: func(PixelGridPoint, PixelGridCell, bool) {}})
	}
	var terminal *Terminal
	for _, test := range []struct {
		name  string
		page  Element
		then  func(view *UI)
		again func(in *ScrollInput) // how the second event differs from the first
		keeps bool
	}{
		{name: "nobody hears", page: area(list(nil)), keeps: true},
		{name: "something heard before", page: area(), then: func(view *UI) {
			view.OnEvent = func(Event) {}
			view.Dispatch(Event{})
			view.OnEvent = nil
			view.Dispatch(Event{})
		}, keeps: true},
		{name: "OnScroll", page: area().OnScroll(func(ScrollOffset) {})},
		{name: "UI.OnEvent", page: area(), then: func(view *UI) { view.OnEvent = func(Event) {} }},
		{name: "a binding that writes", page: area(), then: func(view *UI) {
			if _, err := Bind(view, "area", Ref[bool](NewProperty(false)), Target[bool]{Name: "scrolled", Apply: func(*UI, *Widget, bool) error { return nil },
				Read: func(_ *UI, _ *Widget, event Event) (bool, bool) { return true, event.Type == Scroll }}); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "a binding that only shows", page: area().BindVisible(NewProperty(true)), keeps: true},
		{name: "messages", page: messages(nil), keeps: true},
		{name: "messages with OnChange", page: messages(func(MessageScrollerState) {})},
		{name: "messages with a wrapped OnEvent", page: messages(nil), then: func(view *UI) {
			viewport := view.byID["chat::viewport"]
			inner := viewport.OnEvent
			viewport.OnEvent = func(e Event) { inner(e) }
		}},
		{name: "a list of controls", page: idList("rows", NewProperty(someNotes(100)), noteRow).Key(noteKey).Size(400, 200)},
		{name: "a list with OnHover", page: area(list(func(int) {}))},
		{name: "a list with OnHover, on the same row", page: area(list(func(int) {})), then: func(view *UI) { view.PointerMove(20, 20) }, again: func(in *ScrollInput) { in.DeltaY = 5 }, keeps: true},
		{name: "a grid with OnHover", page: area(idNewVirtualGrid("grid", VirtualGridOptions{Flex: fixed, ItemHeight: 80, Items: []GridItem{{ID: "card"}}, Paint: func(*Renderer, GridItem, int, Rect, GridItemState) {}, OnHover: func(string) {}}))},
		{name: "pixels with OnInspect", page: area(pixels())},
		{name: "pixels with OnInspect, left behind", page: area(pixels()), then: func(view *UI) { view.PointerMove(20, 20) }, again: func(in *ScrollInput) { in.DeltaY = 90 }},
		{name: "a tree with RowTooltip", page: area(idNewTreeView("tree", TreeViewOptions{Flex: fixed, Nodes: []TreeNode{{ID: "a", Text: "A"}, {ID: "b", Text: "B"}}, RowTooltip: func(string) string { return "" }}))},
		{name: "a surface with Pointer", page: area(idNewEmbeddedSurface("surface", EmbeddedSurfaceProps{Pointer: func(SurfacePointer) {}}).WithFlex(*fixed))},
		{name: "a custom element", page: area(idNewCustomElement("custom", &hoverProbe{}, CustomElementOptions{}).WithFlex(*fixed))},
		{name: "a terminal that follows the mouse", page: area(idFlexColumn("gap").Height(Px(25)).NoShrink(), idNewTerminal("terminal", TerminalOptions{OnInput: func(string) {}}).WithFlex(*fixed).Into(&terminal)), then: func(*UI) {
			if _, err := terminal.Write([]byte("\x1b[?1003h")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "nothing to scroll", page: idFlexColumn("still")},
		{name: "a control that takes the wheel", page: area(idNewPanZoom("surface", PanZoomOptions{}).WithFlex(*fixed))},
		{name: "an area that hands over to the page", page: area(idScrollArea("inner", idFlexColumn("rows").Height(Px(105)).NoShrink()).WithBounds(Rect{W: 300, H: 100}))},
		{name: "a pull", page: area(), then: func(view *UI) { view.byID["area"].ScrollArea = &ScrollAreaOptions{PullToRefresh: true} }, again: func(in *ScrollInput) { in.DeltaY = -20 }},
		{name: "a moved pointer", page: area(), again: func(in *ScrollInput) { in.X++ }},
		{name: "a gesture with phases", page: area(), again: func(in *ScrollInput) { in.Phase = ScrollUpdate }},
		{name: "a wheel, whoever hears", page: area().OnScroll(func(ScrollOffset) {}), again: func(in *ScrollInput) { in.Precise = false }, keeps: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			view := listView(t, test.page)
			if test.then != nil {
				test.then(view)
			}
			in := ScrollInput{X: 20, Y: 20, DeltaY: 10, Precise: true}
			if view.HostWheel(uihost.Key{}, in) {
				t.Fatal("a new gesture skipped layout")
			}
			if test.again != nil {
				test.again(&in)
			}
			keeps := view.HostWheel(uihost.Key{}, in)
			view.PointerMove(in.X, in.Y) // as the host does next
			if keeps = keeps && !view.HostScrollHeard(uihost.Key{}); keeps != test.keeps {
				t.Fatalf("keeping the layout is %t", keeps)
			}
		})
	}
}
