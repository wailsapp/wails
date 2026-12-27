package fluidui

// timePickerStepped is seconds moved delta steps of unit, or, with
// options' MinuteStep at minute precision, delta steps of that many minutes
// landing on its multiples: a time between two multiples first steps to the
// next one in that direction.
func timePickerStepped(options *TimePickerOptions, seconds, delta, unit int) int {
	if options == nil || options.MinuteStep <= 1 || options.MinuteStep > 24*60 || options.precision() != TimePrecisionMinute {
		return seconds + delta*unit
	}
	step := options.MinuteStep * 60
	if delta > 0 {
		return (seconds/step + delta) * step
	}
	below := seconds / step * step
	if below < seconds {
		delta++ // a time between multiples steps down to the one below it first
	}
	return below + delta*step
}
