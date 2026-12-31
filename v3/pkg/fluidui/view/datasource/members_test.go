package datasource_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// members is the slice whose fields say what their values may be: a level from three
// choices, defaulting to Adult; visits, a whole number never below 0; the day a member
// joined, defaulting to today; an email no two members share; and when a member was
// last seen, which every update stamps.
const members = "testdata/members"

// memberRecord is views/member_gen.go's Member.
type memberRecord struct {
	ID     string    `data:"id,key"`
	Name   string    `data:"name"`
	Email  string    `data:"email"`
	Level  string    `data:"level"`
	Visits int       `data:"visits"`
	Joined time.Time `data:"joined"`
	Seen   time.Time `data:"seen" ui:"Last seen"`
}

func TestTheMembersAppIsWhatSyncWrites(t *testing.T) {
	isWhatSyncWrites(t, members, "member_gen.go")
}

func membersWindow(t *testing.T, db *data.DB, generated bool) *window {
	t.Helper()
	b := view.NewBindings()
	project := datasource.Open(b, "members", db)
	if generated {
		datasource.Define[memberRecord](project, "member", "member")
	}
	project.Connect("members", "member", datasource.Options{Order: []string{"name"}})
	v, err := view.LoadView(os.DirFS(filepath.Join(members, "views")), "members.view.json", b)
	must(t, err)
	return show(t, v)
}

func membersWindowRoot(t *testing.T) *viewdoc.Window {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(members, "views", "members.view.json"))
	must(t, err)
	var project viewdoc.Project
	must(t, json.Unmarshal(content, &project))
	return project.Windows[0]
}

// memberRows reads what the members Table shows below its heading.
func (w *window) memberRows() [][]string {
	var rows [][]string
	for slot := 0; ; slot++ {
		var cells []string
		for col := range 5 {
			cell, found := w.host.Lookup(fmt.Sprintf("%s::rows:row:%d:cell%d", viewdoc.WidgetID("members_table"), slot, col))
			if !found {
				return rows
			}
			cells = append(cells, cell.Text)
		}
		rows = append(rows, cells)
	}
}

// retype replaces what a field holds with text, as a person clearing it would.
func (w *window) retype(id, text string) {
	w.t.Helper()
	must(w.t, w.app.Press(context.Background(), control(id)))
	events := []automation.InputEvent{{Type: "key", Key: "end"}}
	for range []rune(w.value(id)) {
		events = append(events, automation.InputEvent{Type: "key", Key: "backspace"})
	}
	must(w.t, w.app.Driver.Input(context.Background(), append(events, automation.InputEvent{Type: "text", Text: text})...))
	if got := w.value(id); got != text {
		w.t.Fatalf("%s holds %q after retyping %q", id, got, text)
	}
}

// fieldMessage is the message a form shows below a field, or "" for none.
func (w *window) fieldMessage(id string) string {
	if line, found := w.host.Lookup(viewdoc.WidgetID(id) + "::error"); found && !line.Hidden {
		return line.Text
	}
	return ""
}

// choices are a select's options, by value.
func choices(widget *fluidui.Widget) []string {
	var values []string
	for _, option := range widget.Options {
		values = append(values, option.Value)
	}
	return values
}

