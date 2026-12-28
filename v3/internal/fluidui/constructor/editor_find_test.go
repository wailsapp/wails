package constructor

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// findPanel opens the fixture's method, where Publish is twice and Notes once.
func findPanel(t *testing.T) (*Editor, *fakeCode) {
	t.Helper()
	e, code, _ := quickFixture(t)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	return e, code
}

func primaryKey(t *testing.T, e *Editor, key fluidui.Key, shift bool) {
	t.Helper()
	mods := primaryModifier()
	mods.Shift = shift
	if err := e.UI.KeyDownWithModifiers(key, mods); err != nil {
		t.Fatal(err)
	}
	e.Tick()
}

func plainKey(t *testing.T, e *Editor, key fluidui.Key, shift bool) {
	t.Helper()
	if err := e.UI.KeyDownWithModifiers(key, fluidui.Modifiers{Shift: shift}); err != nil {
		t.Fatal(err)
	}
	e.Tick()
}

// lookFor opens the bar and types into Find, as someone would.
func lookFor(t *testing.T, e *Editor, query string) {
	t.Helper()
	primaryKey(t, e, fluidui.KeyF, false)
	if got := e.UI.Focused(); got != codeFind {
		t.Fatalf("focus is on %q", got)
	}
	e.UI.TextInput(query)
	e.Tick()
}

// clickFind presses one of the bar's controls with the pointer, as the app is used.
func clickFind(t *testing.T, e *Editor, id string) {
	t.Helper()
	b, ok := e.UI.Bounds(id)
	if !ok || b.W == 0 {
		t.Fatalf("%s is not on show", id)
	}
	press(e, b.X+b.W/2, b.Y+b.H/2)
}

func findCount(e *Editor) string { return e.widgets[codeFindCount].Text }

// selectText selects the first place the text is in the editor.
func selectText(t *testing.T, e *Editor, text string) {
	t.Helper()
	source := e.widgets[codeSource].Text
	at := strings.Index(source, text)
	if at < 0 {
		t.Fatalf("%q is not in %q", text, source)
	}
	start := len([]rune(source[:at]))
	if err := e.UI.SetSelection(codeSource, start, start+len([]rune(text))); err != nil {
		t.Fatal(err)
	}
}

func strongMarks(e *Editor) (marks, strong int) {
	for _, mark := range e.widgets[codeSource].TextHighlights {
		if mark.Strong {
			strong++
		}
	}
	return len(e.widgets[codeSource].TextHighlights), strong
}

func TestFindOpensOnThePrimaryKeyWithTheSelection(t *testing.T) {
	e, _ := findPanel(t)
	before := e.widgets[codeSource].Bounds
	for _, id := range findWidgets {
		if !e.widgets[id].Hidden {
			t.Fatalf("%s shows before the bar is asked for", id)
		}
	}
	selectText(t, e, "Publish")
	primaryKey(t, e, fluidui.KeyF, false)
	if e.UI.Focused() != codeFind || e.widgets[codeFind].Text != "Publish" {
		t.Fatalf("focus %q, looking for %q", e.UI.Focused(), e.widgets[codeFind].Text)
	}
	if got := findCount(e); got != "1 of 2" {
		t.Fatalf("count %q", got)
	}
	if marks, strong := strongMarks(e); marks != 2 || strong != 1 {
		t.Fatalf("%d marks, %d of them strong", marks, strong)
	}
	for _, id := range findWidgets {
		if e.widgets[id].Hidden {
			t.Fatalf("%s is hidden", id)
		}
	}
	after := e.widgets[codeSource].Bounds
	if after.Y <= before.Y || after.Y+after.H != before.Y+before.H {
		t.Fatalf("the text went from %v to %v", before, after)
	}
	// Typing replaces what was seeded, as it is all selected.
	e.UI.TextInput("nil")
	if e.widgets[codeFind].Text != "nil" || findCount(e) != "1 of 1" {
		t.Fatalf("looking for %q, count %q", e.widgets[codeFind].Text, findCount(e))
	}
}

