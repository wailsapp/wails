package expr

import "testing"

func TestRewriteComparedRewritesOnlyTheNamedComparisons(t *testing.T) {
	status := func(path []string) bool {
		return len(path) == 1 && path[0] == "status" || len(path) == 2 && path[0] == "row" && path[1] == "status"
	}
	done := func(text string) (string, bool) {
		if text == "Done" {
			return "It's done", true
		}
		return "", false
	}
	for _, tc := range []struct{ in, want string }{
		{"status = 'Done'", `status = 'It\'s done'`},
		{`"Done" != row.status`, `"It's done" != row.status`},
		{`status == "Done" or title = 'Done'`, `status == "It's done" or title = 'Done'`},
		{"title = 'Done'", "title = 'Done'"},
		{"status = 'Doing' and if(status = 'Done', 1, 0) > 0", "status = 'Doing' and if(status = 'It\\'s done', 1, 0) > 0"},
		{"status > 'Done'", "status > 'Done'"},
		{"note = 'status = \\'Done\\''", "note = 'status = \\'Done\\''"},
	} {
		got, changed, err := RewriteCompared(tc.in, status, done)
		if err != nil {
			t.Fatalf("%s: %v", tc.in, err)
		}
		if got != tc.want || changed != (tc.in != tc.want) {
			t.Errorf("%s: got %s (changed %v), want %s", tc.in, got, changed, tc.want)
		}
	}
	if got, _, err := RewriteCompared("status = (", status, done); err == nil || got != "status = (" {
		t.Fatalf("a broken expression: %q %v", got, err)
	}
}
