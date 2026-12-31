package expr

import (
	"strings"
	"testing"
)

// Check refuses the text + yes-or-no that Eval refuses, naming the yes or
// no, and still accepts text joined with text or a number.
func TestCheckRefusesTextPlusYesOrNo(t *testing.T) {
	types := func(path []string) (Type, bool) {
		switch strings.Join(path, ".") {
		case "name":
			return TextType, true
		case "active":
			return Bool, true
		}
		return Any, false
	}
	for _, src := range []string{"'x' + true", "true + 'x'", "name + active"} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		_, err = parsed.Check(types)
		if err == nil || !strings.Contains(err.Error(), "yes or no") {
			t.Errorf("%s checked with %v; want a refusal of the yes or no", src, err)
		}
		if _, err := parsed.Eval(env(map[string]any{"name": "x", "active": true})); err == nil {
			t.Errorf("%s evaluated", src)
		}
	}
	for _, src := range []string{"'x' + 1", "name + 'y'", "1 + name"} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if typ, err := parsed.Check(types); err != nil || typ != TextType {
			t.Errorf("%s checked as %s, %v; want text", src, typ, err)
		}
	}
}
