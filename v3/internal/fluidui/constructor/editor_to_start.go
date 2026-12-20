package constructor

// GoToStart is File's Start Screen… and the finish's Examples: the project closes, as it
// would on quitting, with the same questions about unsaved work and a running app, and
// the host shows the Start screen once it has. Cancelling either question stays here.
func (e *Editor) GoToStart(examples bool) {
	if !e.OnStartScreen {
		e.Status = "The Start screen needs Constructor opened with wails3 constructor"
		return
	}
	e.AskToClose()
	e.toStart = &examples // after: a close asked for any other way is only a close
}

// StartAfterClose says whether the window closed for the Start screen, and whether
// at Examples. It means something only once Closing does.
func (e *Editor) StartAfterClose() (start, examples bool) {
	if !e.closing || e.toStart == nil {
		return false, false
	}
	return true, *e.toStart
}

// ShowExamples opens the Start screen's Examples.
func (e *Editor) ShowExamples() {
	if e.start != nil {
		e.start.tab, e.start.dirty, e.start.toGallery = examplesTab, true, true
	}
}
