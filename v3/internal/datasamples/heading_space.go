package datasamples

import "regexp"

var

// headingSpace collapses runs of white space, so a typed where matches a
// preset's clause however it is spaced.
headingSpace = regexp.MustCompile(`\s+`)
