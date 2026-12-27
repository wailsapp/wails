package viewdoc

// A data file says which fields are money and which locale its numbers are written in,
// and a view bound to its rows shows them so without being told: a table's price
// column, a stat's total and a chart's axis read £82.60. RenderOptions.BoundFormats
// carries the formats FieldFormats makes, by the rows bound, and the canvas, Preview,
// a development run and a shipped application all compile with them, so they agree.
// A format the view gives wins.

// boundFormats are the formats of the fields of the rows a node is bound to.
func (o RenderOptions) boundFormats(n *Node) map[string]CellFormat {
	if o.BoundFormats == nil {
		return nil
	}
	return o.BoundFormats[rowsSource(n)]
}

// valueFormatGiven reports whether a stat or a chart gives its value a format of its
// own, rather than taking the number it has by default.
func valueFormatGiven(p Props) bool {
	for _, key := range []string{"format", "currency", "decimals"} {
		if raw, set := p[key]; set && !empty(raw) {
			return true
		}
	}
	return false
}

// valueFormat is the format a stat or a chart shows its value in when it gives none:
// money, when every column it adds up, and not counts, is money in one currency; and
// the data file's locale for any number.
func valueFormat(given CellFormat, explicit bool, aggregates [][2]string, defaults map[string]CellFormat) CellFormat {
	if len(defaults) == 0 {
		return given
	}
	var locale string
	for _, format := range defaults {
		locale = format.Locale
		break
	}
	if explicit {
		if given.Locale == "" {
			given.Locale = locale
		}
		if given.Format == FormatCurrency && given.Currency == "" {
			if money, ok := sharedMoney(aggregates, defaults); ok {
				given.Currency = money.Currency
			}
		}
		return given
	}
	if money, ok := sharedMoney(aggregates, defaults); ok {
		return money
	}
	given.Locale = locale
	return given
}

// sharedMoney is the money format every aggregate's column has, when they all have
// one and it is the same currency. A count of rows is not money.
func sharedMoney(aggregates [][2]string, defaults map[string]CellFormat) (CellFormat, bool) {
	var money CellFormat
	for i, aggregate := range aggregates {
		format, ok := defaults[aggregate[1]]
		if aggregate[0] == AggregateCount || aggregate[1] == "" || !ok || format.Format != FormatCurrency {
			return CellFormat{}, false
		}
		if i > 0 && format.Currency != money.Currency {
			return CellFormat{}, false
		}
		money = format
	}
	return money, len(aggregates) > 0
}

// WithDefaults is the stat with the format its column takes where it gives none.
func (s StatView) WithDefaults(defaults map[string]CellFormat) StatView {
	s.Format = valueFormat(s.Format, s.formatGiven, [][2]string{{s.Aggregate, s.Column}}, defaults)
	return s
}

// WithDefaults is the chart with the format its series' columns take where it gives
// none.
func (c ChartView) WithDefaults(defaults map[string]CellFormat) ChartView {
	aggregates := make([][2]string, len(c.Series))
	for i, series := range c.Series {
		aggregates[i] = [2]string{series.Aggregate, series.Column}
	}
	c.Format = valueFormat(c.Format, c.formatGiven, aggregates, defaults)
	return c
}
