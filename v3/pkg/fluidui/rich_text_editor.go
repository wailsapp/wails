package fluidui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	richTextTextSize     = 14.0
	richTextLineHeight   = 22.0
	richTextPadding      = 12.0
	richTextListIndent   = 24.0
	richTextBlockGap     = 4.0
	richTextUndoLimit    = 256
	richTextDragDistance = 4.0
)

// RichTextEditorOptions configures an editable rich-text document. Document is
// copied and normalised; OnChange receives a detached copy after every content
// or formatting change. Label supplies the accessible name.
type RichTextEditorOptions struct {
	ID, Parent        string
	Document          RichTextDocument
	Bounds            Rect
	Flex              *FlexStyle
	Placeholder       string
	Label             string
	Description       string
	OnChange          func(RichTextDocument)
	ReadOnly          bool
	OnLink            func(string)
	ResolveAttachment func(RichTextAttachment) *Bitmap
}

// RichTextEditor is a native editable document with inline marks and paragraph
// or list blocks. Call Focus before sending text or keyboard input. Pointer,
// keyboard and toolbar methods share one undo history that records both text
// and formatting.
type RichTextEditor struct {
	accessibilityRoot      *richBlockNode
	accessibilityTextCache AccessibilityTextSnapshot
	composition            *richTextComposition
	ui                     *UI
	id                     string
	root                   *Widget
	content                *Widget

	document         richDocument
	placeholder      string
	anchor           int
	caret            int
	typingMarks      RichTextMark
	typingAttributes RichTextAttributes
	goalX            float64
	hasGoal          bool

	revision                     uint64
	layout                       *richTextLayout
	layoutCache                  *richTextLayoutCache
	layoutScroll, layoutViewport float64
	measuredHeight               float64
	dirty                        bool

	pressed, dragging bool
	pressX, pressY    float64
	unit              textUnitDrag // a double- or triple-click, while it is held

	history           richTextHistory
	onChange          func(RichTextDocument)
	label             string
	readOnly          bool
	onLink            func(string)
	resolveAttachment func(RichTextAttachment) *Bitmap
}

type richTextSnapshot struct {
	document      richDocument
	anchor, caret int
	marks         RichTextMark
	attributes    RichTextAttributes
}

type richTextHistory struct {
	undo, redo []richTextSnapshot
}

// AddRichTextEditor mounts an editable document inside a native scroll area.
func (ui *UI) AddRichTextEditor(options RichTextEditorOptions) (*RichTextEditor, error) {
	return addMounted[*RichTextEditor](ui, idNewRichTextEditor(options.ID, options))
}

// NewRichTextEditor is an editable document inside a native scroll area.
// Options.ID is replaced by id. Use Into to reach its *RichTextEditor.
func NewRichTextEditor(options RichTextEditorOptions) Element {
	return idNewRichTextEditor(placeholderID(), options)
}

// idNewRichTextEditor is NewRichTextEditor with the ID it is given.
func idNewRichTextEditor(id string, options RichTextEditorOptions) Element {
	if id == "" {
		return failedElement(id, fmt.Errorf("rich text editor requires an ID"))
	}
	document := newRichDocument(options.Document.Normalized())
	label := options.Label
	if label == "" {
		label = "Rich text editor"
	}
	description := options.Description
	if description == "" {
		description = "Editable rich text. Ctrl+B bold, Ctrl+I italic, Ctrl+E code, Ctrl+Shift+L bullet list."
	}
	e := &RichTextEditor{
		ui: unmounted, id: id, document: document,
		placeholder: options.Placeholder, onChange: options.OnChange, label: label, dirty: true,
		readOnly: options.ReadOnly, onLink: options.OnLink, resolveAttachment: options.ResolveAttachment,
	}
	e.caret = document.Length()
	e.anchor = e.caret
	e.typingMarks = e.marksAt(e.caret)
	e.typingAttributes = e.attributesAtCaret(e.caret)
	content := &Widget{
		ID: id + "::content", Kind: FlexKind,
		Flex: &FlexStyle{Width: Percent(100), NoShrink: true},
		Accessibility: &AccessibilityOptions{
			Role: AccessibilityTextArea, Label: &e.label, Description: description, TextSource: e,
		},
	}
	content.component = &componentHooks{
		measure: e.measure, paint: e.paint, pointer: e.componentPointer,
		key: e.key, text: e.text, step: e.stepLayout, stepPending: e.stepLayout,
	}
	content.OnPointer = e.pointer
	content.TextInputSource = e
	content.EditCommands = e.editCommands
	e.content = content

	root := idScrollArea(id, Element{Widget: content}).Variant(Outline)
	e.root = root.Widget
	e.root.StateProvider = e
	if options.Bounds != (Rect{}) {
		e.root.Bounds = options.Bounds
	}
	e.root.Parent = options.Parent
	if options.Flex != nil {
		root = root.WithFlex(*options.Flex)
		e.root = root.Widget
	}
	return mounted(root, e, func(ui *UI) { e.ui = ui }, nil)
}

// Root returns the editor's scroll-area widget.
func (e *RichTextEditor) Root() *Widget { return e.root }

// Focus moves keyboard focus to the editable document.
func (e *RichTextEditor) Focus() error {
	if !e.registered() {
		return fmt.Errorf("rich text editor is no longer registered")
	}
	if !e.ui.focusAvailable(e.content) {
		return fmt.Errorf("rich text editor is unavailable")
	}
	e.ui.setFocus(e.content, true)
	return nil
}

func (e *RichTextEditor) registered() bool {
	return e != nil && e.ui != nil && e.content != nil && e.ui.byID[e.content.ID] == e.content
}

