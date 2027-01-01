package constructor

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The What's new window: the notes for this release, shown once on the first start
// after an upgrade and again from Help. What has been shown is one line in the state folder, the notes' own hash, so a
// release with new notes shows them once more and nothing needs a version number.

//go:embed release-notes.md
var releaseNotes string

const (
	releaseNotesDialog = "editor:release-notes"
	releaseNotesBody   = "editor:release-notes:body"
	releaseNotesScroll = "editor:release-notes:scroll"
	releaseNotesRows   = "editor:release-notes:rows"
	releaseNotesFooter = "editor:release-notes:footer"
	releaseNotesDone   = "editor:release-notes:done"
	releaseNotesWide   = 480.
	releaseNotesHigh   = 360.

	// ReleaseNotesSeenFile is the file in the state folder that remembers which notes
	// have been shown.
	ReleaseNotesSeenFile = "release-notes-seen"
)

type releaseNotesState struct {
	file    string // where what was shown is kept; empty when there is nowhere
	pending bool   // to be opened on the next Tick
	// closedAt is when the window was first seen closed, for its text to be put away
	// once it has faded out.
	closedAt time.Time
}

// releaseNotesFade is longer than the window takes to fade out when it closes.
const releaseNotesFade = time.Second

type noteBlock struct {
	kind byte // '#' title, '2' heading, '-' bullet, 'p' paragraph
	text string
}

// releaseNotesID names these notes: the start of their hash.
func releaseNotesID() string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(releaseNotes)))
	return hex.EncodeToString(sum[:8])
}

func parseReleaseNotes(source string) []noteBlock {
	var blocks []noteBlock
	for _, line := range strings.Split(source, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "":
		case strings.HasPrefix(line, "## "):
			blocks = append(blocks, noteBlock{'2', strings.TrimSpace(line[3:])})
		case strings.HasPrefix(line, "# "):
			blocks = append(blocks, noteBlock{'#', strings.TrimSpace(line[2:])})
		case strings.HasPrefix(line, "- "):
			blocks = append(blocks, noteBlock{'-', strings.TrimSpace(line[2:])})
		default:
			blocks = append(blocks, noteBlock{'p', line})
		}
	}
	return blocks
}

// plainNote is a line without its code marks, which the window has no font for.
func plainNote(s string) string { return strings.ReplaceAll(s, "`", "") }

// UseReleaseNotes says whether this session may show the notes by itself. A host leaves
// it off for automation, shots and tests, where a dialog would be in the way, as it
// leaves off the tour's offer. Someone being offered the tour sees that first: the notes
// wait for the next start, as they have still not been shown.
func (e *Editor) UseReleaseNotes(show bool) {
	n := &e.notes
	if state := StateFolder(); state != "" {
		n.file = filepath.Join(state, ReleaseNotesSeenFile)
	}
	if !show || n.seen() || e.tour.offering {
		return
	}
	first := n.firstRun()
	n.remember()
	// What's new means something only to someone who had an earlier release: a
	// first run has the Start screen to greet it, and the notes stay in Help.
	n.pending = !first
}

// firstRun reports whether no notes have ever been shown here.
func (n *releaseNotesState) firstRun() bool {
	_, err := os.Stat(n.file)
	return n.file != "" && os.IsNotExist(err)
}

func (n *releaseNotesState) seen() bool {
	if n.file == "" {
		return true // nowhere to remember it: asking every time would be worse
	}
	data, err := os.ReadFile(n.file)
	return err == nil && strings.TrimSpace(string(data)) == releaseNotesID()
}

func (n *releaseNotesState) remember() {
	if n.file == "" {
		return
	}
	if os.MkdirAll(filepath.Dir(n.file), 0o755) == nil {
		_ = writeFileAtomically(n.file, []byte(releaseNotesID()+"\n"))
	}
}

// ShowReleaseNotes opens the window, as the Help menu does.
func (e *Editor) ShowReleaseNotes() {
	e.notes.pending = false
	e.notes.closedAt = time.Time{}
	e.widgets[releaseNotesRows].Hidden = false
	e.report(e.UI.OpenOverlay(releaseNotesDialog))
}

// ReleaseNotesOpen reports whether the window is up.
func (e *Editor) ReleaseNotesOpen() bool {
	w, found := e.UI.Lookup(releaseNotesDialog)
	return found && w.Open
}

