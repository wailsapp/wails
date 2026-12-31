package fluidui

// The roles a widget publishes when its kind alone does not say: typography
// headings, a menu bar and its titles, and the rows of an open select.

// typographyAccessibility is what a screen reader is told a typography widget
// is: a heading at its level, or text. Without it a typography widget, which
// paints as a custom widget, was left out of the accessibility tree.
func typographyAccessibility(style TypographyStyle) *AccessibilityOptions {
	if level := typographyHeadingLevel(style); level > 0 {
		return &AccessibilityOptions{Role: AccessibilityHeading, Level: level}
	}
	return &AccessibilityOptions{Role: AccessibilityText}
}

// typographyHeadingLevel is a heading style's outline level, or zero.
func typographyHeadingLevel(style TypographyStyle) int {
	switch style {
	case Heading1:
		return 1
	case Heading2:
		return 2
	case Heading3:
		return 3
	case Heading4:
		return 4
	}
	return 0
}

// withAccessibilityRole is options with role, unless they already name one.
// The options are copied, so the caller's are never changed.
func withAccessibilityRole(options *AccessibilityOptions, role AccessibilityRole) *AccessibilityOptions {
	if options == nil {
		return &AccessibilityOptions{Role: role}
	}
	copied := *options
	if copied.Role == "" {
		copied.Role = role
	}
	return &copied
}

// selectListBox says whether w's open menu is a list box of options, as a
// select's popup is on the web. A nested select's is a menu, because its
// rows open submenus; a dropdown's is always a menu.
func selectListBox(w *Widget) bool {
	return w.Kind == SelectKind && !selectNested(w)
}

// menuRowRole is the role of one row of w's open menu. In a list box every
// choice is an option. In a nested select the choices are radio items, one
// of which is the committed choice.
func menuRowRole(w *Widget, option SelectOption, listBox bool) AccessibilityRole {
	switch option.Kind {
	case MenuSeparator:
		return AccessibilitySeparator
	case MenuLabel:
		return AccessibilityText
	}
	switch {
	case listBox:
		return AccessibilityOption
	case w.Kind == SelectKind && len(option.Children) == 0:
		return AccessibilityMenuItemRadio
	case option.Kind == MenuCheckbox:
		return AccessibilityMenuItemCheckbox
	case option.Kind == MenuRadio:
		return AccessibilityMenuItemRadio
	}
	return AccessibilityMenuItem
}
