package expr

import "math"

// Totals keep the error each addition rounds away
// (Kahan-Babuska-Neumaier), so 0.1 + 0.2 + 0.3 is 0.6. Added one by one they
// make 0.6000000000000001, and an invoice of 0.6 paid by those three
// payments owed -1.1e-16: owed < 0 held, so the overpay check refused the
// payment that settled it, and owed = 0 left it out.

// compensatedSum is numbers' sum with that error kept: the running sum plus
// the error its additions rounded away, or the running sum alone when that
// error overflowed.
func compensatedSum(numbers []float64) float64 {
	sum, lost := 0.0, 0.0
	for _, number := range numbers {
		next := sum + number
		if math.Abs(sum) > math.Abs(number) {
			lost += (sum - next) + number
		} else {
			lost += (number - next) + sum
		}
		sum = next
	}
	if math.IsInf(lost, 0) || math.IsNaN(lost) {
		return sum
	}
	return sum + lost
}