func TestFindIsNotSeededWithSeveralLines(t *testing.T) {
	e, _ := findPanel(t)
	if err := e.UI.SetSelection(codeSource, 0, 30); err != nil {
		t.Fatal(err)
	}
	primaryKey(t, e, fluidui.KeyF, false)
	if !e.code.find.open || e.widgets[codeFind].Text != "" || findCount(e) != "" {
		t.Fatalf("open %v, looking for %q, count %q", e.code.find.open, e.widgets[codeFind].Text, findCount(e))
	}
	if marks, _ := strongMarks(e); marks != 0 {
		t.Fatalf("%d marks for nothing", marks)
	}
	// Nothing to look for is nowhere to go.
	plainKey(t, e, fluidui.KeyEnter, false)
	if anchor, caret, _ := e.UI.Selection(codeSource); anchor != 0 || caret != 30 {
		t.Fatalf("the selection moved to %d/%d", anchor, caret)
	}
}

func TestFindOpensWithEitherModifierAndNotBoth(t *testing.T) {
	skipSlow(t)
	for _, tc := range []struct {
		mods fluidui.Modifiers
		open bool
	}{
		{fluidui.Modifiers{Meta: true}, true},
		{fluidui.Modifiers{Control: true}, true},
		{fluidui.Modifiers{Meta: true, Control: true}, false}, // full screen on macOS
		{fluidui.Modifiers{Control: true, Alt: true}, false},  // AltGr
		{fluidui.Modifiers{Meta: true, Shift: true}, false},
		{fluidui.Modifiers{}, false},
	} {
		e, _ := findPanel(t)
		if err := e.UI.KeyDownWithModifiers(fluidui.KeyF, tc.mods); err != nil {
			t.Fatal(err)
		}
		if e.code.find.open != tc.open {
			t.Errorf("%+v: open %v", tc.mods, e.code.find.open)
		}
	}
}

func TestTypingIntoFindStaysOnTheMatchItIsOn(t *testing.T) {
	e, _ := findPanel(t)
	if err := e.UI.SetSelection(codeSource, 0, 0); err != nil {
		t.Fatal(err)
	}
	lookFor(t, e, "P")
	first, _, _ := e.UI.Selection(codeSource)
	e.UI.TextInput("u")
	e.UI.TextInput("b")
	if anchor, caret, _ := e.UI.Selection(codeSource); anchor != first || caret != first+3 || e.UI.SelectedText(codeSource) != "Pub" {
		t.Fatalf("selection %d/%d %q, first match at %d", anchor, caret, e.UI.SelectedText(codeSource), first)
	}
	if got := findCount(e); got != "1 of 2" {
		t.Fatalf("count %q", got)
	}
}

func TestFindGoesRoundTheMatches(t *testing.T) {
	e, _ := findPanel(t)
	if err := e.UI.SetSelection(codeSource, 0, 0); err != nil {
		t.Fatal(err)
	}
	lookFor(t, e, "publish")
	want := func(count string) {
		t.Helper()
		if got := findCount(e); got != count {
			t.Fatalf("count %q, want %q", got, count)
		}
		if got := e.UI.SelectedText(codeSource); got != "Publish" {
			t.Fatalf("selected %q", got)
		}
		if _, strong := strongMarks(e); strong != 1 {
			t.Fatalf("%d strong marks", strong)
		}
	}
	want("1 of 2")
	plainKey(t, e, fluidui.KeyEnter, false)
	want("2 of 2")
	plainKey(t, e, fluidui.KeyEnter, false)
	want("1 of 2")
	plainKey(t, e, fluidui.KeyEnter, true)
	want("2 of 2")
	primaryKey(t, e, fluidui.KeyG, false)
	want("1 of 2")
	primaryKey(t, e, fluidui.KeyG, true)
	want("2 of 2")
	clickFind(t, e, codeFindNext)
	want("1 of 2")
	clickFind(t, e, codeFindPrevious)
	want("2 of 2")
	var said []string
	for _, announcement := range e.UI.AccessibilityAnnouncements(0) {
		said = append(said, announcement.Text)
	}
	// Each count is spoken once, as it changes.
	if got := strings.Join(said, "|"); !strings.HasSuffix(got, "1 of 2|2 of 2|1 of 2|2 of 2|1 of 2|2 of 2|1 of 2|2 of 2") {
		t.Fatalf("announced %q", got)
	}
	if e.UI.Focused() == codeSource {
		t.Fatal("going to a match took the focus from the bar")
	}
}

