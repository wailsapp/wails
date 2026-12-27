package expr

import "testing"

// Rewrite renames names, not a function called by the same name or the
// literals true, false and null; a braced ${true} is a name.
func TestRewriteLeavesFunctionsAndLiteralsAlone(t *testing.T) {
	rename := map[string]string{"round": "rounded", "days": "day_count", "true": "1", "null": "0", "false": "1"}
	for src, want := range map[string]string{
		"round(price) + round":                "round(price) + rounded",
		"days(due, now.date) > days":          "days(due, now.date) > day_count",
		"true or ${true}":                     "true or 1",
		"null = x and false":                  "null = x and false",
		"count(deals where round > 2) + days": "count(deals where rounded > 2) + day_count",
		"ROUND (price)":                       "ROUND (price)",
	} {
		got, err := Rewrite(src, func(path []string) (string, bool) {
			text, ok := rename[path[0]]
			return text, ok && len(path) == 1
		})
		if err != nil || got != want {
			t.Errorf("%s: %s, %v; want %s", src, got, err, want)
		}
	}
}
