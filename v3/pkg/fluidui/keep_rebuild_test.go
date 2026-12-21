//go:build !production

package fluidui

import (
	"encoding/json"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"weak"

	"github.com/wailsapp/wails/v3/internal/devstate"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
)

// rebuildBroker plays wails3 dev, and each call of next plays one build of the
// application, replacing the one before.
type rebuildBroker struct {
	t      *testing.T
	broker *devstate.Broker
	launch int
	mu     sync.Mutex
	notes  []string
}

func newRebuildBroker(t *testing.T) *rebuildBroker {
	t.Helper()
	b := &rebuildBroker{t: t}
	broker, err := devstate.NewBroker(func(line string) {
		b.mu.Lock()
		defer b.mu.Unlock()
		b.notes = append(b.notes, line)
	})
	if err != nil {
		t.Fatal(err)
	}
	b.broker = broker
	savedClient, savedState := rebuildClient, rebuild
	t.Cleanup(func() {
		rebuildClient, rebuild = savedClient, savedState
		broker.Close()
	})
	return b
}

// next starts the next build: a new connection and nothing kept yet, as a new process has.
func (b *rebuildBroker) next() {
	b.t.Helper()
	client := devstate.Dial(b.broker.Env(), b.broker.Launch())
	if client == nil {
		b.t.Fatal("no connection to the broker")
	}
	rebuildClient, rebuild = func() *devstate.Client { return client }, newRebuildState()
	keptWindowsMu.Lock()
	keptWindows = nil
	keptWindowCount.Store(0)
	keptWindowsMu.Unlock()
	// The build has been running for a while before a rebuild asks it for anything.
	client.State()
}

// waitSaid waits for wails3 dev to tell the developer something. What the app says
// reaches it over the connection, a moment later.
func (b *rebuildBroker) waitSaid(want string) {
	b.t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !strings.Contains(b.said(), want) {
		if time.Now().After(deadline) {
			b.t.Fatalf("the developer was not told %q:\n%s", want, b.said())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (b *rebuildBroker) said() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.Join(b.notes, "\n")
}

type keptNote struct {
	Title string
	Done  bool
}

func TestNamedPropertiesKeepTheirValuesAcrossARebuild(t *testing.T) {
	b := newRebuildBroker(t)
	b.next()
	count := NewProperty(0).Named("count")
	count.Set(177)
	current := NewProperty(keptNote{}).Named("note")
	current.Set(keptNote{Title: "Shopping", Done: true})
	password := NewProperty("")
	password.MarkSecret()
	password.Named("password").Set("hunter2")
	unnamed := NewProperty("left alone")
	unnamed.Set("typed")
	NewProperty(1).Named("twice")
	NewProperty(2).Named("twice")
	changes := NewProperty(3).Named("changes type")
	changes.Set(4)
	pointer := NewProperty(&keptNote{Title: "x"}).Named("pointer")
	firstNav := NewNav("home")
	navRecording{firstNav}.label("page")
	firstNav.Set("notes")
	firstNav.Set("note/3")
	firstNav.Back()

	b.next()
	if got := NewProperty(0).Named("count").Get(); got != 177 {
		t.Fatalf("count = %d", got)
	}
	if got := NewProperty(keptNote{}).Named("note").Get(); got != (keptNote{Title: "Shopping", Done: true}) {
		t.Fatalf("note = %+v", got)
	}
	secret := NewProperty("")
	secret.MarkSecret()
	if got := secret.Named("password").Get(); got != "" {
		t.Fatalf("a secret was handed over: %q", got)
	}
	if got := NewProperty(9).Named("twice").Get(); got != 9 {
		t.Fatalf("a name two properties shared was handed over: %d", got)
	}
	if got := NewProperty("x").Named("changes type").Get(); got != "x" {
		t.Fatalf("a value of another type was given back: %q", got)
	}
	if got := NewProperty(&keptNote{}).Named("pointer").Get(); got.Title != "" {
		t.Fatal("a pointer was handed over as a copy")
	}
	nav := NewNav("home")
	navRecording{nav}.label("page")
	if nav.Get() != "notes" || !nav.CanBack() || !nav.CanForward() {
		t.Fatalf("nav is at %q, back %v, forward %v", nav.Get(), nav.CanBack(), nav.CanForward())
	}
	nav.Forward()
	if nav.Get() != "note/3" {
		t.Fatalf("forward went to %q", nav.Get())
	}
	for _, want := range []string{"Kept 4 values", "twice: two properties have this name", "changes type: its type changed from int to string", "pointer: a *fluidui.keptNote does not come back"} {
		b.waitSaid(want)
	}
	// The first build's properties are referenced only weakly by what keeps them, as in
	// an app, where its bindings hold them: here the test holds them.
	runtime.KeepAlive([]any{unnamed, changes, pointer, current, count, password, firstNav})
}

func TestAValueIsGivenBackOnce(t *testing.T) {
	b := newRebuildBroker(t)
	b.next()
	text := NewProperty("draft").Named("text")
	text.Set("typed")
	b.next()
	runtime.KeepAlive(text)
	if got := NewProperty("draft").Named("text").Get(); got != "typed" {
		t.Fatalf("got %q", got)
	}
	if got := NewProperty("draft").Named("text").Get(); got != "draft" {
		t.Fatalf("a second property with the name got %q too", got)
	}
}

func TestABoundPasswordIsNeverHandedOver(t *testing.T) {
	b := newRebuildBroker(t)
	b.next()
	view := NewUI()
	secret := NewProperty("")
	field := idInput("pw").BindValue(secret)
	field.Widget.Password = true
	if err := view.AddTree(field); err != nil {
		t.Fatal(err)
	}
	secret.Set("hunter2")
	state := rebuild.collect()
	if _, kept := state.Properties["pw.value"]; kept {
		t.Fatal("a password bound to an input was in the snapshot")
	}
}

func TestNothingHappensWithoutWailsDev(t *testing.T) {
	saved := rebuildClient
	rebuildClient = func() *devstate.Client { return nil }
	t.Cleanup(func() { rebuildClient = saved })
	p := NewProperty(1).Named("count")
	if p.Get() != 1 {
		t.Fatal("changed with no wails3 dev")
	}
}

// widgetWindow is one build's window: the same IDs in each build, and defaults the
// code can change between builds.
func widgetWindow(t *testing.T, changedDefault string, bound *Property[string], heardName func(string)) *UI {
	t.Helper()
	rows := make([]Element, 60)
	for i := range rows {
		rows[i] = idText("row-"+strconv.Itoa(i), "row").WithHeight(Px(20))
	}
	password := idNewInput("password", InputProps{})
	password.Widget.Password = true
	view := NewUI()
	if err := view.AddTree(idFlexColumn("root",
		idNewInput("name", InputProps{OnChange: heardName}),
		idNewInput("changed", InputProps{Value: changedDefault}),
		idInput("bound").BindValue(bound),
		password,
		idCheckbox("agree"),
		idNewScrollArea("list", ScrollAreaProps{}, idFlexColumn("rows", rows...)).WithHeight(Px(100)),
	)); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 400, H: 600}); err != nil {
		t.Fatal(err)
	}
	return view
}

