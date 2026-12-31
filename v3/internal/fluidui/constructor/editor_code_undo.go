package constructor

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// codeGesture is the Go a menu gesture added beside its edit to the design. The
// document keeps it on that edit, so whatever undoes the edit finds it, and it goes
// when the history does.
type codeGesture struct {
	view, ref string
	kind      string // the property's type; empty for an action
	takes     string // the struct an action is given
	source    string // the action as it was written, to tell whether it still is
	removed   bool
}

func (g *codeGesture) action() bool { return g.kind == "" }

// addGesture writes the Go. An action remembers what it looks like.
func (e *Editor) addGesture(g *codeGesture) error {
	if !g.action() {
		return e.Code.AddProperty(g.view, g.ref, g.kind)
	}
	if err := e.Code.AddAction(g.view, g.ref, g.takes); err != nil {
		return err
	}
	if method, err := e.Code.ReadMethod(g.view, g.ref); err == nil {
		g.source = method.Source
	}
	return nil
}

// followHistory keeps the Go in step with an edit that was just undone or redone.
func (e *Editor) followHistory() bool {
	steps := e.Document.takeSteps()
	for _, step := range steps {
		if deletion, ok := step.tag.(*componentDeletion); ok {
			e.followDeletion(deletion, step.undone)
			continue
		}
		if edit, ok := step.tag.(*configEdit); ok {
			e.followConfig(edit, step.undone)
			continue
		}
		if edit, ok := step.tag.(*dataEdit); ok {
			e.followData(edit, step.undone)
			continue
		}
		g, ok := step.tag.(*codeGesture)
		if !ok || g.view != e.Path || e.Code == nil {
			continue
		}
		if step.undone {
			e.undoGesture(g)
		} else if g.removed {
			e.redoGesture(g)
		}
	}
	return len(steps) > 0
}

// undoGesture removes what the gesture added, if it is still exactly that. The view
// is saved first: the file still holding the binding is the very thing that would
// stop the member going, and a rebuild would otherwise read a view naming it.
func (e *Editor) undoGesture(g *codeGesture) {
	keep := func(why string) { e.Status = "Undone, and " + g.ref + " was kept: " + why }
	if e.code.dirty() {
		keep("the code panel has unsaved text")
		return
	}
	if err := e.SaveProject(e.Path); errors.Is(err, errFileChanged) {
		keep("the view changed on disk")
		e.askAboutFileChange()
		return
	} else if err != nil {
		keep(err.Error())
		return
	}
	var err error
	if g.action() {
		method, readErr := e.Code.ReadMethod(g.view, g.ref)
		if readErr != nil {
			keep(readErr.Error())
			return
		}
		if method.Source != g.source {
			keep("it has been changed")
			return
		}
		if panel := e.code.panel; panel != nil && !panel.file && strings.EqualFold(panel.name, g.ref) {
			e.code.closeCode()
		}
		err = e.Code.RemoveAction(g.view, g.ref)
	} else {
		err = e.Code.RemoveProperty(g.view, g.ref, g.kind)
	}
	if err != nil {
		keep(err.Error())
		return
	}
	g.removed = true
	e.LoadViewManifest(filepath.Dir(g.view))
	e.syncCodePanel()
	e.Status = "Undone, and " + g.ref + " removed"
}

// redoGesture puts back what Undo removed, because the edit coming back names it.
func (e *Editor) redoGesture(g *codeGesture) {
	if err := e.addGesture(g); err != nil {
		e.Status = "Redone, but " + g.ref + " could not be added back: " + err.Error()
		return
	}
	g.removed = false
	e.LoadViewManifest(filepath.Dir(g.view))
	e.syncCodePanel()
	e.Status = "Redone, and " + g.ref + " added back"
	if err := e.SaveProject(e.Path); errors.Is(err, errFileChanged) {
		e.askAboutFileChange()
	} else if err != nil {
		e.Status = "Redone, but the view was not saved: " + err.Error()
	}
}

type unusedMember struct {
	name     string
	property bool
	kept     string // why it cannot be deleted, for one that nothing uses but stays
}

