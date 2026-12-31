package fluidui

// A toast is a live region: a screen reader announces its title
// and description as it appears, and again when Update changes them,
// without moving focus from what the person was doing. It is polite,
// read once the reader is idle, as a status, unless it is Destructive or
// its Live is assertive: then it is an alert, read at once.

// toastAccessibility is a toast's root semantics for options: named by its
// title and described by its description, which are the words announced.
func toastAccessibility(options ToastOptions) *AccessibilityOptions {
	live := options.Live
	if live == "" && options.Variant == Destructive {
		live = AccessibilityLiveAssertive
	}
	title := options.Title
	a := &AccessibilityOptions{Role: AccessibilityStatus, Live: AccessibilityLivePolite, Label: &title, Description: options.Description}
	if live == AccessibilityLiveAssertive {
		a.Role, a.Live = AccessibilityAlert, live
	}
	return a
}
