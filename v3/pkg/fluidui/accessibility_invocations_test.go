package fluidui

import (
	"testing"
	"time"
)

func TestAccessibilityInvocationOrdinaryNativeAndRemoval(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{W: 400, H: 300}
	calls := 0
	button := &Widget{ID: "command", Kind: ButtonKind, Text: "Run", Bounds: Rect{X: 10, Y: 10, W: 100, H: 30}}
	button.OnEvent = func(e Event) {
		if e.Type == Click {
			calls++
			if len(app.AccessibilityInvocations(0)) != calls-1 {
				t.Fatal("completion published before command returned")
			}
		}
	}
	if err := app.Add(button); err != nil {
		t.Fatal(err)
	}
	id := app.AccessibilityTree()[0].ID
	app.PointerDown(20, 20)
	app.PointerUp(20, 20)
	if calls != 1 || len(app.AccessibilityInvocations(0)) != 1 {
		t.Fatal("pointer completion missing")
	}
	if !app.FocusWidget(button.ID) {
		t.Fatal("focus failed")
	}
	app.KeyDown(KeyEnter, false)
	if !app.PerformAccessibilityAction(id, AccessibilityActivate) {
		t.Fatal("native action rejected")
	}
	events := app.AccessibilityInvocations(0)
	if calls != 3 || len(events) != 3 {
		t.Fatalf("missing/duplicate completion: calls=%d events=%v", calls, events)
	}
	for i, e := range events {
		if e.ID != id || e.Sequence != uint64(i+1) {
			t.Fatal(events)
		}
	}
	if len(app.AccessibilityInvocations(2)) != 1 {
		t.Fatal("cursor ignored")
	}
	events[0].ID = 999
	if app.AccessibilityInvocations(0)[0].ID != id {
		t.Fatal("journal alias")
	}
	button.OnEvent = func(e Event) {
		if e.Type == Click {
			_ = app.Remove(button.ID)
		}
	}
	if !app.PerformAccessibilityAction(id, AccessibilityActivate) {
		t.Fatal("self-removing action rejected")
	}
	if len(app.AccessibilityTree()) != 0 || app.AccessibilityInvocations(3)[0].ID != id {
		t.Fatal("removed source identity lost")
	}
	if app.PerformAccessibilityAction(id, AccessibilityActivate) || len(app.AccessibilityInvocations(0)) != 4 {
		t.Fatal("stale action completed")
	}
}

func TestAccessibilityInvocationRejectsCancelledDisabledAndNonActions(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{W: 400, H: 300}
	button := &Widget{ID: "command", Kind: ButtonKind, Bounds: Rect{X: 10, Y: 10, W: 100, H: 30}}
	if err := app.Add(button); err != nil {
		t.Fatal(err)
	}
	id := app.AccessibilityTree()[0].ID
	app.PointerMove(20, 20)
	app.PointerDown(20, 20)
	app.PointerUp(200, 200)
	button.Disabled = true
	app.PointerDown(20, 20)
	app.PointerUp(20, 20)
	if app.PerformAccessibilityAction(id, AccessibilityActivate) || len(app.AccessibilityInvocations(0)) != 0 {
		t.Fatal("cancelled/disabled action completed")
	}
	button.Disabled = false
	app.PerformAccessibilityAction(id, AccessibilityFocus)
	if len(app.AccessibilityInvocations(0)) != 0 {
		t.Fatal("focus counted as invocation")
	}
	for range 150 {
		app.PerformAccessibilityAction(id, AccessibilityActivate)
	}
	events := app.AccessibilityInvocations(0)
	if len(events) != 128 || events[0].Sequence != 23 || events[127].Sequence != 150 {
		t.Fatal("journal is not bounded/ordered")
	}
}

type invocationParts struct{ perform func() bool }

func (*invocationParts) AccessibilityChildren() []AccessibilityChild {
	return []AccessibilityChild{{Key: "command", Node: AccessibilityNode{Role: AccessibilityButton, Name: "Part command", Actions: AccessibilityActivate}}}
}
func (p *invocationParts) PerformAccessibilityChildRequest(string, AccessibilityRequest) bool {
	return p.perform()
}