// Document returns a detached copy of the current document.
func (e *RichTextEditor) Document() RichTextDocument {
	if e == nil {
		return RichTextDocument{}
	}
	return e.document.Clone()
}

// SetDocument replaces the document and resets the undo history. Selection is
// clamped to the new text.
func (e *RichTextEditor) SetDocument(document RichTextDocument) error {
	if !e.registered() {
		return fmt.Errorf("rich text editor is no longer registered")
	}
	e.cancelComposition()
	e.document = newRichDocument(document.Normalized())
	e.revision++
	e.history = richTextHistory{}
	e.clampSelection()
	e.dirty = true
	e.typingMarks = e.marksAt(e.caret)
	e.typingAttributes = e.attributesAtCaret(e.caret)
	return nil
}

// PlainText returns the document's text with newlines between blocks.
func (e *RichTextEditor) PlainText() string {
	if e == nil {
		return ""
	}
	return e.document.PlainText()
}

// Selection returns the anchor and active caret as rune offsets. Newlines
// between blocks count as one offset.
func (e *RichTextEditor) Selection() (anchor, caret int) {
	if e == nil {
		return 0, 0
	}
	e.clampSelection()
	return e.anchor, e.caret
}

// SetSelection sets the anchor and caret without changing content.
func (e *RichTextEditor) SetSelection(anchor, caret int) error {
	if !e.registered() {
		return fmt.Errorf("rich text editor is no longer registered")
	}
	e.cancelComposition()
	e.anchor, e.caret = anchor, caret
	e.clampSelection()
	e.typingMarks = e.marksAt(e.caret)
	e.typingAttributes = e.attributesAtCaret(e.caret)
	e.hasGoal = false
	e.revealOffset(e.caret)
	return nil
}

// SelectedText returns the selected text in document order.
func (e *RichTextEditor) SelectedText() string {
	if e == nil {
		return ""
	}
	start, end := e.selectionBounds()
	text := []rune(e.document.PlainText())
	return string(text[start:end])
}

// ActiveMarks returns the marks that newly typed text receives.
func (e *RichTextEditor) ActiveMarks() RichTextMark { return e.typingMarks }

// ToggleBold applies or removes bold on the selection, or toggles the marks for
// the next typed character when the selection is collapsed.
func (e *RichTextEditor) ToggleBold() bool { return e.ToggleMark(RichTextBold) }

// ToggleItalic applies or removes italic.
func (e *RichTextEditor) ToggleItalic() bool { return e.ToggleMark(RichTextItalic) }

// ToggleInlineCode applies or removes inline code.
func (e *RichTextEditor) ToggleInlineCode() bool { return e.ToggleMark(RichTextCode) }

// ToggleMark applies one mark to a non-empty selection. When every selected
// character already has it, the mark is removed instead. A collapsed selection
// only affects subsequently typed text.
func (e *RichTextEditor) ToggleMark(mark RichTextMark) bool {
	if e == nil || e.readOnly || mark == 0 {
		return false
	}
	start, end := e.selectionBounds()
	if start == end {
		e.typingMarks = e.typingMarks.Toggle(mark)
		return true
	}

	all := true
	for offset := start; offset < end; offset++ {
		if !e.markAt(offset).Has(mark) {
			all = false
			break
		}
	}
	e.recordSnapshot()
	startBlock, startColumn := e.document.Location(start)
	endBlock, endColumn := e.document.Location(end)
	for block := startBlock; block <= endBlock && block < e.document.Len(); block++ {
		chars := richTextBlockChars(e.document.Block(block))
		from, to := 0, len(chars)
		if block == startBlock {
			from = startColumn
		}
		if block == endBlock {
			to = endColumn
		}
		for i := from; i < to && i < len(chars); i++ {
			if all {
				chars[i].marks &^= mark
			} else {
				chars[i].marks |= mark
			}
		}
		value := e.document.Block(block)
		value.Spans = richTextCharsSpan(chars)
		e.document.Set(block, value)
	}
	e.dirty = true
	e.emitChange()
	return true
}

// SetBlockKind applies a structural block kind to every selected block, or to
// the caret's block when the selection is collapsed.
func (e *RichTextEditor) SetBlockKind(kind RichTextBlockKind) bool {
	if normalizeRichTextBlock(RichTextBlock{Kind: kind}).Kind != kind {
		return false
	}
	return e.setBlocks(kind, false)
}

// SetParagraph converts the selected blocks to paragraphs.
func (e *RichTextEditor) SetParagraph() bool { return e.setBlocks(RichTextParagraph, false) }

// SetList converts the selected blocks to bulleted or ordered list items.
func (e *RichTextEditor) SetList(ordered bool) bool { return e.setBlocks(RichTextList, ordered) }

func (e *RichTextEditor) setBlocks(kind RichTextBlockKind, ordered bool) bool {
	if e == nil || e.readOnly || e.document.Len() == 0 {
		return false
	}
	start, end := e.selectionBounds()

	first, _ := e.document.Location(start)
	last, lastColumn := e.document.Location(end)
	if last > first && lastColumn == 0 {
		last--
	}
	changed := false
	for block := first; block <= last && block < e.document.Len(); block++ {
		if e.document.Block(block).Kind != kind || kind == RichTextList && e.document.Block(block).Ordered != ordered {
			changed = true
			break
		}
	}
	if !changed {
		return false
	}
	e.recordSnapshot()
	for block := first; block <= last && block < e.document.Len(); block++ {
		value := e.document.Block(block)
		value.Kind = kind
		value.Ordered = kind == RichTextList && ordered
		e.document.Set(block, normalizeRichTextBlock(value))
	}
	e.dirty = true
	e.emitChange()
	return true
}

