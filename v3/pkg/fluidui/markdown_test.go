package fluidui

import (
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
)

const markdownFixture = `# Native Markdown

A paragraph with **bold**, *italic*, ` + "`inline code`" + `, and a [link](https://example.com/docs).

> A quoted line with [another link](mailto:team@example.com).

## Lists

- First item
- Second item
  - Nested item

1. Ordered one
2. Ordered two

` + "```go" + `
func main() {
	fmt.Println("hello")
}
` + "```" + `

---

<div onclick="alert(1)">raw HTML stays text</div>
`

type markdownPaintRecorder struct {
	*recordingGPU
	textRects  []Rect
	textLabels []string
	fillRects  []Rect
}

func (g *markdownPaintRecorder) Fill(bounds Rect, radius float64, ink color.Color) {
	g.fillRects = append(g.fillRects, bounds)
	g.recordingGPU.Fill(bounds, radius, ink)
}

func (g *markdownPaintRecorder) Text(bounds Rect, text string, size float64, weight int, ink color.Color, center bool, spacing float64) {
	g.textRects = append(g.textRects, bounds)
	g.textLabels = append(g.textLabels, text)
	g.recordingGPU.Text(bounds, text, size, weight, ink, center, spacing)
}

func TestMarkdownParsesCommonBlocksAndInlineStyles(t *testing.T) {
	doc := parseMarkdown(markdownFixture)
	if len(doc.blocks) < 8 {
		t.Fatalf("parsed %d blocks, want representative document", len(doc.blocks))
	}
	if doc.blocks[0].kind != markdownHeading || doc.blocks[0].level != 1 {
		t.Fatalf("first block = %+v, want level-1 heading", doc.blocks[0])
	}
	var paragraph, quote, list, ordered, code, rule, raw bool
	for _, block := range doc.blocks {
		switch block.kind {
		case markdownParagraph:
			paragraph = true
			styles := map[string]bool{}
			for _, span := range block.spans {
				styles["bold"] = styles["bold"] || span.bold
				styles["italic"] = styles["italic"] || span.italic
				styles["code"] = styles["code"] || span.code
				styles["link"] = styles["link"] || span.link != ""
			}
			for _, style := range []string{"bold", "italic", "code", "link"} {
				if !styles[style] {
					t.Fatalf("paragraph is missing %s inline style", style)
				}
			}
		case markdownQuote:
			quote = true
			if len(block.children) == 0 {
				t.Fatal("quote has no parsed children")
			}
		case markdownList:
			if block.ordered {
				ordered = true
			} else {
				list = true
			}
		case markdownCode:
			code = block.lang == "go" && len(block.code) > 2
		case markdownThematicBreak:
			rule = true
		case markdownHTML:
			raw = strings.Contains(block.text, "<div")
		}
	}
	for name, found := range map[string]bool{"paragraph": paragraph, "quote": quote, "list": list, "ordered list": ordered, "code": code, "rule": rule, "raw HTML": raw} {
		if !found {
			t.Errorf("missing %s block", name)
		}
	}
	if len(doc.links) != 2 {
		t.Fatalf("links = %d, want 2", len(doc.links))
	}
	if doc.links[0].url != "https://example.com/docs" || doc.links[0].label != "link" {
		t.Fatalf("first link = %+v", doc.links[0])
	}
}

func TestMarkdownListEndsAtBlankLine(t *testing.T) {
	doc := parseMarkdown("- one\n\nOutside paragraph\n\n- two")
	if len(doc.blocks) != 3 {
		t.Fatalf("blocks = %d, want list, paragraph, list: %+v", len(doc.blocks), doc.blocks)
	}
	if doc.blocks[0].kind != markdownList || doc.blocks[1].kind != markdownParagraph || doc.blocks[2].kind != markdownList {
		t.Fatalf("unexpected block sequence: %+v", doc.blocks)
	}
	if got := doc.blocks[1].text; got != "Outside paragraph" {
		t.Fatalf("paragraph = %q", got)
	}
}

