package fluidui

// controlFlex describes how a control behaves in a flex parent when it sets no
// size of its own. Controls keep their natural size, so a button stays button
// sized in a tall row. Width in a column still stretches, because full-width
// fields are normal; checks and switches are fixed in both directions.
type controlFlex struct {
	keepsWidth, keepsHeight bool
	// growsInRow makes the control take the free width of a row.
	growsInRow bool
}

func controlFlexOf(kind Kind) controlFlex {
	switch kind {
	case ButtonKind, ToggleKind, InputKind, TextareaKind, SelectKind, ComboboxKind, DropdownKind, ProgressKind:
		return controlFlex{keepsHeight: true}
	case CheckboxKind, SwitchKind:
		return controlFlex{keepsWidth: true, keepsHeight: true}
	case SliderKind:
		return controlFlex{keepsHeight: true, growsInRow: true}
	}
	return controlFlex{}
}

// keepsCross reports whether a control ignores AlignStretch from its parent. A
// control that sets AlignSelf or AspectRatio has chosen its own cross size.
func (c controlFlex) keepsCross(row bool, style *FlexStyle) bool {
	if style.AlignSelf != AlignAuto || style.AspectRatio > 0 {
		return false
	}
	if row {
		return c.keepsHeight
	}
	return c.keepsWidth
}

// applyDefaults fills in what an unsized control left unset. A control with a
// size, basis, Grow, Shrink or AspectRatio along the line is already taking part
// in layout, so it flexes as it asked to.
func (c controlFlex) applyDefaults(style *FlexStyle, row, sized bool) {
	if !c.keepsWidth && !c.keepsHeight || sized || style.Grow != 0 || style.Shrink != 0 || style.AspectRatio > 0 {
		return
	}
	style.NoShrink = true
	if c.growsInRow && row {
		style.Grow = 1
	}
}
