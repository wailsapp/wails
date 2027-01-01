package fluidui

import (
	"iter"
	"strings"
	"sync/atomic"
)

// Paragraphs are immutable once inserted. Edits copy the search path, so undo
// retains one root instead of cloning the document. The public document remains
// an ordinary detached value for storage and callers that explicitly request it.
type richDocument struct{ root *richBlockNode }
type richBlockNode struct {
	left, right  *richBlockNode
	block        RichTextBlock
	priority     uint64
	count, runes int
	allOrdered   bool
}

var richBlockSequence atomic.Uint64

func richPriority() uint64 {
	x := richBlockSequence.Add(1) + 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}
func richCount(n *richBlockNode) int {
	if n == nil {
		return 0
	}
	return n.count
}
func richRunes(n *richBlockNode) int {
	if n == nil {
		return 0
	}
	return n.runes
}
func richNode(n *richBlockNode, left, right *richBlockNode) *richBlockNode {
	return &richBlockNode{left: left, right: right, block: n.block, priority: n.priority, count: 1 + richCount(left) + richCount(right), runes: richTextBlockLength(n.block) + 1 + richRunes(left) + richRunes(right), allOrdered: n.block.Kind == RichTextList && n.block.Ordered && (left == nil || left.allOrdered && left.block.Indent == n.block.Indent) && (right == nil || right.allOrdered && right.block.Indent == n.block.Indent)}
}
func richMerge(a, b *richBlockNode) *richBlockNode {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	if a.priority > b.priority {
		return richNode(a, a.left, richMerge(a.right, b))
	}
	return richNode(b, richMerge(a, b.left), b.right)
}
func richSplit(n *richBlockNode, index int) (*richBlockNode, *richBlockNode) {
	if n == nil {
		return nil, nil
	}
	left := richCount(n.left)
	if index <= left {
		a, b := richSplit(n.left, index)
		return a, richNode(n, b, n.right)
	}
	a, b := richSplit(n.right, index-left-1)
	return richNode(n, n.left, a), b
}
func newRichDocument(d RichTextDocument) richDocument {
	var out richDocument
	for _, b := range d.Blocks {
		out.root = richMerge(out.root, &richBlockNode{block: b, priority: richPriority(), count: 1, runes: richTextBlockLength(b) + 1, allOrdered: b.Kind == RichTextList && b.Ordered})
	}
	return out
}
func (d richDocument) Len() int    { return richCount(d.root) }
func (d richDocument) Length() int { return max(0, richRunes(d.root)-1) }
func (d richDocument) Block(index int) RichTextBlock {
	n := d.root
	for n != nil {
		k := richCount(n.left)
		if index == k {
			return n.block
		}
		if index < k {
			n = n.left
		} else {
			index -= k + 1
			n = n.right
		}
	}
	return RichTextBlock{}
}
func (d richDocument) Start(index int) int {
	n := d.root
	offset := 0
	for n != nil {
		k := richCount(n.left)
		if index == k {
			return offset + richRunes(n.left)
		}
		if index < k {
			n = n.left
		} else {
			index -= k + 1
			offset += richRunes(n.left) + richTextBlockLength(n.block) + 1
			n = n.right
		}
	}
	return offset
}
func (d richDocument) Location(offset int) (int, int) {
	offset = max(0, min(d.Length(), offset))
	n := d.root
	index := 0
	for n != nil {
		left := richRunes(n.left)
		length := richTextBlockLength(n.block)
		if offset < left {
			n = n.left
			continue
		}
		if offset <= left+length {
			return index + richCount(n.left), offset - left
		}
		offset -= left + length + 1
		index += richCount(n.left) + 1
		n = n.right
	}
	return 0, 0
}
func (d *richDocument) Set(index int, b RichTextBlock) { d.Splice(index, index+1, []RichTextBlock{b}) }
func (d *richDocument) Splice(from, to int, blocks []RichTextBlock) {
	a, tail := richSplit(d.root, from)
	_, b := richSplit(tail, to-from)
	insert := newRichDocument(RichTextDocument{Blocks: blocks})
	d.root = richMerge(richMerge(a, insert.root), b)
}
func (d richDocument) All() iter.Seq2[int, RichTextBlock] {
	return func(yield func(int, RichTextBlock) bool) {
		index := 0
		var walk func(*richBlockNode) bool
		walk = func(n *richBlockNode) bool {
			if n == nil {
				return true
			}
			if !walk(n.left) {
				return false
			}
			if !yield(index, n.block) {
				return false
			}
			index++
			return walk(n.right)
		}
		walk(d.root)
	}
}
func (d richDocument) Clone() RichTextDocument {
	out := RichTextDocument{Blocks: make([]RichTextBlock, 0, d.Len())}
	for _, b := range d.All() {
		b.Spans = append([]RichTextSpan(nil), b.Spans...)
		out.Blocks = append(out.Blocks, b)
	}
	return out
}
func (d richDocument) PlainText() string {
	var s strings.Builder
	for i, b := range d.All() {
		if i > 0 {
			s.WriteByte('\n')
		}
		for _, span := range b.Spans {
			s.WriteString(span.Text)
		}
	}
	return s.String()
}
func (d richDocument) Empty() bool { return d.Length() == 0 }
func (d richDocument) Slice(start, end int) RichTextDocument {
	start = max(0, min(d.Length(), start))
	end = max(start, min(d.Length(), end))
	first, a := d.Location(start)
	last, b := d.Location(end)
	out := RichTextDocument{Blocks: make([]RichTextBlock, 0, last-first+1)}
	for i := first; i <= last; i++ {
		block := d.Block(i)
		chars := richTextBlockChars(block)
		from, to := 0, len(chars)
		if i == first {
			from = a
		}
		if i == last {
			to = b
		}
		block.Spans = richTextCharsSpan(chars[from:to])
		block.ID = ""
		out.Blocks = append(out.Blocks, block)
	}
	return out
}

// orderedTail counts the consecutive same-indent ordered items immediately
// before end. Homogeneous subtrees collapse long lists to logarithmic work.
func orderedTail(n *richBlockNode, end, indent int) int {
	if n == nil || end <= 0 {
		return 0
	}
	end = min(end, n.count)
	if end == n.count && n.allOrdered && n.block.Indent == indent {
		return end
	}
	left := richCount(n.left)
	if end <= left {
		return orderedTail(n.left, end, indent)
	}
	right := end - left - 1
	count := orderedTail(n.right, right, indent)
	if count < right {
		return count
	}
	if n.block.Kind != RichTextList || !n.block.Ordered || n.block.Indent != indent {
		return count
	}
	return count + 1 + orderedTail(n.left, left, indent)
}
