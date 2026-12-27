package datasamples

import (
	"strings"
	"time"
)

var

// sampleStampWords name a column a row stamps when it is saved.
sampleStampWords = []string{"created", "signed_up", "signedup", "submitted", "logged", "updated", "modified", "registered", "joined", "recorded", "stamped"}

// sampleStampColumn reports whether c is a date or datetime column a row
// stamps when it is saved.
func sampleStampColumn(c *DatabaseColumn) bool {
	if c == nil {
		return false
	}
	switch NormalizeDatabaseType(c.Type) {
	case "date", "datetime":
	default:
		return false
	}
	return strings.EqualFold(strings.TrimSpace(c.Default), "now") || strings.EqualFold(strings.TrimSpace(c.OnUpdate), "now") || sampleNameHas(sampleSnake(c.Name), sampleStampWords...)
}

// readStamps notes table's stamp columns.
func (s *sampleSense) readStamps(table *DatabaseTable) {
	for _, c := range table.Columns {
		if sampleStampColumn(c) {
			s.stamps = append(s.stamps, c)
		}
	}
}

// settleStamps pulls row's stamps that fall after now back to now: today
// for a date, the current minute for a datetime.
func (s *sampleSense) settleStamps(row map[string]any) {
	now := ruleNow()
	for _, c := range s.stamps {
		text, ok := row[c.Name].(string)
		if !ok {
			continue
		}
		at, ok := sampleParseDate(text)
		if !ok || !at.After(now) {
			continue
		}
		if NormalizeDatabaseType(c.Type) == "date" {
			if today := sampleToday(); at.After(today) {
				row[c.Name] = today.Format(time.DateOnly)
			}
			continue
		}
		row[c.Name] = sampleStoredDateTime(now.Truncate(time.Minute))
	}
}
