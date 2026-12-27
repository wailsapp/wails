package datalogic_test

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
)

// keysOf are the keys of an object's records, as text, and whether any repeats.
func keysOf(memory *datalogic.Memory, object, key string) ([]string, bool) {
	var keys []string
	seen := map[string]bool{}
	repeated := false
	for _, row := range memory.Rows(object) {
		text := datalogic.Text(row[key])
		repeated = repeated || seen[text]
		seen[text] = true
		keys = append(keys, text)
	}
	return keys, repeated
}

// A key memory makes for a new record is one no record has, as the database's
// numbering never repeats a key: after a save gives a student key 4, the next new
// student is not 4 too. So for a text key, and for samples whose keys run ahead of
// their count.
func TestAKeyMemoryMakesIsNeverOneARecordHas(t *testing.T) {
	memory := school(t)
	if _, _, err := memory.Save("student", map[string]any{"id": 4.0, "name": "Lin"}); err != nil {
		t.Fatal(err)
	}
	made, _, err := memory.Save("student", map[string]any{"name": "Mo"})
	if err != nil {
		t.Fatal(err)
	}
	if keys, repeated := keysOf(memory, "student", "id"); repeated || made["id"] == 4.0 {
		t.Fatalf("the students' keys are %v", keys)
	}

	members, err := datalogic.NewMemory(object(t, "member", memberWithRulesFile))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := members.Save("member", map[string]any{"id": "member-3", "name": "Lin"}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Mo", "Jo"} {
		if _, _, err := members.Save("member", map[string]any{"name": name}); err != nil {
			t.Fatal(err)
		}
	}
	if keys, repeated := keysOf(members, "member", "id"); repeated {
		t.Fatalf("the members' keys are %v", keys)
	}

	ahead, err := datalogic.NewMemory(object(t, "student", strings.Replace(studentFile, `[{"id": 1, "name": "Ada"}, {"id": 2, "name": "Grace"}]`, `[{"id": 2, "name": "Ada"}, {"id": 3, "name": "Grace"}]`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Lin", "Mo"} {
		if _, _, err := ahead.Save("student", map[string]any{"name": name}); err != nil {
			t.Fatal(err)
		}
	}
	if keys, repeated := keysOf(ahead, "student", "id"); repeated {
		t.Fatalf("the students' keys are %v", keys)
	}
}
