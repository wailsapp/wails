package fluidui

import (
	"math"
	"strconv"
)

// Round axis ticks. A cartesian
// chart's value axis used to split its data's range into four equal steps,
// so a count of 1 drew ticks at 0.25, 0.5 and 0.75 and a pipeline of $7.50
// drew $1.88 and $5.63. Now the axis runs between round numbers on a round
// step (1, 2, 2.5 or 5 × 10^n), and data of whole numbers only (counts) gets
// whole-number steps. Explicit Min and Max bounds are kept as given.

// chartTickTarget is about how many steps the value axis is split into.
const chartTickTarget = 4

// chartNiceSteps are the multiples of a power of ten a step may be.
var chartNiceSteps = []float64{1, 2, 2.5, 5, 10}

// chartWholeData reports whether every value c plots is a whole number.
func chartWholeData(c *ChartOptions) bool {
	for _, s := range c.Series {
		for _, value := range s.Values {
			if value != math.Trunc(value) {
				return false
			}
		}
	}
	return true
}

// chartNiceStep is the smallest round step that splits span into at most
// about chartTickTarget steps; whole keeps it a whole number of at least 1.
func chartNiceStep(span float64, whole bool) float64 {
	if !(span > 0) || math.IsInf(span, 0) {
		return 1
	}
	raw := span / chartTickTarget
	base := math.Pow(10, math.Floor(math.Log10(raw)))
	for scale := base; ; scale *= 10 {
		for _, m := range chartNiceSteps {
			step := m * scale
			if whole && (step < 1 || step != math.Trunc(step)) {
				continue
			}
			if step >= raw*(1-1e-9) {
				return step
			}
		}
	}
}

// chartRound drops the floating-point noise of adding steps: 0.30000000000000004 is 0.3.
func chartRound(value float64) float64 {
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(value, 'g', 12, 64), 64)
	if err != nil {
		return value
	}
	return rounded
}

// chartNiceDomain widens [lo, hi] to whole multiples of a round step and
// returns the step.
func chartNiceDomain(lo, hi float64, whole bool) (float64, float64, float64) {
	step := chartNiceStep(hi-lo, whole)
	niceLo := chartRound(math.Floor(lo/step+1e-9) * step)
	niceHi := chartRound(math.Ceil(hi/step-1e-9) * step)
	if niceHi <= niceLo {
		niceHi = chartRound(niceLo + step)
	}
	return niceLo, niceHi, step
}

// chartTicks are the values the value axis labels and draws gridlines at,
// from lo to hi. A domain chartDomain made round gets its round steps; one
// set by Min or Max is split into chartTickTarget equal steps, as before.
func chartTicks(c *ChartOptions, lo, hi float64) []float64 {
	if c.Min == nil && c.Max == nil {
		dataLo, dataHi := chartDataDomain(c)
		_, _, step := chartNiceDomain(dataLo, dataHi, chartWholeData(c))
		if count := (hi - lo) / step; math.Abs(count-math.Round(count)) < 1e-6 && count >= 1 && count <= 3*chartTickTarget {
			ticks := make([]float64, 0, int(math.Round(count))+1)
			for i := 0; i <= int(math.Round(count)); i++ {
				ticks = append(ticks, chartRound(lo+float64(i)*step))
			}
			return ticks
		}
	}
	ticks := make([]float64, 0, chartTickTarget+1)
	for i := 0; i <= chartTickTarget; i++ {
		ticks = append(ticks, lo+(hi-lo)*float64(i)/chartTickTarget)
	}
	return ticks
}
