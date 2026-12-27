package datasamples

type

// ReferenceFill is one condition a new reference column's fill matches:
// Column of the referenced table equals Match, a column of the row filled
// or one step through one of its references (assignment.course).
ReferenceFill struct {
	Column string `json:"column"`
	Match  string `json:"match"`
}
