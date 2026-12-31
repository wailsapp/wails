package datasamples

import (
	"fmt"
	"slices"
	"strings"
)

const

// sampleDomainSchool is a school's project: students, teachers, enrolments,
// a gradebook.
sampleDomainSchool = "school"

var

// sampleAssignmentTitles name a course's assignments; past them rows are
// further homework.
sampleAssignmentTitles = []string{"Homework 1", "Quiz 1", "Essay", "Lab report", "Midterm", "Homework 2", "Presentation", "Quiz 2", "Group project", "Homework 3", "Reading response", "Final exam"}

var

// sampleExamTitles name a course's exams; past them rows are further unit
// tests.
sampleExamTitles = []string{"Midterm", "Final exam", "Unit test 1", "Mock exam", "Oral exam", "Unit test 2", "Practical", "Unit test 3", "Retake", "Placement test", "Unit test 4", "End of term"}

var (
	assignmentWords = []string{"assignment", "homework", "coursework", "assessment"}
)

var (
	examWords = []string{"exam", "examination"}
)

// schoolTitle is row index's title in a table of assignments or exams;
// ok is false in any other table.
func (s sampleRow) schoolTitle(index int) (string, bool) {
	if len(s.words) == 0 {
		return "", false
	}
	word := s.words[len(s.words)-1]
	is := func(words []string) bool {
		return slices.Contains(words, word) || slices.Contains(words, sampleSingular(word))
	}
	switch {
	case is(assignmentWords):
		return schoolNumbered(sampleAssignmentTitles, "Homework", 4, index), true
	case is(examWords):
		return schoolNumbered(sampleExamTitles, "Unit test", 5, index), true
	}
	return "", false
}

// schoolNumbered is list[index], or past its end more numbered on from from:
// "Homework 4", "Homework 5", so every title stays distinct.
func schoolNumbered(list []string, more string, from, index int) string {
	if index < len(list) {
		return list[index]
	}
	return fmt.Sprintf("%s %d", more, from+index-len(list))
}

var

// madeUpLists are the status lists Constructor makes up for a status
// column with no choices (sampleTextValue): the ones that end in an
// outcome follow the rows' age.
madeUpLists = func() [][]string {
	status, _ := sampleCategoryValues("status")
	stage, _ := sampleCategoryValues("stage")
	return [][]string{status, stage, sampleOrderStatuses, sampleBookStatuses}
}()

// madeUpStatus is the made-up list (madeUpLists) a status column
// with no choices and no Select's options takes its values from, or nil.
// It reads the values the column would get without touching meaning's
// rotations, so the rows' other columns keep theirs.
func madeUpStatus(meaning sampleRow, status *DatabaseColumn) []string {
	if status == nil || len(status.ChoiceList()) > 0 || NormalizeDatabaseType(status.Type) != "text" {
		return nil
	}
	probe := meaning
	probe.rotations = map[string]int{}
	var seen []string
	for i := range probeRows {
		if value := sampleTextValue(probe, status.Name, i); !slices.Contains(seen, value) {
			seen = append(seen, value)
		}
	}
	for _, list := range madeUpLists {
		if !slices.ContainsFunc(seen, func(value string) bool { return !slices.Contains(list, value) }) {
			return list
		}
	}
	return nil
}

const

// probeRows is how many rows madeUpStatus reads: every value of a
// repeated list has appeared by then (sampleRepeatIndex reaches the fourth
// on from the eleventh row).
probeRows = 30

// madeUpOrder reads a made-up status list as a row's story: its last
// positive outcome is where an old row ends (Done, Won, Delivered), the
// value before it where one is still under way (In progress, Proposal,
// Shipped), and its first negative outcome where one stopped (Lost,
// Cancelled), "" when it has none. ok is false for a list with no positive
// outcome after a first value.
func madeUpOrder(values []string) (step, positive, negative string, ok bool) {
	last := -1
	for i, value := range values {
		if positiveIn(values, value) {
			last = i
		}
	}
	for i, value := range values {
		if last < 0 && i > 0 && outcomeRests(values, value) {
			last = i // Ordered, Received, Returned: an old order rests on Received
		}
	}
	if last <= 0 {
		return "", "", "", false
	}
	for _, value := range values {
		if finalIn(values, value) && !positiveIn(values, value) {
			negative = value
			break
		}
	}
	return values[last-1], values[last], negative, true
}

// agedMadeUp is row index's made-up status (current) as the rows' age
// has it: the newest rows, the first len(values), keep theirs, and older
// rows mostly end (agedTail).
func agedMadeUp(values []string, current string, index int) string {
	step, positive, negative, ok := madeUpOrder(values)
	if !ok || index < len(values) {
		return current
	}
	tail := index - len(values)
	switch agedTail[tail%len(agedTail)] {
	case 'S':
		return step
	case 'N':
		if negative != "" {
			return negative
		}
	}
	return positive
}

// statusValues are the values the status takes: its declared choices, else
// a Select's options, else the list Constructor makes up for it (madeUp).
func (s *sampleSense) statusValues() []string {
	if s == nil || s.status == nil {
		return nil
	}
	if declared := s.status.ChoiceList(); len(declared) > 0 {
		return declared
	}
	if options := s.options[s.status.Name]; len(options) > 0 {
		return options
	}
	return s.madeUp
}

// statusAges reports whether the status's values follow the rows' age:
// declared or offered values that are steps then outcomes
// (statusOrder), or a made-up list with an outcome (madeUpOrder).
func (s *sampleSense) statusAges() bool {
	values := s.statusValues()
	if len(values) == 0 {
		return false
	}
	if _, _, _, ok := statusOrder(values); ok {
		return true
	}
	if s.status != nil && len(s.status.ChoiceList()) == 0 && len(s.options[s.status.Name]) == 0 {
		_, _, _, ok := madeUpOrder(values)
		return ok
	}
	return false
}

// schoolSettleEventStatus keeps row index of a table of events, starting at
// start, off a completion (Completed, Done) when it starts after today: it
// hasn't happened yet, so it takes one of the status's steps instead.
func schoolSettleEventStatus(sense *sampleSense, start *DatabaseColumn, row map[string]any, index int) {
	if sense == nil || sense.status == nil || start == nil {
		return
	}
	text, _ := row[start.Name].(string)
	at, ok := sampleParseDate(text)
	if !ok || !linkedDay(at).After(sampleToday()) {
		return
	}
	value, _ := row[sense.status.Name].(string)
	if !slices.Contains(completionWords, strings.ToLower(strings.TrimSpace(value))) {
		return
	}
	var steps []string
	values := sense.statusValues()
	for _, choice := range values {
		if !finalIn(values, choice) {
			steps = append(steps, choice)
		}
	}
	if len(steps) == 0 {
		return
	}
	row[sense.status.Name] = ParseSampleInput(sense.status, steps[index%len(steps)])
}

func init() {
	sampleDomainWords[sampleDomainSchool] = []string{"school", "gradebook", "student", "pupil", "teacher", "enrolment", "enrollment", "classroom", "homework", "coursework"}
	for i, entry := range sampleKindWords {
		if entry.kind == sampleKindProject {
			sampleKindWords[i].words = append(slices.Clone(entry.words), "initiative", "workstream")
		}
	}
}
