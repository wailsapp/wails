package constructor

import (
	"errors"
	"strings"
)

// saveOutcome is what happened to the two things Save all saves. Neither stops the
// other: whatever one meets, the other still gets written.
type saveOutcome struct {
	codeSaved, designSaved       bool
	codeConflict, designConflict bool // another program changed the file: both versions are whole
	codeErr, designErr           error
	problem                      string // the text was saved, but does not parse yet
	componentSaved               bool
	componentErr                 error
}

func (o saveOutcome) conflict() bool { return o.codeConflict || o.designConflict }

// failure says which part could not be saved, and why, for a dialog or the status bar.
func (o saveOutcome) failure() string {
	var parts []string
	if o.codeErr != nil {
		parts = append(parts, "Code not saved: "+o.codeErr.Error())
	}
	if o.designErr != nil {
		parts = append(parts, "Design not saved: "+o.designErr.Error())
	}
	if o.componentErr != nil {
		parts = append(parts, "Component not saved: "+o.componentErr.Error())
	}
	return strings.Join(parts, " · ")
}

// saved names what did get written, so a failure of one part never reads as both.
func (o saveOutcome) saved() string {
	if o.componentSaved {
		o.componentSaved = false
		return strings.TrimSuffix("Saved component · "+o.saved(), " · ")
	}
	switch {
	case o.codeSaved && o.designSaved:
		return "Saved design and code"
	case o.codeSaved:
		return "Saved code"
	case o.designSaved:
		return "Saved design"
	}
	return ""
}

// saveParts writes whatever is unsaved. It is what every Save does, whether it comes
// from the navbar, a key, the menu or a dialog.
func (e *Editor) saveParts() saveOutcome {
	var outcome saveOutcome
	if e.componentDirty() {
		outcome.componentErr = e.saveComponent()
		outcome.componentSaved = outcome.componentErr == nil
	}
	e.onDesign(func() { e.saveDesignParts(&outcome) })
	return outcome
}

func (e *Editor) saveDesignParts(result *saveOutcome) {
	outcome := *result
	defer func() { *result = outcome }()
	if e.code.dirty() {
		e.debug.letAppRun()
		problem, err := e.writeCode()
		switch {
		case errors.Is(err, errCodeChanged):
			outcome.codeConflict = true
		case err != nil:
			outcome.codeErr = err
			e.setCodeMessage(err.Error())
		default:
			outcome.codeSaved, outcome.problem = true, problem
			e.setCodeMessage("")
		}
	}
	// With nothing unsaved this still writes the view: it may have been deleted.
	if e.Document.Dirty() || !e.code.dirty() && !outcome.codeSaved && !outcome.componentSaved {
		err := e.SaveProject(e.Path)
		switch {
		case errors.Is(err, errFileChanged):
			outcome.designConflict = true
		case err != nil:
			outcome.designErr = err
		default:
			outcome.designSaved = true
		}
	}
}

// saveAll is Save all. It asks about one changed file at a time, because there is one
// dialog: settling the first comes back here, which finds the second.
func (e *Editor) saveAll() {
	outcome := e.saveParts()
	e.afterSave(outcome)
	switch {
	case outcome.designConflict:
		e.saveResumes = outcome.codeConflict
		e.askAboutFileChange()
	case outcome.codeConflict:
		e.code.askAboutChange()
	}
}

// afterSave starts what a saved file calls for, and says what happened last, because
// everything on the way there reports as it goes.
func (e *Editor) afterSave(outcome saveOutcome) {
	if outcome.codeSaved || outcome.codeErr != nil {
		e.report(e.UI.Focus(codeSource))
	}
	if outcome.codeSaved {
		e.tour.noteSave()
	}
	status := outcome.saved()
	if failure := outcome.failure(); failure != "" {
		status = strings.TrimPrefix(status+" · "+failure, " · ")
	}
	if outcome.codeSaved && outcome.problem != "" {
		// A check of the text before this one is out of date, and must not clear this.
		e.code.generation++
		e.console.endRecheck()
		e.setCodeMessage("Saved, but it does not parse yet: " + outcome.problem)
	} else if outcome.codeSaved {
		if outcome.failure() == "" {
			status += " · compiling"
		}
		e.code.startCheck(true)
	}
	if status != "" {
		e.Status = status
	}
}

// resumeSave picks Save all up again once the dialog that stopped it is settled.
func (e *Editor) resumeSave(choice string) {
	resume := e.saveResumes
	e.saveResumes = false
	if resume && choice != "cancel" && e.Unsaved() {
		e.saveAll()
	}
}
