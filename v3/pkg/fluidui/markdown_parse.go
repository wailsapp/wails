package fluidui

import (
	"html"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// markdownBlockKind is the parsed block vocabulary. The viewer keeps the
// syntax deliberately close to CommonMark's common subset rather than
// implementing an HTML or JavaScript execution model.
type markdownBlockKind uint8

const (
	markdownParagraph markdownBlockKind = iota
	markdownHeading
	markdownCode
	markdownQuote
	markdownList
	markdownTable
	markdownThematicBreak
	markdownHTML
)

// markdownTableAlign is the column alignment declared by a pipe table's
// delimiter row. The supported table subset is intentionally small: one header
// row, a delimiter row, body rows separated by unescaped pipes, and inline
// Markdown inside cells. There are no spans, captions, or nested block cells.
type markdownTableAlign uint8

const (
	markdownTableLeft markdownTableAlign = iota
	markdownTableCenter
	markdownTableRight
)

type markdownTableCell struct {
	text  string
	spans []markdownInline
}

type markdownTableData struct {
	header []markdownTableCell
	rows   [][]markdownTableCell
	align  []markdownTableAlign
}

type markdownInline struct {
	text   string
	bold   bool
	italic bool
	strike bool
	code   bool
	html   bool
	image  bool
	// imageSource is the untrusted destination of an image span. The viewer
	// decides whether it can be loaded; an unsafe source still shows alt text.
	imageSource string
	link        string
	// linkIndex is assigned after parsing so consecutive runs of the same
	// link share one activation target.
	linkIndex int
}

type markdownBlock struct {
	kind             markdownBlockKind
	level            int
	text             string
	spans            []markdownInline
	lang             string
	code             []string
	ordered          bool
	start            int
	items            []markdownListItem
	children         []markdownBlock
	table            *markdownTableData
	srcStart, srcEnd int
	srcAvailable     bool
}

type markdownListItem struct {
	blocks []markdownBlock
	task   markdownTask
}

// markdownTask is a GitHub task list item's box: "- [ ] to do", "- [x] done".
type markdownTask uint8

const (
	markdownNoTask markdownTask = iota
	markdownTaskOpen
	markdownTaskDone
)

// markdownTakeTask finds a task list marker as GitHub does: after the item's
// blocks are parsed, at the start of its first block when that is a
// paragraph, "[ ]", "[x]" or "[X]" then whitespace. Its text after the marker
// stays paragraph text, so "- [ ] # x" is a task reading "# x", never a
// heading. The marker comes off the paragraph.
func markdownTakeTask(blocks []markdownBlock) markdownTask {
	if len(blocks) == 0 || blocks[0].kind != markdownParagraph {
		return markdownNoTask
	}
	text := blocks[0].text
	if len(text) < 4 || text[0] != '[' || text[2] != ']' || (text[3] != ' ' && text[3] != '\t' && text[3] != '\n') {
		return markdownNoTask
	}
	task := markdownTaskOpen
	switch text[1] {
	case ' ':
	case 'x', 'X':
		task = markdownTaskDone
	default:
		return markdownNoTask
	}
	rest := strings.TrimLeft(text[4:], " \t\n")
	blocks[0].text, blocks[0].spans = rest, parseMarkdownInline(rest)
	return task
}

type markdownLinkRef struct{ url, label string }

type markdownDocument struct {
	blocks []markdownBlock
	links  []markdownLinkRef
	tables []*markdownBlock
	source string
}

func parseMarkdown(source string) markdownDocument {
	source = normalizeMarkdownSource(source)
	lines := strings.Split(source, "\n")
	offsets := markdownLineOffsets(lines)
	blocks := parseMarkdownBlocks(lines, offsets)
	doc := markdownDocument{blocks: blocks, source: source}
	doc.collectTables()
	doc.indexLinks()
	return doc
}

func (d *markdownDocument) collectTables() {
	var visit func([]markdownBlock)
	visit = func(blocks []markdownBlock) {
		for i := range blocks {
			block := &blocks[i]
			if block.kind == markdownTable && block.table != nil {
				d.tables = append(d.tables, block)
			}
			visit(block.children)
			for j := range block.items {
				visit(block.items[j].blocks)
			}
		}
	}
	visit(d.blocks)
}

func normalizeMarkdownSource(source string) string {
	source = strings.ReplaceAll(source, "\r\n", "\n")
	return strings.ReplaceAll(source, "\r", "\n")
}

func markdownLineOffsets(lines []string) []int {
	offsets := make([]int, len(lines))
	pos := 0
	for i, line := range lines {
		offsets[i] = pos
		pos += len(line)
		if i < len(lines)-1 {
			pos++ // the newline separating source lines
		}
	}
	return offsets
}

// parseMarkdownBlocks parses source lines. offsets is supplied for the original
// document and nil for quote or list buffers that no longer map one-to-one to
// source lines; in that case the enclosing block owns the source range.
func parseMarkdownBlocks(lines []string, offsets []int) []markdownBlock {
	var blocks []markdownBlock
	appendBlock := func(block markdownBlock, start, next int) {
		if offsets != nil && start >= 0 && start < len(offsets) {
			end := min(next-1, len(lines)-1)
			if end >= start {
				block.srcStart = offsets[start]
				block.srcEnd = offsets[end] + len(lines[end])
				block.srcAvailable = true
			}
		}
		blocks = append(blocks, block)
	}
	for i := 0; i < len(lines); {
		line := lines[i]
		if markdownBlank(line) {
			i++
			continue
		}
		start := i
		indent := markdownIndent(line)
		trimmed := strings.TrimSpace(line)
		if indent >= 4 {
			block, next := parseMarkdownIndentedCode(lines, i)
			appendBlock(block, start, next)
			i = next
			continue
		}
		if char, count, info, ok := markdownFence(line); ok {
			block, next := parseMarkdownFence(lines, i, char, count, info)
			appendBlock(block, start, next)
			i = next
			continue
		}
		if level, text, ok := markdownATXHeading(line); ok {
			appendBlock(markdownBlock{kind: markdownHeading, level: level, text: text, spans: parseMarkdownInline(text)}, start, i+1)
			i++
			continue
		}
		if markdownTableStart(lines, i) {
			block, next := parseMarkdownTable(lines, i)
			blocks = append(blocks, block)
			i = next
			continue
		}
		if i+1 < len(lines) {
			underline := strings.TrimSpace(lines[i+1])
			if markdownSetext(underline) && markdownIndent(lines[i+1]) <= 3 {
				level := 2
				if strings.HasPrefix(underline, "=") {
					level = 1
				}
				appendBlock(markdownBlock{kind: markdownHeading, level: level, text: trimmed, spans: parseMarkdownInline(trimmed)}, start, i+2)
				i += 2
				continue
			}
		}
		if markdownRule(trimmed) {
			appendBlock(markdownBlock{kind: markdownThematicBreak}, start, i+1)
			i++
			continue
		}
		if markdownQuoteStart(line) {
			block, next := parseMarkdownQuote(lines, i)
			appendBlock(block, start, next)
			i = next
			continue
		}
		if marker, ok := markdownListMarker(line); ok {
			block, next := parseMarkdownList(lines, i, marker.indent)
			appendBlock(block, start, next)
			i = next
			continue
		}
		if markdownHTMLStart(trimmed) {
			block, next := parseMarkdownHTMLBlock(lines, i)
			appendBlock(block, start, next)
			i = next
			continue
		}
		block, next := parseMarkdownParagraph(lines, i)
		appendBlock(block, start, next)
		i = next
	}
	return blocks
}

func parseMarkdownParagraph(lines []string, start int) (markdownBlock, int) {
	var parts []string
	i := start
	for i < len(lines) && !markdownBlank(lines[i]) {
		if i > start && markdownStartsBlock(lines, i) {
			break
		}
		parts = append(parts, strings.TrimLeft(lines[i], " \t"))
		i++
	}
	text := strings.Join(parts, "\n")
	return markdownBlock{kind: markdownParagraph, text: text, spans: parseMarkdownInline(text)}, i
}

// markdownTableStart reports whether two adjacent lines form the header and
// delimiter row of the supported pipe-table subset. A table needs at least one
// unescaped pipe and an identical cell count on both rows, so malformed input
// such as "Foo\n---" stays a setext heading and separator mismatches stay text.
func markdownTableStart(lines []string, start int) bool {
	if start+1 >= len(lines) || markdownIndent(lines[start]) > 3 {
		return false
	}
	header, ok := splitMarkdownTableRow(lines[start])
	if !ok || len(header) == 0 {
		return false
	}
	align, ok := parseMarkdownTableDelimiter(lines[start+1])
	return ok && len(align) == len(header)
}

func parseMarkdownTable(lines []string, start int) (markdownBlock, int) {
	headerText, _ := splitMarkdownTableRow(lines[start])
	align, _ := parseMarkdownTableDelimiter(lines[start+1])
	table := &markdownTableData{
		header: makeMarkdownTableCells(headerText),
		align:  align,
	}
	i := start + 2
	for i < len(lines) {
		line := lines[i]
		if markdownBlank(line) || markdownTableInterrupt(line) {
			break
		}
		texts, ok := splitMarkdownTableRow(line)
		if !ok || len(texts) == 0 {
			break
		}
		// GFM pads short rows and ignores cells beyond the delimiter's width.
		row := make([]markdownTableCell, len(align))
		for column := range row {
			if column < len(texts) {
				row[column] = makeMarkdownTableCell(texts[column])
			}
		}
		table.rows = append(table.rows, row)
		i++
	}
	var plain []string
	for _, cell := range table.header {
		plain = append(plain, cell.text)
	}
	for _, row := range table.rows {
		for _, cell := range row {
			plain = append(plain, cell.text)
		}
	}
	return markdownBlock{kind: markdownTable, text: strings.Join(plain, " | "), table: table}, i
}

func makeMarkdownTableCells(texts []string) []markdownTableCell {
	cells := make([]markdownTableCell, len(texts))
	for i, text := range texts {
		cells[i] = makeMarkdownTableCell(text)
	}
	return cells
}

func makeMarkdownTableCell(text string) markdownTableCell {
	return markdownTableCell{text: text, spans: parseMarkdownInline(text)}
}

// markdownTableInterrupt reports block starts that end a table body even when
// the line contains a pipe.
func markdownTableInterrupt(line string) bool {
	trimmed := strings.TrimSpace(line)
	if markdownIndent(line) >= 4 || markdownQuoteStart(line) || markdownRule(trimmed) || markdownHTMLStart(trimmed) {
		return true
	}
	if _, _, _, ok := markdownFence(line); ok {
		return true
	}
	if _, _, ok := markdownATXHeading(line); ok {
		return true
	}
	_, ok := markdownListMarker(line)
	return ok
}

// splitMarkdownTableRow splits on unescaped pipes and removes one optional
// leading or trailing pipe. Backslash escapes remain in the cell text so the
// inline parser can turn "\|" into a literal pipe.
func splitMarkdownTableRow(line string) ([]string, bool) {
	if markdownIndent(line) > 3 {
		return nil, false
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return nil, false
	}
	var cells []string
	start, pipes := 0, 0
	for i := 0; i < len(line); i++ {
		if line[i] == '\\' {
			if i+1 < len(line) {
				i++
			}
			continue
		}
		if line[i] == '|' {
			cells = append(cells, line[start:i])
			start = i + 1
			pipes++
		}
	}
	if pipes == 0 {
		return nil, false
	}
	cells = append(cells, line[start:])
	if len(cells) > 0 && strings.TrimSpace(cells[0]) == "" {
		cells = cells[1:]
	}
	if len(cells) > 0 && strings.TrimSpace(cells[len(cells)-1]) == "" {
		cells = cells[:len(cells)-1]
	}
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	if len(cells) == 0 {
		return nil, false
	}
	return cells, true
}

func parseMarkdownTableDelimiter(line string) ([]markdownTableAlign, bool) {
	cells, ok := splitMarkdownTableRow(line)
	if !ok || len(cells) == 0 {
		return nil, false
	}
	align := make([]markdownTableAlign, len(cells))
	for i, cell := range cells {
		cell = strings.TrimSpace(cell)
		left := strings.HasPrefix(cell, ":")
		right := strings.HasSuffix(cell, ":")
		core := strings.TrimSuffix(strings.TrimPrefix(cell, ":"), ":")
		if core == "" {
			return nil, false
		}
		for j := 0; j < len(core); j++ {
			if core[j] != '-' {
				return nil, false
			}
		}
		switch {
		case left && right:
			align[i] = markdownTableCenter
		case right:
			align[i] = markdownTableRight
		default:
			align[i] = markdownTableLeft
		}
	}
	return align, true
}

func parseMarkdownFence(lines []string, start int, char byte, count int, info string) (markdownBlock, int) {
	block := markdownBlock{kind: markdownCode}
	if fields := strings.Fields(info); len(fields) > 0 {
		block.lang = fields[0]
	}
	i := start + 1
	for i < len(lines) {
		if closeChar, closeCount, _, ok := markdownFence(lines[i]); ok && closeChar == char && closeCount >= count && strings.TrimSpace(strings.TrimLeft(lines[i], " \t")[closeCount:]) == "" {
			i++
			break
		}
		block.code = append(block.code, stripMarkdownIndent(lines[i], markdownIndent(lines[start])))
		i++
	}
	return block, i
}

func parseMarkdownIndentedCode(lines []string, start int) (markdownBlock, int) {
	block := markdownBlock{kind: markdownCode}
	i := start
	for i < len(lines) {
		if markdownBlank(lines[i]) {
			block.code = append(block.code, "")
			i++
			continue
		}
		if markdownIndent(lines[i]) < 4 {
			break
		}
		block.code = append(block.code, stripMarkdownIndent(lines[i], 4))
		i++
	}
	// Trailing blank lines are separators, not code.
	for len(block.code) > 0 && block.code[len(block.code)-1] == "" {
		block.code = block.code[:len(block.code)-1]
	}
	return block, i
}

func parseMarkdownQuote(lines []string, start int) (markdownBlock, int) {
	var inner []string
	i := start
	for i < len(lines) {
		line := lines[i]
		if markdownQuoteStart(line) {
			rest := strings.TrimLeft(line, " \t")[1:]
			if strings.HasPrefix(rest, " ") {
				rest = rest[1:]
			}
			inner = append(inner, rest)
			i++
			continue
		}
		if markdownBlank(line) {
			j := i + 1
			for j < len(lines) && markdownBlank(lines[j]) {
				j++
			}
			if j < len(lines) && markdownQuoteStart(lines[j]) {
				inner = append(inner, "")
				i = j
				continue
			}
		}
		break
	}
	return markdownBlock{kind: markdownQuote, children: parseMarkdownBlocks(inner, nil)}, i
}

func parseMarkdownList(lines []string, start, baseIndent int) (markdownBlock, int) {
	first, _ := markdownListMarker(lines[start])
	block := markdownBlock{kind: markdownList, ordered: first.ordered, start: first.number}
	i := start
	for i < len(lines) {
		marker, ok := markdownListMarker(lines[i])
		if !ok || marker.indent != baseIndent || marker.ordered != block.ordered {
			break
		}
		item := markdownListItem{}
		itemLines := []string{marker.text}
		contentIndent := marker.contentIndent
		i++
		for i < len(lines) {
			line := lines[i]
			if markdownBlank(line) {
				next := i + 1
				for next < len(lines) && markdownBlank(lines[next]) {
					next++
				}
				if next >= len(lines) {
					break
				}
				if m, ok := markdownListMarker(lines[next]); ok && m.indent <= baseIndent {
					break
				}
				// A blank line ends lazy continuation. Only indented content
				// still belongs to this item.
				if markdownIndent(lines[next]) < contentIndent {
					break
				}
				itemLines = append(itemLines, "")
				i++
				continue
			}
			if next, ok := markdownListMarker(line); ok && next.indent <= baseIndent {
				break
			}
			indent := markdownIndent(line)
			if indent > baseIndent {
				itemLines = append(itemLines, stripMarkdownIndent(line, contentIndent))
				i++
				continue
			}
			// Lazy paragraph continuation belongs to the item when it is not
			// another block or list.
			if !markdownStartsBlock(lines, i) {
				itemLines = append(itemLines, strings.TrimLeft(line, " \t"))
				i++
				continue
			}
			break
		}
		item.blocks = parseMarkdownBlocks(itemLines, nil)
		item.task = markdownTakeTask(item.blocks)
		block.items = append(block.items, item)
	}
	return block, i
}

func parseMarkdownHTMLBlock(lines []string, start int) (markdownBlock, int) {
	var raw []string
	i := start
	for i < len(lines) && !markdownBlank(lines[i]) {
		raw = append(raw, lines[i])
		i++
	}
	text := strings.Join(raw, "\n")
	return markdownBlock{kind: markdownHTML, text: text, spans: []markdownInline{{text: text, html: true}}}, i
}

func markdownStartsBlock(lines []string, i int) bool {
	line := lines[i]
	if markdownBlank(line) {
		return true
	}
	trimmed := strings.TrimSpace(line)
	if markdownIndent(line) >= 4 || markdownQuoteStart(line) || markdownRule(trimmed) || markdownHTMLStart(trimmed) {
		return true
	}
	if _, _, _, ok := markdownFence(line); ok {
		return true
	}
	if _, _, ok := markdownATXHeading(line); ok {
		return true
	}
	// As in CommonMark, only a list numbered from 1 may interrupt a paragraph:
	// hard-wrapped prose can begin a line with "1986. A great year".
	if marker, ok := markdownListMarker(line); ok && (!marker.ordered || marker.number == 1) {
		return true
	}
	if markdownTableStart(lines, i) {
		return true
	}
	return false
}

type markdownMarker struct {
	indent, contentIndent int
	ordered               bool
	number                int
	text                  string
}

func markdownListMarker(line string) (markdownMarker, bool) {
	indent := markdownIndent(line)
	rest := stripMarkdownIndent(line, indent)
	marker := markdownMarker{indent: indent}
	if rest == "" {
		return marker, false
	}
	switch rest[0] {
	case '-', '+', '*':
		if len(rest) < 2 || (rest[1] != ' ' && rest[1] != '\t') {
			return marker, false
		}
		spaces := 1
		for spaces < len(rest) && (rest[spaces] == ' ' || rest[spaces] == '\t') {
			spaces++
		}
		marker.text = strings.TrimLeft(rest[spaces:], " \t")
		marker.contentIndent = indent + spaces
		return marker, true
	}
	digits := 0
	for digits < len(rest) && rest[digits] >= '0' && rest[digits] <= '9' {
		digits++
	}
	if digits == 0 || digits > 9 || digits >= len(rest) || (rest[digits] != '.' && rest[digits] != ')') {
		return marker, false
	}
	if digits+1 >= len(rest) || (rest[digits+1] != ' ' && rest[digits+1] != '\t') {
		return marker, false
	}
	number, err := strconv.Atoi(rest[:digits])
	if err != nil {
		return marker, false
	}
	spaces := digits + 1
	for spaces < len(rest) && (rest[spaces] == ' ' || rest[spaces] == '\t') {
		spaces++
	}
	marker.ordered, marker.number = true, number
	marker.text = strings.TrimLeft(rest[spaces:], " \t")
	marker.contentIndent = indent + spaces
	return marker, true
}

func markdownATXHeading(line string) (int, string, bool) {
	indent := markdownIndent(line)
	if indent > 3 {
		return 0, "", false
	}
	rest := stripMarkdownIndent(line, indent)
	level := 0
	for level < len(rest) && rest[level] == '#' {
		level++
	}
	if level == 0 || level > 6 {
		return 0, "", false
	}
	if level < len(rest) && rest[level] != ' ' && rest[level] != '\t' {
		return 0, "", false
	}
	text := strings.TrimSpace(rest[level:])
	// Closing hashes are optional and must be preceded by whitespace.
	if end := len(text); end > 0 {
		j := end
		for j > 0 && text[j-1] == '#' {
			j--
		}
		if j > 0 && (text[j-1] == ' ' || text[j-1] == '\t') {
			text = strings.TrimSpace(text[:j])
		} else if j == 0 {
			text = ""
		}
	}
	return level, text, true
}

func markdownSetext(line string) bool {
	if line == "" {
		return false
	}
	char := line[0]
	if char != '=' && char != '-' {
		return false
	}
	for i := 0; i < len(line); i++ {
		if line[i] != char {
			return false
		}
	}
	return true
}

func markdownRule(line string) bool {
	compact := strings.ReplaceAll(line, " ", "")
	compact = strings.ReplaceAll(compact, "\t", "")
	if len(compact) < 3 {
		return false
	}
	char := compact[0]
	if char != '-' && char != '*' && char != '_' {
		return false
	}
	for i := 1; i < len(compact); i++ {
		if compact[i] != char {
			return false
		}
	}
	return true
}

func markdownFence(line string) (byte, int, string, bool) {
	indent := markdownIndent(line)
	if indent > 3 {
		return 0, 0, "", false
	}
	rest := stripMarkdownIndent(line, indent)
	if len(rest) < 3 || (rest[0] != '`' && rest[0] != '~') {
		return 0, 0, "", false
	}
	char := rest[0]
	count := 0
	for count < len(rest) && rest[count] == char {
		count++
	}
	if count < 3 {
		return 0, 0, "", false
	}
	return char, count, strings.TrimSpace(rest[count:]), true
}

func markdownQuoteStart(line string) bool {
	return markdownIndent(line) <= 3 && strings.HasPrefix(stripMarkdownIndent(line, markdownIndent(line)), ">")
}

func markdownHTMLStart(line string) bool {
	if !strings.HasPrefix(line, "<") || len(line) < 2 {
		return false
	}
	rest := line[1:]
	if strings.HasPrefix(rest, "http://") || strings.HasPrefix(rest, "https://") || strings.HasPrefix(rest, "mailto:") {
		return false
	}
	first := rest[0]
	return first == '/' || first == '!' || first == '?' || first >= 'A' && first <= 'Z' || first >= 'a' && first <= 'z'
}

func markdownBlank(line string) bool { return strings.TrimSpace(line) == "" }

func markdownIndent(line string) int {
	columns := 0
	for _, r := range line {
		switch r {
		case ' ':
			columns++
		case '\t':
			columns += 4
		default:
			return columns
		}
	}
	return columns
}

func stripMarkdownIndent(line string, columns int) string {
	for columns > 0 && line != "" {
		switch line[0] {
		case ' ':
			line = line[1:]
			columns--
		case '\t':
			line = line[1:]
			columns -= 4
		default:
			return line
		}
	}
	return line
}

// parseMarkdownInline turns inline Markdown into styled runs. Raw HTML is kept
// as literal text and never becomes an executable or navigable element.
func parseMarkdownInline(text string) []markdownInline {
	var out []markdownInline
	scanMarkdownInline(text, markdownInline{}, &out)
	return out
}

// scanMarkdownInline reads the text left to right into pieces and runs of
// emphasis delimiters, then pairs the runs, as CommonMark does.
func scanMarkdownInline(text string, style markdownInline, out *[]markdownInline) {
	var nodes []markdownNode
	appendText := func(value string, current markdownInline) {
		if value == "" {
			return
		}
		if !current.code {
			value = html.UnescapeString(value)
		}
		current.text = value
		nodes = append(nodes, markdownNode{span: current})
	}
	var buffer strings.Builder
	flush := func() {
		if buffer.Len() > 0 {
			appendText(buffer.String(), style)
			buffer.Reset()
		}
	}
	for i := 0; i < len(text); {
		if text[i] == '\\' && i+1 < len(text) {
			flush()
			if text[i+1] == '\n' {
				appendText("\n", style)
			} else {
				r, size := utf8.DecodeRuneInString(text[i+1:])
				appendText(string(r), style)
				i += size
			}
			i += 1
			continue
		}
		if text[i] == '\n' {
			flush()
			if i >= 2 && text[i-1] == ' ' && text[i-2] == ' ' {
				appendText("\n", style)
			} else {
				appendText(" ", style)
			}
			i++
			continue
		}
		if text[i] == '`' {
			run := 1
			for i+run < len(text) && text[i+run] == '`' {
				run++
			}
			if end := findMarkdownCodeClose(text, i+run, run); end >= 0 {
				flush()
				content := strings.ReplaceAll(text[i+run:end], "\n", " ")
				if len(content) >= 2 && content[0] == ' ' && content[len(content)-1] == ' ' && strings.TrimSpace(content) != "" {
					content = content[1 : len(content)-1]
				}
				code := style
				code.code = true
				appendText(content, code)
				i = end + run
				continue
			}
		}
		if strings.HasPrefix(text[i:], "![") || text[i] == '[' {
			image := strings.HasPrefix(text[i:], "![")
			start := i
			if image {
				start++
			}
			if label, destination, end, ok := parseMarkdownLink(text, start); ok {
				flush()
				if image {
					// Keep one marker so layout can reserve a box and paint the
					// bitmap. The destination stays untrusted until the image
					// loader validates it; alt text remains available for the
					// loading and failure states.
					marker := style
					marker.image, marker.imageSource = true, destination
					marker.text, marker.link = label, ""
					nodes = append(nodes, markdownNode{span: marker})
					i = end
					continue
				}
				url, safe := safeMarkdownURL(destination)
				inner := style
				if safe {
					inner.link = url
				}
				var linked []markdownInline
				scanMarkdownInline(label, inner, &linked)
				for _, span := range linked {
					nodes = append(nodes, markdownNode{span: span})
				}
				if label == "" {
					appendText(destination, inner)
				}
				i = end
				continue
			}
		}
		if text[i] == '<' {
			if end := strings.IndexByte(text[i:], '>'); end > 1 && !strings.ContainsAny(text[i+1:i+end], " \t\n") {
				target := text[i+1 : i+end]
				if url, safe := safeMarkdownURL(target); safe && (strings.Contains(target, "://") || strings.HasPrefix(strings.ToLower(target), "mailto:")) {
					flush()
					link := style
					link.link = url
					appendText(target, link)
					i += end + 1
					continue
				}
			}
			end := strings.IndexByte(text[i:], '>')
			if end > 0 {
				flush()
				literal := style
				literal.html = true
				appendText(text[i:i+end+1], literal)
				i += end + 1
				continue
			}
		}
		if char := text[i]; char == '*' || char == '_' || char == '~' {
			count := 1
			for i+count < len(text) && text[i+count] == char {
				count++
			}
			// Only a pair of tildes strikes through.
			canOpen, canClose := markdownFlanking(text, i, i+count)
			if (canOpen || canClose) && (char != '~' || count == 2) {
				flush()
				nodes = append(nodes, markdownNode{delimiter: char, count: count, length: count, canOpen: canOpen, canClose: canClose})
			} else {
				buffer.WriteString(text[i : i+count])
			}
			i += count
			continue
		}
		r, size := utf8.DecodeRuneInString(text[i:])
		buffer.WriteRune(r)
		i += size
	}
	flush()
	matchMarkdownEmphasis(nodes)
	writeMarkdownNodes(nodes, style, out)
}

// markdownNode is one piece of a line of inline Markdown: a styled span, or a
// run of delimiter characters that may open or close emphasis.
type markdownNode struct {
	span      markdownInline
	delimiter byte // zero for a span
	// count is how many of the run's characters are still unpaired, and length
	// how many it began with.
	count, length     int
	canOpen, canClose bool
	index             int // of an opener in the list of nodes
	opens, closes     markdownEmphasis
}

// markdownEmphasis counts the styles that start or end at a delimiter run.
type markdownEmphasis struct{ bold, italic, strike int }

// markdownFlanking applies CommonMark's left- and right-flanking rules to the
// delimiter run text[start:end]. So that a space beside a delimiter keeps it
// literal, as in "2 * 3", a run can only open before a word and close after
// one. Chinese, Japanese and Korean are written without spaces, so next to
// their letters punctuation does not stop a run from opening or closing.
func markdownFlanking(text string, start, end int) (canOpen, canClose bool) {
	before, after := ' ', ' '
	if start > 0 {
		before, _ = utf8.DecodeLastRuneInString(text[:start])
	}
	if end < len(text) {
		after, _ = utf8.DecodeRuneInString(text[end:])
	}
	punctuation := func(r rune) bool { return unicode.IsPunct(r) || unicode.IsSymbol(r) }
	cjk := func(r rune) bool {
		return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
	}
	left := !unicode.IsSpace(after) &&
		(!punctuation(after) || unicode.IsSpace(before) || punctuation(before) || cjk(before))
	right := !unicode.IsSpace(before) &&
		(!punctuation(before) || unicode.IsSpace(after) || punctuation(after) || cjk(after))
	if text[start] != '_' {
		return left, right
	}
	// An underscore inside a word, as in snake_case, is part of the word.
	return left && (!right || punctuation(before)), right && (!left || punctuation(after))
}

// matchMarkdownEmphasis pairs each closing run with the nearest run that opens
// the same character, recording the style on both.
func matchMarkdownEmphasis(nodes []markdownNode) {
	var openers []int // unpaired runs that can open, as indexes into nodes
	// floor is where the search for an opener stops: nothing below it matched an
	// earlier closer of the same sort, which keeps unpaired runs cheap.
	var floor [3][2][3]int
	for i := range nodes {
		closer := &nodes[i]
		if closer.delimiter == 0 {
			continue
		}
		if closer.canClose {
			kind, both := strings.IndexByte("*_~", closer.delimiter), 0
			if closer.canOpen {
				both = 1
			}
			lowest := &floor[kind][both][closer.length%3]
			for k := len(openers) - 1; closer.count > 0 && k >= 0 && openers[k] >= *lowest; k-- {
				opener := &nodes[openers[k]]
				if opener.delimiter != closer.delimiter {
					continue
				}
				// CommonMark's "multiple of three" rule, which reads
				// "*a**b*" as one emphasis around two asterisks.
				if (opener.canClose || closer.canOpen) && (opener.length+closer.length)%3 == 0 &&
					(opener.length%3 != 0 || closer.length%3 != 0) {
					continue
				}
				use := 1
				if opener.count >= 2 && closer.count >= 2 {
					use = 2
				}
				for _, style := range []*markdownEmphasis{&opener.opens, &closer.closes} {
					switch {
					case closer.delimiter == '~':
						style.strike++
					case use == 2:
						style.bold++
					default:
						style.italic++
					}
				}
				opener.count -= use
				closer.count -= use
				// Runs between the pair can no longer match anything.
				openers = openers[:k]
				if opener.count > 0 {
					openers = append(openers, opener.index)
					k = len(openers)
				}
			}
			if closer.count > 0 {
				*lowest = i
			}
		}
		if closer.canOpen && closer.count > 0 {
			closer.index = i
			openers = append(openers, i)
		}
	}
}

// writeMarkdownNodes appends the spans of nodes in the styles their paired
// delimiters give them. Unpaired delimiter characters stay as text.
func writeMarkdownNodes(nodes []markdownNode, style markdownInline, out *[]markdownInline) {
	var open markdownEmphasis
	// The text of the last span is gathered here: a line with many unpaired
	// delimiters has many pieces, and adding each to a string would copy it.
	var text strings.Builder
	var last string // the piece most recently added to it
	finish := func() {
		if text.Len() > 0 {
			(*out)[len(*out)-1].text = text.String()
			text.Reset()
		}
	}
	for _, node := range nodes {
		span := node.span
		if node.delimiter != 0 {
			open.bold -= node.closes.bold
			open.italic -= node.closes.italic
			open.strike -= node.closes.strike
			span = style
			span.text = strings.Repeat(string(node.delimiter), node.count)
		}
		if span.text != "" || span.image {
			span.bold = span.bold || open.bold > 0
			span.italic = span.italic || open.italic > 0
			span.strike = span.strike || open.strike > 0
			if n := len(*out); !span.image && text.Len() > 0 && sameMarkdownStyle((*out)[n-1], span) && !strings.HasSuffix(last, "\n") {
				text.WriteString(span.text)
			} else {
				finish()
				*out = append(*out, span)
				if !span.image {
					text.WriteString(span.text)
				}
			}
			last = span.text
		}
		open.bold += node.opens.bold
		open.italic += node.opens.italic
		open.strike += node.opens.strike
	}
	finish()
}

func sameMarkdownStyle(a, b markdownInline) bool {
	return a.bold == b.bold && a.italic == b.italic && a.strike == b.strike && a.code == b.code &&
		a.html == b.html && a.image == b.image && a.imageSource == b.imageSource && a.link == b.link
}

func findMarkdownCodeClose(text string, start, run int) int {
	for i := start; i < len(text); {
		if text[i] != '`' {
			i++
			continue
		}
		count := 1
		for i+count < len(text) && text[i+count] == '`' {
			count++
		}
		if count == run {
			return i
		}
		i += count
	}
	return -1
}

// parseMarkdownLink reads "[label](destination "title")" beginning at the
// opening bracket. It returns the end offset just past the closing parenthesis.
func parseMarkdownLink(text string, start int) (label, destination string, end int, ok bool) {
	if start >= len(text) || text[start] != '[' {
		return "", "", start, false
	}
	depth, closeBracket := 1, -1
	for i := start + 1; i < len(text); i++ {
		if text[i] == '\\' {
			i++
			continue
		}
		switch text[i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				closeBracket = i
			}
		}
		if closeBracket >= 0 {
			break
		}
	}
	if closeBracket < 0 || closeBracket+1 >= len(text) || text[closeBracket+1] != '(' {
		return "", "", start, false
	}
	label = text[start+1 : closeBracket]
	depth, closeParen := 1, -1
	for i := closeBracket + 2; i < len(text); i++ {
		if text[i] == '\\' {
			i++
			continue
		}
		switch text[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				closeParen = i
			}
		}
		if closeParen >= 0 {
			break
		}
	}
	if closeParen < 0 {
		return "", "", start, false
	}
	inside := strings.TrimSpace(text[closeBracket+2 : closeParen])
	if inside == "" {
		return "", "", start, false
	}
	if strings.HasPrefix(inside, "<") {
		if close := strings.IndexByte(inside, '>'); close > 0 {
			destination = inside[1:close]
			return label, destination, closeParen + 1, true
		}
	}
	fields := strings.Fields(inside)
	destination = fields[0]
	return label, destination, closeParen + 1, true
}

