package fluidui

// FlexRow lays children out left to right. Defaults match NewFlex with a zero
// FlexStyle; refine with the chainable modifiers below, for example
//
//	FlexRow(save, cancel).Gap(8).Align(AlignCenter).Fluid()
func FlexRow(children ...Element) Element {
	return idFlexRow(placeholderID(), children...)
}

// idFlexRow is FlexRow with the ID it is given.
func idFlexRow(id string, children ...Element) Element {
	return idNewFlex(id, FlexStyle{Direction: Row}, children...)
}

// FlexColumn lays children out top to bottom. See FlexRow.
func FlexColumn(children ...Element) Element {
	return idFlexColumn(placeholderID(), children...)
}

// idFlexColumn is FlexColumn with the ID it is given.
func idFlexColumn(id string, children ...Element) Element {
	return idNewFlex(id, FlexStyle{Direction: Column}, children...)
}

// The modifiers below edit the element's FlexStyle in place and return the
// element, so calls chain. They apply to any element: container properties
// (Gap, Align, Justify, Wrap, Padding) affect its children, item properties
// (Grow, Width, AlignSelf, ...) affect its own placement in the parent. Like
// WithFlex, they must run before the element is registered with a UI.

func (e Element) edit(f func(*FlexStyle)) Element {
	w := e.Widget
	if w == nil {
		return e
	}
	if w.Flex == nil {
		w.Flex = &FlexStyle{}
		if w.Kind == CollapsibleKind || w.Kind == CollapsibleContentKind {
			w.Flex.Direction = Column // the implicit direction when Flex is nil
		}
	}
	f(w.Flex)
	return e
}

// Direction sets the main axis.
func (e Element) Direction(d FlexDirection) Element {
	return e.edit(func(s *FlexStyle) { s.Direction = d })
}

// Wrap lets children flow onto further lines; pass WrapReverse to reverse them.
func (e Element) Wrap(modes ...FlexWrap) Element {
	mode := Wrap
	if len(modes) > 0 {
		mode = modes[0]
	}
	return e.edit(func(s *FlexStyle) { s.Wrap = mode })
}

// Gap sets the space between children on both axes.
func (e Element) Gap(gap float64) Element { return e.edit(func(s *FlexStyle) { s.Gap = gap }) }

// GapXY sets distinct row and column gaps.
func (e Element) GapXY(row, column float64) Element {
	return e.edit(func(s *FlexStyle) { s.RowGap, s.ColumnGap = row, column })
}

// Align positions children on the cross axis.
func (e Element) Align(a FlexAlign) Element { return e.edit(func(s *FlexStyle) { s.AlignItems = a }) }

// AlignContent distributes wrapped lines on the cross axis.
func (e Element) AlignContent(a FlexAlign) Element {
	return e.edit(func(s *FlexStyle) { s.AlignContent = a })
}

// AlignSelf overrides the parent's Align for this element.
func (e Element) AlignSelf(a FlexAlign) Element {
	return e.edit(func(s *FlexStyle) { s.AlignSelf = a })
}

// Justify distributes children on the main axis.
func (e Element) Justify(j FlexJustify) Element { return e.edit(func(s *FlexStyle) { s.Justify = j }) }

// Center centres children on both axes.
func (e Element) Center() Element {
	return e.edit(func(s *FlexStyle) { s.Justify, s.AlignItems = JustifyCenter, AlignCenter })
}

// Padding follows CSS shorthand: one value for all sides, two for
// vertical/horizontal, four for top/right/bottom/left. Other counts are ignored.
func (e Element) Padding(v ...float64) Element {
	if edges, ok := edgeShorthand(v); ok {
		e.edit(func(s *FlexStyle) { s.Padding = edges })
	}
	return e
}

// Margin takes the same shorthand as Padding.
func (e Element) Margin(v ...float64) Element {
	if edges, ok := edgeShorthand(v); ok {
		e.edit(func(s *FlexStyle) { s.Margin = edges })
	}
	return e
}

func edgeShorthand(v []float64) (Edges, bool) {
	switch len(v) {
	case 1:
		return AllEdges(v[0]), true
	case 2:
		return Edges{v[0], v[1], v[0], v[1]}, true
	case 4:
		return Edges{v[0], v[1], v[2], v[3]}, true
	}
	return Edges{}, false
}

// Grow sets the share of leftover main-axis space this element takes.
func (e Element) Grow(factor float64) Element { return e.edit(func(s *FlexStyle) { s.Grow = factor }) }

// NoShrink keeps the element from shrinking below its basis.
func (e Element) NoShrink() Element { return e.edit(func(s *FlexStyle) { s.NoShrink = true }) }

// Fluid makes the element fill its parent's width (Width 100%).
func (e Element) Fluid() Element { return e.Width(Percent(100)) }

// Fill makes the element fill its parent in both dimensions.
func (e Element) Fill() Element {
	return e.edit(func(s *FlexStyle) { s.Width, s.Height = Percent(100), Percent(100) })
}

// Width and Height set border-box sizes; use Px or Percent.
func (e Element) Width(l Length) Element  { return e.edit(func(s *FlexStyle) { s.Width = l }) }
func (e Element) Height(l Length) Element { return e.edit(func(s *FlexStyle) { s.Height = l }) }

// Size sets both dimensions in pixels.
func (e Element) Size(width, height float64) Element {
	return e.edit(func(s *FlexStyle) { s.Width, s.Height = Px(width), Px(height) })
}

func (e Element) MinWidth(l Length) Element  { return e.edit(func(s *FlexStyle) { s.MinWidth = l }) }
func (e Element) MaxWidth(l Length) Element  { return e.edit(func(s *FlexStyle) { s.MaxWidth = l }) }
func (e Element) MinHeight(l Length) Element { return e.edit(func(s *FlexStyle) { s.MinHeight = l }) }
func (e Element) MaxHeight(l Length) Element { return e.edit(func(s *FlexStyle) { s.MaxHeight = l }) }

// Basis sets the initial main-axis size before growing or shrinking.
func (e Element) Basis(l Length) Element { return e.edit(func(s *FlexStyle) { s.Basis = l }) }

// AspectRatio sets the preferred width/height ratio.
func (e Element) AspectRatio(ratio float64) Element {
	return e.edit(func(s *FlexStyle) { s.AspectRatio = ratio })
}

// Order changes layout order without reordering the children.
func (e Element) Order(order int) Element { return e.edit(func(s *FlexStyle) { s.Order = order }) }

// Absolute takes the element out of flow, positioned by the given insets.
func (e Element) Absolute(top, right, bottom, left Length) Element {
	return e.edit(func(s *FlexStyle) {
		s.Position, s.Top, s.Right, s.Bottom, s.Left = Absolute, top, right, bottom, left
	})
}
