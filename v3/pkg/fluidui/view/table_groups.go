package view

import (
	"fmt"
	"strconv"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A table that groups its rows shows them as the canvas does, under a heading for each
// group, through viewdoc.TableView's Groups. Its list holds lines rather than rows:
// each line is a group's heading or one of its rows. A heading is a line of its own,
// so the rows keep the height they have in a table that does not group, and a change
// to the rows of a group makes its heading again, with its new count and total.

// tableLine is one line of a grouped table: a group's heading, or a row.
type tableLine struct {
	heading bool
	group   viewdoc.RowGroup
	row     any
	// version is the version of what the row reads beyond itself, so that the list
	// makes the row again when that changes, as versionedList does an ungrouped
	// table's. A heading needs none: its count and total are in group.
	version uint64
	// key identifies a row's line by the row's key, and a heading's by its label, so
	// a line that moves keeps its widgets.
	key string
}

// lines are the lines of a grouped table over rows that a TableView has already
// chosen, ordered and grouped: group gives the groups of them. They are made again
// when the version of what the rows read beyond themselves changes, which can change
// a row's cells, its group's total and the group it is in.
func (r typedRows[T]) lines(key string, group func(count int, field func(row int, name string) (string, bool)) []viewdoc.RowGroup) fluidui.Ref[[]tableLine] {
	if r.version == nil {
		return fluidui.Computed(r.rows, func(all []T) []tableLine { return r.linesOf(all, 0, key, group) })
	}
	return fluidui.Computed2(r.rows, r.version, func(all []T, version uint64) []tableLine {
		return r.linesOf(all, version, key, group)
	})
}

// linesOf are the headings and rows of all, each row stamped with version.
func (r typedRows[T]) linesOf(all []T, version uint64, key string, group func(count int, field func(row int, name string) (string, bool)) []viewdoc.RowGroup) []tableLine {
	field := func(row int, name string) (string, bool) { return r.field(all[row], name) }
	starts := map[int]viewdoc.RowGroup{}
	for _, g := range group(len(all), field) {
		starts[g.First] = g
	}
	lines := make([]tableLine, 0, len(all)+len(starts))
	for i, value := range all {
		if g, starts := starts[i]; starts {
			lines = append(lines, tableLine{heading: true, group: g, key: "group:" + g.Label})
		}
		line := tableLine{row: value, version: version, key: "row:" + strconv.Itoa(i)}
		if key != "" {
			if text, ok := viewdoc.RowField(value, key); ok {
				line.key = "row:" + text
			}
		}
		lines = append(lines, line)
	}
	return lines
}

// groupedList is the list of a grouped table's lines: row makes a row's line, as an
// ungrouped table makes its rows, and rows names the rows the table binds, which say
// what its headings count. A heading cannot be chosen, so the keyboard passes over
// it. A bound selection, a fluidui.Ref[T] as an ungrouped table's is, holds the row
// of the line chosen, and setting it chooses the line of the row with its key.
func (r typedRows[T]) groupedList(id, key string, selected any, group func(count int, field func(row int, name string) (string, bool)) []viewdoc.RowGroup, rows string, row func(any) fluidui.Element) (fluidui.Element, error) {
	list := fluidui.List[tableLine](r.lines(key, group), func(line tableLine) fluidui.Element {
		if line.heading {
			return viewdoc.TableGroupHeading(line.group, rows)
		}
		return row(line.row)
	}).ID(id).RowPadding(fluidui.Edges{}) // the rows' own padding, as an ungrouped table's
	list = list.Choosable(func(line tableLine) bool { return !line.heading })
	if key != "" {
		list = list.Key(func(line tableLine) string { return line.key })
	}
	if selected != nil {
		ref, ok := selected.(fluidui.Ref[T])
		if !ok {
			return fluidui.Element{}, fmt.Errorf("the selected property does not hold a row of this table")
		}
		list = list.Select(fluidui.Mapped(ref,
			func(value T) tableLine { return r.lineOf(value, key) },
			func(line tableLine) T {
				value, _ := line.row.(T)
				return value
			}))
	}
	return list.Element, nil
}

// lineOf is the line of a grouped table that shows value, as lines makes it, which a
// bound selection chooses by its key.
func (r typedRows[T]) lineOf(value T, key string) tableLine {
	line := tableLine{row: value}
	if r.version != nil {
		line.version = r.version.Get()
	}
	if text, ok := viewdoc.RowField(value, key); ok {
		line.key = "row:" + text
	}
	return line
}