// Undo restores the previous content, formatting and selection.
func (e *RichTextEditor) Undo() bool { return e.restoreSnapshot(true) }

// Redo reapplies the next undone edit.
func (e *RichTextEditor) Redo() bool { return e.restoreSnapshot(false) }

// CanUndo reports whether an undo step is available.
func (e *RichTextEditor) CanUndo() bool { return e != nil && len(e.history.undo) > 0 }

// CanRedo reports whether a redo step is available.
func (e *RichTextEditor) CanRedo() bool { return e != nil && len(e.history.redo) > 0 }

func (e *RichTextEditor) selectionBounds() (start, end int) {
	e.clampSelection()
	return min(e.anchor, e.caret), max(e.anchor, e.caret)
}

func (e *RichTextEditor) clampSelection() {
	length := e.document.Length()
	e.anchor = min(max(0, e.anchor), length)
	e.caret = min(max(0, e.caret), length)
}

func (e *RichTextEditor) snapshot() richTextSnapshot {
	return richTextSnapshot{
		document: e.document, anchor: e.anchor, caret: e.caret, marks: e.typingMarks, attributes: e.typingAttributes,
	}
}

func (e *RichTextEditor) recordSnapshot() {
	e.cancelComposition()
	e.history.undo = appendRichTextSnapshot(e.history.undo, e.snapshot())
	e.history.redo = nil
}

func appendRichTextSnapshot(stack []richTextSnapshot, snapshot richTextSnapshot) []richTextSnapshot {
	if len(stack) == richTextUndoLimit {
		copy(stack, stack[1:])
		stack[len(stack)-1] = snapshot
		return stack
	}
	return append(stack, snapshot)
}

func (e *RichTextEditor) restoreSnapshot(undo bool) bool {
	if e == nil || e.readOnly {
		return false
	}
	from, to := &e.history.undo, &e.history.redo
	if !undo {
		from, to = to, from
	}
	if len(*from) == 0 {
		return false
	}
	current := e.snapshot()
	restored := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	*to = appendRichTextSnapshot(*to, current)
	e.document = restored.document
	e.anchor, e.caret, e.typingMarks = restored.anchor, restored.caret, restored.marks
	e.typingAttributes = restored.attributes
	e.dirty = true
	e.hasGoal = false
	e.emitChange()
	return true
}

func (e *RichTextEditor) emitChange() {
	e.revision++
	e.revealOffset(e.caret)
	if e.onChange != nil {
		e.onChange(e.document.Clone())
	}
	if e.ui != nil && e.content != nil && e.ui.byID[e.content.ID] == e.content && (e.content.OnEvent != nil || e.ui.OnEvent != nil) {
		e.ui.emit(e.content, Change, e.document.Clone())
	}
}

func (e *RichTextEditor) markAt(offset int) RichTextMark {

	block, column := e.document.Location(offset)
	chars := richTextBlockChars(e.document.Block(block))
	if column >= 0 && column < len(chars) {
		return chars[column].marks
	}
	return 0
}

func (e *RichTextEditor) marksAt(offset int) RichTextMark {
	if offset <= 0 {
		return 0
	}
	return e.markAt(offset - 1)
}

// replaceRange replaces rune offsets [start, end) with text and marks. The
// caller owns history recording.
func (e *RichTextEditor) replaceRange(start, end int, text string, marks RichTextMark) bool {
	return e.replaceRangeCaret(start, end, text, marks, -1)
}

func (e *RichTextEditor) replaceRangeCaret(start, end int, text string, marks RichTextMark, caret int) bool {

	length := e.document.Length()
	start = min(max(0, start), length)
	end = min(max(start, end), length)
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	if start == end && text == "" {
		return false
	}
	startBlock, startColumn := e.document.Location(start)
	endBlock, endColumn := e.document.Location(end)
	base := e.document.Block(startBlock)
	prefix := richTextBlockChars(e.document.Block(startBlock))[:startColumn]
	suffix := richTextBlockChars(e.document.Block(endBlock))[endColumn:]

	inserted := make([]richTextChar, 0, utf8.RuneCountInString(text))
	for _, r := range text {
		inserted = append(inserted, richTextChar{r: r, marks: marks, attributes: e.typingAttributes})
	}
	lines := splitRichTextChars(inserted, '\n')
	var generated []RichTextBlock
	newBlock := func(chars []richTextChar) RichTextBlock {
		b := base
		if len(generated) > 0 {
			b.ID = ""
		}
		b.Spans = richTextCharsSpan(chars)
		return b
	}
	if len(lines) == 1 {
		generated = append(generated, newBlock(append(append(append([]richTextChar(nil), prefix...), lines[0]...), suffix...)))
	} else {
		generated = append(generated, newBlock(append(append([]richTextChar(nil), prefix...), lines[0]...)))
		for _, line := range lines[1 : len(lines)-1] {
			generated = append(generated, newBlock(line))
		}
		generated = append(generated, newBlock(append(append([]richTextChar(nil), lines[len(lines)-1]...), suffix...)))
	}

	e.document.Splice(startBlock, endBlock+1, generated)
	e.anchor = start + utf8.RuneCountInString(text)
	if caret >= 0 {
		e.anchor = min(e.document.Length(), caret)
	}
	e.caret = e.anchor
	e.typingMarks = marks
	e.dirty = true
	e.hasGoal = false
	e.emitChange()
	return true
}

func splitRichTextChars(chars []richTextChar, separator rune) [][]richTextChar {
	lines := [][]richTextChar{{}}
	for _, char := range chars {
		if char.r == separator {
			lines = append(lines, nil)
			continue
		}
		lines[len(lines)-1] = append(lines[len(lines)-1], char)
	}
	return lines
}

