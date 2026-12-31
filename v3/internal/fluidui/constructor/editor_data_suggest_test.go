package constructor

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Typing a new object's name alone offers its usual fields, shaped by the objects
// there, and one press makes it as the command and the suggestion's settings would.
func TestTheDataTabSuggestsANewObjectsFields(t *testing.T) {
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "member", []viewgen.FieldSpec{{Name: "Name", Type: "string"}}))
	cli := copyFolder(t, views)
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	if _, shown := e.UI.Lookup("data:new:suggested"); shown {
		t.Fatal("an empty line suggests fields")
	}
	typeText(t, e, "data:new", "booking")
	e.Tick()
	words, shown := e.UI.Lookup("data:new:suggested")
	if !shown || !strings.Contains(words.Text, "Member (a member)") || !strings.Contains(words.Text, "Status (Booked, Waitlisted, Cancelled; starts as Booked)") {
		t.Fatalf("booking beside members suggests %+v", words)
	}
	typeText(t, e, "data:new", "booking: when")
	e.Tick()
	if _, shown := e.UI.Lookup("data:new:suggested"); shown {
		t.Fatal("a line with its own fields still suggests others")
	}
	typeText(t, e, "data:new", "booking:")
	e.Tick()
	// Tab from the line reaches the suggestion, so Tab then Enter takes it.
	if !e.UI.FocusWidget("data:new") {
		t.Fatal("no focus on the New object line")
	}
	e.Tick()
	e.UI.KeyDown(fluidui.KeyTab, false)
	e.Tick()
	if got := e.UI.Focused(); got != "data:new:suggested:use" {
		t.Fatalf("Tab from the line went to %q; status %q", got, e.Status)
	}
	if _, made := readObjectIfThere(views, "booking"); made {
		t.Fatal("leaving the line made the object with no fields")
	}
	before := folderState(t, views)
	pressWidget(t, e, "data:new:suggested:use")

	booking := readObject(t, views, "booking")
	status, _ := booking.Field("status")
	member, _ := booking.Field("member")
	if member == nil || status == nil || !slices.Equal(status.Choices, []string{"Booked", "Waitlisted", "Cancelled"}) || status.Default != "Booked" {
		t.Fatalf("the suggested object was not made with its settings: %+v; status %q", booking.Fields, e.Status)
	}
	// The member it suggests holds a member's record, so it is made a reference to one,
	// as an agent makes it with the suggestion's holds.
	if member.References != "member" {
		t.Fatalf("the suggested member field references %q, not member", member.References)
	}
	fields := viewgen.SuggestFields("booking", []*dataobject.Object{readObject(t, cli, "member")})
	mustChange(t)(viewgen.NewObject(cli, "booking", viewgen.SuggestedSpecs(fields)))
	mustChange(t)(viewgen.UpdateObject(cli, "booking", func(object *dataobject.Object) error {
		if err := viewgen.ApplySuggested(object, fields); err != nil {
			return err
		}
		for _, field := range fields {
			if field.Link != "" {
				holds := field.Link
				if err := viewgen.ApplyFieldSettings(object, field.Spec.Name, viewgen.FieldSettings{References: &holds}); err != nil {
					return err
				}
			}
		}
		return nil
	}))
	sameFolders(t, "a suggested object", views, cli)
	checkData(t, views)
	undoStep(t, e)
	if got := folderState(t, views); !mapsEqual(got, before) {
		t.Fatalf("one undo did not take the suggested object away; status %q", e.Status)
	}
}

// A long suggestion has the room it needs, and nothing it pushes down overlaps.
func TestASuggestionHasRoomForAllItsFields(t *testing.T) {
	views := viewsProject(t)
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	typeText(t, e, "data:new", "attendees")
	e.Tick()
	layoutEditor(t, e, fluidui.Rect{W: 1100, H: 900})
	e.inspectorDirty = true
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	if found := inspectorOverlaps(e); len(found) > 0 {
		t.Fatalf("a suggestion overlaps:\n%s", strings.Join(found, "\n"))
	}
	words, ok := e.UI.Lookup("data:new:suggested")
	if !ok {
		t.Fatal("attendees suggests nothing")
	}
	if lines := dataSuggestionLines(words.Text, words.Flex.Width.Value); lines < 2 {
		t.Fatalf("an attendee's fields fit one line at %v wide: %q", words.Flex.Width.Value, words.Text)
	}
}

func readObjectIfThere(views, name string) (*dataobject.Object, bool) {
	object, err := viewgen.LoadObject(views, name)
	return object, err == nil
}
