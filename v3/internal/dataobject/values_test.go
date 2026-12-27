package dataobject

import (
	"strings"
	"testing"
	"time"
)

func number(value float64) *float64 { return &value }
func count(value int) *int          { return &value }

// member is an object with a field of each kind the checks apply to.
func member(change func(*Object)) *Object {
	object := New("member")
	object.Fields = append(object.Fields,
		Field{ID: "name", Name: "Name", Type: "string", Required: true, MaxLength: count(40)},
		Field{ID: "level", Name: "Level", Type: "string", Choices: []string{"Junior", "Adult", "Senior"}, Default: "Adult"},
		Field{ID: "visits", Name: "Visits", Type: "int", Min: number(0), Max: number(365), Default: "0"},
		Field{ID: "rating", Name: "Rating", Type: "float64", ExclusiveMin: number(0), Max: number(5)},
		Field{ID: "joined", Name: "Joined", Type: "time", Default: "today"},
		Field{ID: "updated", Name: "Updated", Type: "time", Default: "now", OnUpdate: "now"},
		Field{ID: "email", Name: "Email", Type: "string", Unique: true},
	)
	if change != nil {
		change(object)
	}
	return object
}

// A field's choices, default and bounds are optional, and a file without them reads
// as it did: they are left out when written.
func TestValuesAreOptionalAndRoundTrip(t *testing.T) {
	object := member(nil)
	if err := object.Validate(); err != nil {
		t.Fatal(err)
	}
	written, err := Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	read, err := Parse("member", written)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := Marshal(read)
	if string(again) != string(written) {
		t.Fatalf("the file changed when read and written:\n%s\n%s", written, again)
	}
	plain, _ := Marshal(New("note"))
	if strings.Contains(string(plain), "choices") || strings.Contains(string(plain), "default") || strings.Contains(string(plain), "unique") {
		t.Fatalf("a field without values writes them:\n%s", plain)
	}
}

// A choice, a bound or a default that could never be met is the file's mistake,
// reported when it is read rather than found when every record is refused.
func TestValidateRefusesValuesThatCannotWork(t *testing.T) {
	for _, tc := range []struct {
		change func(*Object)
		want   string
	}{
		{func(o *Object) { o.Fields[2].Choices = []string{"Junior", "junior"} }, `choices 1 and 2 are both "junior"`},
		{func(o *Object) { o.Fields[2].Choices = []string{"Junior", ""} }, "choice 2"},
		{func(o *Object) { o.Fields[2].Choices = []string{" Adult"} }, "spaces around it"},
		{func(o *Object) { o.Fields[3].Choices = []string{"1"} }, "choices are for a string or text field, and this is int"},
		{func(o *Object) { o.Fields[2].Default = "Elder" }, `its default "Elder" is refused: it must be one of Junior, Adult or Senior`},
		{func(o *Object) { o.Fields[3].Default = "many" }, `its default "many" is not a whole number`},
		{func(o *Object) { o.Fields[3].Default = "400" }, `its default "400" is refused: it must be 365 or less`},
		{func(o *Object) { o.Fields[3].Default = "now" }, "for a time, string or text field, and this is int"},
		{func(o *Object) { o.Fields[5].Default = "soon" }, "not now, today or a date"},
		{func(o *Object) { o.Fields[0].Default = "x" }, "the key is given its own value"},
		{func(o *Object) { o.Fields[1].Min = number(1) }, "min is for an int or float64 field, and this is string"},
		{func(o *Object) { o.Fields[3].Min, o.Fields[3].Max = number(10), number(5) }, "its bounds leave no number it can be"},
		{func(o *Object) { o.Fields[4].ExclusiveMin, o.Fields[4].ExclusiveMax = number(5), number(5) }, "its bounds leave no number it can be"},
		{func(o *Object) { o.Fields[3].MaxLength = count(3) }, "maxLength is for a string or text field"},
		{func(o *Object) { o.Fields[1].MaxLength = count(0) }, "maxLength must be 1 or more"},
		{func(o *Object) { o.Fields[2].MaxLength = count(5) }, `choice "Junior" is longer than maxLength 5`},
		{func(o *Object) { o.Fields[5].OnUpdate = "later" }, `onUpdate "later" is not one it can have`},
		{func(o *Object) { o.Fields[3].OnUpdate = "now" }, `onUpdate "now" is not one it can have`},
		{func(o *Object) { o.Fields = append(o.Fields, Field{ID: "ok", Name: "OK", Type: "bool", Unique: true}) }, "a bool field cannot be unique"},
	} {
		err := member(tc.change).Validate()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("got %v, want %q", err, tc.want)
		}
	}
}

// Problem is the one checker every write goes through, in the words a form shows
// after the field's title.
func TestProblemSaysWhatAValueMustBe(t *testing.T) {
	object := member(nil)
	field := func(name string) Field {
		found, _ := object.Field(name)
		return *found
	}
	for _, tc := range []struct {
		field     string
		value     any
		problem   string
		rule      string
		fullTitle string
	}{
		{"Level", "Adult", "", "", ""},
		{"Level", "adult", `must be one of Junior, Adult or Senior; did you mean "Adult"?`, RuleChoices, ""},
		{"Level", "Senor", `must be one of Junior, Adult or Senior; did you mean "Senior"?`, RuleChoices, ""},
		{"Level", "Gold", "must be one of Junior, Adult or Senior", RuleChoices, ""},
		{"Level", "", "", "", ""},
		{"Visits", -1., "must be 0 or more", RuleMin, ""},
		{"Visits", 366., "must be 365 or less", RuleMax, ""},
		{"Rating", 0., "must be more than 0", RuleExclusiveMin, ""},
		{"Rating", 4.5, "", "", ""},
		{"Name", strings.Repeat("é", 41), "must be at most 40 characters", RuleMaxLength, ""},
		{"Name", strings.Repeat("é", 40), "", "", ""},
	} {
		problem, rule := field(tc.field).Problem(tc.value)
		if problem != tc.problem || rule != tc.rule {
			t.Errorf("%s %v: got %q (%s), want %q (%s)", tc.field, tc.value, problem, rule, tc.problem, tc.rule)
		}
	}
}