func (e *RichTextEditor) insertText(text string) {
	if e == nil || e.readOnly || text == "" {
		return
	}
	start, end := e.selectionBounds()
	e.recordSnapshot()
	if !e.replaceRange(start, end, text, e.typingMarks) {
		e.history.undo = e.history.undo[:len(e.history.undo)-1]
	}
}

func (e *RichTextEditor) insertLineBreak() {
	if e.readOnly {
		return
	}
	start, end := e.selectionBounds()
	e.recordSnapshot()
	if start != end {
		e.replaceRange(start, end, "", 0)
	}

	block, column := e.document.Location(e.caret)
	blockValue := e.document.Block(block)
	chars := richTextBlockChars(blockValue)
	if (blockValue.Kind == RichTextList || blockValue.Kind == RichTextTask || blockValue.Kind == RichTextQuote) && len(chars) == 0 {
		e.document.Set(block, RichTextBlock{Kind: RichTextParagraph})
	} else {
		left := append([]richTextChar(nil), chars[:column]...)
		right := append([]richTextChar(nil), chars[column:]...)
		leftBlock := blockValue
		leftBlock.Spans = richTextCharsSpan(left)
		next := blockValue
		next.ID = ""
		next.Checked = false
		next.Spans = richTextCharsSpan(right)
		if next.Kind == RichTextHeading && len(right) == 0 {
			next.Kind = RichTextParagraph
			next.Level = 0
		}
		e.document.Splice(block, block+1, []RichTextBlock{leftBlock, next})
		e.caret = e.document.Start(block) + len(left) + 1
		e.anchor = e.caret
	}
	e.typingMarks = e.marksAt(e.caret)
	e.typingAttributes = e.attributesAtCaret(e.caret)
	e.dirty = true
	e.hasGoal = false
	e.emitChange()
}

func (e *RichTextEditor) deleteBackward(word bool) {
	if e.readOnly {
		return
	}
	start, end := e.selectionBounds()
	if start != end {
		e.recordSnapshot()
		e.replaceRange(start, end, "", 0)
		e.typingMarks = e.marksAt(e.caret)
		e.typingAttributes = e.attributesAtCaret(e.caret)
		return
	}
	if e.caret == 0 {
		return
	}
	target := e.graphemeMove(e.caret, false)
	if word {
		target = wordBoundary(segmentText(e.document.PlainText()), e.caret, false)
	}
	e.recordSnapshot()
	e.replaceRange(target, e.caret, "", 0)
	e.typingMarks = e.marksAt(e.caret)
	e.typingAttributes = e.attributesAtCaret(e.caret)
}

func (e *RichTextEditor) deleteForward(word bool) {
	if e.readOnly {
		return
	}
	start, end := e.selectionBounds()
	if start != end {
		e.recordSnapshot()
		e.replaceRange(start, end, "", 0)
		e.typingMarks = e.marksAt(e.caret)
		e.typingAttributes = e.attributesAtCaret(e.caret)
		return
	}
	length := e.document.Length()
	if e.caret >= length {
		return
	}
	target := e.graphemeMove(e.caret, true)
	if word {
		target = wordBoundary(segmentText(e.document.PlainText()), e.caret, true)
	}
	e.recordSnapshot()
	e.replaceRange(e.caret, target, "", 0)
	e.typingMarks = e.marksAt(e.caret)
	e.typingAttributes = e.attributesAtCaret(e.caret)
}

// deleteToLineEdge deletes from the caret to the start or end of its row, or the
// selection if there is one.
func (e *RichTextEditor) deleteToLineEdge(end bool) {
	if e.readOnly {
		return
	}
	if start, stop := e.selectionBounds(); start != stop {
		e.deleteBackward(false)
		return
	}
	from := e.caret
	e.moveLineEdge(end, false, false)
	to := e.caret
	e.setCaret(from, false)
	if from == to {
		return
	}
	e.recordSnapshot()
	e.replaceRange(min(from, to), max(from, to), "", 0)
	e.typingMarks = e.marksAt(e.caret)
	e.typingAttributes = e.attributesAtCaret(e.caret)
}

func (e *RichTextEditor) copySelection(cut bool) error { return e.richClipboardCopy(cut) }
func (e *RichTextEditor) paste() error                 { return e.richClipboardPaste() }

func (e *RichTextEditor) setCaret(offset int, extend bool) {
	e.cancelComposition()
	length := e.document.Length()
	if !extend {
		e.anchor = offset
	}
	e.caret = min(max(0, offset), length)
	e.anchor = min(max(0, e.anchor), length)
	e.typingMarks = e.marksAt(e.caret)
	e.typingAttributes = e.attributesAtCaret(e.caret)
	e.hasGoal = false
	e.revealOffset(e.caret)
}

func (e *RichTextEditor) moveHorizontal(delta int, extend, word bool) {
	start, end := e.selectionBounds()
	if !extend && start != end {
		if delta < 0 {
			e.setCaret(start, false)
		} else {
			e.setCaret(end, false)
		}
		return
	}
	offset := e.graphemeMove(e.caret, delta > 0)
	if word {
		offset = wordBoundary(segmentText(e.document.PlainText()), e.caret, delta > 0)
	}
	e.setCaret(offset, extend)
}

