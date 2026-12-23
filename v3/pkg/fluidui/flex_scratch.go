package fluidui

import "sync"

// Separate chunks keep live item pointers stable as a layout grows. Only private
// flex items are reused; widgets passed to application callbacks are untouched.
type flexItemChunk [128]flexItem

var flexItemChunks = sync.Pool{New: func() any { return new(flexItemChunk) }}

type flexItemScratch struct {
	chunks []*flexItemChunk
	used   int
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
}
