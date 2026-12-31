package datasamples

type

// checkReferences reads a referenced row's cell for a create's terms
// defaults (WithCheckReferenceCells).
checkReferences struct {
	schema *DatabaseSchema
	cell   ReferencedCell
}
