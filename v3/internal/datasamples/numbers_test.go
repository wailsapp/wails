package datasamples

import ()

// leaveSchema is walkthrough 11's leave planner: teams, people in a
// team, and their requests over whole days with a status.
func leaveSchema() DatabaseSchema {
	return DatabaseSchema{Tables: []*DatabaseTable{
		{ID: "teams", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}}, SampleRows: []map[string]any{{"name": "Engineering"}, {"name": "Design"}}},
		{ID: "people", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}, {Name: "team", Type: "reference", References: "teams"}},
			SampleRows: []map[string]any{{"name": "Ada", "team": 1}, {"name": "Katherine", "team": 1}, {"name": "Alan", "team": 2}}},
		{ID: "requests", Columns: []*DatabaseColumn{
			{Name: "person", Type: "reference", References: "people"}, {Name: "starts_on", Type: "date"}, {Name: "ends_on", Type: "date"},
			{Name: "status", Type: "text", Choices: []string{"Pending", "Approved", "Rejected"}, Default: "Pending"},
		}, SampleRows: []map[string]any{{"person": 1, "starts_on": "2026-03-18", "ends_on": "2026-03-19", "status": "Approved"}}},
	}}
}