// serveUIThread runs what is posted to view while the test waits on the next build.
func serveUIThread(t *testing.T, view *UI) (stop func()) {
	done := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		for {
			select {
			case <-done:
				return
			case <-time.After(2 * time.Millisecond):
				view.Flush()
			}
		}
	}()
	return func() { close(done); <-finished }
}

func TestWidgetStateComesBackByID(t *testing.T) {
	b := newRebuildBroker(t)
	b.next()
	bound := NewProperty("")
	first := widgetWindow(t, "old default", bound, func(string) {})
	first.keepAcrossRebuild("main")
	for id, text := range map[string]string{"name": "Ada", "changed": "edited", "password": "hunter2"} {
		w, _ := first.Lookup(id)
		w.Text = text
	}
	agree, _ := first.Lookup("agree")
	agree.Checked = true
	bound.Set("bound value")
	if err := first.SetSelection("name", 1, 3); err != nil {
		t.Fatal(err)
	}
	if err := first.Focus("name"); err != nil {
		t.Fatal(err)
	}
	if err := first.ScrollTo("list", 0, 240); err != nil {
		t.Fatal(err)
	}

	stop := serveUIThread(t, first)
	b.next()
	stop()
	// The build before closes its window as it stops.
	first.Close()

	nextBound := NewProperty("")
	var heard []string
	second := widgetWindow(t, "new default", nextBound, func(text string) { heard = append(heard, text) })
	// The window package asks through devstate, as a window's view is made.
	devstate.KeepWindow(second, "main")
	for range restoreTries {
		if second.Flush() {
			break
		}
	}
	text := func(id string) string { w, _ := second.Lookup(id); return w.Text }
	if got := text("name"); got != "Ada" {
		t.Fatalf("name = %q", got)
	}
	if got := text("changed"); got != "new default" {
		t.Fatalf("a control whose default changed in code shows %q", got)
	}
	if got := text("password"); got != "" {
		t.Fatalf("a password came back: %q", got)
	}
	if got := text("bound"); got != "bound value" || nextBound.Get() != "bound value" {
		t.Fatalf("bound field %q, property %q", got, nextBound.Get())
	}
	if w, _ := second.Lookup("agree"); !w.Checked {
		t.Fatal("the checkbox was not ticked again")
	}
	if len(heard) != 1 || heard[0] != "Ada" {
		t.Fatalf("the app heard %q, as if it had been typed", heard)
	}
	if anchor, caret, _ := second.Selection("name"); anchor != 1 || caret != 3 {
		t.Fatalf("selection %d..%d", anchor, caret)
	}
	if second.Focused() != "name" {
		t.Fatalf("focus is on %q", second.Focused())
	}
	if w, _ := second.Lookup("list"); w.ScrollY != 240 {
		t.Fatalf("list scrolled to %v", w.ScrollY)
	}
	b.waitSaid("widget states")
}

