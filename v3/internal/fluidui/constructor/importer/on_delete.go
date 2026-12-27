package importer

import (
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// Constructor refused deleting a row that other rows referred to ("restrict", its
// default), or cleared their reference ("setNull"). A data file says what a field
// references and nothing about deletes, so a delete goes through and leaves the
// records that referred to it holding the key of one that is gone. Each object that
// others reference gets one note: what Constructor did, and the computed value and
// rule that refuse the delete instead, which compile as they are written. A rule
// cannot change another object's records, so a reference that was cleared is
// refused too.

// referrer is a reference to an object: the table it is in, and its column.
type referrer struct {
	table  *table
	column column
	field  dataobject.Field
}

// deleteNotes says, for each object others reference, what deleting one of its
// records did in Constructor and how its data file can refuse it.
func deleteNotes(made []*table) []Note {
	var notes []Note
	for _, target := range made {
		var refs []referrer
		for _, t := range made {
			for _, c := range t.Columns {
				at := t.fieldIndex(c.Name)
				if c.References == "" || at < 0 || t.object.Fields[at].References != target.object.File {
					continue
				}
				refs = append(refs, referrer{table: t, column: c, field: t.object.Fields[at]})
			}
		}
		if len(refs) > 0 {
			notes = append(notes, deleteNote(target, refs))
		}
	}
	return notes
}

// deleteNote is the note on deleting a record of target, which refs refer to.
func deleteNote(target *table, refs []referrer) Note {
	record := strings.ToLower(dataobject.Words(target.object.Name))
	var counts, named, refused, cleared []string
	for _, ref := range refs {
		rows := strings.ReplaceAll(cmp(ref.table.ID, ref.table.Name), "_", " ")
		total := "count(" + ref.table.object.Table + ")"
		if slices.ContainsFunc(ref.table.object.Fields, func(other dataobject.Field) bool {
			return other.ID != ref.field.ID && other.References == target.object.File
		}) {
			total = "count(" + ref.table.object.Table + " via " + ref.field.ID + ")"
		}
		counts = append(counts, total)
		if !slices.Contains(named, rows) {
			named = append(named, rows)
		}
		if strings.EqualFold(strings.TrimSpace(ref.column.OnDelete), "setNull") {
			cleared = append(cleared, fmt.Sprintf("the %s of the %s", strings.ToLower(dataobject.Words(ref.field.Name)), rows))
		} else if !slices.Contains(refused, rows) {
			refused = append(refused, rows)
		}
	}
	var did []string
	if len(refused) > 0 {
		did = append(did, fmt.Sprintf("was refused while %s named it (onDelete \"restrict\", the default)", strings.Join(refused, " or ")))
	}
	if len(cleared) > 0 {
		did = append(did, fmt.Sprintf("cleared %s that named it (onDelete \"setNull\")", strings.Join(cleared, " and ")))
	}
	value := "referred_to"
	if len(named) == 1 {
		value = "has_" + refs[0].table.object.Table
	}
	reason := fmt.Sprintf("deleting %s %s. Data files have no onDelete, so the delete goes through and leaves those %s naming %s that is gone. "+
		"To refuse it instead, give %s the computed value %s, %q, and a rule on delete whose condition is truthy ${event.%s} and whose action is record.refuse, "+
		"with a message such as \"Move its %s first\"",
		article(record), strings.Join(did, ", and "), strings.Join(named, " and "), article(record), target.object.File, value, strings.Join(counts, " + ")+" > 0", value, strings.Join(named, " and "))
	if len(cleared) > 0 {
		reason += ": a rule cannot clear another record's reference yet"
	}
	return Note{Kind: NeedsData, Property: "table " + cmp(target.ID, target.Name) + " onDelete", Reason: reason}
}

// article puts a or an before a noun, as it is said: an order, an item, a unit.
func article(noun string) string {
	if noun != "" && strings.ContainsRune("aeio", rune(noun[0])) {
		return "an " + noun
	}
	return "a " + noun
}
