package fluidui

import (
	"fmt"
	"strings"
)

// A description lists at most this many values; a longer chart is summarised by
// series, so a screen reader is not read thousands of numbers.
const chartSpokenValues = 32

// chartAccessibilityDescription says what a chart draws: the selected value,
// the chart's own description, then its data.
func (ui *UI) chartAccessibilityDescription(c *ChartOptions) string {
	parts := make([]string, 0, 3)
	if c.Selection != nil {
		if spoken := chartSpokenSelection(c, *c.Selection); spoken != "" {
			parts = append(parts, spoken)
		}
	}
	if c.Description != "" {
		parts = append(parts, c.Description)
	}
	if c.Type == ChartTreemap {
		parts = append(parts, ui.chartTreemapData(c)...)
	} else {
		parts = append(parts, ui.chartSeriesData(c)...)
	}
	return strings.Join(parts, ". ")
}

func (ui *UI) chartSeriesData(c *ChartOptions) []string {
	if len(c.Labels) == 0 || len(c.Series) == 0 {
		return []string{ui.Locale().Text("chart-no-data")}
	}
	list := len(c.Labels)*len(c.Series) <= chartSpokenValues
	parts := make([]string, 0, len(c.Series))
	for _, s := range c.Series {
		// The options may have changed since they were validated.
		count := min(len(c.Labels), len(s.Values))
		if count == 0 {
			continue
		}
		if list {
			values := make([]string, count)
			for i := range values {
				values[i] = c.Labels[i] + " " + chartFormat(c, s.Values[i])
			}
			parts = append(parts, chartSeriesLabel(s)+": "+strings.Join(values, ", "))
			continue
		}
		lo, hi := s.Values[0], s.Values[0]
		for _, value := range s.Values[1:count] {
			lo, hi = min(lo, value), max(hi, value)
		}
		summary := fmt.Sprintf(ui.Locale().Text("chart-series-summary"), ui.Locale().Number(count), chartFormat(c, lo), chartFormat(c, hi))
		parts = append(parts, chartSeriesLabel(s)+": "+summary)
	}
	return parts
}

// chartTreemapData reads the top level; the keyboard reaches what is inside.
func (ui *UI) chartTreemapData(c *ChartOptions) []string {
	var values []string
	more := 0
	for i := range c.Nodes {
		size := chartTreemapSize(&c.Nodes[i])
		switch {
		case size <= 0:
		case len(values) == chartSpokenValues:
			more++
		default:
			values = append(values, chartNodeLabel(c.Nodes[i])+" "+chartFormat(c, size))
		}
	}
	if len(values) == 0 {
		return []string{ui.Locale().Text("chart-no-data")}
	}
	text := strings.Join(values, ", ")
	if more > 0 {
		text += ", …"
	}
	return []string{text}
}

// chartSpokenSelection words a selected value as the tooltip shows it.
func chartSpokenSelection(c *ChartOptions, s ChartSelection) string {
	if c.Type == ChartTreemap {
		label := s.Path
		if label == "" {
			label = s.Label
		}
		return label + ": " + chartFormat(c, s.Value)
	}
	current, ok := chartSelection(c, s.Index, s.Series)
	if !ok {
		return ""
	}
	return current.Label + ", " + chartSeriesLabel(c.Series[current.Series]) + ": " + chartFormat(c, current.Value)
}
