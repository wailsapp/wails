//go:build darwin && !ios

package wailsui

// SetTextInputSelection receives only virtual-document metadata. The hosted
// bridge calls it on the AppKit main thread, including session teardown.
func (s *surface) SetTextInputSelection(caretUTF16 int, active bool) {
	s.selection.begin(caretUTF16, active)
	s.marked = ""
}
