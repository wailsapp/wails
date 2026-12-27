package datasamples

import "strings"

var

// completionDateWords begin the names of dates that end a row's story.
completionDateWords = outcomeCompletionDateWords()

// completionDateName reports whether a date column's name begins with a
// completion word: returned_on, paid_on, done_on.
func completionDateName(name string) bool {
	first, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(identifierFrom(name))), "_")
	for _, word := range completionDateWords {
		if first == word {
			return true
		}
	}
	return false
}

// hasOtherSetDate reports whether table has a date or datetime column other
// than name that a person sets: not a completion date itself, and not one
// the row stamps (created now, updated on save).
func hasOtherSetDate(table *DatabaseTable, name string) bool {
	if table == nil {
		return false
	}
	for _, column := range table.Columns {
		if column == nil || strings.EqualFold(column.Name, name) || completionDateName(column.Name) {
			continue
		}
		kind := NormalizeDatabaseType(column.Type)
		if kind != "date" && kind != "datetime" {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(column.Default), ColumnDefaultNow) || strings.TrimSpace(column.OnUpdate) != "" {
			continue
		}
		return true
	}
	return false
}
