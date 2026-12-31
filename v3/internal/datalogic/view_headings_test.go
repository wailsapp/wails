package datalogic

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// headingObject is an object of the fields given, for its views' headings.
func headingObject(t *testing.T, file, name, fields string) *dataobject.Object {
	t.Helper()
	object, err := dataobject.Parse(file, []byte(`{"version": 1, "name": "`+name+`", "table": "`+file+`", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true}`+fields+`]}`))
	if err != nil {
		t.Fatal(err)
	}
	return object
}

// preset is the where of a field's date preset, as the editor writes it.
func preset(t *testing.T, object *dataobject.Object, field, label string) string {
	t.Helper()
	for _, p := range DatePresets(object, field) {
		if p.Label == label {
			return p.Where
		}
	}
	t.Fatalf("%s has no %s preset", field, label)
	return ""
}

// A view is headed by what it keeps of its rows, in the words a person would use:
// its object's name for every row, a choice, a period by the preset the editor wrote,
// the open rows and the record a table chooses. What the words cannot say gives no
// heading.
func TestAViewIsHeadedByWhatItKeeps(t *testing.T) {
	shifts := headingObject(t, "shift", "Shift", `, {"id": "startsAt", "name": "StartsAt", "type": "time"},
	  {"id": "role", "name": "Role", "type": "string", "choices": ["Driver", "Packer"]}`)
	tasks := headingObject(t, "task", "Task", `, {"id": "due", "name": "DueOn", "type": "time"}, {"id": "done", "name": "Done", "type": "bool"}`)
	leave := headingObject(t, "leave", "LeaveRequest", `, {"id": "startsOn", "name": "StartsOn", "type": "time"},
	  {"id": "status", "name": "Status", "type": "string", "choices": ["Pending", "Approved", "Declined"]}`)
	chores := headingObject(t, "chore", "Chore", `, {"id": "done", "name": "Done", "type": "bool"}`)
	visits := headingObject(t, "appointment", "Appointment", `, {"id": "startsAt", "name": "StartsAt", "type": "time"},
	  {"id": "status", "name": "Status", "type": "string", "choices": ["Booked", "Arrived", "Done", "No-show", "Cancelled"]}`)
	memberships := headingObject(t, "membership", "Membership", `, {"id": "expires", "name": "ExpiresOn", "type": "time"}`)
	spend := headingObject(t, "spend", "Spend", `, {"id": "spentOn", "name": "SpentOn", "type": "time"}, {"id": "back", "name": "Back", "type": "bool", "label": "Paid back"}`)
	oil := headingObject(t, "well", "Well", `, {"id": "category", "name": "Category", "type": "string", "choices": ["Oil or gas", "Coal (open)", "Two  spaces"]}`)
	today := preset(t, visits, "startsAt", "Today")
	for _, c := range []struct {
		name   string
		object *dataobject.Object
		view   HeadingView
		want   string
	}{
		{"every row", shifts, HeadingView{}, "Shifts"},
		{"every row of a two-word name", leave, HeadingView{}, "Leave requests"},
		{"this week", shifts, HeadingView{Where: preset(t, shifts, "startsAt", "This week")}, "This week's shifts"},
		{"today", shifts, HeadingView{Where: preset(t, shifts, "startsAt", "Today")}, "Today's shifts"},
		{"this quarter", shifts, HeadingView{Where: preset(t, shifts, "startsAt", "This quarter")}, "This quarter's shifts"},
		{"the last 30 days", spend, HeadingView{Where: preset(t, spend, "spentOn", "Last 30 days")}, "Spends in the last 30 days"},
		{"due this week", tasks, HeadingView{Where: preset(t, tasks, "due", "This week")}, "Tasks due this week"},
		{"overdue", tasks, HeadingView{Where: preset(t, tasks, "due", "Overdue")}, "Overdue tasks"},
		{"expired", memberships, HeadingView{Where: preset(t, memberships, "expires", "Overdue")}, "Expired memberships"},
		{"expiring", memberships, HeadingView{Where: preset(t, memberships, "expires", "This week")}, "Memberships expiring this week"},
		{"a choice", leave, HeadingView{Where: "status = 'Pending'"}, "Pending leave requests"},
		{"a choice spaced and cased as typed", leave, HeadingView{Where: "Status  =  'pending'"}, "Pending leave requests"},
		{"a period and a choice", leave, HeadingView{Where: AndWhere(preset(t, leave, "startsOn", "This month"), "status = 'Approved'")}, "This month's approved leave requests"},
		{"a preset narrowing a where", leave, HeadingView{Where: AndWhere("status = 'Approved'", preset(t, leave, "startsOn", "This month"))}, "This month's approved leave requests"},
		{"a tick box", chores, HeadingView{Where: "done"}, "Done chores"},
		{"the open rows", chores, HeadingView{Where: "not done"}, "Open chores"},
		{"a tick box by its label", spend, HeadingView{Where: "not back"}, "Spends not paid back"},
		{"a tick box by true", spend, HeadingView{Where: "back = true"}, "Paid back spends"},
		{"kept from a choice", visits, HeadingView{Where: "status != 'Cancelled'"}, "Appointments not cancelled"},
		{"kept from two choices", visits, HeadingView{Where: "status != 'No-show' and status != 'Cancelled'"}, "Appointments not no-show or cancelled"},
		{"a day leaves out what never takes place", visits, HeadingView{Where: today + " and status != 'No-show' and status != 'Cancelled'"}, "Today's appointments"},
		{"a day still says what it leaves out", visits, HeadingView{Where: today + " and status != 'Done'"}, "Today's appointments not done"},
		{"one choice says what it leaves out", visits, HeadingView{Where: "status != 'Cancelled' and status = 'Booked'"}, "Booked appointments"},
		{"the chosen record", tasks, HeadingView{Follows: true, Chosen: "for the chosen project"}, "Tasks for the chosen project"},
		{"overdue for the chosen record", tasks, HeadingView{Where: preset(t, tasks, "due", "Overdue"), Follows: true, Chosen: "for the chosen project"}, "Overdue tasks for the chosen project"},
		// Nothing the words can say.
		{"an or", shifts, HeadingView{Where: "role = 'Driver' or role = 'Packer'"}, ""},
		{"a choice it does not have", shifts, HeadingView{Where: "role = 'Pilot'"}, ""},
		{"a number by hand", leave, HeadingView{Where: "status = 'Pending' and startsOn > now.date"}, ""},
		{"a field it does not have", tasks, HeadingView{Where: "missing"}, ""},
		{"two periods", shifts, HeadingView{Where: AndWhere(preset(t, shifts, "startsAt", "Today"), preset(t, shifts, "startsAt", "This week"))}, ""},
		{"a choice it cannot name", tasks, HeadingView{Follows: true}, ""},
		{"two periods of a due date", tasks, HeadingView{Where: AndWhere(preset(t, tasks, "due", "Today"), preset(t, tasks, "due", "This week"))}, ""},
		{"an or in brackets beside a part it can say", chores, HeadingView{Where: "(done or not done) and (done)"}, ""},
		{"an or inside a choice", oil, HeadingView{Where: "category = 'Oil or gas'"}, "Oil or gas wells"},
		{"a bracket inside a choice", oil, HeadingView{Where: "(category = 'Coal (open)') and (category != 'Oil or gas')"}, "Coal (open) wells"},
		{"spaces inside a choice", oil, HeadingView{Where: "category  =  'Two  spaces'"}, "Two  spaces wells"},
	} {
		if got := ViewHeading(c.object, c.view); got != c.want {
			t.Errorf("%s: %q heads as %q, want %q", c.name, c.view.Where, got, c.want)
		}
	}
}

