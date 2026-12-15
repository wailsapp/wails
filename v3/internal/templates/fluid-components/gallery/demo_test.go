package gallery

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

func TestGalleryLayoutAndInteractions(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []fluidui.Rect{{W: 1536, H: 1024}, {W: 900, H: 680}, {W: 680, H: 420}, {W: 1536, H: 1024}} {
		if err = d.UI.Layout(size); err != nil {
			t.Fatal(err)
		}
		gallery, _ := d.UI.Lookup("gallery")
		if gallery.Bounds.X != gallerySidebarWidth || gallery.Bounds.W != size.W-gallerySidebarWidth {
			t.Fatalf("gallery not anchored: %+v", gallery.Bounds)
		}
		board, _ := d.UI.Lookup("board")
		if board.Bounds.W > gallery.Bounds.W {
			t.Fatalf("board exceeds scroll area: %+v", board.Bounds)
		}
	}
	if err = d.UI.Focus("documents::tab:portrait"); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput("ignored")
	if err = d.UI.Focus("portrait-notes"); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput("edited")
	w, _ := d.UI.Lookup("portrait-notes")
	saved := w.Text
	if err = d.UI.SetTabsValue("documents", "landscape"); err != nil {
		t.Fatal(err)
	}
	if err = d.UI.SetTabsValue("documents", "portrait"); err != nil {
		t.Fatal(err)
	}
	if w.Text != saved {
		t.Fatal("tab switch lost edited document")
	}
	if err = d.UI.OpenOverlay("settings"); err != nil {
		t.Fatal(err)
	}
	if err = d.UI.Focus("search"); err == nil {
		t.Fatal("background accepted focus through modal")
	}
	d.UI.KeyDown(fluidui.KeyEscape, false)
	modal, _ := d.UI.Lookup("settings")
	if modal.Open {
		t.Fatal("Escape left modal open")
	}
	if err = d.UI.Focus("project-tree"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyDown, false)
	if d.message.Text != "Tree selection: lakes" {
		t.Fatalf("tree keys not delivered: %s", d.message.Text)
	}
	overflow, ok := d.UI.Lookup("project-members::overflow")
	if !ok || overflow.Text != "+4" {
		t.Fatalf("avatar group overflow: %+v", overflow)
	}
	if err = d.UI.Focus(overflow.ID); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if d.message.Text != "Overflow indicator: 4 more project members" {
		t.Fatalf("avatar group overflow not activated: %s", d.message.Text)
	}

	if d.assetGrid == nil || d.assetGrid.Count() != 1200 || d.assetGrid.Columns() < 2 {
		t.Fatalf("large asset grid was not mounted: %+v", d.assetGrid)
	}
	if err = d.UI.Focus("asset-grid"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnd, false)
	if d.assetGrid.Selected() != "asset-1199" || d.message.Text != "Grid selection: asset-1199" {
		t.Fatalf("grid keyboard selection: %q / %s", d.assetGrid.Selected(), d.message.Text)
	}
	if b := d.assetGrid.ItemBounds("asset-1199"); b.H <= 0 {
		t.Fatalf("grid did not reveal the selected card: %+v", b)
	}

	if d.chat == nil || d.composer == nil {
		t.Fatal("demo conversation was not mounted")
	}
	before := len(d.chat.State().MessageIDs)
	if err = d.UI.Focus(d.composer.InputID()); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput("Hello from the kitchen sink")
	d.UI.KeyDown(fluidui.KeyEnter, false)
	after := len(d.chat.State().MessageIDs)
	if after != before+2 {
		t.Fatalf("composer submit appended %d messages, want 2", after-before)
	}
	if d.composer.Value() != "" {
		t.Fatal("demo did not clear its application-owned draft")
	}
	if _, ok := d.UI.Lookup("chat-assistant-1::message::bubble::text"); !ok {
		t.Fatal("demo reply was not appended")
	}
}