// Defaults are made at the moment a record is: now to the minute, today at midnight,
// and constants of the field's type. An update stamps only onUpdate now.
func TestDefaultsAreMadeAtTheMomentOfTheRecord(t *testing.T) {
	object := member(nil)
	at := time.Date(2026, 12, 24, 9, 30, 42, 0, time.Local)
	want := map[string]any{
		"level": "Adult", "visits": 0., "joined": time.Date(2026, 12, 24, 0, 0, 0, 0, time.Local),
		"updated": time.Date(2026, 12, 24, 9, 30, 0, 0, time.Local),
	}
	for _, field := range object.Fields {
		value, known := field.DefaultAt(at)
		expected, wanted := want[field.ID]
		if known != wanted || known && !equal(value, expected) {
			t.Errorf("%s defaults to %v (%v), want %v", field.Name, value, known, expected)
		}
		stamp, stamps := field.StampAt(at)
		if stamps != (field.ID == "updated") || stamps && !equal(stamp, want["updated"]) {
			t.Errorf("%s stamps %v (%v)", field.Name, stamp, stamps)
		}
	}
	text := Field{ID: "on", Name: "On", Type: "string", Default: "today"}
	if value, _ := text.DefaultAt(at); value != "2026-12-24" {
		t.Errorf("today in a string field is %v", value)
	}
}

func equal(a, b any) bool {
	if moment, ok := a.(time.Time); ok {
		other, ok := b.(time.Time)
		return ok && moment.Equal(other)
	}
	return a == b
}

func TestTitlesAreWords(t *testing.T) {
	for name, want := range map[string]string{"UnitPrice": "Unit price", "ID": "ID", "Email": "Email", "URLPath": "URL path", "MaxLength": "Max length"} {
		if got := (Field{Name: name}).Title(); got != want {
			t.Errorf("%s reads %q, want %q", name, got, want)
		}
	}
	if got := (Field{Name: "Qty", Label: "Quantity"}).Title(); got != "Quantity" {
		t.Errorf("a label reads %q", got)
	}
}

// An int field's bounds can hold numbers and still no whole number, which an int is:
// min 0.5 and max 0.9, or above 1 and below 2. Every record would be refused, so the
// file is, saying what the bounds are; bounds that hold one whole number pass.
func TestValidateRefusesIntBoundsWithNoWholeNumberBetween(t *testing.T) {
	for _, tc := range []struct {
		change func(*Field)
		want   string
	}{
		{func(f *Field) { f.Min, f.Max = number(0.5), number(0.9) }, "its bounds leave no whole number it can be: 0.5 to 0.9"},
		{func(f *Field) { f.Min, f.Max, f.ExclusiveMin, f.ExclusiveMax = nil, nil, number(1), number(2) }, "its bounds leave no whole number it can be"},
		{func(f *Field) { f.Min, f.ExclusiveMax = number(1), number(2) }, ""},
		{func(f *Field) { f.Max, f.ExclusiveMin = number(2), number(1) }, ""},
		{func(f *Field) { f.Min, f.Max = number(0.5), number(1.5) }, ""},
		{func(f *Field) { f.Type, f.Min, f.Max = "float64", number(0.5), number(0.9) }, ""},
	} {
		err := member(func(o *Object) { o.Fields[3].Default = ""; tc.change(&o.Fields[3]) }).Validate()
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("bounds with a whole number between are refused: %v", err)
		case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
			t.Errorf("got %v, want %q", err, tc.want)
		}
	}
}

// Bounds that meet at a number leave that number when the bound there is inclusive:
// at least 5 and at most 5 is 5, whatever looser exclusive bound comes with them. One
// that excludes the number where they meet leaves none.
func TestBoundsThatMeetAtANumberTheyAllowLeaveIt(t *testing.T) {
	for name, change := range map[string]func(*Field){
		"a looser exclusive minimum": func(f *Field) { f.Min, f.Max, f.ExclusiveMin = number(5), number(5), number(0) },
		"a looser exclusive maximum": func(f *Field) { f.Min, f.Max, f.ExclusiveMax = number(5), number(5), number(10) },
	} {
		object := member(func(o *Object) { o.Fields[4].ExclusiveMin, o.Fields[4].Max = nil, nil; change(&o.Fields[4]) })
		if err := object.Validate(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if problem, _ := object.Fields[4].Problem(5.0); problem != "" {
			t.Errorf("%s: 5 is refused: %s", name, problem)
		}
	}
	for name, change := range map[string]func(*Field){
		"an exclusive minimum where they meet": func(f *Field) { f.Min, f.Max, f.ExclusiveMin = number(5), number(5), number(5) },
		"an exclusive maximum where they meet": func(f *Field) { f.Min, f.Max, f.ExclusiveMax = number(5), number(5), number(5) },
	} {
		object := member(func(o *Object) { o.Fields[4].ExclusiveMin, o.Fields[4].Max = nil, nil; change(&o.Fields[4]) })
		if err := object.Validate(); err == nil || !strings.Contains(err.Error(), "its bounds leave no number it can be") {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