func TestAccessibilityInvocationControllerScopesAndReentrancy(t *testing.T) {
	app := NewUI()
	source := &invocationParts{}
	owner := &Widget{ID: "owner", Kind: ButtonKind, Accessibility: &AccessibilityOptions{Children: source}}
	if err := app.Add(owner); err != nil {
		t.Fatal(err)
	}
	var child AccessibilityID
	for _, n := range app.AccessibilityTree() {
		if n.Name == "Part command" {
			child = n.ID
		}
	}
	if child == 0 {
		t.Fatal("part missing")
	}
	source.perform = func() bool { app.emit(owner, Click, nil); return true }
	if !app.PerformAccessibilityAction(child, AccessibilityActivate) {
		t.Fatal("part action failed")
	}
	events := app.AccessibilityInvocations(0)
	if len(events) != 1 || events[0].ID != child {
		t.Fatalf("parent/part completion duplicated: %v", events)
	}
	source.perform = func() bool { app.emit(owner, Click, nil); return false }
	if app.PerformAccessibilityAction(child, AccessibilityActivate) || len(app.AccessibilityInvocations(0)) != 1 {
		t.Fatal("rejected part leaked tentative completion")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("panic lost")
			}
		}()
		app.runAccessibilityInvocation(child, owner.accessibilityID, func() bool { app.emit(owner, Click, nil); panic("failed command") })
	}()
	if len(app.AccessibilityInvocations(0)) != 1 || app.accessibility.invocationStage != nil {
		t.Fatal("panic leaked completion/scope")
	}
	second := &Widget{ID: "second", Kind: ButtonKind}
	if err := app.Add(second); err != nil {
		t.Fatal(err)
	}
	owner.OnEvent = func(e Event) {
		if e.Type == Click {
			app.activate(second)
		}
	}
	source.perform = func() bool { app.emit(owner, Click, nil); return true }
	app.PerformAccessibilityAction(child, AccessibilityActivate)
	events = app.AccessibilityInvocations(1)
	if len(events) != 2 || events[0].ID != second.accessibilityID || events[1].ID != child {
		t.Fatalf("nested completion order/identity: %v", events)
	}
}

func TestAccessibilityInvocationMenuIdentitySurvivesDismissal(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{W: 400, H: 300}
	menu := &Widget{ID: "menu", Kind: DropdownKind, Bounds: Rect{W: 100, H: 30}, Options: []SelectOption{{Value: "run", Label: "Run"}}}
	if err := app.Add(menu); err != nil {
		t.Fatal(err)
	}
	app.openSelect(menu)
	var id AccessibilityID
	for _, node := range app.AccessibilityTree() {
		if node.Role == AccessibilityMenuItem {
			id = node.ID
		}
	}
	if id == 0 {
		t.Fatal("menu item missing")
	}
	app.chooseSelect(0)
	events := app.AccessibilityInvocations(0)
	if app.selectMenu != nil || len(events) != 1 || events[0].ID != id {
		t.Fatalf("menu completion lost source or duplicated trigger: %v", events)
	}
}