func TestHoldToConfirmDemo(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	if _, ok := d.UI.Lookup("hold-confirm-demo"); !ok {
		t.Fatal("hold-to-confirm control is missing from the kitchen-sink demo")
	}
	if err := d.UI.Focus("hold-confirm-demo"); err != nil {
		t.Fatal(err)
	}
	d.UI.Update(0)
	d.UI.KeyDown(fluidui.KeyEnter, false)
	d.UI.Update(600 * time.Millisecond)
	d.UI.KeyUp(fluidui.KeyEnter, false)
	if d.message.Text != "Delete cancelled" {
		t.Fatalf("early key release did not cancel: %s", d.message.Text)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	d.UI.Update(2 * time.Second)
	if d.message.Text != "Project deleted" {
		t.Fatalf("completed hold did not confirm: %s", d.message.Text)
	}
	d.UI.KeyUp(fluidui.KeyEnter, false)
	d.UI.Update(3 * time.Second)
	if d.message.Text != "Project deleted" {
		t.Fatalf("completed hold fired again: %s", d.message.Text)
	}
}

func TestCardStackDemoNavigation(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	if _, ok := d.UI.Lookup("card-stack-widget"); !ok {
		t.Fatal("card stack is missing from the kitchen-sink demo")
	}
	if !d.UI.FocusWidget("card-stack-widget") {
		t.Fatal("card stack did not take focus")
	}
	d.UI.KeyDown(fluidui.KeyRight, false)
	if d.message.Text != "Card 2 of 4: Input & focus" {
		t.Fatalf("card stack keyboard navigation: %q", d.message.Text)
	}
	next, _ := d.UI.Lookup("card-stack-widget::next")
	if next.Disabled {
		t.Fatal("next control disabled before the end")
	}
}

func TestRelationshipGraphDemo(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	if d.graph == nil {
		t.Fatal("relationship graph was not mounted")
	}
	if _, ok := d.UI.Lookup("relationship-graph"); !ok {
		t.Fatal("relationship graph is missing from the kitchen-sink demo")
	}
	if err := d.UI.Focus("relationship-graph"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyRight, false)
	if !strings.HasPrefix(d.message.Text, "Graph selection: ") {
		t.Fatalf("graph keyboard selection: %q", d.message.Text)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if !strings.HasPrefix(d.message.Text, "Graph opened: ") {
		t.Fatalf("graph activation: %q", d.message.Text)
	}
	found := false
	for _, node := range d.UI.AccessibilityTree() {
		if node.WidgetID == "relationship-graph" {
			found = strings.Contains(node.Name, "FluidUI relationship graph")
			break
		}
	}
	if !found {
		t.Fatal("graph is missing its accessible group name")
	}
}

// TestChartsAreInTheGallery: the charts section shows a bar chart, a donut and an empty
// chart that keeps its frame, and a selection reaches the status line.
func TestChartsAreInTheGallery(t *testing.T) {
	d, err := New(false)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, id := range []string{"demo-regions", "demo-share", "demo-empty", "demo-treemap"} {
		if w, ok := d.UI.Lookup(id); !ok || w.Kind != fluidui.ChartKind {
			t.Fatalf("chart %q is missing from the gallery", id)
		}
	}
	if err := d.UI.Focus("demo-regions"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyRight, false)
	if !strings.HasPrefix(d.message.Text, "Activity: ") {
		t.Fatalf("chart selection status = %q", d.message.Text)
	}
}

func TestImageComparisonDemoInteraction(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err = d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	comparison, ok := d.UI.Lookup("image-comparison-demo")
	if !ok {
		t.Fatal("image comparison is missing from the kitchen-sink demo")
	}
	if comparison.Flex == nil || comparison.Flex.Height != fluidui.Px(210) {
		t.Fatalf("image comparison geometry: %+v", comparison.Flex)
	}
	if err = d.UI.Focus("image-comparison-demo::divider"); err != nil {
		t.Fatal(err)
	}
	divider, _ := d.UI.Lookup("image-comparison-demo::divider")
	if divider.Value != 42 {
		t.Fatalf("starting split = %v", divider.Value)
	}
	d.UI.KeyDown(fluidui.KeyRight, false)
	if divider.Value != 43 || !strings.Contains(d.message.Text, "43% original") {
		t.Fatalf("keyboard split: %v / %s", divider.Value, d.message.Text)
	}
	bounds, _ := d.UI.Bounds(divider.ID)
	d.UI.PointerDown(bounds.X+bounds.W*.8, bounds.Y+bounds.H/2)
	d.UI.PointerUp(bounds.X+bounds.W*.8, bounds.Y+bounds.H/2)
	if divider.Value != 80 || !strings.Contains(d.message.Text, "80% original") {
		t.Fatalf("pointer split: %v / %s", divider.Value, d.message.Text)
	}
}

func TestPixelGridDemoEditing(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	if d.pixelGrid == nil || d.pixelGrid.Rows() != 8 || d.pixelGrid.Cols() != 8 {
		t.Fatalf("pixel grid missing from the kitchen sink: %+v", d.pixelGrid)
	}
	if !d.UI.FocusWidget("pixel-editor") {
		t.Fatal("pixel grid did not take focus")
	}
	d.UI.KeyDown(fluidui.KeyRight, false)
	d.UI.KeyDown(fluidui.KeyDown, false)
	d.UI.TextInput("A")
	cell, ok := d.pixelGrid.Cell(1, 1)
	if !ok || cell.Text != "A" {
		t.Fatalf("typed pixel cell: %+v", cell)
	}
	if d.pixelGrid.Cursor() != (fluidui.PixelGridPoint{Row: 1, Col: 2}) {
		t.Fatalf("pixel cursor did not advance: %+v", d.pixelGrid.Cursor())
	}
	if err := d.pixelGrid.SetCursor(fluidui.PixelGridPoint{Row: 1, Col: 1}); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyDelete, false)
	if cell, _ := d.pixelGrid.Cell(1, 1); cell.Text != "" {
		t.Fatalf("Delete did not clear the pixel: %+v", cell)
	}
	ink := fluidui.RGB(0x3fb8af)
	d.pixelGrid.SetInk(ink)
	d.pixelGrid.SelectAll()
	d.UI.KeyDown(fluidui.KeySpace, false)
	for _, cell := range d.pixelGrid.Cells() {
		if cell.Color != ink {
			t.Fatalf("Space did not paint the selection: %+v", cell)
		}
	}
	if err := d.pixelGrid.ZoomBy(1.25); err != nil || d.pixelGrid.Zoom() != 1.25 {
		t.Fatalf("demo zoom: %g %v", d.pixelGrid.Zoom(), err)
	}
	if d.message.Text == "" {
		t.Fatal("pixel interaction did not report through the demo status line")
	}
}

func TestMarkdownDemoLinkActivation(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	if d.markdownView == nil {
		t.Fatal("markdown viewer was not mounted")
	}
	if _, ok := d.UI.Lookup("markdown-viewer"); !ok {
		t.Fatal("markdown viewer is missing from the kitchen-sink demo")
	}
	if err := d.UI.Focus("markdown-viewer::link:0"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if d.message.Text != "Markdown link: https://github.com/leaanthony/aurora/issues/324" {
		t.Fatalf("markdown link activation: %q", d.message.Text)
	}
	table, ok := d.UI.Lookup("markdown-viewer::table:0")
	if !ok {
		t.Fatal("markdown table navigation target is missing from the kitchen-sink demo")
	}
	if err := d.UI.Focus(table.ID); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyDown, false)
	d.UI.KeyDown(fluidui.KeyRight, false)
	if table.Accessibility == nil || table.Accessibility.Label == nil || !strings.Contains(*table.Accessibility.Label, "row 2 of 4, column 2 of 3") {
		t.Fatalf("markdown table keyboard navigation: %+v", table.Accessibility)
	}
}

func TestMarkdownDemoImagesLoadFailAndReflow(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err = d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = d.markdownView.WaitForImages(ctx); err != nil {
		t.Fatal(err)
	}
	d.UI.Update(0)
	if err = d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	images := d.markdownView.Images()
	if len(images) != 2 {
		t.Fatalf("demo Markdown images = %d, want success and failure examples", len(images))
	}
	loaded, failed := images[0], images[1]
	if loaded.Bitmap == nil || loaded.Err != nil {
		t.Fatalf("demo success image did not load: %+v", loaded)
	}
	if loaded.Bounds.W > 320 || loaded.Bounds.H > 160 || math.Abs(loaded.Bounds.W/loaded.Bounds.H-3) > .001 {
		t.Fatalf("demo image ignored its limits or aspect ratio: %+v", loaded.Bounds)
	}
	if failed.Bitmap != nil || failed.Err == nil || failed.Alt != "Missing preview" {
		t.Fatalf("demo failure image did not retain a placeholder: %+v", failed)
	}
	wide := loaded.Bounds.W
	if err = d.UI.Layout(fluidui.Rect{W: 320, H: 420}); err != nil {
		t.Fatal(err)
	}
	resized := d.markdownView.Images()[0]
	if resized.Bounds.W >= wide || resized.Bounds.W <= 0 {
		t.Fatalf("demo image did not reflow after resize: %g then %g", wide, resized.Bounds.W)
	}
	if !strings.Contains(d.markdownImageStatus(), "1 loaded, 1 unavailable") {
		t.Fatalf("demo did not report image states: %q", d.markdownImageStatus())
	}
}

type demoClipboard struct{ text string }

func (c *demoClipboard) ReadText() (string, error) { return c.text, nil }
func (c *demoClipboard) WriteText(text string) error {
	c.text = text
	return nil
}

func TestMarkdownDemoCopyActions(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"markdown-copy-text", "markdown-copy-source"} {
		if _, ok := d.UI.Lookup(id); !ok {
			t.Fatalf("markdown copy action %q is missing from the kitchen-sink demo", id)
		}
	}
	clipboard := &demoClipboard{}
	d.UI.Clipboard = clipboard
	d.markdownView.SelectAll()

	if err := d.UI.Focus("markdown-copy-text"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if !strings.Contains(clipboard.text, "Native Markdown") || strings.Contains(clipboard.text, "# Native") {
		t.Fatalf("plain copy wrote %q", clipboard.text)
	}

	if err := d.UI.Focus("markdown-copy-source"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if !strings.HasPrefix(clipboard.text, "# Native Markdown") {
		t.Fatalf("Markdown copy wrote %q", clipboard.text)
	}
}

func TestUnifiedPatchDemo(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	if _, ok := d.UI.Lookup("patch-diff"); !ok {
		t.Fatal("unified patch diff is missing from the kitchen-sink demo")
	}
	if _, ok := d.UI.Lookup("patch-source"); !ok {
		t.Fatal("serialized unified patch is missing from the kitchen-sink demo")
	}
	if d.patchSource == nil {
		t.Fatal("serialized unified patch view was not retained")
	}
	source := d.patchSource.Text()
	if !strings.Contains(source, "@@ -") || !strings.Contains(source, "+++ docs/release-notes.md") {
		t.Fatalf("demo patch text was not serialized: %q", source)
	}
}

func TestRichTextDemo(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err = d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	if d.richText == nil {
		t.Fatal("rich text editor was not mounted")
	}
	if _, ok := d.UI.Lookup("rich-text-editor"); !ok {
		t.Fatal("rich text editor is missing from the kitchen-sink demo")
	}
	content, ok := d.UI.Lookup("rich-text-editor::content")
	if !ok || content.Accessibility == nil || content.Accessibility.Role != fluidui.AccessibilityTextArea || content.TextInputSource == nil || content.Accessibility.TextSource == nil || content.Accessibility.Label == nil {
		t.Fatalf("rich text content accessibility = %+v", content)
	}
	document := d.richText.Document()
	var bold, italic, code, list, ordered bool
	for _, block := range document.Blocks {
		list = list || block.Kind == fluidui.RichTextList
		ordered = ordered || block.Kind == fluidui.RichTextList && block.Ordered
		for _, span := range block.Spans {
			bold = bold || span.Marks.Has(fluidui.RichTextBold)
			italic = italic || span.Marks.Has(fluidui.RichTextItalic)
			code = code || span.Marks.Has(fluidui.RichTextCode)
		}
	}
	if !bold || !italic || !code || !list || !ordered {
		t.Fatalf("demo document is not a kitchen sink: %+v", document)
	}
	data, err := json.Marshal(document)
	if err != nil || len(data) == 0 {
		t.Fatalf("serialize document: %v (%d bytes)", err, len(data))
	}
	var restored fluidui.RichTextDocument
	if err = json.Unmarshal(data, &restored); err != nil || len(restored.Blocks) != len(document.Blocks) {
		t.Fatalf("round trip document: %v (%+v)", err, restored)
	}

	if err = d.richText.SetSelection(0, 0); err != nil {
		t.Fatal(err)
	}
	if err = d.UI.Focus("rich-text-bold"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if !d.richText.ActiveMarks().Has(fluidui.RichTextBold) {
		t.Fatalf("toolbar callback did not enable bold: %v", d.richText.ActiveMarks())
	}
	for _, id := range []string{"rich-text-italic", "rich-text-code", "rich-text-bullets", "rich-text-numbered", "rich-text-paragraph", "rich-text-undo", "rich-text-redo", "rich-text-serialize"} {
		if _, ok := d.UI.Lookup(id); !ok {
			t.Fatalf("rich text toolbar action %q is missing from the kitchen-sink demo", id)
		}
	}
}

func TestEditableDataGridDemo(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err = d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	if d.dataGrid == nil || len(d.editableRows) != 1200 {
		t.Fatalf("editable grid missing from the kitchen sink: %+v", d.dataGrid)
	}
	editor := "editable-grid-data::cell-editor"
	if err = d.dataGrid.EditCell("record-0002", "name"); err != nil {
		t.Fatal(err)
	}
	if row, column, ok := d.dataGrid.Editing(); !ok || row != "record-0002" || column != "name" {
		t.Fatalf("editing %q %q %v", row, column, ok)
	}
	w, ok := d.UI.Lookup(editor)
	if !ok {
		t.Fatal("demo editor is not mounted")
	}
	if err = d.UI.SetSelection(editor, 0, len([]rune(w.Text))); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput("Renamed project")
	if err = d.UI.KeyDownWithModifiers(fluidui.KeyEnter, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if got := d.editableRows[2].Cells[1]; got != "Renamed project" {
		t.Fatalf("application-owned row was not updated: %q", got)
	}
	if got := d.dataGrid.Visible()[2].Cells[1]; got != "Renamed project" {
		t.Fatalf("grid did not show the committed value: %q", got)
	}
	if d.UI.Focused() != "editable-grid-data::rows" {
		t.Fatalf("focus did not return to the grid: %q", d.UI.Focused())
	}

	if err = d.dataGrid.EditCell("record-0003", "quantity"); err != nil {
		t.Fatal(err)
	}
	w, _ = d.UI.Lookup(editor)
	if err = d.UI.SetSelection(editor, 0, len([]rune(w.Text))); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput("many")
	if err = d.UI.KeyDownWithModifiers(fluidui.KeyEnter, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := d.dataGrid.Editing(); !ok {
		t.Fatal("invalid quantity closed the editor")
	}
	if !w.Invalid {
		t.Fatal("invalid quantity was not marked on the editor")
	}
	if got := d.editableRows[3].Cells[2]; got != "4" {
		t.Fatalf("invalid quantity was committed: %q", got)
	}
	if err = d.UI.KeyDownWithModifiers(fluidui.KeyEscape, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := d.dataGrid.Editing(); ok {
		t.Fatal("Escape did not cancel the demo edit")
	}
	if d.UI.Focused() != "editable-grid-data::rows" {
		t.Fatalf("focus did not return after cancel: %q", d.UI.Focused())
	}

	// Keyboard navigation stays on the grid and Enter opens the editor.
	d.UI.KeyDown(fluidui.KeyLeft, false)
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if _, column, ok := d.dataGrid.Editing(); !ok || column != "name" {
		t.Fatalf("Enter did not edit the name cell: %q %v", column, ok)
	}
	d.UI.KeyDown(fluidui.KeyEscape, false)
}

func TestDataGridDemoResizeReorderAndPersistence(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err = d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	if d.columnGrid == nil {
		t.Fatal("data grid was not mounted")
	}
	before := d.columnGrid.ColumnLayout()
	if len(before) != 4 || before[0].ID != "name" || before[3].ID != "modified" {
		t.Fatalf("initial columns %+v", before)
	}
	if err = d.UI.Focus("data-grid-table::header"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDownWithModifiers(fluidui.KeyRight, fluidui.Modifiers{Alt: true})
	reordered := d.columnGrid.ColumnLayout()
	if reordered[0].ID != before[1].ID || reordered[1].ID != before[0].ID {
		t.Fatalf("reorder %+v -> %+v", before, reordered)
	}
	if len(d.columnGridCols) != 4 || d.columnGridCols[0].ID != reordered[0].ID {
		t.Fatalf("host did not retain the layout: %+v", d.columnGridCols)
	}
	width := reordered[1].Width
	d.UI.KeyDownWithModifiers(fluidui.KeyRight, fluidui.Modifiers{Shift: true})
	if got := d.columnGrid.ColumnLayout()[1].Width; got <= width {
		t.Fatalf("resize %.2f -> %.2f", width, got)
	}
	d.columnGrid.ResetColumnLayout()
	restored := d.columnGrid.ColumnLayout()
	if restored[0].ID != before[0].ID || restored[3].ID != before[3].ID {
		t.Fatalf("reset %+v", restored)
	}
}

func TestGalleryCompositionInvariants(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []fluidui.Rect{{W: 1536, H: 1024}, {W: 900, H: 680}, {W: 680, H: 420}, {W: 1536, H: 1024}} {
		if err = d.UI.Layout(size); err != nil {
			t.Fatal(err)
		}
		bounds := func(id string) fluidui.Rect {
			w, ok := d.UI.Lookup(id)
			if !ok {
				t.Fatalf("%q is missing at %+v", id, size)
			}
			return w.Bounds
		}
		board, gallery := bounds("board"), bounds("gallery")
		header, footer := bounds("header"), bounds("footer")
		sidebar := bounds("sidebar")
		top, secondary := bounds("dash-top"), bounds("dash-secondary")
		welcome, profile := bounds("gallery-hero"), bounds("profile-card")
		insights, services := bounds("insights"), bounds("services")
		tertiary := bounds("dash-tertiary")
		schedule, tasks := bounds("schedule"), bounds("tasks")
		calendar := bounds("schedule-calendar")
		curve, band := bounds("curve"), bounds("feature-band")
		charts, rail := bounds("charts"), bounds("feature-rail")
		shell, colors, states := bounds("shell"), bounds("colors"), bounds("states")
		contentWidth := board.W - 2*galleryBoardPadding
		if math.Abs(gallery.X-gallerySidebarWidth) > .01 || math.Abs(gallery.W-(size.W-gallerySidebarWidth)) > .01 {
			t.Fatalf("gallery anchor changed: %+v at %+v", gallery, size)
		}
		if math.Abs(sidebar.W-gallerySidebarWidth) > .01 || math.Abs(header.H-galleryHeaderHeight) > .01 || math.Abs(footer.H-galleryFooterHeight) > .01 {
			t.Fatalf("shell chrome lost its rhythm: header=%+v footer=%+v sidebar=%+v", header, footer, sidebar)
		}
		// The dashboard owns the first line: all three opening rows fill the board.
		if math.Abs(top.W-contentWidth) > .01 || math.Abs(secondary.W-contentWidth) > .01 || math.Abs(tertiary.W-contentWidth) > .01 {
			t.Fatalf("dashboard rows do not fill the board: top=%+v secondary=%+v tertiary=%+v content=%g", top, secondary, tertiary, contentWidth)
		}
		if math.Abs(top.Y-(board.Y+galleryBoardPadding)) > .01 {
			t.Fatalf("dashboard does not start at the board padding: top=%+v board=%+v", top, board)
		}
		if math.Abs(welcome.H-galleryHeroHeight) > .01 || math.Abs(profile.H-galleryHeroHeight) > .01 {
			t.Fatalf("opening cards lost their shared height: welcome=%+v profile=%+v", welcome, profile)
		}
		if math.Abs(insights.H-dashboardRowHeight) > .01 || math.Abs(services.H-dashboardRowHeight) > .01 {
			t.Fatalf("second dashboard row lost its height: insights=%+v services=%+v", insights, services)
		}
		if math.Abs(schedule.H-dashboardTertiaryHeight) > .01 || math.Abs(tasks.H-dashboardTertiaryHeight) > .01 {
			t.Fatalf("third dashboard row lost its height: schedule=%+v tasks=%+v", schedule, tasks)
		}
		if calendar.W <= 0 || calendar.H <= 0 {
			t.Fatalf("schedule calendar has no bounds at %+v: %+v", size, calendar)
		}
		if w, _ := d.UI.Lookup("schedule-calendar"); w == nil || w.Kind != fluidui.CalendarKind {
			t.Fatalf("schedule card must embed a real calendar, got %+v", w)
		}
		// At wide sizes the welcome card dominates beside the profile card; when
		// the board narrows the two cards wrap and each takes the full width.
		sameLine := math.Abs(welcome.W+profile.W+galleryGap-contentWidth) < .01
		if sameLine {
			if math.Abs(profile.X-(welcome.X+welcome.W+galleryGap)) > .01 || math.Abs(profile.Y-welcome.Y) > .01 {
				t.Fatalf("profile card is not beside the welcome card: welcome=%+v profile=%+v", welcome, profile)
			}
			if welcome.W <= profile.W {
				t.Fatalf("welcome card does not dominate the opening row: welcome=%+v profile=%+v", welcome, profile)
			}
		} else if math.Abs(welcome.W-contentWidth) > .01 || math.Abs(profile.W-contentWidth) > .01 || profile.Y < welcome.Y+welcome.H {
			t.Fatalf("narrow dashboard did not stack cleanly: welcome=%+v profile=%+v content=%g", welcome, profile, contentWidth)
		}
		sameSecondaryLine := math.Abs(insights.W+services.W+galleryGap-contentWidth) < .01
		if sameSecondaryLine {
			if math.Abs(services.X-(insights.X+insights.W+galleryGap)) > .01 || math.Abs(services.Y-insights.Y) > .01 {
				t.Fatalf("services panel is not beside the activity panel: insights=%+v services=%+v", insights, services)
			}
		} else if math.Abs(insights.W-contentWidth) > .01 || math.Abs(services.W-contentWidth) > .01 || services.Y < insights.Y+insights.H {
			t.Fatalf("narrow secondary dashboard did not stack cleanly: insights=%+v services=%+v content=%g", insights, services, contentWidth)
		}
		sameTertiaryLine := math.Abs(schedule.W+tasks.W+galleryGap-contentWidth) < .01
		if sameTertiaryLine {
			if math.Abs(tasks.X-(schedule.X+schedule.W+galleryGap)) > .01 || math.Abs(tasks.Y-schedule.Y) > .01 {
				t.Fatalf("tasks table is not beside the schedule card: schedule=%+v tasks=%+v", schedule, tasks)
			}
		} else if math.Abs(schedule.W-contentWidth) > .01 || math.Abs(tasks.W-contentWidth) > .01 || tasks.Y < schedule.Y+schedule.H {
			t.Fatalf("narrow tertiary dashboard did not stack cleanly: schedule=%+v tasks=%+v content=%g", schedule, tasks, contentWidth)
		}
		if secondary.Y < top.Y+top.H || tertiary.Y < secondary.Y+secondary.H || curve.Y < tertiary.Y+tertiary.H || curve.Y+curve.H > band.Y {
			t.Fatalf("dashboard rows, tone lab and feature band are out of order: top=%+v secondary=%+v tertiary=%+v curve=%+v band=%+v", top, secondary, tertiary, curve, band)
		}
		if math.Abs(band.W-contentWidth) > .01 || math.Abs(charts.H-galleryFeatureHeight) > .01 || charts.W <= 0 || rail.W <= 0 {
			t.Fatalf("feature band did not fill its line: band=%+v charts=%+v rail=%+v", band, charts, rail)
		}
		if charts.W > contentWidth+.01 || rail.W > contentWidth+.01 {
			t.Fatalf("feature band overflows the board at %+v: charts=%+v rail=%+v content=%g", size, charts, rail, contentWidth)
		}
		if shell.Y+shell.H > colors.Y || colors.Y+colors.H > states.Y {
			t.Fatalf("feature rail lost its stack: shell=%+v colors=%+v states=%+v", shell, colors, states)
		}
		for _, id := range []string{"brand-lockup", "gallery-context", "gallery-motion", "theme"} {
			if _, ok := d.UI.Lookup(id); !ok {
				t.Fatalf("gallery toolbar %q is missing at %+v", id, size)
			}
		}
		for _, group := range galleryNavigation {
			for _, item := range group.items {
				w, ok := d.UI.Lookup(item.id)
				if !ok {
					t.Fatalf("navigation target %q is missing", item.id)
				}
				if err = d.UI.ScrollTo("gallery", 0, w.Bounds.Y); err != nil {
					t.Fatalf("scroll to %q: %v", item.id, err)
				}
			}
		}
		_ = d.UI.ScrollTo("gallery", 0, 0)
	}
}

func TestDashboardProfileQuickSettings(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err = d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	var themed []bool
	d.OnTheme = func(dark bool) { themed = append(themed, dark) }

	for _, id := range []string{
		"profile-avatar", "profile-name", "profile-role", "profile-address",
		"profile-notifications", "profile-email", "profile-theme-row", "profile-dark",
		"profile-language", "profile-manage",
		"service-drive", "service-git", "service-slack",
		"schedule", "schedule-calendar", "schedule-title", "schedule-hours", "schedule-set",
		"tasks", "tasks-tabs", "tasks-title-text", "tasks-header", "tasks-rows",
		"tasks-accept", "tasks-reject", "tasks-footer-count", "tasks-prev", "tasks-next",
	} {
		if _, ok := d.UI.Lookup(id); !ok {
			t.Fatalf("dashboard profile element %q is missing", id)
		}
	}

	email, _ := d.UI.Lookup("profile-email")
	if !email.Checked {
		t.Fatal("email notifications should start enabled")
	}
	if err = d.UI.Focus("profile-email"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if email.Checked || d.message.Text != "Email notifications muted" {
		t.Fatalf("email toggle: checked=%t status=%q", email.Checked, d.message.Text)
	}

	// The profile switch and the header switch are one theme control.
	headerTheme, _ := d.UI.Lookup("theme")
	profileTheme, _ := d.UI.Lookup("profile-dark")
	if !headerTheme.Checked || !profileTheme.Checked {
		t.Fatal("dark mode should start enabled in both switches")
	}
	if err = d.UI.Focus("profile-dark"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if d.Dark || headerTheme.Checked || profileTheme.Checked {
		t.Fatalf("profile switch did not update the theme: dark=%t header=%t profile=%t", d.Dark, headerTheme.Checked, profileTheme.Checked)
	}
	if len(themed) != 1 || themed[0] {
		t.Fatalf("profile switch did not forward the theme: %v", themed)
	}
	if err = d.UI.Focus("theme"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if !d.Dark || !headerTheme.Checked || !profileTheme.Checked || len(themed) != 2 || !themed[1] {
		t.Fatalf("header switch did not update the profile card: dark=%t header=%t profile=%t themes=%v", d.Dark, headerTheme.Checked, profileTheme.Checked, themed)
	}

	// The integration rows are real buttons with live status.
	if err = d.UI.Focus("service-drive"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if !strings.Contains(d.message.Text, "Drive") {
		t.Fatalf("service row did not activate: %q", d.message.Text)
	}

	language, _ := d.UI.Lookup("profile-language")
	if language.Kind != fluidui.SelectKind {
		t.Fatalf("language quick setting is not a native select: %q", language.Kind)
	}

	// The painted dashboard surfaces still describe themselves to assistive
	// technology, and the avatar keeps the signed-in identity.
	for id, want := range map[string]string{
		"gallery-hero": "1,284 sessions",
		"insights":     "86% GPU budget",
		"schedule":     "Selected range 10 to 12 October 2026",
		"tasks":        "Five of twelve tasks",
	} {
		w, _ := d.UI.Lookup(id)
		if w.Accessibility == nil || !strings.Contains(w.Accessibility.Description, want) {
			t.Fatalf("%s accessibility description = %+v", id, w.Accessibility)
		}
	}
	avatar, _ := d.UI.Lookup("profile-avatar")
	if avatar.Accessibility == nil || avatar.Accessibility.Label == nil || *avatar.Accessibility.Label != "Avery Quinn, signed in" {
		t.Fatalf("profile avatar accessibility = %+v", avatar.Accessibility)
	}
	if err = d.UI.Focus("profile-manage"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	settings, _ := d.UI.Lookup("settings")
	if !settings.Open {
		t.Fatal("manage account did not open the settings dialog")
	}
	d.UI.KeyDown(fluidui.KeyEscape, false)
}

func TestWorkflowDemo(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	if d.workflow == nil {
		t.Fatal("workflow was not mounted")
	}
	canvas, ok := d.UI.Lookup("workflow-canvas")
	if !ok || canvas.Kind != fluidui.FlowKind || canvas.Flow == nil {
		t.Fatalf("workflow canvas = %+v", canvas)
	}
	if len(d.workflow.Nodes()) != 6 || len(d.workflow.Edges()) != 7 {
		t.Fatalf("workflow data = %d nodes, %d edges", len(d.workflow.Nodes()), len(d.workflow.Edges()))
	}
	panel, _ := d.UI.Lookup("workflow")
	if err := d.UI.ScrollTo("gallery", 0, panel.Bounds.Y); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
		t.Fatal(err)
	}
	d.workflow.SetViewport(flow.Viewport{Zoom: 1})
	bounds, ok := d.UI.Bounds("workflow-canvas")
	if !ok || bounds.W <= 0 || bounds.Y < 0 || bounds.Y > 1024 {
		t.Fatalf("workflow canvas is not visible: %+v", bounds)
	}
	// The trigger node is at (0,100) with a 180x68 card. Click its center.
	x, y := bounds.X+90, bounds.Y+134
	d.UI.PointerDown(x, y)
	d.UI.PointerUp(x, y)
	if d.message.Text != "Workflow node: Webhook" {
		t.Fatalf("workflow node click: %q", d.message.Text)
	}
	if selected := d.workflow.State().SelectedNodes; len(selected) != 1 || selected[0] != "trigger" {
		t.Fatalf("workflow selection = %v", selected)
	}
	before := d.workflow.Viewport()
	panX, panY := bounds.X+bounds.W/2, bounds.Y+bounds.H-20
	d.UI.PointerDown(panX, panY)
	d.UI.PointerMove(panX-30, panY-30)
	d.UI.PointerUp(panX-30, panY-30)
	after := d.workflow.Viewport()
	if after.X == before.X || after.Y == before.Y {
		t.Fatalf("workflow pan: %+v -> %+v", before, after)
	}
	if err := d.UI.Focus("workflow-canvas"); err != nil {
		t.Fatal(err)
	}
	zoom := d.workflow.Viewport().Zoom
	d.UI.Wheel(bounds.X+bounds.W/2, bounds.Y+bounds.H/2, 0, -100)
	if d.workflow.Viewport().Zoom <= zoom {
		t.Fatal("workflow wheel did not zoom in")
	}
	found := false
	for _, node := range d.UI.AccessibilityTree() {
		if node.WidgetID == "workflow-canvas" {
			found = strings.Contains(node.Name, "FluidUI workflow builder")
			break
		}
	}
	if !found {
		t.Fatal("workflow is missing its accessible group name")
	}
}
