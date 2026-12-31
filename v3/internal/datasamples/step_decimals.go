package datasamples

import "math"

// stepDecimals is how many decimals a slider step shows: 1 → 0, 0.5 → 1.
func stepDecimals(step float64) int {
	for decimals := 0; decimals < 4; decimals++ {
		scaled := step * math.Pow(10, float64(decimals))
		if math.Abs(scaled-math.Round(scaled)) < 1e-9 {
			return decimals
		}
	}
	return 4
}
