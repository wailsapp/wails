package datasamples

import "strings"

type

// outcomeRole is what a status word says about the row it ends.
outcomeRole uint16

const (
	// outcomeCompletion finishes the row: Done, Closed (completionWords).
	// A run of completions alone is a sequence's last steps.
	outcomeCompletion outcomeRole = 1 << iota
	// outcomeDecision decides it, one way or the other: Won, Lost, Approved,
	// Cancelled (outcomeWords). Next stage stops at it.
	outcomeDecision
	// outcomePositive decides it the way it was meant: Won, Approved
	// (positiveOutcomes).
	outcomePositive
	// outcomeCancelled says the row doesn't happen: it takes no place, holds
	// no slot and costs nothing (sampleCancelledWords, cancelledLike).
	outcomeCancelled
	// sampleDone is a sample's done row, whose done dates are set:
	// Done, Paid, Shipped (sampleDoneWords).
	sampleDone
	// outcomeShelved ends a row without deciding it: Paid, Returned, Archived.
	// Open and Rows where… read it with the completions and the words that
	// take no place, wherever it sits (outcomeEnded).
	outcomeShelved
)

var

// statusWords is every status word that ends a row, lower case, and
// its roles.
statusWords = []struct {
	word  string
	roles outcomeRole
}{
	{"done", outcomeCompletion | sampleDone},
	{"complete", outcomeCompletion | sampleDone},
	{"completed", outcomeCompletion | sampleDone},
	{"finished", outcomeCompletion | sampleDone},
	{"closed", outcomeCompletion | sampleDone | outcomeQuiet},
	{"received", outcomeCompletion | sampleDone | mayStart}, // an order received; a ticket's first step too
	{"fulfilled", outcomeCompletion | sampleDone},
	{"restocked", outcomeCompletion | sampleDone},
	{"hired", outcomeCompletion | sampleDone}, // a pipeline's last step, final as Completed is
	{"resolved", sampleDone | outcomeShelved}, // not a completion: Open, Resolved, Closed is a sequence
	{"paid", sampleDone | outcomeShelved},
	{"delivered", sampleDone | outcomeShelved},
	{"shipped", sampleDone},                                     // a step for Open: an order shipped is still out (stepWords)
	{"dispatched", sampleDone},                                  // shipped's other word, a step too
	{"returned", outcomeShelved | outcomeQuiet | outcomeUndoes}, // comes after a receipt
	{"archived", outcomeShelved | outcomeQuiet},
	{"won", outcomeDecision | outcomePositive | sampleDone},
	{"closed won", outcomeDecision | outcomePositive},
	{"approved", outcomeDecision | outcomePositive},
	{"accepted", outcomeDecision | outcomePositive},
	{"lost", outcomeDecision | outcomeNegative},
	{"closed lost", outcomeDecision | outcomeNegative},
	{"abandoned", outcomeDecision | outcomeNegative},
	{"failed", outcomeDecision | outcomeNegative},
	{"cancelled", outcomeDecision | outcomeCancelled | outcomeQuiet},
	{"canceled", outcomeDecision | outcomeCancelled | outcomeQuiet},
	{"declined", outcomeDecision | outcomeCancelled | outcomeNegative},
	{"rejected", outcomeDecision | outcomeCancelled | outcomeNegative},
	{"denied", outcomeDecision | outcomeCancelled | outcomeNegative},
	{"refused", outcomeDecision | outcomeCancelled | outcomeNegative},
	{"withdrawn", outcomeDecision | outcomeCancelled | outcomeQuiet},
	{"refunded", outcomeDecision | outcomeCancelled | outcomeQuiet | outcomeUndoes},
	{"reversed", outcomeDecision | outcomeCancelled | outcomeQuiet | outcomeUndoes}, // a payment received, then reversed
	{"charged back", outcomeDecision | outcomeCancelled | outcomeNegative | outcomeUndoes},
	{"chargeback", outcomeDecision | outcomeCancelled | outcomeNegative | outcomeUndoes},
	{"removed", outcomeDecision | outcomeCancelled | outcomeQuiet},
	{"expired", outcomeDecision | outcomeCancelled | outcomeNegative},
	{"void", outcomeDecision | outcomeCancelled | outcomeQuiet},
	{"voided", outcomeDecision | outcomeCancelled | outcomeQuiet},
	{"no-show", outcomeDecision | outcomeCancelled | outcomeQuiet},
	{"no show", outcomeDecision | outcomeCancelled | outcomeQuiet},
	{"noshow", outcomeDecision | outcomeCancelled | outcomeQuiet}, // now everyone's
	{"missed", outcomeDecision | outcomeCancelled | outcomeQuiet}, // a booking missed
	{"did not attend", outcomeDecision | outcomeCancelled | outcomeQuiet},
}

// outcomeRoleWords are the words of every role in roles, in statusWords'
// order.
func outcomeRoleWords(roles outcomeRole) []string {
	var out []string
	for _, w := range statusWords {
		if w.roles&roles != 0 {
			out = append(out, w.word)
		}
	}
	return out
}

// outcomeRoles are value's roles, none for a word that doesn't end a row.
func outcomeRoles(value string) outcomeRole {
	lower := strings.ToLower(strings.TrimSpace(value))
	for _, w := range statusWords {
		if w.word == lower {
			return w.roles
		}
	}
	return 0
}

// outcomeEnded reports whether value ends a row wherever it sits among a
// column's choices: completed, shelved, or not happening. Open leaves it
// out and Rows where… offers "is not" it before the periods. A decision
// that happens (Won, Approved, Lost) ends a row only among a column's
// trailing outcomes (pipelineOutcome): Draft, Approved, Sent, Paid is a
// sequence, and an approved invoice is still open.
func outcomeEnded(value string) bool {
	return outcomeRoles(value)&(outcomeCompletion|outcomeShelved|outcomeCancelled) != 0
}
