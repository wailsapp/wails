package expr

import "testing"

// TestRewriteExistsCount: a count of the check's own table compared
// with > 0 or >= 1 becomes its where, which a check reads over the other
// rows; what it can't rewrite faithfully it leaves alone.
func TestRewriteExistsCount(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"count(requests where status = 'Approved' and person.team = form.person.team) > 0", "status = 'Approved' and person.team = form.person.team"},
		{"count(requests where person = this.person) >= 1", "person = this.person"},
		{"0 < count(requests where person = form.person)", "person = form.person"},
		{"1 <= count(requests where person = form.person)", "person = form.person"},
		// Walkthrough 11's first check, with the row being saved's status.
		{"form.status = 'Approved' and count(requests where status = 'Approved' and person.team = form.person.team and starts_on <= form.ends_on and ends_on >= form.starts_on) > 0",
			"form.status = 'Approved' and (status = 'Approved' and person.team = form.person.team and starts_on <= form.ends_on and ends_on >= form.starts_on)"},
		{"count(requests where a = form.a or b = form.b) > 0 and form.x = 1", "(a = form.a or b = form.b) and form.x = 1"},
	} {
		got, ok := RewriteExistsCount(c.src, "requests")
		if !ok || got != c.want {
			t.Errorf("%s\n got %q %v\nwant %q", c.src, got, ok, c.want)
			continue
		}
		if _, err := Parse(got); err != nil {
			t.Errorf("%s rewrote to %q, which doesn't parse: %v", c.src, got, err)
		}
	}
	for _, src := range []string{
		"count(requests where person = form.person) > 2",                      // a limit, not existence
		"count(people where team = form.team) > 0",                            // another table
		"count(requests via person where status = 'Approved') > 0",            // via: the count rewrite
		"count(requests) > 0",                                                 // no where
		"count(requests where person = form.person and id != form.id) > 0",    // leaves itself out
		"status = 'Open' and count(requests where person = form.person) > 0",  // a bare column beside it
		"count(requests where a = form.a) > 0 or form.x = 1",                  // or
		"count(requests where a = 1) > 0 and count(requests where b = 2) > 0", // two
		"days(form.starts_on, now) > 3 and count(requests where a = 1) > 0",   // a function beside it
	} {
		if got, ok := RewriteExistsCount(src, "requests"); ok {
			t.Errorf("%s rewrote to %q", src, got)
		}
	}
}
