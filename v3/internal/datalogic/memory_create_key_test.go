package datalogic_test

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
)

// A create that gives the key of a record memory already holds is refused, as the
// app refuses a second record with one key: it does not slip past the unique check
// by matching the record it clashes with, and it stores nothing. An update keeps its
// own unique values.
func TestACreateWithAKeyAlreadyHeldIsRefused(t *testing.T) {
	memory, err := datalogic.NewMemory(object(t, "member", memberWithRulesFile))
	if err != nil {
		t.Fatal(err)
	}
	seeded := memory.Rows("member")[0]
	if _, err := memory.Create("member", map[string]any{"id": seeded["id"], "name": "Grace", "email": "ada@example.com"}); err == nil {
		t.Fatalf("a create with %v's key and email landed: %v", seeded["id"], memory.Rows("member"))
	}
	if rows := memory.Rows("member"); len(rows) != 1 {
		t.Fatalf("a refused create left %d members: %v", len(rows), rows)
	}
	if _, _, err := memory.Save("member", seeded); err != nil {
		t.Fatalf("an update that keeps its own email was refused: %v", err)
	}

	// An object with no unique field but its key refuses it too.
	students := school(t)
	if _, err := students.Create("student", map[string]any{"id": 1.0, "name": "Lin"}); err == nil {
		t.Fatalf("a second student with key 1 landed: %v", students.Rows("student"))
	}
	if rows := students.Rows("student"); len(rows) != 2 {
		t.Fatalf("a refused create left %d students", len(rows))
	}
}
