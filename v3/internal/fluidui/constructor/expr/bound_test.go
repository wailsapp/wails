package expr

import "testing"

func TestNumberBoundReadsOneComparisonWithANumber(t *testing.T) {
	for _, tc := range []struct {
		src    string
		op     string
		number float64
		ok     bool
	}{
		{"form.qty <= 0", "<=", 0, true},
		{"0 >= form.qty", "<=", 0, true},
		{"form.qty < -1.5", "<", -1.5, true},
		{"100 < form.qty", ">", 100, true},
		{"form.qty = 0", "", 0, false},
		{"form.qty <= 0 and form.qty > -5", "", 0, false},
		{"form.qty <= form.max", "", 0, false},
		{"form.name < 'b'", "", 0, false},
	} {
		parsed, err := Parse(tc.src)
		if err != nil {
			t.Fatalf("%s: %v", tc.src, err)
		}
		path, op, number, ok := parsed.NumberBound()
		if ok != tc.ok || op != tc.op || number != tc.number {
			t.Fatalf("%s: got %v %q %v %v, want %q %v %v", tc.src, path, op, number, ok, tc.op, tc.number, tc.ok)
		}
		if ok && (len(path) != 2 || path[0] != "form" || path[1] != "qty") {
			t.Fatalf("%s: path %v", tc.src, path)
		}
	}
}