func (e *RichTextEditor) moveVertical(delta int, extend bool) {
	e.cancelComposition()
	e.refreshLayout()
	if e.layout == nil || len(e.layout.lines) == 0 {
		return
	}
	index, x, ok := e.caretLine()
	if !ok {
		return
	}
	if !e.hasGoal {
		e.goalX, e.hasGoal = x, true
	}
	index = min(max(0, index+delta), len(e.layout.lines)-1)
	offset := e.offsetAtLineX(index, e.goalX)
	if !extend {
		e.anchor = offset
	}
	e.caret = offset
	e.typingMarks = e.marksAt(e.caret)
	e.typingAttributes = e.attributesAtCaret(e.caret)
	e.revealOffset(e.caret)
}

func (e *RichTextEditor) moveLineEdge(end bool, document bool, extend bool) {
	e.refreshLayout()
	if document {
		length := e.document.Length()
		if end {
			e.setCaret(length, extend)
		} else {
			e.setCaret(0, extend)
		}
		return
	}
	index, _, ok := e.caretLine()
	if !ok {
		return
	}
	line := e.layout.lines[index]
	offset := line.docStart
	if end {
		offset = line.docEnd
	}
	e.setCaret(offset, extend)
}

func (e *RichTextEditor) caretLine() (int, float64, bool) {
	if e.layout == nil || len(e.layout.lines) == 0 {
		return 0, 0, false
	}

	block, column := e.displayDocument().Location(e.displayCaret())
	index := -1
	for i, line := range e.layout.lines {
		if line.block != block {
			continue
		}
		first, last := line.columns()
		if index < 0 && column <= last {
			index = i
		}
		if column >= first && column <= last {
			index = i
			break
		}
	}
	if index < 0 {
		for i := len(e.layout.lines) - 1; i >= 0; i-- {
			if e.layout.lines[i].block == block {
				index = i
				break
			}
		}
	}
	if index < 0 {
		index = len(e.layout.lines) - 1
	}
	line := e.layout.lines[index]
	if len(line.runs) == 0 {
		return index, e.layout.padding + line.indent, true
	}
	first, last := line.columns()
	column = min(max(column, first), last)
	for _, run := range line.runs {
		runEnd := run.column + utf8.RuneCountInString(run.text)
		if column <= runEnd {
			rel := min(max(0, column-run.column), len(run.advances)-1)
			return index, run.x + run.advances[rel], true
		}
	}
	lastRun := line.runs[len(line.runs)-1]
	return index, lastRun.x + lastRun.width, true
}

func (e *RichTextEditor) offsetAtLineX(index int, x float64) int {
	if index < 0 || index >= len(e.layout.lines) {
		return e.caret
	}
	line := e.layout.lines[index]
	return e.snapOffset(richTextLineOffsetAtX(line, x), false)
}

func (e *RichTextEditor) drawable() bool {
	return e != nil && e.layout != nil && e.content != nil
}

// ---- layout ----

type richTextToken struct {
	text       string
	offset     int
	marks      RichTextMark
	attributes RichTextAttributes
	space      bool
}

type richTextRun struct {
	text       string
	offset     int
	column     int
	x, width   float64
	marks      RichTextMark
	attributes RichTextAttributes
	size       float64
	advances   []float64
}

type richTextLine struct {
	baseline float64
	y, h     float64
	block    int
	indent   float64
	marker   string
	docStart int
	docEnd   int
	runs     []richTextRun
}

func (l richTextLine) columns() (first, last int) {
	if len(l.runs) == 0 {
		return 0, 0
	}
	first = l.runs[0].column
	lastRun := l.runs[len(l.runs)-1]
	return first, lastRun.column + utf8.RuneCountInString(lastRun.text)
}

type richTextLayout struct {
	width, height float64
	padding       float64
	size          float64
	lineHeight    float64
	lines         []richTextLine
}

func richTextMeasurement(ui *UI) func(string, float64, int, FontFamily) float64 {
	return documentMeasurement(ui, ui.TextScale())
}

func richTextTokens(block RichTextBlock, blockStart int) []richTextToken {
	var tokens []richTextToken
	offset := blockStart
	for _, span := range block.Spans {
		text := []rune(span.Text)
		for index := 0; index < len(text); {
			space := unicode.IsSpace(text[index])
			end := index + 1
			for end < len(text) && unicode.IsSpace(text[end]) == space {
				end++
			}
			tokens = append(tokens, richTextToken{
				text: string(text[index:end]), offset: offset + index,
				marks: span.Marks, attributes: span.Attributes, space: space,
			})
			index = end
		}
		offset += len(text)
	}
	return tokens
}

func (e *RichTextEditor) buildLayout(ui *UI, width float64) { e.buildVisibleLayout(ui, width) }

