package gpudraw

// InvalidateGraphicsResources discards GPU-derived coverage and recordings after
// a device reset. Uploaded bitmaps and source glyphs are restored by the engine;
// packed glyph pages, icon tiles, layers and retained targets need repainting.
func (b *Backend) InvalidateGraphicsResources() {
	if b.closed {
		return
	}
	b.frames.release()
	b.frames = retainedFrames{off: b.frames.off, direct: b.frames.direct}
	b.reuse = reuseState{}
	b.icons.close()
	b.shared.images.close() // (the next draw uploads them again from their bitmaps)
	for _, page := range b.text.pages {
		page.image.Dispose()
	}
	b.text.pages = nil
	clear(b.text.seen)
	b.text.draws = nil
	b.text.glyphs = nil
	clear(b.textInks)
	b.gen++
}
