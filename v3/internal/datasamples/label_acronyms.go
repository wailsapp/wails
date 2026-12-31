package datasamples

import (
	"strings"
	"unicode"
)

var

// labelAcronyms are the words a label writes in capitals, by their lower
// case. Words that are English words too, it and us, are written in
// capitals only where they come from a name: an it_contact column is the
// "IT contact", and a heading's prose never has its words changed.
labelAcronyms = map[string]string{
	"sla": "SLA", "vat": "VAT", "id": "ID", "url": "URL", "uri": "URI", "api": "API", "po": "PO", "gp": "GP",
	"hr": "HR", "it": "IT", "uk": "UK", "us": "US", "pdf": "PDF", "csv": "CSV", "sms": "SMS", "sku": "SKU",
	"gst": "GST", "hst": "HST", "isbn": "ISBN", "ean": "EAN", "upc": "UPC", "iban": "IBAN", "bic": "BIC",
	"ssn": "SSN", "nhs": "NHS", "dob": "DOB", "abn": "ABN", "ein": "EIN", "mot": "MOT", "kpi": "KPI",
	"eta": "ETA", "faq": "FAQ", "crm": "CRM", "ip": "IP", "ni": "NI",
}

// labelAcronym is word in capitals when it is a common acronym.
func labelAcronym(word string) (string, bool) {
	upper, ok := labelAcronyms[strings.ToLower(word)]
	return upper, ok
}

// labelLower is label in lower case but for the acronyms in it, which
// keep their capitals: "SLA hours" reads "SLA hours" after "Total", where
// strings.ToLower wrote "Total sla hours". A word in capitals that isn't a
// common acronym is lowered as before.
func labelLower(label string) string {
	var b strings.Builder
	b.Grow(len(label))
	start := -1
	flush := func(end int) {
		if start < 0 {
			return
		}
		word := label[start:end]
		if upper, ok := labelAcronym(word); ok && word == upper {
			b.WriteString(word)
		} else {
			b.WriteString(strings.ToLower(word))
		}
		start = -1
	}
	for i, r := range label {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if start < 0 {
				start = i
			}
			continue
		}
		flush(i)
		b.WriteRune(r)
	}
	flush(len(label))
	return b.String()
}