func layoutRichTextBlock(block RichTextBlock, index, start int, width, y float64, ordered int, textScale float64, measure func(string, float64, int, FontFamily) float64) ([]richTextLine, float64) {
	baseY := y
	indent := float64(block.Indent) * richTextListIndent * textScale
	marker := ""
	size := richTextTextSize
	switch block.Kind {
	case RichTextList:
		indent += richTextListIndent * textScale
		marker = "•"
		if block.Ordered {
			marker = strconv.Itoa(ordered) + "."
		}
	case RichTextTask:
		indent += richTextListIndent * textScale
		marker = "☐"
		if block.Checked {
			marker = "☑"
		}
	case RichTextQuote:
		indent += richTextListIndent * textScale
	case RichTextCodeBlock:
		indent += 8
	case RichTextHeading:
		size = []float64{28, 24, 21, 18, 16, 15}[min(5, max(0, block.Level-1))]
	}
	if block.Kind == RichTextList {
		indent = max(indent, float64(block.Indent)*richTextListIndent*textScale+measure(marker, richTextTextSize, 400, SansFont)+8)
	}
	lineHeight := max(richTextLineHeight, size*1.5) * textScale
	startX := richTextPadding + indent
	maxX := max(startX+1, width-richTextPadding)
	line := richTextLine{y: y, h: lineHeight, block: index, indent: indent, marker: marker, docStart: start, docEnd: start}
	var lines []richTextLine
	x := startX
	flush := func() {
		if len(line.runs) > 0 {
			extra := max(0, maxX-x)
			if block.Align == RichTextAlignCenter {
				extra /= 2
			} else if block.Align != RichTextAlignEnd {
				extra = 0
			}
			for i := range line.runs {
				line.runs[i].x += extra
			}
		}
		lines = append(lines, line)
		y += line.h
		line = richTextLine{y: y, h: lineHeight, block: index, indent: indent, docStart: line.docEnd, docEnd: line.docEnd}
		x = startX
	}
	add := func(text string, offset int, marks RichTextMark, a RichTextAttributes, w, runSize, runHeight float64) {
		run := richTextRun{text: text, offset: offset, column: offset - start, x: x, width: w, marks: marks, attributes: a, size: runSize}
		weight, family := richTextStyledFace(marks, a)
		run.advances = richTextStyledAdvances(text, w, measure, runSize, weight, family)
		if a.Attachment != (RichTextAttachment{}) {
			run.advances = []float64{0, w}
		}
		if len(line.runs) == 0 {
			line.docStart = offset
		}
		line.runs = append(line.runs, run)
		line.docEnd = offset + utf8.RuneCountInString(text)
		line.h = max(line.h, runHeight)
		x += w
	}
	for _, token := range richTextTokens(block, start) {
		marks := token.marks
		if block.Kind == RichTextHeading {
			marks |= RichTextBold
		}
		if block.Kind == RichTextCodeBlock {
			marks |= RichTextCode
		}
		a := token.attributes
		runSize := size
		if a.Size > 0 {
			runSize = a.Size
		}
		weight, family := richTextStyledFace(marks, a)
		tokenWidth := measure(token.text, runSize, weight, family)
		runHeight := max(lineHeight, runSize*1.5*textScale)
		if a.Attachment != (RichTextAttachment{}) {
			tokenWidth = a.Attachment.Width
			if tokenWidth == 0 {
				tokenWidth = 120
			}
			runHeight = a.Attachment.Height
			if runHeight == 0 {
				runHeight = 80
			}
			scale := min(1, (maxX-startX)/tokenWidth)
			tokenWidth *= scale
			runHeight *= scale
		}
		if len(line.runs) > 0 && x+tokenWidth > maxX && !token.space {
			flush()
		}
		if tokenWidth > maxX-startX && a.Attachment == (RichTextAttachment{}) {
			boundaries := segmentText(token.text)
			for i := 1; i < len(boundaries.stops); i++ {
				from, to := boundaries.stops[i-1], boundaries.stops[i]
				piece := string(boundaries.runes[from:to])
				w := measure(piece, runSize, weight, family)
				if len(line.runs) > 0 && x+w > maxX {
					flush()
				}
				add(piece, token.offset+from, marks, a, w, runSize, runHeight)
			}
		} else {
			add(token.text, token.offset, marks, a, tokenWidth, runSize, runHeight)
		}
	}
	flush()
	return lines, y - baseY
}

func richTextStyledFace(marks RichTextMark, a RichTextAttributes) (int, FontFamily) {
	weight, family := richTextRunStyle(marks)
	if a.Weight != 0 {
		weight = a.Weight
	}
	if a.Family != "" {
		family = a.Family
	}
	return weight, family
}
func richTextStyledAdvances(text string, width float64, measure func(string, float64, int, FontFamily) float64, size float64, weight int, family FontFamily) []float64 {
	runes := []rune(text)
	a := make([]float64, len(runes)+1)
	for i := 1; i <= len(runes); i++ {
		a[i] = measure(string(runes[:i]), size, weight, family)
	}
	if last := a[len(a)-1]; last > 0 && width > 0 {
		for i := range a {
			a[i] *= width / last
		}
	}
	return a
}

func richTextRunStyle(marks RichTextMark) (weight int, family FontFamily) {
	weight, family = 400, SansFont
	if marks.Has(RichTextBold) {
		weight = 700
	}
	if marks.Has(RichTextCode) {
		family = MonospaceFont
	}
	return weight, family
}

func richTextAdvances(text string, width float64, marks RichTextMark, measure func(string, float64, int, FontFamily) float64, size float64) []float64 {
	weight, family := richTextRunStyle(marks)
	return richTextStyledAdvances(text, width, measure, size, weight, family)
}

func (e *RichTextEditor) selectionAt(x, y float64) int {
	_, offset := e.lineOffsetAt(x, y)
	return offset
}

// lineOffsetAt returns the laid out line at y and the caret offset nearest x on it.
func (e *RichTextEditor) lineOffsetAt(x, y float64) (richTextLine, int) {
	if e.layout == nil || len(e.layout.lines) == 0 {
		return richTextLine{}, 0
	}
	lines := e.layout.lines
	index := len(lines) - 1
	for i := range lines {
		if y < lines[i].y+lines[i].h {
			index = i
			break
		}
	}
	return lines[index], e.snapOffset(richTextLineOffsetAtX(lines[index], x), false)
}

func richTextNearestBoundary(advances []float64, x float64) int {
	if len(advances) == 0 {
		return 0
	}
	if x <= advances[0] {
		return 0
	}
	for i := 1; i < len(advances); i++ {
		if x < (advances[i-1]+advances[i])/2 {
			return i - 1
		}
	}
	return len(advances) - 1
}