func TestAccessibilityInvocationReplacementAndRecursiveClick(t *testing.T) {
	app := NewUI()
	button := &Widget{ID: "run", Kind: ButtonKind}
	if err := app.Add(button); err != nil {
		t.Fatal(err)
	}
	old := button.accessibilityID
	replacement := &Widget{ID: "run", Kind: ButtonKind}
	button.OnEvent = func(e Event) {
		if e.Type == Click {
			_ = app.Remove("run")
			if err := app.Add(replacement); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !app.PerformAccessibilityAction(old, AccessibilityActivate) {
		t.Fatal("replacement activation rejected")
	}
	events := app.AccessibilityInvocations(0)
	if len(events) != 1 || events[0].ID != old || replacement.accessibilityID == old {
		t.Fatal("completion rebound to replacement incarnation", events)
	}
	if app.PerformAccessibilityAction(old, AccessibilityActivate) {
		t.Fatal("old incarnation accepted")
	}
	calls := 0
	replacement.OnEvent = func(e Event) {
		if e.Type == Click {
			calls++
			if calls == 1 {
				app.activate(replacement)
			}
		}
	}
	if !app.PerformAccessibilityAction(replacement.accessibilityID, AccessibilityActivate) {
		t.Fatal("recursive command rejected")
	}
	events = app.AccessibilityInvocations(1)
	if calls != 2 || len(events) != 2 || events[0].ID != replacement.accessibilityID || events[1].ID != replacement.accessibilityID {
		t.Fatal("legitimate recursive clicks deduplicated", events)
	}
}

type invocationCustom struct{ calls int }

func (*invocationCustom) Measure(ElementConstraints) ElementSize {
	return ElementSize{Width: 100, Height: 30}
}
func (*invocationCustom) Layout(ElementSize)                  {}
func (*invocationCustom) Paint(*Renderer, CustomPaintContext) {}
func (*invocationCustom) Accessibility() CustomAccessibility {
	return CustomAccessibility{Actions: AccessibilityActivate}
}
func (c *invocationCustom) PerformAccessibilityAction(ctx CustomElementContext, _ AccessibilityAction) bool {
	return ctx.Invoke(func() bool { c.calls++; return true })
}
func TestAccessibilityInvocationCustomOrdinaryAndNativeRoutes(t *testing.T) {
	app := NewUI()
	custom := &invocationCustom{}
	widget := idNewCustomElement("command", custom, CustomElementOptions{Focusable: true, Accessibility: &AccessibilityOptions{Role: AccessibilityButton}})
	if err := app.AddTree(widget); err != nil {
		t.Fatal(err)
	}
	w, _ := app.Lookup("command")
	ctx := app.customContext(w)
	if !ctx.Invoke(func() bool { custom.calls++; return true }) || !app.PerformAccessibilityAction(w.accessibilityID, AccessibilityActivate) {
		t.Fatal("custom command rejected")
	}
	if custom.calls != 2 || len(app.AccessibilityInvocations(0)) != 2 {
		t.Fatal("custom nested boundary duplicated completion")
	}
	w.Disabled = true
	if ctx.Invoke(func() bool { t.Fatal("disabled callback called"); return true }) {
		t.Fatal("disabled accepted")
	}
	_ = app.Remove(w.ID)
	if ctx.Invoke(func() bool { t.Fatal("stale callback called"); return true }) {
		t.Fatal("stale accepted")
	}
}

func TestAccessibilityInvocationBuiltInCollectionInput(t *testing.T) {
	t.Run("list", func(t *testing.T) {
		app, list, _ := listFixture(t, 20)
		calls := 0
		list.onActivate = func(int) { calls++ }
		_ = app.Focus("list")
		app.KeyDown(KeyHome, false)
		app.AccessibilityTree()
		app.KeyDown(KeyEnter, false)
		events := app.AccessibilityInvocations(0)
		if calls != 1 || len(events) != 1 || events[0].ID == list.root.accessibilityID {
			t.Fatal("list command not attributed to part", events)
		}
	})
	t.Run("grid", func(t *testing.T) {
		app, grid, _ := gridFixture(t, 20, VirtualGridOptions{})
		calls := 0
		grid.onActivate = func(string) { calls++ }
		_ = app.Focus(grid.root.ID)
		app.KeyDown(KeyHome, false)
		app.AccessibilityTree()
		app.KeyDown(KeyEnter, false)
		events := app.AccessibilityInvocations(0)
		if calls != 1 || len(events) != 1 || events[0].ID == grid.root.accessibilityID {
			t.Fatal("grid command not attributed to part", events)
		}
	})
	t.Run("tree", func(t *testing.T) {
		app, tree := treeFixture(t)
		calls := 0
		tree.onActivate = func(string) { calls++ }
		app.KeyDown(KeyEnd, false)
		app.AccessibilityTree()
		app.KeyDown(KeyEnter, false)
		events := app.AccessibilityInvocations(0)
		if calls != 1 || len(events) != 1 || events[0].ID == tree.root.accessibilityID {
			t.Fatal("tree command not attributed to part", events)
		}
	})
}

func TestAccessibilityInvocationCustomControllerOrdinaryInput(t *testing.T) {
	app := NewUI()
	source := &invocationParts{}
	owner := &Widget{ID: "owner", Kind: ButtonKind, Accessibility: &AccessibilityOptions{Children: source}}
	if err := app.Add(owner); err != nil {
		t.Fatal(err)
	}
	calls := 0
	app.AccessibilityTree()
	if !app.InvokeAccessibilityChild("owner", "command", func() bool { calls++; app.emit(owner, Click, nil); return true }) {
		t.Fatal("ordinary controller rejected")
	}
	events := app.AccessibilityInvocations(0)
	if calls != 1 || len(events) != 1 || events[0].ID == owner.accessibilityID {
		t.Fatal("controller completion lost part identity", events)
	}
	if !app.InvokeAccessibilityChild("owner", "unpublished", func() bool { calls++; app.emit(owner, Click, nil); return true }) || calls != 2 || len(app.AccessibilityInvocations(0)) != 1 {
		t.Fatal("unpublished semantics disabled ordinary command or invented event")
	}
}

func TestAccessibilityInvocationCalendarDayInput(t *testing.T) {
	app, calendar := calendarFixture(t, nil)
	date := calendar.Calendar.Today
	app.AccessibilityTree()
	child := app.accessibility.children[accessibilityChildKey{calendar.accessibilityID, date.Format("2006-01-02")}].id
	if child == 0 {
		t.Fatal("day semantics missing")
	}
	clickCalendarDate(t, app, calendar, date)
	_ = app.Focus(calendar.ID)
	calendar.Calendar.focusedDate = date
	app.KeyDown(KeyEnter, false)
	events := app.AccessibilityInvocations(0)
	if len(events) != 2 || events[0].ID != child || events[1].ID != child {
		t.Fatal("calendar input completion identity", events)
	}
	calendar.Calendar.DisabledDate = func(time.Time) bool { return true }
	clickCalendarDate(t, app, calendar, date)
	if len(app.AccessibilityInvocations(0)) != 2 {
		t.Fatal("disabled date completed")
	}
}
