package datasamples

import ()

// outcomeSchema is agents and a child table whose status has choices.
func outcomeSchema(child string, choices ...string) (*DatabaseSchema, *DatabaseTable, *DatabaseColumn) {
	status := &DatabaseColumn{Name: "status", Type: "text", Choices: choices}
	agents := &DatabaseTable{ID: "agents", Columns: []*DatabaseColumn{{Name: "name", Type: "text"}}}
	rows := &DatabaseTable{ID: child, Columns: []*DatabaseColumn{{Name: "title", Type: "text"}, {Name: "agent", Type: "reference", References: "agents"}, status}}
	return &DatabaseSchema{Tables: []*DatabaseTable{agents, rows}}, agents, status
}