func TestFindScrollsToTheMatch(t *testing.T) {
	e, _ := findPanel(t)
	source := e.widgets[codeSource]
	if err := e.UI.SetSelection(codeSource, 0, 0); err != nil {
		t.Fatal(err)
	}
	e.UI.TextInput(strings.Repeat("// filler\n", 200))
	if err := e.UI.SetSelection(codeSource, 0, 0); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	lookFor(t, e, "return nil")
	if findCount(e) != "1 of 1" {
		t.Fatalf("count %q", findCount(e))
	}
	caret, _ := e.UI.CaretBounds(codeSource)
	world, _ := e.UI.Bounds(codeSource)
	if source.Bounds.H > 2000 {
		t.Fatalf("the text is %v high, and needs no scrolling", source.Bounds.H)
	}
	if caret.Y < world.Y || caret.Y+caret.H > world.Y+world.H {
		t.Fatalf("the match at %v is outside the text at %v", caret, world)
	}
}

func TestFindMatchesCaseWhenAsked(t *testing.T) {
	e, _ := findPanel(t)
	lookFor(t, e, "publish")
	if got := findCount(e); got != "1 of 2" {
		t.Fatalf("count %q", got)
	}
	clickFind(t, e, codeFindCase)
	if !e.code.find.matchCase || findCount(e) != "No results" || !e.widgets[codeFind].Invalid {
		t.Fatalf("match case %v, count %q", e.code.find.matchCase, findCount(e))
	}
	clickFind(t, e, codeFindCase)
	if got := findCount(e); got != "1 of 2" {
		t.Fatalf("count %q", got)
	}
}

func TestFindSaysThereAreNoResults(t *testing.T) {
	e, _ := findPanel(t)
	anchor, caret, _ := e.UI.Selection(codeSource)
	text := e.widgets[codeSource].Text
	lookFor(t, e, "zebra")
	if findCount(e) != "No results" || !e.widgets[codeFind].Invalid {
		t.Fatalf("count %q, invalid %v", findCount(e), e.widgets[codeFind].Invalid)
	}
	for _, id := range []string{codeFindPrevious, codeFindNext, codeReplaceOne, codeReplaceAll} {
		if !e.widgets[id].Disabled {
			t.Errorf("%s can be pressed", id)
		}
	}
	if said := e.UI.AccessibilityAnnouncements(0); len(said) == 0 || said[len(said)-1].Text != "No results" {
		t.Fatalf("announced %v", said)
	}
	plainKey(t, e, fluidui.KeyEnter, false)
	primaryKey(t, e, fluidui.KeyG, false)
	e.replaceMatch()
	e.replaceMatches()
	if a, c, _ := e.UI.Selection(codeSource); a != anchor || c != caret || e.widgets[codeSource].Text != text || e.code.dirty() {
		t.Fatalf("selection %d/%d, text %q", a, c, e.widgets[codeSource].Text)
	}
	// Taking the letters out again is nothing to look for, and no complaint.
	for range "zebra" {
		plainKey(t, e, fluidui.KeyBackspace, false)
	}
	if findCount(e) != "" || e.widgets[codeFind].Invalid {
		t.Fatalf("count %q, invalid %v", findCount(e), e.widgets[codeFind].Invalid)
	}
}

