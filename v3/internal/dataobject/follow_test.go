package dataobject

import "testing"

// A following default may follow any field an ID can name, hyphens and leading digits
// included, and FollowDefault writes one that Follows reads back.
func TestAFollowingDefaultFollowsAnyFieldID(t *testing.T) {
	for _, id := range []string{"out_on", "out-on", "2nd-visit"} {
		object, err := Parse("loan", []byte(`{"version": 1, "name": "Loan", "table": "loan", "fields": [
			{"id": "id", "name": "ID", "type": "string", "key": true},
			{"id": "`+id+`", "name": "OutOn", "type": "time"},
			{"id": "due", "name": "Due", "type": "time", "default": "`+FollowDefault(id, 14)+`"}]}`))
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		due, _ := object.Field("Due")
		if following, follows := due.Follows(); !follows || following.From != id || following.Days != 14 {
			t.Errorf("%q follows %+v, %v; want %s by 14 days", due.Default, following, follows, id)
		}
	}
	// A date written as a value follows nothing.
	if following, follows := (Field{Type: "time", Default: "2026-12-24"}).Follows(); follows {
		t.Errorf("a date follows %+v", following)
	}
}
