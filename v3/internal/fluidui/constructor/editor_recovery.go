package constructor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Unsaved work is copied into Constructor's own state folder every few seconds, never
// into the project, so that a crash loses at most those seconds. Opening the project
// again offers the copy back, as unsaved work to look over and save. Saving or
// discarding everything removes it.

// recoveryEvery is how long work stays unsaved before it is copied, and the most often
// a copy is written.
const recoveryEvery = 3 * time.Second

// recoveryRecord is what a recovery file holds.
type recoveryRecord struct {
	Path  string    `json:"path"`
	Saved time.Time `json:"saved"`
	// Design is the view as edited, and DesignBase the hash of the file on disk it
	// was edited from, which it is restored over only while that is unchanged.
	Design     json.RawMessage `json:"design,omitempty"`
	DesignBase string          `json:"designBase,omitempty"`
	Code       []recoveredCode `json:"code,omitempty"`
}

// recoveredCode is the unsaved text of one code tab. Method is the method's text as it
// was opened when the tab showed one method, and Base otherwise the hash of the whole
// file as it was opened.
type recoveredCode struct {
	File   string `json:"file"`
	Target string `json:"target"`
	Method string `json:"method,omitempty"`
	Base   string `json:"base,omitempty"`
	Text   string `json:"text"`
}

type recoveryState struct {
	path    string // the view this is about
	written string // what the file holds, as a key; empty when there is no file
	pending string // unsaved work not yet written, as a key
	due     time.Time
	offer   *recoveryRecord // found on opening, until it is answered
	toast   string
	// closed says the offer's toast went. The toaster takes the toast down before it
	// runs Restore, so what closing means is decided a Tick later, once Restore has
	// had its turn.
	closed bool
}

func hashText(text []byte) string {
	sum := sha256.Sum256(text)
	return hex.EncodeToString(sum[:])
}

// recoveryFile is where the copy for a view goes, or "" with no state folder.
func recoveryFile(path string) string {
	folder := StateFolder()
	if folder == "" || path == "" {
		return ""
	}
	if absolute, err := filepath.Abs(path); err == nil {
		path = absolute
	}
	return filepath.Join(folder, "recovery", hashText([]byte(path))[:20]+".json")
}

// tickRecovery copies unsaved work once it has been unsaved a few seconds, removes the
// copy once nothing is unsaved, and offers back a copy found for a view on opening it.
func (e *Editor) tickRecovery(now time.Time) bool {
	r := &e.recovery
	if e.start != nil || !viewdoc.IsViewFile(e.Path) {
		return false
	}
	changed := false
	if r.closed {
		r.closed = false
		e.discardRecovery() // nothing, if Restore took the offer
	}
	if r.path != e.Path {
		changed = e.leaveRecovery()
		*r = recoveryState{path: e.Path}
		changed = e.offerRecovery() || changed
	}
	if r.offer != nil {
		return changed // a copy waiting for an answer is not written over
	}
	if !e.Unsaved() {
		if r.written != "" {
			_ = os.Remove(recoveryFile(r.path))
			r.written = ""
		}
		r.pending = ""
		return changed
	}
	key := e.recoveryKey()
	if key == r.written {
		r.pending = ""
		return changed
	}
	if key != r.pending {
		r.pending, r.due = key, now.Add(recoveryEvery)
		if r.written == "" {
			return changed
		}
	}
	if now.Before(r.due) {
		return changed
	}
	if err := e.writeRecovery(now); err == nil {
		r.written, r.pending = key, ""
	}
	return changed
}

// recoveryWait is how long until a copy is due, which the window must wake for, or a
// negative duration when none is.
func (e *Editor) recoveryWait(now time.Time) time.Duration {
	if e.recovery.pending == "" {
		return -1
	}
	return max(e.recovery.due.Sub(now), time.Millisecond)
}

// recoveryKey changes whenever the unsaved work does.
func (e *Editor) recoveryKey() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d %v\x00", e.design().Revision, e.design().Dirty())
	for _, c := range e.unsavedCode() {
		b.WriteString(c.File + "\x00" + c.Text + "\x00")
	}
	return hashText([]byte(b.String()))
}

// unsavedCode is the text of every code tab with unsaved changes.
func (e *Editor) unsavedCode() []recoveredCode {
	var code []recoveredCode
	add := func(panel *codePanel, text string) {
		if panel == nil || panel.image != nil || text == panel.shown {
			return
		}
		c := recoveredCode{File: panel.method.File, Target: panel.target, Text: text}
		if panel.file {
			c.Base = hashText([]byte(panel.shown))
		} else {
			c.Method = panel.shown
		}
		code = append(code, c)
	}
	if source := e.widgets[codeSource]; source != nil {
		add(e.code.panel, source.Text)
	}
	for i, tab := range e.code.tabs {
		if i != e.code.active {
			add(tab.panel, tab.text)
		}
	}
	return code
}