func TestReplaceChangesTheMatchAndGoesToTheNext(t *testing.T) {
	e, code := findPanel(t)
	original := e.widgets[codeSource].Text
	if err := e.UI.SetSelection(codeSource, 0, 0); err != nil {
		t.Fatal(err)
	}
	lookFor(t, e, "Publish")
	plainKey(t, e, fluidui.KeyTab, false)
	if got := e.UI.Focused(); got != codeReplace {
		t.Fatalf("Tab went to %q", got)
	}
	e.UI.TextInput("Send")
	plainKey(t, e, fluidui.KeyEnter, false)
	once := strings.Replace(original, "Publish", "Send", 1)
	if got := e.widgets[codeSource].Text; got != once {
		t.Fatalf("text %q", got)
	}
	if findCount(e) != "1 of 1" || e.UI.SelectedText(codeSource) != "Publish" || !e.code.dirty() {
		t.Fatalf("count %q, selected %q, dirty %v", findCount(e), e.UI.SelectedText(codeSource), e.code.dirty())
	}
	clickFind(t, e, codeReplaceOne)
	twice := strings.ReplaceAll(original, "Publish", "Send")
	if got := e.widgets[codeSource].Text; got != twice || findCount(e) != "No results" {
		t.Fatalf("text %q, count %q", got, findCount(e))
	}
	// Each was its own edit, and Save writes them like anything typed.
	e.saveCode()
	if code.written != twice {
		t.Fatalf("written %q", code.written)
	}
	<-code.checks
	if !e.UI.Undo(codeSource) || e.widgets[codeSource].Text != once {
		t.Fatalf("one undo gave %q", e.widgets[codeSource].Text)
	}
	if !e.UI.Undo(codeSource) || e.widgets[codeSource].Text != original {
		t.Fatalf("two undos gave %q", e.widgets[codeSource].Text)
	}
	e.Tick()
	if got := findCount(e); got != "1 of 2" {
		t.Fatalf("count %q after undo", got)
	}
}

func TestReplaceFirstGoesToAMatch(t *testing.T) {
	e, _ := findPanel(t)
	lookFor(t, e, "Publish")
	// Typing in the editor leaves the caret between matches.
	if err := e.UI.Focus(codeSource); err != nil {
		t.Fatal(err)
	}
	if err := e.UI.SetSelection(codeSource, 0, 0); err != nil {
		t.Fatal(err)
	}
	e.UI.TextInput("// Publish\n")
	e.Tick()
	if got := findCount(e); got != "3 results" {
		t.Fatalf("count %q", got)
	}
	text := e.widgets[codeSource].Text
	clickFind(t, e, codeReplaceOne)
	if e.widgets[codeSource].Text != text || e.UI.SelectedText(codeSource) != "Publish" || findCount(e) != "2 of 3" {
		t.Fatalf("text %q, selected %q, count %q", e.widgets[codeSource].Text, e.UI.SelectedText(codeSource), findCount(e))
	}
}

// Moving the caret changes no text, and the match the bar is on must still follow it.
func TestTheCurrentMatchFollowsTheCaret(t *testing.T) {
	e, _ := findPanel(t)
	if err := e.UI.SetSelection(codeSource, 0, 0); err != nil {
		t.Fatal(err)
	}
	lookFor(t, e, "Publish")
	if got := findCount(e); got != "1 of 2" {
		t.Fatalf("count %q", got)
	}
	text := e.widgets[codeSource].Text
	between := strings.Index(text, "func")
	if err := e.UI.SetSelection(codeSource, between, between); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if _, strong := strongMarks(e); findCount(e) != "2 results" || strong != 0 {
		t.Fatalf("count %q, %d strong marks", findCount(e), strong)
	}
	// Replace goes to the match after the caret first, and changes nothing unseen.
	clickFind(t, e, codeReplaceOne)
	if e.widgets[codeSource].Text != text || findCount(e) != "2 of 2" {
		t.Fatalf("text %q, count %q", e.widgets[codeSource].Text, findCount(e))
	}
	// Without a tick between, Next still starts from where the caret is.
	if err := e.UI.SetSelection(codeSource, 0, 0); err != nil {
		t.Fatal(err)
	}
	e.stepFind(true)
	if got := findCount(e); got != "1 of 2" {
		t.Fatalf("count %q after Next from the top", got)
	}
	if err := e.UI.SetSelection(codeSource, between, between); err != nil {
		t.Fatal(err)
	}
	e.stepFind(false)
	if got := findCount(e); got != "1 of 2" {
		t.Fatalf("count %q after Previous from between", got)
	}
}

