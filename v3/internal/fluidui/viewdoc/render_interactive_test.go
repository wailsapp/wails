package viewdoc

import (
	"reflect"
	"testing"
)

// The honest test needs valid values for these, and the toaster's properties
// are read when the first toast is raised, not when the view compiles.
func init() {
	for key, value := range map[string]any{
		"calendar.value":   "2026-05-06",
		"calendar.min":     "2026-05-06",
		"calendar.max":     "2026-05-06",
		"combobox.value":   "Option 2",
		"command.value":    "Open file",
		"input-otp.value":  "123",
		"input-otp.length": 4.,
	} {
		chosenValues[key] = value
	}
	readLater["toaster.position"] = "read by View.Toast"
	readLater["toaster.maxVisible"] = "read by View.Toast"
	readLater["toaster.duration"] = "read by View.Toast"
}

func TestEvenGroupsAlwaysSumToTheSlots(t *testing.T) {
	for _, test := range []struct {
		slots, groups int
		want          []int
	}{{6, 1, []int{6}}, {6, 2, []int{3, 3}}, {7, 2, []int{4, 3}}, {6, 4, []int{2, 2, 1, 1}}, {2, 4, []int{1, 1}}} {
		if got := evenGroups(test.slots, test.groups); !reflect.DeepEqual(got, test.want) {
			t.Errorf("evenGroups(%d, %d) = %v, want %v", test.slots, test.groups, got, test.want)
		}
	}
}

func TestRepeatedChoicesAreReported(t *testing.T) {
	window := &Window{Width: 400, Height: 300, Root: &Node{ID: "page", Type: "page", Children: []*Node{
		{ID: "c", Type: "combobox", Props: map[string]any{"options": []any{"a", "a"}}},
		{ID: "k", Type: "command", Props: map[string]any{"items": []any{"a", "a"}}},
		{ID: "o", Type: "input-otp", Props: map[string]any{"value": "letters"}},
		{ID: "d", Type: "calendar", Props: map[string]any{"value": "someday"}},
	}}}
	_, issues, err := BuildWidgets(window, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 4 {
		t.Fatalf("issues = %+v", issues)
	}
}
