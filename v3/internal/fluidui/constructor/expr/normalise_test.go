package expr

import "testing"

// A whole number of any Go integer type computes as a number.
func TestEveryIntegerTypeIsANumber(t *testing.T) {
	parsed, err := Parse("quantity * 2")
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []any{int8(7), int16(7), int32(7), int64(7), int(7), uint(7), uint8(7), uint16(7), uint32(7), uint64(7), float32(7)} {
		got, err := parsed.Eval(env(map[string]any{"quantity": value}))
		if err != nil || got != 14.0 {
			t.Errorf("%T quantity * 2 = %#v, %v; want 14", value, got, err)
		}
	}
}
