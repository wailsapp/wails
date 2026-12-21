package constructor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func notesEditor(t *testing.T) (*Editor, string) {
	t.Helper()
	state := t.TempDir()
	t.Setenv(StateEnv, state)
	return menuEditor(t), filepath.Join(state, ReleaseNotesSeenFile)
}

func TestReleaseNotesStayAwayOnAFirstRun(t *testing.T) {
	e, seen := notesEditor(t)
	e.UseReleaseNotes(true)
	e.Tick()
	if e.ReleaseNotesOpen() {
		t.Fatal("What's new shown to someone with no earlier release")
	}
	data, err := os.ReadFile(seen)
	if err != nil || strings.TrimSpace(string(data)) != releaseNotesID() {
		t.Fatalf("seen file %q, %v", data, err)
	}
}

func TestReleaseNotesShowOnceWhenUnseen(t *testing.T) {
	e, seen := notesEditor(t)
	if err := os.WriteFile(seen, []byte("an earlier release\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.UseReleaseNotes(true)
	if e.ReleaseNotesOpen() {
		t.Fatal("opened before the editor could draw it")
	}
	e.Tick()
	if !e.ReleaseNotesOpen() {
		t.Fatal("unseen notes were not shown")
	}
	data, err := os.ReadFile(seen)
	if err != nil || strings.TrimSpace(string(data)) != releaseNotesID() {
		t.Fatalf("seen file %q, %v", data, err)
	}

	// The next start of Constructor.
	again, _ := notesEditor(t)
	if err := os.WriteFile(filepath.Join(os.Getenv(StateEnv), ReleaseNotesSeenFile), data, 0o644); err != nil {
		t.Fatal(err)
	}
	again.UseReleaseNotes(true)
	again.Tick()
	if again.ReleaseNotesOpen() {
		t.Fatal("notes already seen were shown again")
	}
}

func TestNewReleaseNotesShowAgain(t *testing.T) {
	e, seen := notesEditor(t)
	if err := os.WriteFile(seen, []byte("an earlier release\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.UseReleaseNotes(true)
	e.Tick()
	if !e.ReleaseNotesOpen() {
		t.Fatal("notes that changed were not shown")
	}
}

func TestReleaseNotesStayAwayWhenAHostAsksForNone(t *testing.T) {
	e, seen := notesEditor(t)
	e.UseReleaseNotes(false)
	e.Tick()
	if e.ReleaseNotesOpen() {
		t.Fatal("shown to automation")
	}
	if _, err := os.Stat(seen); err == nil {
		t.Fatal("a run nobody read them in marked them as seen")
	}
}

func TestReleaseNotesWaitForTheTourOffer(t *testing.T) {
	e, seen := notesEditor(t)
	if err := os.WriteFile(seen, []byte("an earlier release\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.tour.offering = true
	e.UseReleaseNotes(true)
	e.Tick()
	if e.ReleaseNotesOpen() {
		t.Fatal("shown over the tour's offer")
	}
	if data, _ := os.ReadFile(seen); strings.TrimSpace(string(data)) == releaseNotesID() {
		t.Fatal("marked as seen without being shown")
	}
	// The next start, with no offer, shows them.
	e.tour.offering = false
	e.UseReleaseNotes(true)
	e.Tick()
	if !e.ReleaseNotesOpen() {
		t.Fatal("the notes never shown should show at the next start")
	}
}

func TestWhatsNewInHelpOpensTheNotes(t *testing.T) {
	e, _ := notesEditor(t)
	var found bool
	for _, menu := range AppMenus() {
		for _, command := range menu.Commands {
			if menu.Label == "Help" && command.ID == menuReleaseNotes {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("no What's New in Help")
	}
	if e.ReleaseNotesOpen() {
		t.Fatal("open already")
	}
	e.RunMenuCommand(menuReleaseNotes)
	if !e.ReleaseNotesOpen() {
		t.Fatal("the menu command did not open the notes")
	}
	if err := e.UI.CloseOverlay(releaseNotesDialog); err != nil {
		t.Fatal(err)
	}
	e.RunMenuCommand(menuReleaseNotes) // as often as asked, seen or not
	if !e.ReleaseNotesOpen() {
		t.Fatal("did not open the second time")
	}
}

func TestReleaseNotesAreWritten(t *testing.T) {
	blocks := parseReleaseNotes(releaseNotes)
	if len(blocks) < 4 || blocks[0].kind != '#' || strings.Contains(releaseNotes, "GPU UI") {
		t.Fatalf("notes: %+v", blocks)
	}
	var bullets int
	for _, b := range blocks {
		if b.kind == '-' {
			bullets++
		}
	}
	if bullets == 0 {
		t.Fatal("no bullets")
	}
}

// A closed window is laid out every frame with everything else, so its few hundred
// lines of text are put away once it has faded out, and are back before it opens.
func TestClosedReleaseNotesPutTheirTextAway(t *testing.T) {
	e, _ := notesEditor(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	rows := e.widgets[releaseNotesRows]
	var line string
	for id := range e.widgets {
		if strings.HasPrefix(id, releaseNotesRows+":") && (line == "" || id < line) {
			line = id
		}
	}
	if line == "" {
		t.Fatal("the notes have no lines")
	}
	now := time.Now()
	e.putNotesAway(now)
	e.putNotesAway(now.Add(releaseNotesFade / 2))
	if rows.Hidden {
		t.Fatal("put away before the window could have faded out")
	}
	e.putNotesAway(now.Add(releaseNotesFade))
	if !rows.Hidden {
		t.Fatal("a closed window's text was still laid out")
	}

	e.ShowReleaseNotes()
	if rows.Hidden || !e.ReleaseNotesOpen() {
		t.Fatalf("opened with its text hidden: hidden %v, open %v", rows.Hidden, e.ReleaseNotesOpen())
	}
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	if b, ok := e.UI.Bounds(line); !ok || b.H <= 0 {
		t.Fatalf("%s has no size once open: %+v", line, b)
	}
	e.putNotesAway(now.Add(10 * releaseNotesFade))
	if rows.Hidden {
		t.Fatal("put away while open")
	}
}
