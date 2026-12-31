package datasamples

import (
	"math"
	"math/big"
	"strconv"
)

// admitsNoWholeNumber reports an integer column whose min, max and step allow
// no whole number. Min above max is reported (and ignored) on its own, so it
// is not judged here.
func (c *DatabaseColumn) admitsNoWholeNumber() bool {
	if c == nil || NormalizeDatabaseType(c.Type) != "integer" {
		return false
	}
	if c.Min != nil && c.Max != nil && *c.Min > *c.Max {
		return false
	}
	step := 0.0
	if c.Step != nil && *c.Step > 0 {
		step = *c.Step
	}
	return !wholeNumberFits(c.Min, c.Max, step)
}

// wholeNumberFits reports whether some whole number lies in the range from
// low to high (either may be open) and on step's multiples counted from low
// (or 0). step 0 means any value.
func wholeNumberFits(low, high *float64, step float64) bool {
	if low == nil {
		// 0 and the step's multiples run down without end, so some whole
		// one is at or below any max.
		return true
	}
	if high != nil && math.Ceil(*low-1e-9) > math.Floor(*high+1e-9) {
		return false
	}
	if step <= 0 {
		return true
	}
	first, ok := firstWholeOnStep(*low, step)
	return ok && (high == nil || first <= *high+1e-9)
}

// firstWholeOnStep is the smallest whole number of low, low+step,
// low+2·step, …, worked out exactly from the numbers as typed: with low
// a/D and step b/D, low+k·step is whole when a+k·b ≡ 0 (mod D), which has a
// solution only when gcd(b, D) divides a. ok is false when none is whole.
func firstWholeOnStep(low, step float64) (value float64, ok bool) {
	l, lok := new(big.Rat).SetString(strconv.FormatFloat(low, 'f', -1, 64))
	s, sok := new(big.Rat).SetString(strconv.FormatFloat(step, 'f', -1, 64))
	if !lok || !sok || s.Sign() <= 0 {
		return low, true
	}
	d := new(big.Int).Mul(l.Denom(), s.Denom())
	d.Quo(d, new(big.Int).GCD(nil, nil, l.Denom(), s.Denom()))
	a := new(big.Int).Mul(l.Num(), new(big.Int).Quo(d, l.Denom()))
	b := new(big.Int).Mul(s.Num(), new(big.Int).Quo(d, s.Denom()))
	g := new(big.Int).GCD(nil, nil, b, d)
	if new(big.Int).Mod(a, g).Sign() != 0 {
		return 0, false
	}
	dg := new(big.Int).Quo(d, g)
	k := new(big.Int)
	if dg.Cmp(big.NewInt(1)) != 0 {
		inverse := new(big.Int).ModInverse(new(big.Int).Mod(new(big.Int).Quo(b, g), dg), dg)
		if inverse == nil {
			return low, true
		}
		k.Mul(new(big.Int).Neg(new(big.Int).Quo(a, g)), inverse)
		k.Mod(k, dg)
	}
	whole := new(big.Int).Add(a, new(big.Int).Mul(k, b))
	whole.Quo(whole, d)
	value, _ = new(big.Float).SetInt(whole).Float64()
	return value, true
}
