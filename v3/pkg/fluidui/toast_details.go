package fluidui

// toastDetails builds a notification's Details: a collapsible holding the
// text, closed at first, and the "Show details" button that opens it. Both
// stay in the tree, hidden, when the notification has no details, so Update
// can add some later.
func toastDetails(options ToastOptions) (Element, *Widget) {
	id := options.ID + "::details"
	none := options.Details == ""
	collapsible := &Widget{ID: id, Kind: CollapsibleKind, Hidden: none, Flex: &FlexStyle{Direction: Column, NoShrink: true}}
	content := &Widget{ID: id + ":content", Kind: CollapsibleContentKind, Flex: &FlexStyle{Direction: Column}}
	text := idNewTypography(id+":text", options.Details, TypographyProps{Style: MutedText})
	toggle := &Widget{ID: id + ":toggle", Kind: ButtonKind, Text: toastDetailsLabel(false), Variant: Ghost, Trigger: id, Hidden: none, Flex: &FlexStyle{Height: Px(28), NoShrink: true}}
	collapsible.OnEvent = func(event Event) {
		if event.Type == OpenChange {
			open, _ := event.Value.(bool)
			toggle.Text = toastDetailsLabel(open)
		}
	}
	return Element{Widget: collapsible, Children: []Element{{Widget: content, Children: []Element{text}}}}, toggle
}

func toastDetailsLabel(open bool) string {
	if open {
		return "Hide details"
	}
	return "Show details"
}
