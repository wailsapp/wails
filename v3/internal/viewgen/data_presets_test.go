package viewgen

import (
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

func presetObject(t *testing.T, fields ...[2]string) *dataobject.Object {
	t.Helper()
	object := dataobject.New("order")
	for _, field := range fields {
		if _, _, err := object.AddField(field[0], field[1]); err != nil {
			t.Fatal(err)
		}
	}
	return object
}

// An object's fields suggest computed values, each with a label and a name worth
// keeping.
func TestFieldsSuggestTheirComputedValues(t *testing.T) {
	object := presetObject(t, [2]string{"Qty", "int"}, [2]string{"Price", "float64"}, [2]string{"DueOn", "time"},
		[2]string{"BornOn", "time"}, [2]string{"JoinedOn", "time"}, [2]string{"Note", "string"})
	got := ComputedPresets(object)
	want := []ComputedPreset{
		{presetThisRow, "Total (Qty × price)", "Total", "round(qty * price, 2)"},
		{presetThisRow, "Days until due", "DaysUntilDue", "days(now.date, due_on)"},
		{presetThisRow, "Overdue", "Overdue", "days(now.date, due_on) < 0"},
		{presetThisRow, "Age", "Age", "age(born_on)"},
		{presetThisRow, "Days since joined", "DaysSinceJoined", "days(joined_on, now.date)"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("presets:\n got %v\nwant %v", got, want)
	}
}

// A preset the object already has is not offered again, and one whose name is taken
// gets another.
func TestAPresetTheObjectHasIsNotOfferedAgain(t *testing.T) {
	object := presetObject(t, [2]string{"Qty", "int"}, [2]string{"Price", "float64"}, [2]string{"DueOn", "time"})
	object.Computed = []dataobject.Computed{{ID: "total", Name: "Total", Expr: "qty+price"}, {ID: "overdue", Name: "Overdue", Expr: "days( now.date, due_on ) < 0"}}
	got := ComputedPresets(object)
	if slices.ContainsFunc(got, func(p ComputedPreset) bool { return p.Label == "Overdue" }) {
		t.Fatalf("a value the object has is offered: %v", got)
	}
	at := slices.IndexFunc(got, func(p ComputedPreset) bool { return p.Expression == "round(qty * price, 2)" })
	if at < 0 || got[at].Name != "Total2" {
		t.Fatalf("a taken name is reused: %v", got)
	}
	if ComputedPresets(presetObject(t, [2]string{"Note", "string"})) != nil {
		t.Fatal("a note suggests computed values")
	}
}

// A preset is named so that choosing it adds a computed value, and never finds one the
// object has: by its ID, written as the name would be, or in any other spelling.
func TestChoosingAPresetLeavesTheObjectsOwnValues(t *testing.T) {
	for _, id := range []string{"total", "Total"} {
		object := presetObject(t, [2]string{"Qty", "int"}, [2]string{"Price", "float64"})
		object.Computed = []dataobject.Computed{{ID: id, Name: "Subtotal", Expr: "qty + price"}}
		if err := object.Validate(); err != nil {
			t.Fatal(err)
		}
		presets := ComputedPresetsIn(object, []*dataobject.Object{object})
		if len(presets) != 1 {
			t.Fatalf("ID %s: %+v", id, presets)
		}
		if FindComputed(object, presets[0].Name) >= 0 {
			t.Errorf("ID %s: the preset %s names the subtotal", id, presets[0].Name)
		}
		if err := ApplyComputed(object, presets[0].Name, presets[0].Expression, nil); err != nil {
			t.Fatal(err)
		}
		if len(object.Computed) != 2 || object.Computed[0].Expr != "qty + price" || object.Validate() != nil {
			t.Errorf("ID %s: choosing %s made %+v", id, presets[0].Name, object.Computed)
		}
	}
}