func TestReplaceAllIsOneUndo(t *testing.T) {
	e, code := findPanel(t)
	original := e.widgets[codeSource].Text
	lookFor(t, e, "n")
	matches := strings.Count(strings.ToLower(original), "n")
	if matches < 4 || !strings.HasSuffix(findCount(e), " of "+strconv.Itoa(matches)) {
		t.Fatalf("%d matches, count %q", matches, findCount(e))
	}
	plainKey(t, e, fluidui.KeyTab, false)
	// What goes in holds what is looked for, and is not looked through again.
	e.UI.TextInput("nn")
	clickFind(t, e, codeReplaceAll)
	want := strings.NewReplacer("n", "nn", "N", "nn").Replace(original)
	if got := e.widgets[codeSource].Text; got != want {
		t.Fatalf("text %q, want %q", got, want)
	}
	if !e.code.dirty() || !e.Unsaved() || !strings.Contains(e.Status, "Replaced") {
		t.Fatalf("dirty %v, status %q", e.code.dirty(), e.Status)
	}
	if e.code.completion.shown || !e.code.completion.due.IsZero() {
		t.Fatal("replacing asked for completions")
	}
	e.saveCode()
	if code.written != want {
		t.Fatalf("written %q", code.written)
	}
	<-code.checks
	if !e.UI.Undo(codeSource) || e.widgets[codeSource].Text != original {
		t.Fatalf("one undo gave %q", e.widgets[codeSource].Text)
	}
	if e.UI.Undo(codeSource) {
		t.Fatalf("a second undo gave %q", e.widgets[codeSource].Text)
	}
	if !e.UI.Redo(codeSource) || e.widgets[codeSource].Text != want {
		t.Fatalf("redo gave %q", e.widgets[codeSource].Text)
	}
}

func TestReplaceWithNothingTakesTheMatchesOut(t *testing.T) {
	e, _ := findPanel(t)
	original := e.widgets[codeSource].Text
	lookFor(t, e, "Publish")
	clickFind(t, e, codeReplaceAll)
	if got := e.widgets[codeSource].Text; got != strings.ReplaceAll(original, "Publish", "") {
		t.Fatalf("text %q", got)
	}
	if !e.UI.Undo(codeSource) || e.widgets[codeSource].Text != original || e.code.dirty() {
		t.Fatalf("undo gave %q, dirty %v", e.widgets[codeSource].Text, e.code.dirty())
	}
}

func TestEscapeGivesTheEditorTheMatch(t *testing.T) {
	e, _ := findPanel(t)
	before := e.widgets[codeSource].Bounds
	if err := e.UI.SetSelection(codeSource, 0, 0); err != nil {
		t.Fatal(err)
	}
	lookFor(t, e, "Publish")
	plainKey(t, e, fluidui.KeyEnter, false)
	want := strings.LastIndex(e.widgets[codeSource].Text, "Publish")
	plainKey(t, e, fluidui.KeyEscape, false)
	if e.code.find.open || e.UI.Focused() != codeSource {
		t.Fatalf("open %v, focus %q", e.code.find.open, e.UI.Focused())
	}
	if anchor, caret, _ := e.UI.Selection(codeSource); anchor != want || caret != want+len("Publish") {
		t.Fatalf("selection %d/%d, match at %d", anchor, caret, want)
	}
	if marks, _ := strongMarks(e); marks != 0 || e.widgets[codeSource].Bounds != before {
		t.Fatalf("%d marks left, text at %v, was %v", marks, e.widgets[codeSource].Bounds, before)
	}
	for _, id := range findWidgets {
		if !e.widgets[id].Hidden {
			t.Fatalf("%s still shows", id)
		}
	}
	// What is typed next goes over the match, in the editor.
	e.UI.TextInput("Send")
	if !strings.Contains(e.widgets[codeSource].Text, "Notes) Send()") {
		t.Fatalf("text %q", e.widgets[codeSource].Text)
	}
	// The bar comes back with what it looked for, and Escape in the editor closes it too.
	if err := e.UI.SetSelection(codeSource, 0, 0); err != nil {
		t.Fatal(err)
	}
	primaryKey(t, e, fluidui.KeyF, false)
	if e.widgets[codeFind].Text != "Publish" || findCount(e) != "1 of 1" {
		t.Fatalf("looking for %q, count %q", e.widgets[codeFind].Text, findCount(e))
	}
	if err := e.UI.Focus(codeSource); err != nil {
		t.Fatal(err)
	}
	plainKey(t, e, fluidui.KeyEscape, false)
	if e.code.find.open || e.UI.Focused() != codeSource {
		t.Fatalf("open %v, focus %q", e.code.find.open, e.UI.Focused())
	}
	pressWidget(t, e, codeOpen) // nothing of the bar is left to press or to break
}

