package fluidui

import "sync"

// Separate chunks keep live item pointers stable as a layout grows. Only private
// flex items are reused; widgets passed to application callbacks are untouched.
type flexItemChunk [128]flexItem

var flexItemChunks = sync.Pool{New: func() any { return new(flexItemChunk) }}

type flexItemScratch struct {
	chunks []*flexItemChunk
	used   int
	// refs holds the block that lists of children and items are cut from.
	// A full block is left to the lists already cut from it.
	refs []*flexItem
	kids []*Widget
}

// Blocks start small, so a small tree pays little, and double up to the most.
const flexListBlockMin, flexListBlockMax = 32, 512

// cutList returns an empty list with room for n entries from the end of block,
// starting a new block when this one is full. Appending past n copies the list
// out rather than running into the next one.
func cutList[T any](block *[]T, n int) []T {
	if cap(*block)-len(*block) < n {
		*block = make([]T, 0, max(n, min(max(2*cap(*block), flexListBlockMin), flexListBlockMax)))
	}
	start := len(*block)
	*block = (*block)[:start+n]
	return (*block)[start : start : start+n]
}

// flexItemList is an empty list with room for n items, valid until the layout
// pass ends.
func (ui *UI) flexItemList(n int) []*flexItem {
	if ui.flexScratch == nil {
		return make([]*flexItem, 0, n)
	}
	return cutList(&ui.flexScratch.refs, n)
}

// flexChildren is paintChildren for the flex layout walk. During a pass the list
// is cut from the pass's scratch, so it must not be kept beyond it.
func (ui *UI) flexChildren(parent string) []*Widget {
	if ui.flexScratch == nil || ui.kids.on == 0 {
		return ui.paintChildren(parent)
	}
	indexed := ui.childIndexFor(parent)
	if len(indexed) == 0 {
		return nil
	}
	list := append(cutList(&ui.flexScratch.kids, len(indexed)), indexed...)
	return ui.orderPaintChildren(parent, list)
}

func (ui *UI) nextFlexItem() *flexItem {
	s := ui.flexScratch
	if s == nil {
		return new(flexItem)
	}
	chunk, slot := s.used/128, s.used%128
	if chunk == len(s.chunks) {
		s.chunks = append(s.chunks, flexItemChunks.Get().(*flexItemChunk))
	}
	s.used++
	return &s.chunks[chunk][slot]
}

func (s *flexItemScratch) release() {
	remaining := s.used
	for _, chunk := range s.chunks {
		used := min(remaining, len(chunk))
		clear(chunk[:used])
		remaining -= used
		flexItemChunks.Put(chunk)
	}
	s.chunks = nil
	s.used = 0
	s.refs, s.kids = nil, nil
}
