package datasamples

import "strings"

type

// dateRange is a table's start and end columns and what the range is
// called: lease, or the table's own row (a shift) when the names say
// nothing more.
dateRange struct {
	start, end *DatabaseColumn
	noun       string
	// own is true when noun is the table's row (a shift's start and end),
	// so a heading says "ending" rather than "whose shift ends".
	own      bool
	datetime bool
}

var (
	rangeStartWords = []string{"joined", "start", "started", "starts", "since", "issued", "began", "begins", "from"}
)

var (
	rangeEndWords = []string{"expires", "expiry", "valid_until", "until", "ends", "end"}
)

var (
	genericWords = map[string]bool{"at": true, "on": true, "date": true, "time": true, "datetime": true, "day": true}
)

// tableDateRange is table's start and end, or ok false when it has none.
func tableDateRange(table *DatabaseTable) (r dateRange, ok bool) {
	if table == nil {
		return r, false
	}
	start, end, ok := checkRangeColumns(table)
	if !ok {
		start, end, ok = looseRange(table)
	}
	if !ok || NormalizeDatabaseType(start.Type) != NormalizeDatabaseType(end.Type) {
		return r, false
	}
	r = dateRange{start: start, end: end, datetime: NormalizeDatabaseType(end.Type) == "datetime"}
	var rest []string
	for _, word := range strings.Split(strings.ToLower(end.Name), "_") {
		if word == "" || genericWords[word] || nameHasAny(word, rangeEndWords) || sampleRangeEnds[word] != nil {
			continue
		}
		rest = append(rest, word)
	}
	r.noun = strings.Join(rest, " ")
	row := presetRowNoun(table)
	if r.noun == "" || r.noun == row {
		r.noun, r.own = row, true
	}
	return r, true
}

// looseRange pairs a start-like date with an end-like one of the same
// kind when the names don't pair by their words: joined_on and expires.
func looseRange(table *DatabaseTable) (start, end *DatabaseColumn, ok bool) {
	for _, c := range table.Columns {
		if c == nil || !checkDateType(c.Type) {
			continue
		}
		name := strings.ToLower(c.Name)
		switch {
		case start == nil && nameHasAny(name, rangeStartWords):
			start = c
		case end == nil && nameHasAny(name, rangeEndWords):
			end = c
		}
	}
	return start, end, start != nil && end != nil
}
