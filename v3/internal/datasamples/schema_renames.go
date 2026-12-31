package datasamples

type

// SchemaRename is one entry of the schema's rename log: table, named as it
// was then, renamed to To, or, when Column is set, its column Column.
SchemaRename struct {
	Table  string `json:"table"`
	Column string `json:"column,omitempty"`
	To     string `json:"to"`
}