func TestNamedPropertiesCanBeReadAndChangedWhileTheAppRuns(t *testing.T) {
	savedClient, savedState, savedWanted := rebuildClient, rebuild, liveWanted
	rebuildClient, rebuild, liveWanted = func() *devstate.Client { return nil }, newRebuildState(), func() bool { return true }
	t.Cleanup(func() { rebuildClient, rebuild, liveWanted = savedClient, savedState, savedWanted })

	count := NewProperty(3).Named("count")
	secret := NewProperty("hunter2")
	secret.MarkSecret()
	secret.Named("password")
	nav := NewNav("home")
	navRecording{nav}.label("page")
	heard := make(chan int, 4)
	count.Watch(func(v int) { heard <- v })

	live := liveProperties{}
	list := live.Properties()
	byName := map[string]devstate.Property{}
	for _, p := range list {
		byName[p.Name] = p
	}
	if p := byName["count"]; p.Type != "int" || string(p.Value) != "3" {
		t.Fatalf("count listed as %+v", p)
	}
	if p := byName["password"]; !p.Secret || p.Value != nil {
		t.Fatalf("a secret was listed as %+v", p)
	}
	if err := live.SetProperty("count", json.RawMessage(`5`)); err != nil {
		t.Fatal(err)
	}
	if count.Get() != 5 || <-heard != 5 {
		t.Fatal("the change did not go through Set")
	}
	if err := live.SetProperty("count", json.RawMessage(`"five"`)); err == nil || !strings.Contains(err.Error(), "int") {
		t.Fatalf("a string was accepted for an int: %v", err)
	}
	if err := live.SetProperty("password", json.RawMessage(`"x"`)); err == nil || secret.Get() != "hunter2" {
		t.Fatal("a secret was changed from outside")
	}
	if err := live.SetProperty("missing", json.RawMessage(`1`)); err == nil {
		t.Fatal("an unknown name was accepted")
	}
	if err := live.SetProperty("page", json.RawMessage(`"settings"`)); err != nil || nav.Get() != "settings" || !nav.CanBack() {
		t.Fatalf("nav: %v, at %q", err, nav.Get())
	}
	runtime.KeepAlive([]any{count, secret, nav})
}

func TestARebuildIsOnTheTimeline(t *testing.T) {
	session := viewtrace.NewSession(1000)
	t.Cleanup(viewtrace.Use(session))
	b := newRebuildBroker(t)
	b.next()
	kept := NewProperty(1).Named("kept")
	kept.Set(10)
	changed := NewProperty(2).Named("changed")
	changed.Set(20)
	b.next()
	NewProperty(0).Named("kept")
	NewProperty("x").Named("changed")
	runtime.KeepAlive([]any{kept, changed})

	var applied, refused []viewtrace.Record
	for _, record := range session.Recorder.Since(0, 1000).Records {
		if record.Kind != viewtrace.KindRebuild {
			continue
		}
		if record.Phase == viewtrace.PhaseRefused {
			refused = append(refused, record)
		} else {
			applied = append(applied, record)
		}
	}
	if len(applied) != 1 || !strings.Contains(applied[0].Reason, "kept 2 values") {
		t.Fatalf("applied records: %+v", applied)
	}
	if len(refused) != 1 || refused[0].Name != "changed" || !strings.Contains(refused[0].Reason, "type changed") {
		t.Fatalf("refused records: %+v", refused)
	}
}