func richTextLineOffsetAtX(line richTextLine, x float64) int {
	if len(line.runs) == 0 {
		return line.docStart
	}
	if x <= line.runs[0].x {
		return line.runs[0].offset
	}
	for runIndex, run := range line.runs {
		if x <= run.x+run.width || runIndex == len(line.runs)-1 {
			return run.offset + richTextNearestBoundary(run.advances, x-run.x)
		}
	}
	last := line.runs[len(line.runs)-1]
	return last.offset + utf8.RuneCountInString(last.text)
}

// ---- paint ----

func (e *RichTextEditor) measure(ui *UI, _ *Widget, width, _ float64) (float64, float64) {
	if !finite(width) || width <= 0 {
		width = 640
	}
	if e.dirty || e.layout == nil || e.layoutCache == nil || e.layoutCache.textScale != ui.TextScale() || math.Abs(e.layout.width-width) > .5 || e.root.ScrollY != e.layoutScroll || e.root.Bounds.H != e.layoutViewport {
		e.buildLayout(ui, width)
		e.dirty = false
	}
	e.measuredHeight = e.layout.height
	return width, max(1, e.layout.height)
}

func (e *RichTextEditor) paint(r *Renderer, _ *Widget, bounds Rect) {
	if e.layout != nil && (e.root.ScrollY != e.layoutScroll || e.root.Bounds.H != e.layoutViewport) {
		e.buildVisibleLayout(e.ui, e.layout.width)
	}
	if e.layout == nil {
		return
	}
	focused := e.content != nil && e.ui.focused == e.content.ID
	r.clip(bounds, 0, func() {
		for _, line := range e.layout.lines {
			y := bounds.Y + line.y
			block := e.displayDocument().Block(line.block)
			if line.marker != "" {
				x := bounds.X + richTextPadding + float64(block.Indent)*richTextListIndent*r.TextScale()
				if block.Kind == RichTextTask {
					side := 14 * r.TextScale()
					r.Checkbox(Rect{X: x, Y: y + (line.h-side)/2, W: side, H: side}, State{Checked: block.Checked, Disabled: e.readOnly})
				} else {
					r.Text(Rect{X: x, Y: y, W: line.indent - float64(block.Indent)*richTextListIndent*r.TextScale(), H: line.h}, line.marker, e.layout.size, 400, r.Theme.MutedForeground, false)
				}
			}
			if block.Kind == RichTextQuote {
				r.Fill(Rect{X: bounds.X + richTextPadding, Y: y, W: 3, H: line.h}, 1, r.Theme.Border)
			}
			if block.Kind == RichTextCodeBlock {
				r.Fill(Rect{X: bounds.X + richTextPadding, Y: y, W: max(1, bounds.W-2*richTextPadding), H: line.h}, 0, r.Theme.Muted)
			}
			for _, run := range line.runs {
				weight, family := richTextStyledFace(run.marks, run.attributes)
				line.baseline = max(line.baseline, r.MeasureTextBaseline(family, run.size, weight, line.h))
			}
			for _, run := range line.runs {
				e.paintRun(r, bounds, line, run)
			}
		}
		if e.document.Empty() && e.placeholder != "" {
			r.Text(Rect{X: bounds.X + richTextPadding, Y: bounds.Y + richTextPadding, W: max(1, bounds.W-richTextPadding*2), H: richTextLineHeight},
				e.placeholder, e.layout.size, 400, r.Theme.MutedForeground, false)
		}
		if focused && !e.readOnly && (e.anchor == e.caret || e.composition != nil) {
			if index, x, ok := e.caretLine(); ok && index < len(e.layout.lines) {
				line := e.layout.lines[index]
				r.Fill(Rect{X: bounds.X + x, Y: bounds.Y + line.y + 3, W: 2, H: line.h - 6}, 1, r.Theme.Primary)
			}
		}
	})
}

// ---- input ----

func (e *RichTextEditor) componentPointer(ui *UI, w *Widget, phase pointerPhase, x, y float64) bool {
	if e.layout == nil {
		return false
	}
	localX, localY := ui.inputPoint(w, x, y)
	bounds := ui.worldBounds(w)
	lx, ly := localX-bounds.X, localY-bounds.Y
	switch phase {
	case pointerDown:
		target := ui.hit(x, y)
		if target == nil || !ui.descendant(target, w.ID) || !(Rect{W: bounds.W, H: bounds.H}).Contains(lx, ly) {
			return false
		}
		e.pressed, e.dragging = true, false
		e.pressX, e.pressY = lx, ly
		e.unit = textUnitDrag{}
		return false
	case pointerMove:
		if !e.pressed {
			return false
		}
		if !e.dragging {
			dx, dy := lx-e.pressX, ly-e.pressY
			if dx*dx+dy*dy < richTextDragDistance*richTextDragDistance {
				return false
			}
			e.dragging = true
		}
		e.dragTo(lx, ly)
		e.typingMarks = e.marksAt(e.caret)
		e.typingAttributes = e.attributesAtCaret(e.caret)
		e.hasGoal = false
		return true
	case pointerUp:
		if e.dragging {
			e.dragTo(lx, ly)
			e.typingMarks = e.marksAt(e.caret)
			e.typingAttributes = e.attributesAtCaret(e.caret)
			e.pressed, e.dragging = false, false
			e.hasGoal = false
			return true
		}
		e.pressed, e.dragging = false, false
	}
	return false
}

// dragTo extends the selection to (x, y), by the unit the press selected.
func (e *RichTextEditor) dragTo(x, y float64) {
	if e.unit.id == "" {
		e.caret = e.selectionAt(x, y)
		return
	}
	e.anchor, e.caret = e.unit.selection(e.unitAt(x, y, e.unit.paragraph))
	e.clampSelection() // the document may have been replaced since the press
}