func (e *Editor) writeRecovery(now time.Time) error {
	file := recoveryFile(e.Path)
	if file == "" {
		return errors.New("no state folder")
	}
	record := recoveryRecord{Path: e.Path, Saved: now, Code: e.unsavedCode()}
	if doc := e.design(); doc.Dirty() {
		design, err := json.Marshal(doc.Project)
		if err != nil {
			return err
		}
		record.Design = design
		if disk, err := os.ReadFile(e.Path); err == nil {
			record.DesignBase = hashText(disk)
		}
	}
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	return writeFileAtomically(file, data)
}

// leaveRecovery is the editor moving to another view. A copy of work left unsaved
// stays for next time; an offer nobody answered goes, with its copy kept.
func (e *Editor) leaveRecovery() bool {
	r := &e.recovery
	r.offer = nil // so that taking the toast down discards nothing
	if r.toast == "" || e.notices.toaster == nil {
		return false
	}
	_ = e.notices.toaster.Dismiss(r.toast)
	r.toast = ""
	return true
}

// offerRecovery looks for a copy of work left unsaved in this view, and offers it.
func (e *Editor) offerRecovery() bool {
	r := &e.recovery
	file := recoveryFile(e.Path)
	if file == "" {
		return false
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return false
	}
	var record recoveryRecord
	if json.Unmarshal(data, &record) != nil || (len(record.Design) == 0 && len(record.Code) == 0) {
		_ = os.Remove(file)
		return false
	}
	r.offer = &record
	r.written = "found" // the file is there until the offer is answered
	if e.notices.toaster == nil {
		return false
	}
	what := "changes"
	switch {
	case len(record.Design) == 0:
		what = "Go"
	case len(record.Code) == 0:
		what = "design changes"
	}
	description := fmt.Sprintf("Constructor closed with unsaved %s in %s, from %s. Restore brings them back unsaved; closing this discards them.", what, filepath.Base(e.Path), record.Saved.Local().Format("Jan 2 15:04"))
	r.toast, _ = e.notices.toaster.Add(fluidui.ToastOptions{
		Title: "Unsaved work", Description: description, Persistent: true,
		ActionLabel: "Restore", OnAction: func() { e.restoreRecovery() },
		OnDismiss: func() { e.recovery.closed = true },
	})
	return true
}

// discardRecovery is the offer being closed without Restore.
func (e *Editor) discardRecovery() {
	r := &e.recovery
	if r.offer == nil {
		return
	}
	r.offer, r.toast, r.written = nil, "", ""
	_ = os.Remove(recoveryFile(r.path))
}

// restoreRecovery puts the copy back as unsaved work. Each part goes back only over
// the file it was made from, unchanged; any other part is kept and said.
func (e *Editor) restoreRecovery() {
	r := &e.recovery
	record := r.offer
	if record == nil {
		return
	}
	r.offer, r.toast = nil, ""
	var kept []string
	if len(record.Design) > 0 {
		if err := e.restoreDesign(record); err != nil {
			kept = append(kept, filepath.Base(e.Path)+" ("+err.Error()+")")
		}
	}
	for _, code := range record.Code {
		if err := e.restoreCode(code); err != nil {
			kept = append(kept, filepath.Base(code.File)+" ("+err.Error()+")")
		}
	}
	file := recoveryFile(r.path)
	if len(kept) == 0 {
		_ = os.Remove(file)
		r.written = ""
		e.Status = "Restored unsaved work: save to keep it"
	} else {
		// The copy moves aside, where the next copy of this view does not replace it.
		aside := strings.TrimSuffix(file, ".json") + "-kept-" + time.Now().Format("20060102-150405") + ".json"
		if err := os.Rename(file, aside); err != nil {
			aside = file
		}
		r.written = ""
		e.Status = "Restored what could be. Not restored: " + strings.Join(kept, ", ") + ". The copy is kept at " + aside
	}
	e.refresh()
}

func (e *Editor) restoreDesign(record *recoveryRecord) error {
	if disk, err := os.ReadFile(e.Path); err != nil || hashText(disk) != record.DesignBase {
		return errors.New("the file changed since")
	}
	var project viewdoc.Project
	if err := json.Unmarshal(record.Design, &project); err != nil {
		return err
	}
	return e.design().ReplaceProject("Restore unsaved work", &project)
}

func (e *Editor) restoreCode(code recoveredCode) error {
	if !e.goCode() {
		return errors.New("this view has no Go to restore into")
	}
	e.moveToFile(code.Target, 0, "Restore")
	panel := e.code.panel
	if panel == nil || panel.method.File != code.File {
		return errors.New("it could not be opened")
	}
	text := code.Text
	switch {
	case code.Method != "":
		if !strings.Contains(panel.shown, code.Method) {
			return errors.New("the method changed since")
		}
		text = strings.Replace(panel.shown, code.Method, code.Text, 1)
	case hashText([]byte(panel.shown)) != code.Base:
		return errors.New("the file changed since")
	}
	source, ok := e.UI.Lookup(codeSource)
	if !ok {
		return errors.New("it could not be opened")
	}
	source.Text = text
	if source.OnEvent != nil {
		source.OnEvent(fluidui.Event{Type: fluidui.Change, ID: codeSource, Value: text})
	}
	return nil
}