func TestFindFollowsTheWholeFile(t *testing.T) {
	e, _ := findPanel(t)
	lookFor(t, e, "Notes")
	if got := findCount(e); got != "1 of 1" {
		t.Fatalf("count in the method %q", got)
	}
	// Edit file replaces the text without a Change.
	e.editWholeFile(0)
	e.Tick()
	if !e.code.panel.file || !e.code.find.open {
		t.Fatalf("file %v, open %v", e.code.panel.file, e.code.find.open)
	}
	if got := findCount(e); got != "2 results" {
		t.Fatalf("count in the file %q", got)
	}
	runes := []rune(e.widgets[codeSource].Text)
	for _, mark := range e.widgets[codeSource].TextHighlights {
		if got := string(runes[mark.Start:mark.End]); got != "Notes" {
			t.Fatalf("a mark is on %q", got)
		}
	}
	if err := e.UI.Focus(codeFind); err != nil {
		t.Fatal(err)
	}
	plainKey(t, e, fluidui.KeyEnter, false)
	if got := e.UI.SelectedText(codeSource); got != "Notes" || !strings.HasSuffix(findCount(e), "of 2") {
		t.Fatalf("selected %q, count %q", got, findCount(e))
	}
	plainKey(t, e, fluidui.KeyTab, false)
	e.UI.TextInput("Memo")
	clickFind(t, e, codeReplaceAll)
	if got := e.widgets[codeSource].Text; strings.Contains(got, "Notes") || !strings.Contains(got, "type Memo struct{}") || !strings.Contains(got, "func (n *Memo) Publish()") {
		t.Fatalf("text %q", got)
	}
}

func TestFindOpensInTheWholeFileAndOutlivesThePanel(t *testing.T) {
	e, _, _ := quickFixture(t)
	openPanel(t, e, func() { e.openFile("notes", 0) })
	lookFor(t, e, "os")
	if got := findCount(e); got != "1 of 1" {
		t.Fatalf("count %q", got)
	}
	// Another panel has the bar as it was left.
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.Tick()
	if !e.code.find.open || e.widgets[codeFind].Hidden || e.widgets[codeFind].Text != "os" || findCount(e) != "No results" {
		t.Fatalf("open %v, looking for %q, count %q", e.code.find.open, e.widgets[codeFind].Text, findCount(e))
	}
	e.code.closeCode() // the method's tab, and then the file's
	e.code.closeCode()
	e.Tick()
	if e.widgets[codeFind] != nil {
		t.Fatal("the bar outlived the panel's widgets")
	}
}

func TestFindIsInTheMenuOnTheCodeStage(t *testing.T) {
	e, _, _ := quickFixture(t)
	if !e.MenuStates()[menuFind].Disabled {
		t.Fatal("Find can be chosen with no code open")
	}
	e.RunMenuCommand(menuFind)
	primaryKey(t, e, fluidui.KeyF, false)
	primaryKey(t, e, fluidui.KeyG, false)
	if e.code.find.open || e.Document.Dirty() {
		t.Fatalf("open %v, design changed %v", e.code.find.open, e.Document.Dirty())
	}
	openPanel(t, e, func() { e.openCode("notes.publish") })
	if state := e.MenuStates()[menuFind]; state.Disabled || state.Label != "Find…" {
		t.Fatalf("state %+v on the Code stage", state)
	}
	e.RunMenuCommand(menuFind)
	if !e.code.find.open || e.UI.Focused() != codeFind {
		t.Fatalf("open %v, focus %q", e.code.find.open, e.UI.Focused())
	}
	e.UI.TextInput("nil")
	e.ShowStage(stageDesign)
	e.Tick()
	if !e.MenuStates()[menuFind].Disabled {
		t.Fatal("Find can be chosen on the Design stage")
	}
	text := e.widgets[codeSource].Text
	e.RunMenuCommand(menuFind)
	primaryKey(t, e, fluidui.KeyG, false)
	plainKey(t, e, fluidui.KeyEnter, false)
	plainKey(t, e, fluidui.KeyEscape, false)
	if !e.code.find.open || e.widgets[codeSource].Text != text || e.Document.Dirty() || e.stage != stageDesign {
		t.Fatalf("open %v, stage %q, design changed %v", e.code.find.open, e.stage, e.Document.Dirty())
	}
	e.ShowStage(stageCode)
	e.Tick()
	if e.MenuStates()[menuFind].Disabled || findCount(e) != "1 of 1" {
		t.Fatalf("back on Code: disabled %v, count %q", e.MenuStates()[menuFind].Disabled, findCount(e))
	}
}

