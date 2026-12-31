package datasamples

import (
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

const

// ExpressionPrefix opens a ${= …} expression.
ExpressionPrefix = "${="

const

// NowReferenceRoot is ${now}'s name.
NowReferenceRoot = "now"

// The layouts ${now} is written in.
const (
	nowDateTimeLayout = "2006-01-02 15:04:05"
	nowDateLayout     = "2006-01-02"
	nowTimeLayout     = "15:04"
)

var

// ruleNow is the clock ${now}, ${= …}, form auto values and column
// defaults read. Tests replace it.
ruleNow = dataobject.Now

var

// NowProperties lists what ${now.<property>} reads. monthStart and
// yearStart are the first day of this month and year, so a total
// of this month's rows is "where": "spent_on >= now.monthStart". weekStart
// is this week's Monday, as a chart's weeks start. weekEnd and
// monthEnd are the last day of this week and month, so this
// month's rows are "due >= now.monthStart and days(due, now.monthEnd) >= 0".
NowProperties = []string{"date", "time", "datetime", "weekStart", "monthStart", "yearStart", "weekEnd", "monthEnd", "quarterStart", "quarterEnd", "quarter"}

// expressionSpans finds each ${= …} in text: the offsets of its ${ and of
// the byte after its closing brace. Braces inside quoted text and inner
// ${…} names don't close it.
func expressionSpans(text string) [][2]int {
	var spans [][2]int
	for offset := 0; ; {
		start := strings.Index(text[offset:], ExpressionPrefix)
		if start < 0 {
			return spans
		}
		start += offset
		depth, quote := 0, byte(0)
		end := -1
		for i := start + len(ExpressionPrefix); i < len(text) && end < 0; i++ {
			c := text[i]
			switch {
			case quote != 0:
				if c == '\\' {
					i++
				} else if c == quote {
					quote = 0
				}
			case c == '\'' || c == '"':
				quote = c
			case c == '{':
				depth++
			case c == '}':
				if depth == 0 {
					end = i + 1
				} else {
					depth--
				}
			}
		}
		if end < 0 {
			return spans
		}
		spans = append(spans, [2]int{start, end})
		offset = end
	}
}

// IsExpression reports whether text is exactly one ${= …} expression, which
// keeps its value's type.
func IsExpression(text string) bool {
	text = strings.TrimSpace(text)
	spans := expressionSpans(text)
	return len(spans) == 1 && spans[0][0] == 0 && spans[0][1] == len(text)
}

// expressionSource is the expression inside a ${= …} token.
func expressionSource(token string) string {
	token = strings.TrimSpace(token)
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(token, ExpressionPrefix), "}"))
}
