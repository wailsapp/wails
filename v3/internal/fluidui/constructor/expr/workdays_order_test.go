package expr

import (
	"strings"
	"testing"
)

// workdays reads its dates before its week, in order: a first date that
// isn't one is an error even when the person's week is no week, and a null
// first date is null before a week of the wrong kind is looked at. A week
// cell that isn't a week, between real dates, still counts nothing.
func TestWorkdaysReadsItsDatesBeforeItsWeek(t *testing.T) {
	row := env(map[string]any{
		"start":   "soon",
		"none":    nil,
		"begins":  "2026-05-18",
		"ends":    "2026-05-22",
		"pattern": "invalid",
		"count":   5.0,
	})
	for _, test := range []struct {
		src  string
		want any
		err  string
	}{
		{src: "workdays(start, ends, pattern)", err: "not one"},
		{src: "workdays(none, start, pattern)", want: nil},
		{src: "workdays(none, ends, count)", want: nil},
		{src: "workdays(begins, ends, pattern)", want: nil},
		{src: "workdays(begins, ends, count)", err: "working week is text"},
		{src: "workdays(begins, ends, 'Mon-Wed')", want: 3.0},
	} {
		parsed, err := Parse(test.src)
		if err != nil {
			t.Fatal(err)
		}
		got, err := parsed.Eval(row)
		if test.err != "" {
			if err == nil || !strings.Contains(err.Error(), test.err) {
				t.Errorf("%s = %#v, %v; want an error saying %q", test.src, got, err, test.err)
			}
			continue
		}
		if err != nil || got != test.want {
			t.Errorf("%s = %#v, %v; want %#v", test.src, got, err, test.want)
		}
	}
}
