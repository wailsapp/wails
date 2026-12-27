package datasamples

import ()

// signupSchema is a volunteer scheduler whose sign-ups link a
// volunteer in a team to a shift, with a status of choices.
func signupSchema() DatabaseSchema {
	return DatabaseSchema{Tables: []*DatabaseTable{
		{ID: "teams", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}}, SampleRows: []map[string]any{{"name": "Kitchen"}, {"name": "Drivers"}}},
		{ID: "volunteers", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}, {Name: "team", Type: "reference", References: "teams"}},
			SampleRows: []map[string]any{{"name": "Ada", "team": 1}, {"name": "Katherine", "team": 1}, {"name": "Alan", "team": 2}}},
		{ID: "shifts", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}, {Name: "starts", Type: "datetime"}, {Name: "ends", Type: "datetime"}},
			SampleRows: []map[string]any{
				{"name": "Breakfast", "starts": "2026-03-19 09:00:00", "ends": "2026-03-19 12:00:00"},
				{"name": "Lunch", "starts": "2026-03-19 11:00:00", "ends": "2026-03-19 13:00:00"},
				{"name": "Afternoon", "starts": "2026-03-19 13:00:00", "ends": "2026-03-19 15:00:00"},
			}},
		{ID: "signups", Columns: []*DatabaseColumn{
			{Name: "volunteer", Type: "reference", References: "volunteers"}, {Name: "shift", Type: "reference", References: "shifts"},
			{Name: "status", Type: "text", Choices: []string{"Pending", "Confirmed", "Cancelled"}, Default: "Pending"},
		}, SampleRows: []map[string]any{{"volunteer": 1, "shift": 1, "status": "Confirmed"}}},
	}}
}
