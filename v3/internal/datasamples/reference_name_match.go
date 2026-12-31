package datasamples

type

// referenceNameIndex tells apart the rows of a referenced table by the text
// shown for them.
referenceNameIndex struct {
	// labels is each id's label: its name, or "Name (2)" for a later row
	// sharing an earlier row's name.
	labels map[string]string
	// ids is the id each label names, lower case.
	ids map[string]string
	// exported is the label a CSV export writes for the first of the rows
	// sharing a name, "Alex (1)", which names it alone (csv_export_labels.go).
	exported map[string]string
}
