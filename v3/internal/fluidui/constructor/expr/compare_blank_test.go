package expr

import "testing"

// Text of only spaces is null in a comparison with a number, as it is in
// arithmetic: it equals no number and is neither smaller nor larger than
// one. Numbers written as text still compare as numbers.
func TestBlankTextComparesWithANumberAsNull(t *testing.T) {
	for src, want := range map[string]bool{
		"' ' = 0":   false,
		"' ' != 0":  true,
		"' ' < 1":   false,
		"' ' >= 0":  false,
		"0 = ' '":   false,
		"'7' = 7":   true,
		"' 7 ' < 8": true,
		"' ' = ' '": true,
		"' ' = ''":  false,
		"'' = 0":    false,
	} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := parsed.Eval(env(nil)); err != nil || got != want {
			t.Errorf("%s = %#v, %v; want %v", src, got, err, want)
		}
	}
}
