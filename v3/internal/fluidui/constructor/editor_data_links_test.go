package constructor

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// Link to… on an object's page makes a link object as wails3 edit data link makes
// one. The object's page then lists what its records pick many of through it, which
// opens the link object, whose page says what it links.
func TestTheDataTabLinksTwoObjectsAndShowsTheLink(t *testing.T) {
	skipSlow(t)
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "student", []viewgen.FieldSpec{{Name: "Name", Type: "string", Required: true}}))
	mustChange(t)(viewgen.NewObject(views, "course", []viewgen.FieldSpec{{Name: "Title", Type: "string", Required: true}}))
	cli := copyFolder(t, views)
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	openDataObject(t, e, "student")
	if _, ok := e.UI.Lookup("data:object:student:links:picks:student-course"); ok {
		t.Fatal("a student picks courses before there is a link")
	}
	before := folderState(t, views)
	chooseOption(t, e, "data:object:student:links:new", "course")
	if _, made := readObjectIfThere(views, "student-course"); !made {
		t.Fatalf("Link to… made no link object; status %q", e.Status)
	}
	mustChange(t)(viewgen.NewLink(cli, "", "student", "course"))
	sameFolders(t, "a link", views, cli)
	checkData(t, views)

	openDataObject(t, e, "student")
	picks, ok := e.UI.Lookup("data:object:student:links:picks:student-course")
	if !ok || picks.Text != "Picks many Course records through StudentCourse" {
		t.Fatalf("the student's page shows %+v", picks)
	}
	pressWidget(t, e, "data:object:student:links:picks:student-course")
	linked, ok := e.UI.Lookup("data:object:student-course:links:links")
	if !ok || !strings.HasPrefix(linked.Text, "StudentCourse links Student and Course") {
		t.Fatalf("the link object's page says %+v; status %q", linked, e.Status)
	}
	if _, ok := e.UI.Lookup("data:object:course:links:links"); ok {
		t.Fatal("an object that is no link says it links two")
	}

	// A second link of the same name is refused as the command refuses it.
	after := folderState(t, views)
	openDataObject(t, e, "student")
	chooseOption(t, e, "data:object:student:links:new", "course")
	if got := folderState(t, views); !mapsEqual(got, after) || !strings.Contains(e.Status, "already exists") {
		t.Fatalf("a second link of one name was not refused: status %q", e.Status)
	}
	undoStep(t, e)
	if got := folderState(t, views); !mapsEqual(got, before) {
		t.Fatalf("one undo did not take the link away; status %q", e.Status)
	}
}