func (e *RichTextEditor) pointer(event PointerEvent) bool {
	switch event.Phase {
	case PointerPress:
		e.cancelComposition()
		e.refreshLayout()
		if e.layout == nil {
			return false
		}
		offset := e.selectionAt(event.X, event.Y)
		if event.Modifiers.Control || event.Modifiers.Meta {
			link := e.attributesAt(offset).Link
			if safeRichTextLink(link) && e.onLink != nil {
				e.onLink(link)
				return true
			}
		}
		for _, line := range e.layout.lines {
			if event.Y >= line.y && event.Y < line.y+line.h && event.X < richTextPadding+line.indent && line.marker != "" && e.document.Block(line.block).Kind == RichTextTask {
				return e.ToggleTask(line.block)
			}
		}
		// The click count is read even for a shift-click, so one breaks a run.
		clicks := e.ui.textClickCount(e.content, event.X, event.Y)
		switch {
		case event.Modifiers.Shift:
			e.caret = offset
		case clicks >= 2:
			e.unit = textUnitDrag{id: e.content.ID, paragraph: clicks > 2}
			e.unit.start, e.unit.end = e.unitAt(event.X, event.Y, e.unit.paragraph)
			e.anchor, e.caret = e.unit.start, e.unit.end
		default:
			e.anchor, e.caret = offset, offset
		}
		e.typingMarks = e.marksAt(e.caret)
		e.typingAttributes = e.attributesAtCaret(e.caret)
		e.hasGoal = false
	case PointerCancel:
		e.pressed, e.dragging = false, false
	}
	return false
}

func (e *RichTextEditor) text(ui *UI, w *Widget, text string, _ Modifiers) {
	if ui.focused != w.ID || text == "" {
		return
	}
	e.insertText(text)
}

func (e *RichTextEditor) key(ui *UI, w *Widget, key Key, mods Modifiers) bool {
	if e.layout == nil || e.content == nil || w.ID != e.content.ID || ui.focused != w.ID {
		return false
	}
	if mods.Control || mods.Meta {
		if mods.Alt {
			return false
		}
		switch key {
		case KeyA:
			e.anchor, e.caret = 0, e.document.Length()
			e.typingMarks = e.marksAt(e.caret)
			e.typingAttributes = e.attributesAtCaret(e.caret)
			return true
		case KeyC:
			if err := e.copySelection(false); err != nil {
				ui.emit(w, ClipboardError, err)
			}
			return true
		case KeyX:
			if mods.Shift {
				e.ToggleMark(RichTextStrike)
				return true
			}
			if err := e.copySelection(true); err != nil {
				ui.emit(w, ClipboardError, err)
			}
			return true
		case KeyV:
			if err := e.paste(); err != nil {
				ui.emit(w, ClipboardError, err)
			}
			return true
		case KeyZ:
			if mods.Shift {
				e.Redo()
			} else {
				e.Undo()
			}
			return true
		case KeyY:
			e.Redo()
			return true
		case KeyLeft, KeyRight:
			delta := -1
			if key == KeyRight {
				delta = 1
			}
			e.moveHorizontal(delta, mods.Shift, true)
			return true
		case KeyHome, KeyEnd:
			e.moveLineEdge(key == KeyEnd, true, mods.Shift)
			return true
		case KeyBackspace, KeyDelete:
			// Ctrl deletes a word; Meta alone deletes to the line's edge, as in
			// a plain text field.
			switch {
			case !mods.Control:
				e.deleteToLineEdge(key == KeyDelete)
			case key == KeyDelete:
				e.deleteForward(true)
			default:
				e.deleteBackward(true)
			}
			return true
		case KeyB:
			e.ToggleBold()
			return true
		case KeyU:
			e.ToggleMark(RichTextUnderline)
			return true
		case KeyI:
			e.ToggleItalic()
			return true
		case KeyE:
			e.ToggleInlineCode()
			return true
		case KeyL:
			if mods.Shift {
				e.toggleList(false)
				return true
			}
		case KeyO:
			if mods.Shift {
				e.toggleList(true)
				return true
			}
		}
		return false
	}
	switch key {
	case KeyLeft, KeyRight:
		delta := -1
		if key == KeyRight {
			delta = 1
		}
		e.moveHorizontal(delta, mods.Shift, mods.Control || mods.Alt)
		return true
	case KeyUp, KeyDown:
		if key == KeyUp {
			e.moveVertical(-1, mods.Shift)
		} else {
			e.moveVertical(1, mods.Shift)
		}
		return true
	case KeyHome, KeyEnd:
		e.moveLineEdge(key == KeyEnd, mods.Control || mods.Meta, mods.Shift)
		return true
	case KeyBackspace:
		e.deleteBackward(mods.Control || mods.Alt)
		return true
	case KeyDelete:
		e.deleteForward(mods.Control || mods.Alt)
		return true
	case KeyEnter:
		e.insertLineBreak()
		return true
	case KeyEscape:
		ui.setFocus(nil, false)
		return true
	}
	return false
}

func (e *RichTextEditor) toggleList(ordered bool) {
	if e == nil {
		return
	}
	start, end := e.selectionBounds()

	first, _ := e.document.Location(start)
	last, lastColumn := e.document.Location(end)
	if last > first && lastColumn == 0 {
		last--
	}
	allLists := true
	for block := first; block <= last && block < e.document.Len(); block++ {
		if e.document.Block(block).Kind != RichTextList || e.document.Block(block).Ordered != ordered {
			allLists = false
			break
		}
	}
	if allLists {
		e.SetParagraph()
		return
	}
	e.SetList(ordered)
}
