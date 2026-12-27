package datasamples

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

var samplesNow = time.Date(2026, time.March, 18, 10, 30, 0, 0, time.UTC)

func float(v float64) *float64 { return &v }

func tasksObject() *dataobject.Object {
	length := 24
	return &dataobject.Object{Version: 1, File: "task", Name: "Task", Table: "tasks", Fields: []dataobject.Field{
		{ID: "f1", Name: "ID", Type: "int", Key: true},
		{ID: "f2", Name: "Title", Type: "string", Unique: true, MaxLength: &length},
		{ID: "f3", Name: "Status", Type: "string", Choices: []string{"Open", "In progress", "Done"}},
		{ID: "f4", Name: "DueDate", Type: "time"},
		{ID: "f5", Name: "CompletedAt", Type: "time"},
		{ID: "f6", Name: "Estimate", Type: "float64"},
		{ID: "f7", Name: "Owner", Type: "string"},
		{ID: "f8", Name: "Seats", Type: "int", Min: float(1), Max: float(30)},
	}, Samples: []map[string]any{{"Title": "Buy milk", "Status": "Open"}}}
}

func generateTasks(t *testing.T, count int, options Options) []map[string]any {
	t.Helper()
	options.Now = samplesNow
	tasks := tasksObject()
	records := Generate([]*dataobject.Object{tasks}, tasks, count, options)
	if len(records) != count {
		t.Fatalf("made %d records, want %d: %v", len(records), count, records)
	}
	return records
}

// Records are written as the data file keeps them: by field name, the key the
// application numbers left out, times as the application writes them, and
// each record one its object accepts as a sample.
func TestGenerateWritesRecordsAsTheDataFileKeepsThem(t *testing.T) {
	records := generateTasks(t, 6, Options{})
	tasks := tasksObject()
	tasks.Samples = append(tasks.Samples, records...)
	if err := tasks.Validate(); err != nil {
		t.Fatalf("the object refuses its generated samples: %v", err)
	}
	titles := map[string]bool{"Buy milk": true}
	for _, record := range records {
		if _, has := record["ID"]; has {
			t.Errorf("%v gives the key the application numbers", record)
		}
		title, _ := record["Title"].(string)
		if titles[title] || title == "" || len(title) > 24 {
			t.Errorf("title %q repeats one, is empty or is longer than the field takes", title)
		}
		titles[title] = true
		if owner, _ := record["Owner"].(string); !strings.Contains(owner, " ") || strings.HasPrefix(owner, "Owner") {
			t.Errorf("owner %q is not a person's name", owner)
		}
		status, _ := record["Status"].(string)
		if status != "Open" && status != "In progress" && status != "Done" {
			t.Errorf("status %q is not one of the field's choices", status)
		}
		if seats, _ := record["Seats"].(float64); seats < 1 || seats > 30 || seats != float64(int(seats)) {
			t.Errorf("seats %v is not a whole number from 1 to 30", record["Seats"])
		}
		due, ok := dataobject.ParseTime(record["DueDate"].(string))
		if !ok || due.Hour() != 0 || due.Minute() != 0 {
			t.Errorf("due date %v is not a day", record["DueDate"])
		}
	}
}

// Dates are recent, so "this month" is not empty; a date
// a status implies is given only with it (an open task has no completed
// time) and never ahead of now, and a moment keeps its time of day.
func TestGenerateDatesAreRecentAndFollowTheStatus(t *testing.T) {
	thisMonth := 0
	for _, record := range generateTasks(t, 12, Options{}) {
		due, _ := dataobject.ParseTime(record["DueDate"].(string))
		if gap := due.Sub(samplesNow); gap < -90*24*time.Hour || gap > 45*24*time.Hour {
			t.Errorf("due %s is not near %s", record["DueDate"], samplesNow.Format(time.DateOnly))
		}
		if due.Year() == samplesNow.Year() && due.Month() == samplesNow.Month() {
			thisMonth++
		}
		completed, has := record["CompletedAt"].(string)
		if record["Status"] != "Done" {
			if has {
				t.Errorf("a %v task was completed at %s", record["Status"], completed)
			}
			continue
		}
		at, ok := dataobject.ParseTime(completed)
		if !ok || at.After(samplesNow) || !strings.Contains(completed, ":") {
			t.Errorf("a done task's completed time %q is not a moment before now", completed)
		}
	}
	if thisMonth < 3 {
		t.Errorf("%d of 12 tasks are due this month", thisMonth)
	}
}

// Generating twice makes the same records, so an agent, the CLI and the Data
// tab agree, and more records continue the samples there are.
func TestGenerateIsRepeatable(t *testing.T) {
	first, second := generateTasks(t, 5, Options{}), generateTasks(t, 5, Options{})
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("two runs differ:\n%v\n%v", first, second)
	}
	if more := generateTasks(t, 8, Options{}); !reflect.DeepEqual(more[:5], first) {
		t.Fatalf("more records do not start with the same ones:\n%v\n%v", more[:5], first)
	}
}

// A record the application would refuse is made again, seeing the records
// saved before it, or left out when none fits.
func TestGenerateRemakesRecordsTheApplicationRefuses(t *testing.T) {
	var seen []int
	records := generateTasks(t, 4, Options{Refuses: func(object *dataobject.Object, record map[string]any, before []map[string]any) bool {
		seen = append(seen, len(before))
		seats, _ := record["Seats"].(float64)
		return seats > 10
	}})
	for _, record := range records {
		if record["Seats"].(float64) > 10 {
			t.Errorf("kept a refused record %v", record)
		}
	}
	if len(seen) == 0 || seen[0] != 1 {
		t.Fatalf("the first record was checked after %v records, want the one sample", seen)
	}
	none := Generate([]*dataobject.Object{tasksObject()}, tasksObject(), 3, Options{Now: samplesNow, Refuses: func(*dataobject.Object, map[string]any, []map[string]any) bool { return true }})
	if len(none) != 0 {
		t.Fatalf("kept %v though every record is refused", none)
	}
}

// What the application is about chooses the words, so a
// gradebook's courses are school subjects.
func TestGenerateReadsWhatTheApplicationIsAbout(t *testing.T) {
	courses := &dataobject.Object{File: "course", Name: "Course", Table: "courses", Fields: []dataobject.Field{
		{ID: "c1", Name: "ID", Type: "int", Key: true}, {ID: "c2", Name: "Name", Type: "string"},
	}}
	records := Generate([]*dataobject.Object{courses}, courses, 3, Options{Now: samplesNow, Domain: "Gradebook"})
	var names []string
	for _, record := range records {
		names = append(names, record["Name"].(string))
	}
	if got := strings.Join(names, ", "); got != "Algebra, Biology, World history" {
		t.Fatalf("a gradebook's courses are %s", got)
	}
}

// Values a view offers are what a field's samples are picked from.
func TestGeneratePicksTheValuesAViewOffers(t *testing.T) {
	records := generateTasks(t, 4, Options{Values: map[string]map[string][]string{"task": {"Owner": {"Ada", "Grace"}}}})
	for _, record := range records {
		if owner := record["Owner"]; owner != "Ada" && owner != "Grace" {
			t.Errorf("owner %v is not one the view offers", owner)
		}
	}
}
