package fluidui

import "sync"

// Paint copies are scoped to drawControl; nested calls borrow distinct objects.
var controlDisplayCopies = sync.Pool{New: func() any { return new(Widget) }}

func releaseControlDisplay(w *Widget) {
	*w = Widget{}
	controlDisplayCopies.Put(w)
}
