package fluidui

import "unicode/utf8"

func (ui *UI) accessibilityClipboard(w *Widget, r AccessibilityRequest) bool {
	length := utf8.RuneCountInString(w.Text)
	if w.Password || r.Start < 0 || r.End < r.Start || r.End > length {
		return false
	}
	anchor, caret := w.selectionAnchor, w.cursor
	w.selectionAnchor, w.cursor = r.Start, r.End
	before := editSnapshot(w)
	var err error
	switch r.Action {
	case AccessibilityCopyText:
		err = ui.Copy(w.ID)
	case AccessibilityCutText:
		err = ui.Cut(w.ID)
	case AccessibilityPasteText:
		err = ui.Paste(w.ID)
	}
	if (r.Action == AccessibilityCopyText || err != nil) && ui.byID[w.ID] == w && editSnapshot(w) == before {
		w.selectionAnchor, w.cursor = anchor, caret
	}
	if err != nil {
		ui.emit(w, ClipboardError, err)
	}
	return err == nil
}
