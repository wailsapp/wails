package fluidui

import (
	"strconv"
	"strings"
)

// plainText is the document as it reads on screen: the text of each block on
// its own line, without the Markdown that styles it. It names the view for a
// screen reader, which would otherwise speak every asterisk, pound sign and
// link destination.
func (d *markdownDocument) plainText() string {
	var out strings.Builder
	out.Grow(len(d.source))
	writeMarkdownBlocks(&out, d.blocks)
	return strings.TrimRight(out.String(), "\n ")
}

func writeMarkdownBlocks(out *strings.Builder, blocks []markdownBlock) {
	for _, block := range blocks {
		switch block.kind {
		case markdownCode:
			for _, line := range block.code {
				out.WriteString(line)
				out.WriteByte('\n')
			}
		case markdownQuote:
			writeMarkdownBlocks(out, block.children)
		case markdownList:
			for i, item := range block.items {
				// The marker shares its line with the item's first block. A
				// task's box has no text of its own, so it gets the symbol.
				switch {
				case item.task == markdownTaskDone:
					out.WriteString("☑ ")
				case item.task == markdownTaskOpen:
					out.WriteString("☐ ")
				case block.ordered:
					out.WriteString(strconv.Itoa(block.start+i) + ". ")
				default:
					out.WriteString("• ")
				}
				writeMarkdownBlocks(out, item.blocks)
				if len(item.blocks) == 0 {
					out.WriteByte('\n')
				}
			}
		case markdownTable:
			if block.table == nil {
				continue
			}
			writeMarkdownRow(out, block.table.header)
			for _, row := range block.table.rows {
				writeMarkdownRow(out, row)
			}
		case markdownThematicBreak:
		default:
			// An image is one span holding its alternative text.
			for _, span := range block.spans {
				out.WriteString(span.text)
			}
			out.WriteByte('\n')
		}
	}
}

func writeMarkdownRow(out *strings.Builder, row []markdownTableCell) {
	for i, cell := range row {
		if i > 0 {
			out.WriteString(", ")
		}
		out.WriteString(markdownTableCellText(cell))
	}
	out.WriteByte('\n')
}
