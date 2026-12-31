package datasamples

import "regexp"

var

// owedPattern matches a computed column that subtracts a total of a
// table's column: "- sum(payments.amount)" or "- sum(payments.amount where
// …)", capturing the table.
owedPattern = regexp.MustCompile(`-\s*sum\(\s*([A-Za-z_][A-Za-z0-9_]*)\.[A-Za-z_][A-Za-z0-9_]*\s*(?:where[^)]*)?\)\s*$`)