func TestFindHasItsOwnShortcut(t *testing.T) {
	for _, menu := range AppMenus() {
		for _, command := range menu.Commands {
			if command.ID == menuFind && (menu.Label != "Edit" || command.Accelerator() != "CmdOrCtrl+f") {
				t.Fatalf("Find is in %s with %q", menu.Label, command.Accelerator())
			}
		}
	}
}

func TestFindBarFitsThePanel(t *testing.T) {
	for _, width := range []float64{1440, 1100, 820, 640} {
		e, _ := findPanel(t)
		layoutEditor(t, e, fluidui.Rect{W: width, H: 800})
		lookFor(t, e, "Publish")
		layoutEditor(t, e, fluidui.Rect{W: width, H: 800})
		panel, _ := e.Workspace.ContentBounds(codePanelID)
		source := e.widgets[codeSource].Bounds
		for i, id := range findWidgets {
			b := e.widgets[id].Bounds
			if b.W < 24 || b.X < 0 || b.X+b.W > panel.W || b.Y < 0 || b.Y+b.H > source.Y {
				t.Errorf("at %v wide, %s is at %v in a panel %v wide with its text at %v", width, id, b, panel.W, source.Y)
			}
			for _, other := range findWidgets[i+1:] {
				o := e.widgets[other].Bounds
				if b.X < o.X+o.W && o.X < b.X+b.W && b.Y < o.Y+o.H && o.Y < b.Y+b.H {
					t.Errorf("at %v wide, %s at %v is over %s at %v", width, id, b, other, o)
				}
			}
		}
		if w := e.widgets[codeFind].Bounds.W; w < 120 {
			t.Errorf("at %v wide, Find is %v wide", width, w)
		}
	}
}

func TestFindFieldsAndButtonsAreNamed(t *testing.T) {
	e, _ := findPanel(t)
	lookFor(t, e, "Publish")
	names := map[string]string{}
	for _, node := range e.UI.AccessibilityTree() {
		names[node.WidgetID] = node.Name
	}
	for id, want := range map[string]string{
		codeFind: "Find", codeReplace: "Replace with", codeFindCount: "1 of 2", codeFindPrevious: "Previous match", codeFindNext: "Next match",
		codeFindCase: "Match case", codeReplaceOne: "Replace", codeReplaceAll: "Replace All", codeFindClose: "Close find",
	} {
		if names[id] != want {
			t.Errorf("%s is named %q, want %q", id, names[id], want)
		}
	}
}

func TestFindMatches(t *testing.T) {
	for _, tc := range []struct {
		text, query string
		matchCase   bool
		want        [][2]int
	}{
		{"héllo wörld, HÉLLO", "héllo", false, [][2]int{{0, 5}, {13, 18}}},
		{"héllo wörld, HÉLLO", "héllo", true, [][2]int{{0, 5}}},
		{"日本語 go 日本語", "go", true, [][2]int{{4, 6}}},
		{"aaaaa", "aa", true, [][2]int{{0, 2}, {2, 4}}},
		{"abc", "", false, nil},
		{"ab", "abc", false, nil},
		{"a\nb", "a\nb", true, [][2]int{{0, 3}}},
	} {
		var got [][2]int
		for _, match := range findMatches(tc.text, tc.query, tc.matchCase) {
			got = append(got, [2]int{match.Start, match.End})
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q in %q, case %v: %v, want %v", tc.query, tc.text, tc.matchCase, got, tc.want)
		}
	}
}
