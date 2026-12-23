package fluidui

import (
	"iter"
	"sort"
)

// AccessibilityTextAttribute is one effective attribute interval. Empty Value
// means unknown. Gaps use the supplied default; later overlapping styles win.
type AccessibilityTextAttribute struct {
	Start, End int
	Value      string
}

func (t AccessibilityTextSnapshot) AttributeRanges(start, end int, name, fallback string) iter.Seq[AccessibilityTextAttribute] {
	return func(yield func(AccessibilityTextAttribute) bool) {
		if t.Protected || start < 0 || end < start || end > t.Length() {
			return
		}
		type change struct {
			at, index int
			value     string
			active    bool
		}
		changes := []change{{at: start, index: -1}, {at: end, index: -1}}
		index := 0
		for run := range t.Styles() {
			if value := run.Attribute(name); value != "" && run.End > run.Start && run.End > start && run.Start < end {
				changes = append(changes, change{max(start, run.Start), index, value, true}, change{min(end, run.End), index, "", false})
			}
			index++
		}
		sort.Slice(changes, func(i, j int) bool { return changes[i].at < changes[j].at })
		active := map[int]string{}
		var previous AccessibilityTextAttribute
		hasPrevious := false
		for i := 0; i < len(changes); {
			at := changes[i].at
			for i < len(changes) && changes[i].at == at {
				c := changes[i]
				if c.index >= 0 {
					if c.active {
						active[c.index] = c.value
					} else {
						delete(active, c.index)
					}
				}
				i++
			}
			if i == len(changes) {
				break
			}
			value, latest := fallback, -1
			for id, v := range active {
				if id > latest {
					latest, value = id, v
				}
			}
			if hasPrevious && previous.Value == value {
				previous.End = changes[i].at
				continue
			}
			if hasPrevious && !yield(previous) {
				return
			}
			previous = AccessibilityTextAttribute{at, changes[i].at, value}
			hasPrevious = true
		}
		if hasPrevious {
			yield(previous)
		}
	}
}
