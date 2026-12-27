package datalogic_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A school: students take many courses through enrolments, each of which says the
// grade the student is in it for. A course that is full refuses a new enrolment.
const (
	studentFile = `{"version": 1, "name": "Student", "table": "students", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "name", "name": "Name", "type": "string"}
	], "seed": true, "samples": [{"id": 1, "name": "Ada"}, {"id": 2, "name": "Grace"}]}`
	courseFile = `{"version": 1, "name": "Course", "table": "courses", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "title", "name": "Title", "type": "string"},
	  {"id": "full", "name": "Full", "type": "bool"}
	], "seed": true, "samples": [{"id": 1, "title": "Maths"}, {"id": 2, "title": "Art"}, {"id": 3, "title": "Music", "full": true}]}`
	enrolmentFile = `{"version": 1, "name": "Enrolment", "table": "enrolments", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "student", "name": "Student", "type": "int", "references": "student"},
	  {"id": "course", "name": "Course", "type": "int", "references": "course"},
	  {"id": "grade", "name": "Grade", "type": "string", "default": "Pass"}
	], "rules": [
	  {"id": "full", "on": ["create"], "conditions": [{"type": "equals", "left": "${event.course}", "right": "3"}],
	   "actions": [{"type": "record.refuse", "params": {"message": "The course is full."}}]},
	  {"id": "said", "on": ["create"], "actions": [{"type": "log", "params": {"message": "Enrolled in ${event.course}"}}]}
	]}`
)

func school(t *testing.T) *datalogic.Memory {
	t.Helper()
	memory, err := datalogic.NewMemory(object(t, "student", studentFile), object(t, "course", courseFile), object(t, "enrolment", enrolmentFile))
	if err != nil {
		t.Fatal(err)
	}
	return memory
}

// enrolled are the courses a student's enrolments name, sorted, and their grades.
func enrolled(memory *datalogic.Memory, student float64) (courses, grades []string) {
	for _, row := range memory.Rows("enrolment") {
		if row["student"] == student {
			courses = append(courses, datalogic.Text(row["course"]))
			grades = append(grades, datalogic.Text(row["grade"]))
		}
	}
	slices.Sort(courses)
	return courses, grades
}

// An object with a reference to another and a second reference links the two: a
// student picks many courses through enrolment, and a course many students. An
// object that links one two ways names each by the field it picks with.
func TestALinkObjectLinksTheObjectsItReferences(t *testing.T) {
	objects := []*dataobject.Object{object(t, "student", studentFile), object(t, "course", courseFile), object(t, "enrolment", enrolmentFile)}
	links := dataobject.Links(objects, "student")
	if len(links) != 1 || links[0].Name != "enrolment" || links[0].Via.ID != "student" || links[0].Pick.ID != "course" || links[0].Picked != "course" {
		t.Fatalf("a student links %+v, want courses through enrolment", links)
	}
	if links := dataobject.Links(objects, "course"); len(links) != 1 || links[0].Picked != "student" {
		t.Fatalf("a course links %+v, want students through enrolment", links)
	}
	friendship := object(t, "friendship", `{"version": 1, "name": "Friendship", "table": "friendships", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "student", "name": "Student", "type": "int", "references": "student"},
	  {"id": "course", "name": "Course", "type": "int", "references": "course"},
	  {"id": "since", "name": "Since", "type": "int", "references": "course"}
	]}`)
	var names []string
	for _, link := range dataobject.Links(append(objects, friendship), "student") {
		names = append(names, link.Name)
	}
	if strings.Join(names, " ") != "enrolment friendship.course friendship.since" {
		t.Fatalf("the links are %v", names)
	}
	if links := dataobject.Links(objects, "enrolment"); len(links) != 0 {
		t.Fatalf("a link object links %+v itself", links)
	}
}

// A save that picks many keeps one link record for each record picked: a new student
// gets an enrolment in each course picked, with its defaults, and an edit adds what
// is newly picked and deletes what no longer is, keeping the rest as they are.
func TestASaveKeepsALinkForEachRecordPicked(t *testing.T) {
	memory := school(t)
	saved, err := memory.SaveLinked("student", map[string]any{"name": "Lin"}, datalogic.Picks{"enrolment": {"1", "2"}})
	if err != nil {
		t.Fatal(err)
	}
	key := saved.Stored["id"].(float64)
	if courses, grades := enrolled(memory, key); !slices.Equal(courses, []string{"1", "2"}) || !slices.Equal(grades, []string{"Pass", "Pass"}) {
		t.Fatalf("a new student is in %v with grades %v, want 1 and 2, each a Pass", courses, grades)
	}
	if len(saved.Effects.Logs) != 2 || len(saved.Effects.Created) != 2 {
		t.Fatalf("the enrolments' rules did %+v", saved.Effects)
	}
	// A grade set on the link is kept while its course stays picked.
	for _, row := range memory.Rows("enrolment") {
		if row["course"] == 2.0 {
			row["grade"] = "Merit"
			if _, err := memory.Write("enrolment", "update", row); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := memory.SaveLinked("student", map[string]any{"id": key, "name": "Lin"}, datalogic.Picks{"enrolment": {"2"}}); err != nil {
		t.Fatal(err)
	}
	if courses, grades := enrolled(memory, key); !slices.Equal(courses, []string{"2"}) || !slices.Equal(grades, []string{"Merit"}) {
		t.Fatalf("after unpicking Maths the student is in %v with grades %v, want Art with its Merit", courses, grades)
	}
	if picked := memory.Picked("student", key); !slices.Equal(picked["enrolment"], []string{"2"}) {
		t.Fatalf("the form shows %v picked, want 2", picked)
	}
	if picked := memory.Picked("student", 1.0); len(picked["enrolment"]) != 0 {
		t.Fatalf("Ada shows %v picked, and has no enrolments", picked)
	}
}

// A record picked that cannot be linked keeps the whole save out, named by what shows
// for it: neither the student nor any of its enrolments is stored.
func TestALinkThatIsRefusedKeepsTheSaveOut(t *testing.T) {
	memory := school(t)
	students := len(memory.Rows("student"))
	_, err := memory.SaveLinked("student", map[string]any{"name": "Lin"}, datalogic.Picks{"enrolment": {"1", "3"}})
	var refused *datalogic.LinkRefusal
	if !errors.As(err, &refused) || refused.Picked != "Music" || !strings.Contains(err.Error(), "Music could not be linked: The course is full.") {
		t.Fatalf("a save picking a full course says %v", err)
	}
	if len(memory.Rows("student")) != students || len(memory.Rows("enrolment")) != 0 {
		t.Fatalf("a refused save stored %d students and %v", len(memory.Rows("student")), memory.Rows("enrolment"))
	}
	// A link a save does not name is left alone, and so is an object with no links.
	if _, err := memory.SaveLinked("student", map[string]any{"id": 1.0, "name": "Ada L"}, nil); err != nil {
		t.Fatal(err)
	}
	if got := memory.Find("student", 1.0)["name"]; got != "Ada L" {
		t.Fatalf("a save with no picks stored %v", got)
	}
}

// A choice of many is its keys, comma-separated, as a multiple toggle-group gives
// them; empty is none, and a key given twice is picked once.
func TestPicksAreReadFromAChoiceOfMany(t *testing.T) {
	if got := datalogic.SplitPicks(" 3, 7,,3 "); !slices.Equal(got, []string{"3", "7"}) {
		t.Fatalf("picks read %v", got)
	}
	if got := datalogic.SplitPicks(""); len(got) != 0 {
		t.Fatalf("no picks read %v", got)
	}
}