func TestMarkdownRejectsActiveContentLinks(t *testing.T) {
	doc := parseMarkdown("[click](javascript:alert(1)) [data](data:text/html,<script>) [ok](https://example.com) ![image](https://example.com/a.png)")
	if len(doc.links) != 1 || doc.links[0].url != "https://example.com" {
		t.Fatalf("unsafe links were retained: %+v", doc.links)
	}
	for _, block := range doc.blocks {
		for _, span := range block.spans {
			if span.link == "" && span.linkIndex != -1 {
				t.Fatalf("plain span %q was indexed as a link: %d", span.text, span.linkIndex)
			}
		}
	}
	foundImageAlt := false
	for _, block := range doc.blocks {
		for _, span := range block.spans {
			foundImageAlt = foundImageAlt || span.image && span.text == "image" && span.link == ""
		}
	}
	if !foundImageAlt {
		t.Fatal("image alt text was not retained without a link")
	}
	for _, block := range doc.blocks {
		for _, span := range block.spans {
			if strings.Contains(span.link, "javascript:") || strings.Contains(span.link, "data:") {
				t.Fatalf("unsafe scheme leaked into a span: %+v", span)
			}
		}
	}
}

func TestMarkdownViewerLayoutAndLinkActivation(t *testing.T) {
	ui := NewUI()
	opened := ""
	view, err := ui.AddMarkdownView(MarkdownViewOptions{ID: "markdown-demo", Text: markdownFixture, OnLink: func(url string) { opened = url }})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 520, H: 760}); err != nil {
		t.Fatal(err)
	}
	content := view.content
	if content == nil || content.Bounds.H < 300 || content.Bounds.W <= 0 {
		t.Fatalf("markdown content was not measured: %+v", content.Bounds)
	}
	if view.layout == nil || len(view.layout.code) != 1 || len(view.layout.lines) == 0 {
		t.Fatalf("layout is incomplete: %+v", view.layout)
	}
	if len(view.document.links) != 2 || len(view.linkWidgets) != 2 {
		t.Fatalf("links/widgets = %d/%d, want 2", len(view.document.links), len(view.linkWidgets))
	}

	if err = ui.Focus(view.linkWidgets[0].ID); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if opened != "https://example.com/docs" {
		t.Fatalf("keyboard activation opened %q", opened)
	}

	rect := view.layout.links[0].rects[0]
	world := ui.worldBounds(content)
	ui.PointerDown(world.X+rect.X+2, world.Y+rect.Y+rect.H/2)
	ui.PointerUp(world.X+rect.X+2, world.Y+rect.Y+rect.H/2)
	if opened != "https://example.com/docs" {
		t.Fatalf("pointer activation opened %q", opened)
	}

	var accessible bool
	for _, node := range ui.AccessibilityTree() {
		if node.WidgetID == view.linkWidgets[0].ID {
			accessible = node.Role == AccessibilityLink && node.Name == "link"
		}
	}
	if !accessible {
		t.Fatal("link is missing from the accessibility tree")
	}
}

func TestMarkdownViewerReflowsAndReplacesText(t *testing.T) {
	ui := NewUI()
	host := idFlexColumn("markdown-host").Fluid().Height(Percent(100)).Gap(8)
	if err := ui.AddTree(host); err != nil {
		t.Fatal(err)
	}
	view, err := ui.AddMarkdownView(MarkdownViewOptions{
		ID: "markdown-reflow", Parent: "markdown-host",
		Text:   strings.Repeat("[a long linked phrase](https://example.com) with wrapping words. ", 8),
		Flex:   &FlexStyle{Width: Percent(100), Height: Px(400)},
		OnLink: func(string) {},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 640, H: 500}); err != nil {
		t.Fatal(err)
	}
	narrow := view.content.Bounds.H
	if err = ui.Layout(Rect{W: 280, H: 500}); err != nil {
		t.Fatal(err)
	}
	if view.content.Bounds.H <= narrow {
		t.Fatalf("narrow layout did not grow: %v then %v", narrow, view.content.Bounds.H)
	}
	if len(view.document.links) != 8 {
		t.Fatalf("links = %d, want 8", len(view.document.links))
	}
	if err = view.SetText("## Replaced\n\nNo links here."); err != nil {
		t.Fatal(err)
	}
	if len(view.linkWidgets) != 0 {
		t.Fatalf("SetText retained %d link widgets", len(view.linkWidgets))
	}
	if err = ui.Layout(Rect{W: 640, H: 500}); err != nil {
		t.Fatal(err)
	}
	if view.document.blocks[0].kind != markdownHeading || view.document.blocks[0].level != 2 {
		t.Fatalf("replacement text was not reparsed: %+v", view.document.blocks)
	}
}

