package datasamples

type

// matchedPair is one of a parent table's reference columns, and the path
// of a child table's rows that reads a row of the same table: student and
// student, course and assignment.course.
matchedPair struct {
	Parent string
	Child  []string
}

// matchedPairs are how child's rows match parent's when child has no
// reference to parent: for each of parent's reference columns, child's one
// reference to the same table, or the one a reference of child's leads to
// one step on. nil unless parent has two or more reference columns, every
// one is matched, and at least one directly.
func matchedPairs(schema DatabaseSchema, parent, child *DatabaseTable) []matchedPair {
	if parent == nil || child == nil || parent == child {
		return nil
	}
	if _, all := referenceTo(&schema, child, parent); len(all) > 0 {
		return nil
	}
	var pairs []matchedPair
	direct := false
	for _, column := range parent.Columns {
		if column == nil || !column.IsReference() {
			continue
		}
		target, ok := schema.ReferencedTable(column)
		if !ok {
			return nil
		}
		path, isDirect, ok := matchedPathTo(schema, child, target)
		if !ok {
			return nil
		}
		direct = direct || isDirect
		pairs = append(pairs, matchedPair{Parent: column.Name, Child: path})
	}
	if len(pairs) < 2 || !direct {
		return nil
	}
	return pairs
}

// matchedPathTo is the one path of child's rows to a row of target: its own
// reference column to target, else one step through another reference.
func matchedPathTo(schema DatabaseSchema, child, target *DatabaseTable) (path []string, direct, ok bool) {
	if only, all := referenceTo(&schema, child, target); only != nil {
		return []string{only.Name}, true, true
	} else if len(all) > 1 {
		return nil, false, false
	}
	var found []string
	for _, column := range child.Columns {
		if column == nil || !column.IsReference() {
			continue
		}
		via, ok := schema.ReferencedTable(column)
		if !ok || via == target || via == child {
			continue
		}
		only, all := referenceTo(&schema, via, target)
		if len(all) > 1 || only == nil {
			continue
		}
		if found != nil {
			return nil, false, false // two ways there
		}
		found = []string{column.Name, only.Name}
	}
	return found, false, found != nil
}
