package fluidui

func (e *RichTextEditor) paintRun(r *Renderer, bounds Rect, line richTextLine, run richTextRun) {
	x, y := bounds.X+run.x, bounds.Y+line.y
	a := run.attributes
	ink := r.Theme.Foreground
	if a.Color.A != 0 {
		ink = a.Color
	}
	if a.Link != "" && a.Color.A == 0 {
		ink = r.Theme.Primary
	}
	box := Rect{X: x, Y: y, W: run.width, H: line.h}
	if a.Attachment != (RichTextAttachment{}) {
		var image *Bitmap
		if e.resolveAttachment != nil {
			image = e.resolveAttachment(a.Attachment)
		}
		if image != nil {
			_ = r.DrawBitmap(box, image, ImageContain, 3)
		} else {
			r.Fill(box, 3, r.Theme.Muted)
			r.Clip(box, 3, func() { r.Text(box, a.Attachment.Name, 12, 400, r.Theme.MutedForeground, true) })
		}
		e.paintRunSelection(r, bounds, line, run)
		return
	}
	if a.Background.A != 0 {
		r.Fill(box, 0, a.Background)
	}
	if run.marks.Has(RichTextCode) {
		r.Fill(Rect{X: x - 1, Y: y + 2, W: run.width + 2, H: line.h - 5}, 3, r.Theme.Muted)
	}
	e.paintRunSelection(r, bounds, line, run)
	weight, family := richTextStyledFace(run.marks, a)
	textBox := box
	textBox.Y += line.baseline - r.MeasureTextBaseline(family, run.size, weight, line.h)
	r.WithFontFamily(family, func() {
		r.WithItalic(run.marks.Has(RichTextItalic), func() { r.Text(textBox, run.text, run.size, weight, ink, false) })
	})
	if run.marks.Has(RichTextUnderline) || a.Link != "" {
		r.Fill(Rect{X: x, Y: y + line.baseline + 2*r.TextScale(), W: run.width, H: 1}, 0, ink)
	}
	if c := e.composition; c != nil && c.Valid() && c.value.Text != "" {
		start := min(c.anchor, c.caret)
		end := start + len([]rune(c.value.Text))
		from, to := max(start, run.offset), min(end, run.offset+len(run.advances)-1)
		if to > from {
			r.Fill(Rect{X: x + run.advances[from-run.offset], Y: y + line.h - 2, W: run.advances[to-run.offset] - run.advances[from-run.offset], H: 1}, 0, ink)
		}
	}
	if run.marks.Has(RichTextStrike) {
		r.Fill(Rect{X: x, Y: y + line.baseline - run.size*r.TextScale()*.3, W: run.width, H: 1}, 0, ink)
	}
}

func (e *RichTextEditor) paintRunSelection(r *Renderer, bounds Rect, line richTextLine, run richTextRun) {
	if e.composition != nil {
		return
	}
	start, end := e.selectionBounds()
	from, to := max(start, run.offset), min(end, run.offset+len(run.advances)-1)
	if from >= to {
		return
	}
	x1, x2 := run.x+run.advances[from-run.offset], run.x+run.advances[to-run.offset]
	if x2 > x1 {
		r.Fill(Rect{X: bounds.X + x1, Y: bounds.Y + line.y + 2, W: x2 - x1, H: line.h - 4}, 2, alpha(r.Theme.Primary, .22))
	}
}