func TestADefaultChangedInCodeShows(t *testing.T) {
	b := newRebuildBroker(t)
	b.next()
	greeting := NewProperty("Who are you?").Named("greeting")
	untouched := NewProperty("Hello").Named("untouched")
	typed := NewProperty("").Named("typed")
	typed.Set("Ada")
	b.next()
	// The code now starts greeting and untouched from new text; typed keeps its default.
	if got := NewProperty("What is your name?").Named("greeting").Get(); got != "What is your name?" {
		t.Fatalf("a default changed in code was masked: %q", got)
	}
	if got := NewProperty("Hi").Named("untouched").Get(); got != "Hi" {
		t.Fatalf("an untouched property kept its old default: %q", got)
	}
	if got := NewProperty("").Named("typed").Get(); got != "Ada" {
		t.Fatalf("what was typed was lost: %q", got)
	}
	runtime.KeepAlive([]any{greeting, untouched, typed})
}

// groupsWindow is one build's window of controls that choose among others, with a
// field that is added only after the window was made.
func groupsWindow(t *testing.T, heard func(string)) *UI {
	t.Helper()
	view := NewUI()
	if err := view.AddTree(idFlexColumn("root",
		idNewTabs("tabs", TabsProps{Items: []TabItem{{Value: "a", Text: "A"}, {Value: "b", Text: "B"}}, OnChange: func(v string) { heard("tabs " + v) }}),
		idNewRadioGroup("size", RadioGroupProps{Options: []Choice{{Value: "s", Text: "S"}, {Value: "m", Text: "M"}}, Value: "s", OnChange: func(v string) { heard("size " + v) }}),
		idNewAccordion("faq", AccordionProps{Items: []AccordionItem{{Value: "one", Title: "One"}, {Value: "two", Title: "Two"}}, Values: []string{"one"}}),
		idNewCollapsible("more", CollapsibleProps{OnOpenChange: func(open bool) { heard("more " + strconv.FormatBool(open)) }}),
	)); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 400, H: 600}); err != nil {
		t.Fatal(err)
	}
	return view
}

func addLateField(t *testing.T, view *UI) {
	t.Helper()
	if err := view.AddTree(idFlexColumn("later", idNewInput("late", InputProps{}))); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 400, H: 600}); err != nil {
		t.Fatal(err)
	}
}

func TestChoicesAndLateWidgetsComeBack(t *testing.T) {
	b := newRebuildBroker(t)
	b.next()
	first := groupsWindow(t, func(string) {})
	first.keepAcrossRebuild("main")
	addLateField(t, first)
	if err := first.SetTabsValue("tabs", "b"); err != nil {
		t.Fatal(err)
	}
	m, _ := first.Lookup("size::m")
	first.pick(m)
	two, _ := first.Lookup("faq::two::trigger")
	first.expand(two)
	if err := first.SetCollapsibleOpen("more", true); err != nil {
		t.Fatal(err)
	}
	late, _ := first.Lookup("late")
	late.Text = "typed later"
	if err := first.Focus("late"); err != nil {
		t.Fatal(err)
	}

	stop := serveUIThread(t, first)
	b.next()
	stop()
	first.Close()

	var heard []string
	second := groupsWindow(t, func(what string) { heard = append(heard, what) })
	devstate.KeepWindow(second, "main")
	for range restoreTries {
		if second.Flush() {
			break
		}
	}
	if value, _ := second.GroupValue("tabs"); value != "b" {
		t.Fatalf("tab %q", value)
	}
	if value, _ := second.GroupValue("size"); value != "m" {
		t.Fatalf("radio %q", value)
	}
	if open := second.AccordionValues("faq"); len(open) != 1 || open[0] != "two" {
		t.Fatalf("accordion open %q", open)
	}
	if w, _ := second.Lookup("more"); !w.Open {
		t.Fatal("the collapsible was closed")
	}
	for _, want := range []string{"tabs b", "size m", "more true"} {
		if !slices.Contains(heard, want) {
			t.Fatalf("the app did not hear %q: %q", want, heard)
		}
	}
	// The field the window adds later comes back when it is added.
	addLateField(t, second)
	for range restoreTries {
		if second.Flush() {
			break
		}
	}
	if w, _ := second.Lookup("late"); w.Text != "typed later" || second.Focused() != "late" {
		t.Fatalf("late field %q, focus on %q", w.Text, second.Focused())
	}
}

func TestWindowsWithOneNameAreToldApartByOrder(t *testing.T) {
	saved := keptWindows
	t.Cleanup(func() { keptWindows = saved; keptWindowCount.Store(int32(len(saved))) })
	keptWindows = nil
	one, two, unnamed := NewUI(), NewUI(), NewUI()
	keys := []string{}
	for _, view := range []struct {
		ui   *UI
		name string
	}{{one, "Notes"}, {two, "Notes"}, {unnamed, ""}} {
		kept := &keptWindow{view: weak.Make(view.ui)}
		addWindow(view.name, kept)
		keys = append(keys, kept.key)
	}
	if strings.Join(keys, ",") != "Notes,Notes (2),window" {
		t.Fatalf("keys %q", keys)
	}
	// Once the first closes, the next window with its name takes its key.
	one.Close()
	again := &keptWindow{view: weak.Make(NewUI())}
	addWindow("Notes", again)
	if again.key != "Notes" {
		t.Fatalf("a window opened after one closed is %q", again.key)
	}
	runtime.KeepAlive([]*UI{one, two, unnamed})
}

