package datasamples

import (
	"strconv"
	"strings"
	"time"
)

var

// sampleIssueWords name the date an invoice was issued, best first.
sampleIssueWords = []string{"issued", "issue", "invoiced", "invoice", "quoted", "billed", "raised", "sent", "date", "created"}

var

// sampleTermsWords name a column holding an invoice's payment terms.
sampleTermsWords = []string{"terms", "payment_terms", "net_days", "terms_days"}

var

// sampleTermsDays are the payment terms of each row, alternately: net 30,
// then net 14.
sampleTermsDays = []int{30, 14}

// readTerms finds, for a table of invoices with a due column, the column
// its rows' issue dates are in and the column holding their terms.
func (s *sampleSense) readTerms(table *DatabaseTable, dated func(*DatabaseColumn) bool) {
	if sampleTableKind(table) != sampleKindInvoice || len(s.due) == 0 {
		return
	}
	skip := map[*DatabaseColumn]bool{}
	for _, c := range s.due {
		skip[c] = true
	}
	for _, pair := range s.ranges {
		skip[pair[0]] = true
	}
	for _, c := range s.implied {
		skip[c] = true
	}
	rank := len(sampleIssueWords)
	for _, c := range table.Columns {
		if c == nil || skip[c] || !dated(c) {
			continue
		}
		name := sampleSnake(c.Name)
		for i, word := range sampleIssueWords[:rank] {
			if sampleNameHas(name, word) {
				s.issued, rank = c, i
				break
			}
		}
	}
	if s.issued == nil {
		return
	}
	for _, c := range table.Columns {
		if c == nil || len(c.ChoiceList()) > 0 || !sampleNameHas(sampleSnake(c.Name), sampleTermsWords...) {
			continue
		}
		switch NormalizeDatabaseType(c.Type) {
		case "integer", "real", "text":
			s.terms = c
		}
		break
	}
}

// termsDue is the day row index is due on its terms, and fills its terms
// column; ok is false for a table without an issue date.
func (s *sampleSense) termsDue(row map[string]any, index int) (time.Time, bool) {
	if s.issued == nil {
		return time.Time{}, false
	}
	text, _ := row[s.issued.Name].(string)
	issued, ok := sampleParseDate(text)
	if !ok {
		return time.Time{}, false
	}
	days := s.termsDays(row, index) // its client's terms
	if s.terms != nil {
		if NormalizeDatabaseType(s.terms.Type) == "text" {
			row[s.terms.Name] = "Net " + strconv.Itoa(days)
		} else {
			row[s.terms.Name] = float64(days)
		}
	}
	day := time.Date(issued.Year(), issued.Month(), issued.Day(), 0, 0, 0, 0, issued.Location())
	return day.AddDate(0, 0, days), true
}

var

// sampleTicketPhrases are table names of more than one word that hold
// support tickets though their last word says nothing: a help desk, a
// service desk, customer service (whose "customer" would read as people).
sampleTicketPhrases = []string{"help_desk", "service_desk", "customer_service", "customer_care", "tech_support", "it_support"}

// samplePhraseKind is the kind a table name of several words reads as
// (sampleTicketPhrases); ok is false when its words decide.
func samplePhraseKind(name string) (sampleKind, bool) {
	words := sampleWords(name)
	for i, word := range words {
		words[i] = sampleSingular(word)
	}
	snake := "_" + strings.Join(words, "_") + "_"
	for _, phrase := range sampleTicketPhrases {
		if strings.Contains(snake, "_"+phrase+"_") {
			return sampleKindTicket, true
		}
	}
	return sampleKindGeneric, false
}