// What a view follows reads as the record its table chooses, or what a select's label
// names, or else the field it filters by.
func TestAChoiceReadsAsWhatChoosesIt(t *testing.T) {
	project := headingObject(t, "project", "Project", `, {"id": "name", "name": "Name", "type": "string"}`)
	status := &dataobject.Field{ID: "status", Name: "Status", Type: "string", Choices: []string{"Open", "Closed"}}
	assignee := &dataobject.Field{ID: "assignee", Name: "Assignee", Type: "string"}
	for _, c := range []struct {
		name   string
		chosen *dataobject.Object
		label  string
		by     *dataobject.Field
		want   string
	}{
		{"a table's record", project, "", assignee, "for the chosen project"},
		{"a label naming it", nil, "Choose a person:", assignee, "for the chosen person"},
		{"a label that is the noun", nil, "Team member", assignee, "for the chosen team member"},
		{"a question", nil, "Who is this for?", assignee, "for the chosen assignee"},
		{"a label saying what it shows", nil, "Show tasks for", assignee, "for the chosen assignee"},
		{"a field of choices", nil, "", status, "with the chosen status"},
		{"nothing names it", nil, "", nil, ""},
	} {
		if got := ChosenWords(c.chosen, c.label, c.by); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// A where whose quoted choice shortens when lower-cased, as İ does, still splits at its
// ands: a heading reads it, or gives none, and never reads past the end of the text.
func TestAWhereOfLettersThatShortenWhenLowerCasedIsRead(t *testing.T) {
	towns := headingObject(t, "town", "Town", `, {"id": "city", "name": "City", "type": "string", "choices": ["İZMİR İLİ", "Ankara"]},
	  {"id": "ok", "name": "Ok", "type": "bool"}`)
	for _, c := range []struct{ where, want string }{
		{"city = 'Ankara' and ok", "Ankara ok towns"},
		{"city = 'İZMİR İLİ' and ok", "Izmir ili ok towns"},
		{"city = 'İZMİR İLİ' AND ok", "Izmir ili ok towns"},
	} {
		var got string
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%q panics: %v", c.where, r)
				}
			}()
			got = ViewHeading(towns, HeadingView{Where: c.where})
		}()
		if got != c.want {
			t.Errorf("%q heads as %q, want %q", c.where, got, c.want)
		}
	}
}