func TestAChangeFromOutsideIsOnTheTimeline(t *testing.T) {
	session := viewtrace.NewSession(1000)
	t.Cleanup(viewtrace.Use(session))
	savedClient, savedState, savedWanted := rebuildClient, rebuild, liveWanted
	rebuildClient, rebuild, liveWanted = func() *devstate.Client { return nil }, newRebuildState(), func() bool { return true }
	t.Cleanup(func() { rebuildClient, rebuild, liveWanted = savedClient, savedState, savedWanted })
	count := NewProperty(3).Named("count")
	if err := (liveProperties{}).SetProperty("count", json.RawMessage(`5`)); err != nil {
		t.Fatal(err)
	}
	var asked uint64
	var change *viewtrace.Record
	records := session.Recorder.Since(0, 1000).Records
	for i, record := range records {
		if record.Kind == viewtrace.KindEvent && record.Node == "count" && record.Event == "set from outside" {
			asked = record.Seq
		}
		if record.Kind == viewtrace.KindProperty && record.Name == "count" {
			change = &records[i]
		}
	}
	if asked == 0 || change == nil || change.Cause != asked {
		t.Fatalf("the change was not put down to the request: %+v", records)
	}
	runtime.KeepAlive(count)
}

// tabbedWindow has a scroll area inside the second tab, whose ID sorts before the
// tabs', pagination, and a radio group bound to a property.
func tabbedWindow(t *testing.T, size *Property[string]) *UI {
	t.Helper()
	rows := make([]Element, 40)
	for i := range rows {
		rows[i] = idText("brow-"+strconv.Itoa(i), "row").WithHeight(Px(20))
	}
	view := NewUI()
	if err := view.AddTree(idFlexColumn("root",
		idNewTabs("pages", TabsProps{Items: []TabItem{
			{Value: "a", Text: "A"},
			{Value: "b", Text: "B", Children: []Element{idNewScrollArea("blist", ScrollAreaProps{}, idFlexColumn("brows", rows...)).WithHeight(Px(100))}},
		}}),
		idNewPagination("pager", PaginationProps{Pages: 3}),
		idNewRadioGroup("size", RadioGroupProps{Options: []Choice{{Value: "s", Text: "S"}, {Value: "m", Text: "M"}, {Value: "l", Text: "L"}}}).BindValue(size),
	)); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 400, H: 600}); err != nil {
		t.Fatal(err)
	}
	return view
}

func TestScrollInsideATabAndBoundGroupsComeBackRight(t *testing.T) {
	b := newRebuildBroker(t)
	b.next()
	size := NewProperty("s")
	first := tabbedWindow(t, size)
	first.keepAcrossRebuild("main")
	if err := first.SetTabsValue("pages", "b"); err != nil {
		t.Fatal(err)
	}
	if err := first.ScrollTo("blist", 0, 120); err != nil {
		t.Fatal(err)
	}
	page, _ := first.Lookup("pager::2")
	first.pick(page)
	medium, _ := first.Lookup("size::m")
	first.pick(medium)
	if size.Get() != "m" {
		t.Fatalf("the bound radio group set %q", size.Get())
	}

	stop := serveUIThread(t, first)
	b.next()
	stop()
	first.Close()

	// The code now starts the bound group at "l": that default shows.
	nextSize := NewProperty("l")
	second := tabbedWindow(t, nextSize)
	devstate.KeepWindow(second, "main")
	for range restoreTries {
		if second.Flush() {
			break
		}
	}
	if value, _ := second.GroupValue("pages"); value != "b" {
		t.Fatalf("tab %q", value)
	}
	if w, _ := second.Lookup("blist"); w.ScrollY != 120 {
		t.Fatalf("the list inside the tab scrolled to %v", w.ScrollY)
	}
	if value, _ := second.GroupValue("pager"); value != "2" {
		t.Fatalf("page %q", value)
	}
	if value, _ := second.GroupValue("size"); value != "l" || nextSize.Get() != "l" {
		t.Fatalf("a bound group's changed default was masked: shows %q, property %q", value, nextSize.Get())
	}
	runtime.KeepAlive([]any{size, nextSize})
}