func (e *Editor) tickReleaseNotes() bool {
	if e.notes.pending {
		e.ShowReleaseNotes()
		return true
	}
	e.putNotesAway(time.Now())
	return false
}

// putNotesAway hides the notes' text while the window is closed. A closed window is
// laid out with everything else, every frame, so its bounds stay current, and the
// notes are a few hundred lines of wrapped text: hidden, layout passes over them.
// They are put away only once the window has faded out, and are back before it opens.
func (e *Editor) putNotesAway(now time.Time) {
	rows := e.widgets[releaseNotesRows]
	if rows == nil || rows.Hidden || e.ReleaseNotesOpen() {
		e.notes.closedAt = time.Time{}
		return
	}
	if e.notes.closedAt.IsZero() {
		e.notes.closedAt = now
		return
	}
	if now.Sub(e.notes.closedAt) >= releaseNotesFade {
		rows.Hidden = true
	}
}

func noteText(id, parent, text string, size float64, weight int, ink func(fluidui.Theme) color.NRGBA, indent float64, bullet bool) *fluidui.Widget {
	leading := size + 7
	w := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.CustomKind, Text: text, Size: size, Weight: weight, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), MinHeight: fluidui.Px(leading), NoShrink: true}}
	w.MeasureWrappedText(size, weight, leading, fluidui.Edges{Left: indent})
	w.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		if bullet {
			r.Text(fluidui.Rect{X: b.X + 2, Y: b.Y, W: indent, H: leading}, "•", size, weight, ink(r.Theme), false)
		}
		for i, line := range r.WrapText(w.Text, max(1, b.W-indent), size, weight) {
			r.Text(fluidui.Rect{X: b.X + indent, Y: b.Y + float64(i)*leading, W: max(1, b.W-indent), H: leading}, line, size, weight, ink(r.Theme), false)
		}
	}
	return w
}

func (e *Editor) mountReleaseNotes() error {
	const inner = releaseNotesWide - 14 // room for the scroll bar
	widgets := []*fluidui.Widget{
		{ID: releaseNotesDialog, Kind: fluidui.DialogKind, Text: "What's new in FluidUI", Dialog: &fluidui.DialogOptions{ContentID: releaseNotesBody, FooterID: releaseNotesFooter}},
		{ID: releaseNotesBody, Parent: releaseNotesDialog, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: releaseNotesWide, H: releaseNotesHigh}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(releaseNotesWide), Height: fluidui.Px(releaseNotesHigh)}},
		{ID: releaseNotesScroll, Parent: releaseNotesBody, Kind: fluidui.ScrollAreaKind, ScrollArea: workspaces.Firm(), Bounds: fluidui.Rect{W: releaseNotesWide, H: releaseNotesHigh}, Flex: absolute(0, 0, releaseNotesWide, releaseNotesHigh)},
		{ID: releaseNotesRows, Parent: releaseNotesScroll, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Width: fluidui.Px(inner)}},
		{ID: releaseNotesFooter, Parent: releaseNotesDialog, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: releaseNotesWide, H: 38}, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8}},
		{ID: releaseNotesDone, Parent: releaseNotesFooter, Kind: fluidui.ButtonKind, Text: "Done", Bounds: fluidui.Rect{W: 104, H: 34}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.report(e.UI.CloseOverlay(releaseNotesDialog))
			}
		}},
	}
	foreground := func(t fluidui.Theme) color.NRGBA { return t.Foreground }
	muted := func(t fluidui.Theme) color.NRGBA { return t.MutedForeground }
	for i, block := range parseReleaseNotes(releaseNotes) {
		id := releaseNotesRows + ":" + string(rune('a'+i/26)) + string(rune('a'+i%26))
		text := plainNote(block.text)
		switch block.kind {
		case '2':
			w := noteText(id, releaseNotesRows, text, 14, 600, foreground, 0, false)
			w.Flex.Margin = fluidui.Edges{Top: 8}
			widgets = append(widgets, w)
		case '-':
			widgets = append(widgets, noteText(id, releaseNotesRows, text, 13, 400, foreground, 14, true))
		case 'p':
			widgets = append(widgets, noteText(id, releaseNotesRows, text, 12, 400, muted, 0, false))
		}
	}
	for _, w := range widgets {
		if err := e.add(w); err != nil {
			return err
		}
	}
	return nil
}
