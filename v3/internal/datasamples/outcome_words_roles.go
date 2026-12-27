package datasamples

import (
	"slices"
	"strings"
)

const (
	// outcomeNegative decides a row against what was meant: Lost, Rejected,
	// Expired. Its highlight is danger.
	outcomeNegative outcomeRole = 1 << (iota + 6)
	// outcomeQuiet ends a row quietly: Cancelled, No-show, Archived, Closed.
	// Its highlight is muted.
	outcomeQuiet
	// mayStart can also be where a row starts (Received): as a
	// column's first choice it ends nothing (outcomeStartsAt).
	mayStart
)

// outcomeStartsAt reports whether choice is column's first choice and a word
// that can also start a row (mayStart).
func outcomeStartsAt(column *DatabaseColumn, choice string) bool {
	if column == nil || outcomeRoles(choice)&mayStart == 0 {
		return false
	}
	for _, c := range column.Choices {
		if c = strings.TrimSpace(c); c != "" {
			return strings.EqualFold(c, strings.TrimSpace(choice))
		}
	}
	return false
}

// endedIn reports whether choice ends a row of column wherever it sits
// (outcomeEnded), unless it can start a row and is a step there: the first
// choice, or before a choice that undoes it (Received, stepIn).
func endedIn(column *DatabaseColumn, choice string) bool {
	return outcomeEnded(choice) && !stepIn(column, choice)
}

var

// outcomeIrregular are the status words that read as done without ending in
// -ed.
outcomeIrregular = []string{"done", "won", "lost", "paid", "withdrawn"}

// pastWords are the one-word status words with any of roles that read
// as something that happened (Received, Paid; not Complete or Void): the
// words a date or a tick box is named for.
func pastWords(roles outcomeRole) []string {
	var out []string
	for _, w := range statusWords {
		if w.roles&roles == 0 || strings.ContainsAny(w.word, " -") {
			continue
		}
		if strings.HasSuffix(w.word, "ed") || slices.Contains(outcomeIrregular, w.word) {
			out = append(out, w.word)
		}
	}
	return out
}

const

// anyRole is every role a status word can have.
anyRole = outcomeCompletion | outcomeDecision | outcomePositive | outcomeCancelled | sampleDone | outcomeShelved

// outcomeCompletionDateWords begin the names of dates that end a row's story:
// every status word that reads as having happened, and the end words the
// status list has no status for. A word that can also start a row doesn't:
// a donation's, a payment's or an application's received_on is when it
// came in, not an end still to fill.
func outcomeCompletionDateWords() []string {
	var out []string
	for _, word := range pastWords(anyRole) {
		if outcomeRoles(word)&mayStart == 0 {
			out = append(out, word)
		}
	}
	return append(out, "ended", "sent", "collected", "settled", "repaid")
}

// outcomeStepWords are completion words that mark a step, not the end: sent,
// and a decision's (approved, rejected), as the status words read them, and the
// statuses whose only role is a sample's done row (shipped, dispatched).
func outcomeStepWords() []string {
	out := []string{"sent", "approved", "rejected"}
	for _, w := range statusWords {
		if w.roles&anyRole == sampleDone {
			out = append(out, w.word)
		}
	}
	return out
}