// askUses finds out what deleting each member would meet, which only the Go can
// say and which takes longer than a frame. Until the answer comes nothing is offered.
func (cs *codeState) askUses() {
	e := cs.e
	if !e.goCode() || e.start != nil { // the Start screen shows a template, not a project
		return
	}
	if cs.usesAnswers == nil {
		cs.usesAnswers = make(chan codeUses, 4)
	}
	if cs.usesFor != e.Path {
		cs.uses = nil
	}
	cs.usesFor = e.Path
	cs.usesAsked++
	asked, path, code, answers := cs.usesAsked, e.Path, e.Code, cs.usesAnswers
	go func() {
		uses, err := code.Uses(path)
		answers <- codeUses{asked, uses, err}
	}()
}

// receiveUses takes the latest answer. A project whose Go cannot be read has none,
// and then nothing is offered for deletion rather than something being refused.
func (cs *codeState) receiveUses() bool {
	e := cs.e
	select {
	case answer := <-cs.usesAnswers:
		if answer.asked != cs.usesAsked {
			return false
		}
		cs.usesAnswered = answer.asked
		cs.uses = make(map[string]MemberUse, len(answer.uses))
		if answer.err == nil {
			for _, use := range answer.uses {
				cs.uses[use.Name] = use
			}
		}
		e.inspectorDirty = true
		return true
	default:
		return false
	}
}

// unusedMembers lists the open model's properties and actions nothing in the project
// uses: not this design, not another view and not its Go. That is how one left
// behind is found and cleared away.
func (e *Editor) unusedMembers() []unusedMember {
	if e.manifest == nil || !e.goCode() || e.code.usesFor != e.Path {
		return nil
	}
	project, err := json.Marshal(e.Document.Project)
	if err != nil {
		return nil
	}
	var unused []unusedMember
	add := func(name string, property bool) {
		use, known := e.code.uses[name]
		if known && !use.Used && strings.HasPrefix(name, e.modelName()+".") && !strings.Contains(string(project), strconv.Quote(name)) {
			unused = append(unused, unusedMember{name, property, strings.TrimSuffix(use.Refusal, ", so it was kept")})
		}
	}
	for _, property := range e.manifest.Properties {
		add(property.Name, true)
	}
	for _, action := range e.manifest.Actions {
		add(action, false)
	}
	slices.SortFunc(unused, func(a, b unusedMember) int { return strings.Compare(a.name, b.name) })
	return unused
}

// addUnusedMembers offers those for deletion, and says why of those that stay,
// so that nothing is offered only to be refused.
func (e *Editor) addUnusedMembers(defs *[]*fluidui.Widget, parent string, width float64, y *float64) {
	unused := e.unusedMembers()
	if len(unused) == 0 {
		return
	}
	e.addBindingHeading(defs, parent, "inspector:unused:title", "Not used anywhere", width, y)
	for _, member := range unused {
		if member.kept != "" {
			*defs = append(*defs, &fluidui.Widget{ID: "inspector:unused:" + member.name, Parent: parent, Kind: fluidui.TextKind, Text: member.kept, Size: 11, Flex: absolute(0, *y, width, 30)})
			*y += 36
			continue
		}
		*defs = append(*defs, &fluidui.Widget{ID: "inspector:unused:" + member.name, Parent: parent, Kind: fluidui.ButtonKind, Text: "Delete " + e.shortName(member.name), Variant: fluidui.Outline, Flex: absolute(0, *y, width, 30), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.deleteMember(member)
			}
		}})
		*y += 36
	}
}

func (e *Editor) deleteMember(member unusedMember) {
	if e.Document.Dirty() {
		if err := e.SaveProject(e.Path); errors.Is(err, errFileChanged) {
			e.askAboutFileChange()
			return
		} else if err != nil {
			e.report(err)
			return
		}
	}
	var err error
	if member.property {
		err = e.Code.RemoveProperty(e.Path, member.name, "")
	} else {
		err = e.Code.RemoveAction(e.Path, member.name)
	}
	if err != nil {
		e.Status = err.Error()
		return
	}
	e.LoadViewManifest(filepath.Dir(e.Path))
	e.syncCodePanel()
	e.Status = fmt.Sprintf("Deleted %s", member.name)
}

// usesAnswered reports that the latest question has its answer.
func (e *Editor) usesAnswered() bool { return e.code.usesAnswered == e.code.usesAsked }