func safeMarkdownURL(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, "\x00\r\n\t") {
		return "", false
	}
	if strings.HasPrefix(raw, "#") || strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "./") || strings.HasPrefix(raw, "../") {
		return raw, true
	}
	lower := strings.ToLower(raw)
	for _, scheme := range []string{"javascript:", "data:", "vbscript:", "file:"} {
		if strings.HasPrefix(lower, scheme) {
			return "", false
		}
	}
	if colon := strings.IndexByte(raw, ':'); colon > 0 {
		if scheme := lower[:colon]; scheme != "http" && scheme != "https" && scheme != "mailto" {
			return "", false
		}
	}
	return raw, true
}

// indexLinks assigns activation targets in document order. Consecutive spans
// with the same link share one target; the same URL later is a separate target.
func (d *markdownDocument) indexLinks() {
	previousURL := ""
	previousIndex := -1
	var visit func([]markdownBlock)
	visit = func(blocks []markdownBlock) {
		for bi := range blocks {
			block := &blocks[bi]
			indexSpans := func(spans []markdownInline) {
				for si := range spans {
					span := &spans[si]
					span.linkIndex = -1
					if span.link == "" {
						previousURL, previousIndex = "", -1
						continue
					}
					if previousIndex < 0 || span.link != previousURL {
						previousURL = span.link
						previousIndex = len(d.links)
						d.links = append(d.links, markdownLinkRef{url: span.link})
					}
					span.linkIndex = previousIndex
					d.links[previousIndex].label += span.text
				}
			}
			indexSpans(block.spans)
			if block.table != nil {
				for ci := range block.table.header {
					indexSpans(block.table.header[ci].spans)
				}
				for ri := range block.table.rows {
					for ci := range block.table.rows[ri] {
						indexSpans(block.table.rows[ri][ci].spans)
					}
				}
			}
			visit(block.children)
			for ii := range block.items {
				visit(block.items[ii].blocks)
			}
		}
	}
	visit(d.blocks)
	for i := range d.links {
		d.links[i].label = strings.Join(strings.Fields(d.links[i].label), " ")
		if d.links[i].label == "" {
			d.links[i].label = d.links[i].url
		}
	}
}