func TestMarkdownViewerIgnoresRawHTMLLinks(t *testing.T) {
	ui := NewUI()
	view, err := ui.AddMarkdownView(MarkdownViewOptions{
		ID: "markdown-html", Text: `<a href="javascript:alert(1)">do not run</a>`,
		OnLink: func(string) {},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	if len(view.linkWidgets) != 0 {
		t.Fatal("raw HTML produced an activatable link")
	}
	if !strings.Contains(*view.content.Accessibility.Label, "javascript:alert(1)") {
		t.Fatal("raw HTML source is not preserved as text")
	}
}

func TestMarkdownViewerPaintsThroughGPUPrimitives(t *testing.T) {
	r, backend := gpuRoutingRenderer(t, 800, 640, 1, NeutralDark())
	ui := NewUI()
	ui.MeasureWidget = r.MeasureWidget
	view, err := ui.AddMarkdownView(MarkdownViewOptions{
		ID: "markdown-paint", Text: markdownFixture, Bounds: Rect{W: 760, H: 600},
		Flex:   &FlexStyle{Width: Px(760), Height: Px(600)},
		OnLink: func(string) {},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 800, H: 640}); err != nil {
		t.Fatal(err)
	}
	ui.Draw(r)
	if backend.texts == 0 || backend.fills == 0 {
		t.Fatalf("markdown paint dispatched %d texts and %d fills", backend.texts, backend.fills)
	}
	if view.layout == nil || len(view.layout.code) != 1 {
		t.Fatal("code block was not prepared for paint")
	}
}

func TestMarkdownViewerPaintTracksWidgetOriginAndScroll(t *testing.T) {
	backend := &markdownPaintRecorder{recordingGPU: &recordingGPU{width: 800, height: 640, scale: 1, opacity: 1}}
	r, err := newGPURenderer(800, 640, 1, NeutralDark(), backend)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	ui := NewUI()
	ui.MeasureWidget = r.MeasureWidget
	view, err := ui.AddMarkdownView(MarkdownViewOptions{
		ID: "markdown-offset", Text: markdownFixture,
		Bounds: Rect{X: 123, Y: 97, W: 420, H: 230},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 800, H: 640}); err != nil {
		t.Fatal(err)
	}
	if view.layout == nil || len(view.layout.lines) == 0 {
		t.Fatal("Markdown layout was not prepared")
	}

	for _, scrollY := range []float64{0, 80} {
		if err := ui.ScrollTo(view.root.ID, 0, scrollY); err != nil {
			t.Fatal(err)
		}
		backend.textRects, backend.fillRects, backend.textLabels = nil, nil, nil
		ui.Draw(r)
		if len(backend.textRects) == 0 {
			t.Fatal("Markdown paint submitted no text")
		}
		origin := ui.worldBounds(view.content)
		line, run := view.layout.lines[0], view.layout.lines[0].runs[0]
		wantText := Rect{origin.X + run.x, origin.Y + line.y, run.w, line.h}
		foundText := false
		for i, label := range backend.textLabels {
			if label == run.text && backend.textRects[i] == wantText {
				foundText = true
				break
			}
		}
		if !foundText {
			t.Fatalf("Markdown text %q at scroll %g was not painted at %+v", run.text, scrollY, wantText)
		}
		var codeBox *markdownBox
		for i := range view.layout.boxes {
			if view.layout.boxes[i].kind == markdownBoxCode {
				codeBox = &view.layout.boxes[i]
				break
			}
		}
		if codeBox == nil {
			t.Fatal("fixture did not produce a code block background")
		}
		wantBox := offsetMarkdownRect(codeBox.rect, origin)
		found := false
		for _, got := range backend.fillRects {
			if got == wantBox {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("Markdown code background at scroll %g did not follow content origin %+v", scrollY, wantBox)
		}
	}
}

func TestMarkdownViewerActivatesWrappedLinkRects(t *testing.T) {
	ui := NewUI()
	opened := ""
	view, err := ui.AddMarkdownView(MarkdownViewOptions{
		ID: "markdown-wrapped-link", Bounds: Rect{X: 40, Y: 30, W: 220, H: 90},
		Text:   "[a long linked phrase that wraps across several lines in a narrow viewport](https://example.com/wrapped)",
		OnLink: func(url string) { opened = url },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 220, H: 300}); err != nil {
		t.Fatal(err)
	}
	if len(view.layout.links) != 1 || len(view.layout.links[0].rects) < 2 {
		t.Fatalf("link did not wrap: %+v", view.layout.links)
	}
	if err := ui.ScrollTo(view.root.ID, 0, 20); err != nil {
		t.Fatal(err)
	}
	rect := view.layout.links[0].rects[1]
	world := ui.worldBounds(view.content)
	x, y := world.X+rect.X+2, world.Y+rect.Y+rect.H/2
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if opened != "https://example.com/wrapped" {
		t.Fatalf("wrapped link rect activation opened %q", opened)
	}
}

func TestMarkdownParsesPipeTableAlignmentAndEscapedPipes(t *testing.T) {
	doc := parseMarkdown("| Name | Qty | Notes |\n| :--- | ---: | :---: |\n| alpha \\| beta | 1 | [docs](https://example.com/docs) |\n| gamma | 20 | no link |")
	if len(doc.blocks) != 1 || doc.blocks[0].kind != markdownTable {
		t.Fatalf("blocks = %+v, want one table", doc.blocks)
	}
	table := doc.blocks[0].table
	if table == nil || len(table.header) != 3 || len(table.rows) != 2 {
		t.Fatalf("table = %+v, want 3 header cells and 2 rows", table)
	}
	if table.align[0] != markdownTableLeft || table.align[1] != markdownTableRight || table.align[2] != markdownTableCenter {
		t.Fatalf("alignment = %v", table.align)
	}
	if got := markdownTableCellText(table.header[0]); got != "Name" {
		t.Fatalf("header cell = %q", got)
	}
	if got := markdownTableCellText(table.rows[0][0]); got != "alpha | beta" {
		t.Fatalf("escaped pipe cell = %q", got)
	}
	if got := markdownTableCellText(table.rows[1][0]); got != "gamma" {
		t.Fatalf("body cell = %q", got)
	}
	if len(doc.tables) != 1 {
		t.Fatalf("document table count = %d", len(doc.tables))
	}
	if len(doc.links) != 1 || doc.links[0].url != "https://example.com/docs" || doc.links[0].label != "docs" {
		t.Fatalf("table link index = %+v", doc.links)
	}
}

func TestMarkdownMalformedTablesRemainText(t *testing.T) {
	for _, source := range []string{
		"| A | B |\n| --- |\nMalformed stays readable.",
		"Not | a table\nwithout a delimiter",
		"| A | B |\n| --- | nope |\nstill text",
	} {
		doc := parseMarkdown(source)
		if len(doc.blocks) == 0 || doc.blocks[0].kind == markdownTable {
			t.Fatalf("malformed table parsed as a table: %q -> %+v", source, doc.blocks)
		}
		if !strings.Contains(doc.blocks[0].text, "|") && !strings.Contains(source, "|") {
			t.Fatalf("malformed table lost its literal text: %+v", doc.blocks[0])
		}
	}
}

func findMarkdownRun(layout *markdownLayout, text string) (markdownRun, markdownLine, bool) {
	for _, line := range layout.lines {
		for _, run := range line.runs {
			if run.text == text {
				return run, line, true
			}
		}
	}
	return markdownRun{}, markdownLine{}, false
}

func TestMarkdownTableLayoutAlignmentAndNarrowViewport(t *testing.T) {
	ui := NewUI()
	host := idFlexColumn("markdown-table-host").Fluid().Height(Percent(100))
	if err := ui.AddTree(host); err != nil {
		t.Fatal(err)
	}
	view, err := ui.AddMarkdownView(MarkdownViewOptions{
		ID: "markdown-table-layout", Parent: "markdown-table-host",
		Text: "| Left | Center | Right |\n| :--- | :---: | ---: |\n| aa | bb | 99 |\n| a longer left cell | cc | 7 |",
		Flex: &FlexStyle{Width: Percent(100), Height: Px(400)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	if view.layout == nil || len(view.layout.tables) != 1 {
		t.Fatalf("table layout = %+v", view.layout)
	}
	table := view.layout.tables[0]
	if len(table.columnX) != 3 || len(table.rowY) != 3 || table.h <= 0 {
		t.Fatalf("table geometry = %+v", table)
	}
	left, _, ok := findMarkdownRun(view.layout, "aa")
	if !ok {
		t.Fatal("left-aligned cell text was not laid out")
	}
	right, _, ok := findMarkdownRun(view.layout, "99")
	if !ok {
		t.Fatal("right-aligned cell text was not laid out")
	}
	leftCell := table.cellRect(1, 0)
	rightCell := table.cellRect(1, 2)
	if left.x != leftCell.X+8 {
		t.Fatalf("left cell x = %g, want content start %g", left.x, leftCell.X+8)
	}
	if got, want := right.x+right.w, rightCell.X+rightCell.W-8; math.Abs(got-want) > .5 {
		t.Fatalf("right cell end = %g, want %g", got, want)
	}

	if err = ui.Layout(Rect{W: 180, H: 400}); err != nil {
		t.Fatal(err)
	}
	table = view.layout.tables[0]
	if table.w > 180-32+0.5 {
		t.Fatalf("narrow table width = %g, exceeds content width", table.w)
	}
	for column := range table.columnX {
		if table.columnX[column]+table.columnW[column] > table.x+table.w+0.5 {
			t.Fatalf("column %d exceeds table: %+v", column, table)
		}
	}
	for _, line := range view.layout.lines {
		for _, run := range line.runs {
			if run.clip.W <= 0 {
				continue
			}
			if run.x < run.clip.X-0.5 || run.x+run.w > run.clip.X+run.clip.W+0.5 {
				t.Fatalf("run %q escapes its cell clip: run=%+v clip=%+v", run.text, run, run.clip)
			}
		}
	}
}

func TestMarkdownTableKeyboardNavigationAndAccessibility(t *testing.T) {
	ui := NewUI()
	view, err := ui.AddMarkdownView(MarkdownViewOptions{
		ID:   "markdown-table-keys",
		Text: "| Left | Center | Right |\n| :--- | :---: | ---: |\n| aa | bb | 99 |",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 520, H: 320}); err != nil {
		t.Fatal(err)
	}
	if len(view.tableWidgets) != 1 {
		t.Fatalf("table widgets = %d", len(view.tableWidgets))
	}
	tableWidget := view.tableWidgets[0]
	if err = ui.Focus(tableWidget.ID); err != nil {
		t.Fatal(err)
	}
	if got := *tableWidget.Accessibility.Label; !strings.Contains(got, "row 1 of 2, column 1 of 3, column header: Left") {
		t.Fatalf("initial table label = %q", got)
	}
	ui.KeyDown(KeyRight, false)
	if got := *tableWidget.Accessibility.Label; !strings.Contains(got, "column 2 of 3, column header: Center") {
		t.Fatalf("right navigation label = %q", got)
	}
	ui.KeyDown(KeyDown, false)
	if got := *tableWidget.Accessibility.Label; !strings.Contains(got, "row 2 of 2, column 2 of 3, cell: bb") {
		t.Fatalf("down navigation label = %q", got)
	}
	ui.KeyDown(KeyEnd, false)
	if got := *tableWidget.Accessibility.Label; !strings.Contains(got, "column 3 of 3, cell: 99") {
		t.Fatalf("end navigation label = %q", got)
	}
	ui.KeyDown(KeyUp, false)
	if got := *tableWidget.Accessibility.Label; !strings.Contains(got, "column header: Right") {
		t.Fatalf("up navigation label = %q", got)
	}
	found := false
	for _, node := range ui.AccessibilityTree() {
		if node.WidgetID == tableWidget.ID {
			found = node.Role == AccessibilityGroup && node.Name == *tableWidget.Accessibility.Label
		}
	}
	if !found {
		t.Fatal("table navigation target is missing from the accessibility tree")
	}
}

func TestMarkdownTablePreservesLinkHitRegions(t *testing.T) {
	ui := NewUI()
	opened := ""
	view, err := ui.AddMarkdownView(MarkdownViewOptions{
		ID:   "markdown-table-link",
		Text: "| Item | Link |\n| :--- | :---: |\n| docs | [open](https://example.com/table) |",
		OnLink: func(url string) {
			opened = url
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 420, H: 240}); err != nil {
		t.Fatal(err)
	}
	if len(view.document.links) != 1 || len(view.linkWidgets) != 1 {
		t.Fatalf("table link widgets = %d/%d", len(view.document.links), len(view.linkWidgets))
	}
	rect := view.layout.links[0].rects[0]
	for _, table := range view.layout.tables {
		inside := false
		for row := range table.rowY {
			for column := range table.columnX {
				cell := table.cellRect(row, column)
				inside = inside || rect.X >= cell.X && rect.X+rect.W <= cell.X+cell.W && rect.Y >= cell.Y && rect.Y+rect.H <= cell.Y+cell.H
			}
		}
		if !inside {
			t.Fatalf("link rect %+v is outside every table cell", rect)
		}
	}

	if err = ui.Focus(view.linkWidgets[0].ID); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if opened != "https://example.com/table" {
		t.Fatalf("keyboard link activation opened %q", opened)
	}
	world := ui.worldBounds(view.content)
	x, y := world.X+rect.X+2, world.Y+rect.Y+rect.H/2
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if opened != "https://example.com/table" {
		t.Fatalf("pointer link activation opened %q", opened)
	}
}

func TestMarkdownTablePaintsHeaderAndCells(t *testing.T) {
	backend := &markdownPaintRecorder{recordingGPU: &recordingGPU{width: 640, height: 480, scale: 1, opacity: 1}}
	r, err := newGPURenderer(640, 480, 1, NeutralDark(), backend)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	ui := NewUI()
	ui.MeasureWidget = r.MeasureWidget
	view, err := ui.AddMarkdownView(MarkdownViewOptions{
		ID: "markdown-table-paint", Text: "| Head | Value |\n| --- | ---: |\n| cell | 42 |",
		Bounds: Rect{W: 520, H: 240},
		Flex:   &FlexStyle{Width: Px(520), Height: Px(240)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 640, H: 480}); err != nil {
		t.Fatal(err)
	}
	ui.Draw(r)
	origin := ui.worldBounds(view.content)
	table := view.layout.tables[0]
	header := offsetMarkdownRect(table.cellRect(0, 0), origin)
	foundHeader := false
	for _, rect := range backend.fillRects {
		if rect.X <= header.X && rect.Y <= header.Y && rect.X+rect.W >= header.X+header.W && rect.Y+rect.H >= header.Y+header.H {
			foundHeader = true
		}
	}
	if !foundHeader {
		t.Fatalf("table header background was not painted under %+v", header)
	}
	labels := strings.Join(backend.textLabels, " ")
	for _, want := range []string{"Head", "Value", "cell", "42"} {
		if !strings.Contains(labels, want) {
			t.Fatalf("painted labels %q are missing %q", labels, want)
		}
	}
}

// The words of a code span and the spaces between them are in one box, not each in its
// own. Another span has another box, and so has the part of a span on the next line.
func TestMarkdownCodeSpansHaveOneBoxEach(t *testing.T) {
	const text = "Use `pair pack  now` or `pair` `unpack`."
	for _, test := range []struct {
		text  string
		width float64
		want  []string
	}{
		{text, 1000, []string{"pair pack  now", "pair", "unpack"}},
		{text, 150, []string{"pair ", "pack  now", "pair", "unpack"}},
		{"Use `pair`**`unpack`**`info x`.", 1000, []string{"pair", "unpack", "info x"}}, // nothing between them
	} {
		ui := NewUI()
		ui.MeasureWidget = func(w *Widget) (float64, float64) { return float64(len(w.Text)) * 10, 20 }
		bounds := Rect{W: test.width, H: 1000}
		view, err := ui.AddMarkdownView(MarkdownViewOptions{ID: "code", Text: test.text, Bounds: bounds})
		if err != nil {
			t.Fatal(err)
		}
		if err := ui.Layout(bounds); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, box := range view.layout.boxes {
			if box.kind != markdownBoxInlineCode {
				continue
			}
			var text string
			for _, line := range view.layout.lines {
				for _, run := range line.runs {
					if line.y == box.rect.Y-1 && run.x >= box.rect.X && run.x+run.w <= box.rect.X+box.rect.W {
						text += run.text
					}
				}
			}
			got = append(got, text)
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("%q, %v wide: the boxes hold %q, want %q", test.text, test.width, got, test.want)
		}
	}
}
