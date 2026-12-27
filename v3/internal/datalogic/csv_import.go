package datalogic

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datacsv"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// ImportCSV adds a record of object for each row of a CSV file to the records memory
// holds, as a data-source's importCSV does in an application: each row is a create, so
// the defaults fill what it leaves empty, the rules before a create run and the field
// checks judge what they leave, and a row they refuse is skipped, by its row number and
// why. A unique value that clashes, with a record or with an earlier row, as the rules
// before a create leave it, refuses the file as a whole, and memory is left as it was;
// so does a file none of whose columns is a field. Constructor's Preview imports through
// here, and so does wails3 edit data import-csv on the samples. label is what the
// report calls the records.
//
// The outcome is what the rows that landed did together: the rules that ran, their
// log lines and the records they created, and the notices of the first that showed
// any, as a toast is shown once however many rows set it off.
func (m *Memory) ImportCSV(object, label string, file datacsv.File) (datacsv.Report, Outcome, error) {
	report := datacsv.Report{Object: label}
	held, err := m.object(object)
	if err != nil {
		return report, Outcome{}, err
	}
	definition := held.logic.object
	var columns []datacsv.Column
	for _, field := range definition.Fields {
		if !field.Key {
			columns = append(columns, datacsv.Column{Name: dataobject.ViewName(field.Name), Label: field.Title()})
		}
	}
	mapping := datacsv.Match(columns, file.Headers)
	if !slices.ContainsFunc(mapping, func(column string) bool { return column != datacsv.Skip }) {
		// As the application refuses it: no row could give a record anything.
		report.Failed = fmt.Sprintf("no column of the file (%s) is a field of %s", strings.Join(file.Headers, ", "), label)
		return report, Outcome{}, nil
	}
	values, lines := datacsv.Values(file, mapping)
	before := m.Snapshot()
	var outcome Outcome
	for i, row := range values {
		record, problem := csvRecord(definition, row)
		if problem != "" {
			report.Problems = append(report.Problems, datacsv.RowProblem{Line: lines[i], Problem: problem})
			continue
		}
		landed, err := m.Write(object, "create", record)
		var refusal *Refusal
		if errors.As(err, &refusal) && refusal.Rule == dataobject.RuleUnique {
			// The value is judged as the write stores it, after the rules before a
			// create, which may give it or take it away, as the app's store judges it.
			problem := datacsv.RowProblem{Line: lines[i], Problem: datacsv.Problem(err)}
			m.Restore(before)
			return datacsv.Report{Object: label, Problems: []datacsv.RowProblem{problem}, Failed: problem.String()}, Outcome{}, nil
		}
		if err != nil {
			// The checks or the rules before a create refused it, as a save's would.
			report.Problems = append(report.Problems, datacsv.RowProblem{Line: lines[i], Problem: datacsv.Problem(err)})
			continue
		}
		report.Imported++
		effects := &outcome.Effects
		effects.Ran = append(effects.Ran, landed.Effects.Ran...)
		effects.Logs = append(effects.Logs, landed.Effects.Logs...)
		effects.Created = append(effects.Created, landed.Effects.Created...)
		effects.Problems = append(effects.Problems, landed.Effects.Problems...)
		if len(effects.Notices) == 0 {
			effects.Notices = landed.Effects.Notices
		}
	}
	return report, outcome, nil
}

// csvRecord is a new record from a row of a file, by field ID, or why the row cannot
// be one: a value its field cannot hold.
func csvRecord(object *dataobject.Object, row map[string]string) (map[string]any, string) {
	record := map[string]any{}
	for _, field := range object.Fields {
		text, given := row[dataobject.ViewName(field.Name)]
		if !given || field.Key {
			continue
		}
		value, err := FromTextIn(field, text, object.Locale)
		if err != nil {
			return nil, datacsv.Problem(fmt.Errorf("%s: %w", field.Title(), err))
		}
		if value != nil {
			record[field.ID] = value
		}
	}
	return record, ""
}

// FromTextIn is FromText for text written in an object's locale, as a CSV file a person
// keeps in a spreadsheet is: an amount of money is read with the locale's marks, as a
// form of the object reads one, so 1.234,50 € is 1234.5 in de-DE, where FromText would
// read the first mark as the decimal one.
func FromTextIn(field dataobject.Field, text, locale string) (any, error) {
	if field.Type != dataobject.TypeMoney || locale == "" || strings.TrimSpace(text) == "" {
		return FromText(field, text)
	}
	amount, ok := dataobject.ParseNumber(text, locale)
	if !ok {
		return nil, fmt.Errorf("%s is not an amount of money", strings.TrimSpace(text))
	}
	return Convert(field, amount)
}
