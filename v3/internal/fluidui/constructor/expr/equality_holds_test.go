package expr

import (
	"fmt"
	"strings"
	"testing"
)

// A caller narrowing rows by Equalities compares the two names' values with
// EqualityHolds, which agrees with = itself however the values are held: an
// int64 and its text, null and empty text, a Named and its name.
func TestEqualityHoldsAsEqualsDoes(t *testing.T) {
	room := Named{Value: int64(7), Names: func(text string) bool { return strings.EqualFold(text, "Room 7") }}
	pairs := [][2]any{
		{int64(7), "7"}, {7, 7.0}, {int64(7), "8"}, {nil, ""}, {nil, 0.0}, {"", "x"},
		{"Ada", "ada"}, {"2026-12-27", "2026-12-27 00:00"}, {true, "yes"}, {false, int64(0)},
		{room, "Room 7"}, {room, "7"}, {room, int64(7)}, {room, "Room 8"}, {[]byte("7"), 7},
	}
	parsed, err := Parse("left = right")
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range pairs {
		evaluated, err := parsed.Eval(func(path []string) (any, bool) {
			switch path[0] {
			case "left":
				return pair[0], true
			case "right":
				return pair[1], true
			}
			return nil, false
		})
		if err != nil {
			t.Fatalf("%v = %v: %v", pair[0], pair[1], err)
		}
		if held := EqualityHolds(pair[0], pair[1]); held != evaluated {
			t.Errorf("%s: EqualityHolds says %v, and = says %v", fmt.Sprintf("%#v = %#v", pair[0], pair[1]), held, evaluated)
		}
	}
	if !EqualityHolds(int64(7), "7") {
		t.Error("a number and its text are not equal")
	}
}