// The canvas shows the data file's choices in the select bound to them, its samples
// with their defaults, and the app agrees: its form starts from the defaults, Save
// refuses a taken email and a negative count by the field they are about, and a new
// member takes the default level and today.
func TestTheMembersAppShowsWhatTheCanvasShows(t *testing.T) {
	today := pinToday(t).Format(time.DateOnly)
	files := os.DirFS(filepath.Join(members, "views"))
	window := membersWindowRoot(t)
	var canvas [][]string
	for _, row := range datalogic.PreviewRows(files, ".", window.Root)["members.rows"] {
		canvas = append(canvas, []string{row["name"], row["email"], row["level"], row["visits"], row["joined"]})
	}
	want := [][]string{{"Ada", "ada@example.com", "Senior", "12", "2024-03-01"}, {"Grace", "grace@example.com", "Junior", "0", today}}
	if !slices.EqualFunc(canvas, want, slices.Equal) {
		t.Fatalf("the canvas shows %v, want %v", canvas, want)
	}
	levels := []string{"Junior", "Adult", "Senior"}
	lists := datalogic.PreviewChoices(files, ".", window.Root)
	if got := lists["members.choices.level"]; !slices.Equal(got, levels) {
		t.Fatalf("the canvas's choices are %v", lists)
	}
	theme := fluidui.NeutralLight()
	widgets, _, err := viewdoc.BuildWidgetsWithOptions(window, "", viewdoc.RenderOptions{Theme: &theme, Design: true, BoundLists: lists})
	must(t, err)
	shown := slices.IndexFunc(widgets, func(w *fluidui.Widget) bool {
		return strings.HasPrefix(w.ID, viewdoc.WidgetID("level")) && len(w.Options) > 0
	})
	if shown < 0 || !slices.Equal(choices(widgets[shown]), levels) {
		t.Fatalf("the canvas's select shows no choices of the data file")
	}

	for _, generated := range []bool{true, false} {
		t.Run(map[bool]string{true: "generated struct", false: "type made from the file"}[generated], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "members.db")
			w := membersWindow(t, database(t, path), generated)
			w.until("the seeded rows", func() bool { return len(w.memberRows()) == 2 })
			if got := w.memberRows(); !slices.EqualFunc(got, canvas, slices.Equal) {
				t.Fatalf("the app shows %v, and the canvas %v", got, canvas)
			}
			level, found := w.host.Lookup(control("level"))
			if !found || !slices.Equal(choices(level), levels) {
				t.Fatalf("the app's select shows %v", choices(level))
			}
			draft := func() []string {
				level, _ := w.host.Lookup(control("level"))
				return []string{level.Choice, w.value("visits"), w.value("joined")}
			}
			if got, want := draft(), []string{"Adult", "0", today}; !slices.Equal(got, want) {
				t.Fatalf("the form starts from %q, want the defaults %q", got, want)
			}

			w.typeInto("name", "Linus")
			w.typeInto("email", "ada@example.com")
			w.press("add")
			w.until("the refusal of a taken email", func() bool { return w.fieldMessage("email") != "" })
			if got := w.fieldMessage("email"); got != "Email must be unique; that value is already in use" {
				t.Fatalf("the email field says %q", got)
			}

			w.retype("email", "linus@example.com")
			w.typeInto("visits", "-1") // a number field selects what it shows as it takes focus
			if got := w.value("visits"); got != "-1" {
				t.Fatalf("typing -1 into the visits shows %q", got)
			}
			w.press("add")
			w.until("the refusal of a negative count", func() bool { return w.fieldMessage("visits") != "" })
			if got := w.fieldMessage("visits"); got != "Visits must be 0 or more" {
				t.Fatalf("the visits field says %q", got)
			}
			if got := len(w.memberRows()); got != 2 {
				t.Fatalf("a refused record made %d rows", got)
			}
			if got := w.toasts(); len(got) != 0 {
				t.Fatalf("a refusal shown on its field is toasted as well: %q", got)
			}

			w.typeInto("visits", "3")
			if got := w.value("visits"); got != "3" {
				t.Fatalf("typing 3 over the -1 shows %q", got)
			}
			w.press("add")
			w.until("the added row", func() bool { return len(w.memberRows()) == 3 })
			added := []string{"Linus", "linus@example.com", "Adult", "3", today}
			if got := w.memberRows()[2]; !slices.Equal(got, added) {
				t.Fatalf("the new member shows %v, want %v", got, added)
			}

			// A create is stamped only as its defaults say; every update is stamped
			// with the minute it was saved.
			if seen := lastSeen(t, path, "Linus"); !seen.IsZero() {
				t.Fatalf("a new member was last seen %v", seen)
			}
			w.press("add")
			w.until("the update's stamp", func() bool { return !lastSeen(t, path, "Linus").IsZero() })
			if seen := lastSeen(t, path, "Linus"); time.Since(seen) > 2*time.Minute || seen.Second() != 0 {
				t.Fatalf("an update stamped %v", seen)
			}
			if got := len(w.memberRows()); got != 3 {
				t.Fatalf("an update made %d rows", got)
			}
		})
	}
}

// lastSeen reads a member's stamp from the database file, as whatever reads the
// table would.
func lastSeen(t *testing.T, path, name string) time.Time {
	t.Helper()
	pool, err := sql.Open("sqlite", "file:"+path)
	must(t, err)
	defer pool.Close()
	var text string
	if err := pool.QueryRow(`SELECT "seen" FROM "member" WHERE "name" = ?`, name).Scan(&text); err != nil {
		t.Fatalf("%s's stamp: %v", name, err)
	}
	seen, err := time.Parse(time.RFC3339Nano, text)
	must(t, err)
	return seen
}

// TestTheMembersAppBuildsAndRuns builds and runs the members slice as
// TestTheStockAppBuildsAndRuns does the stock one, and finds its samples seeded with
// their defaults.
func TestTheMembersAppBuildsAndRuns(t *testing.T) {
	db := buildAndRun(t, members)
	store, err := data.OpenTable[memberRecord](db, "member")
	must(t, err)
	seeded, err := store.List(data.OrderBy("Name"))
	must(t, err)
	today := time.Now().Format(time.DateOnly)
	if len(seeded) != 2 || seeded[0].Visits != 12 || seeded[1].Level != "Junior" || seeded[1].Joined.Format(time.DateOnly) != today {
		t.Fatalf("the members app's table holds %+v, want the 2 samples, Grace joining today", seeded)
	}
}
