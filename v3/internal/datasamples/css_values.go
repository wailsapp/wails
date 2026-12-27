package datasamples

type

// cssValue is a CSS calc() term: a unitless number, or a length that combines
// pixels with a percentage of the containing size.
cssValue struct {
	px, pct float64
	length  bool // false for a unitless number
	percent bool // the length includes a percentage
}
