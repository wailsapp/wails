package ui

import "errors"

// IsNormalTermination reports whether every nonnil leaf in err is an allowed
// normal stop. A joined graphics or teardown failure must remain observable even
// when another branch represents ordinary termination or host cancellation.
func IsNormalTermination(err error, normal ...error) bool {
	if err == nil {
		return false
	}
	switch wrapped := err.(type) {
	case interface{ Unwrap() []error }:
		found := false
		for _, child := range wrapped.Unwrap() {
			if child == nil {
				continue
			}
			if !IsNormalTermination(child, normal...) {
				return false
			}
			found = true
		}
		return found
	case interface{ Unwrap() error }:
		if child := wrapped.Unwrap(); child != nil {
			return IsNormalTermination(child, normal...)
		}
	}
	for _, target := range normal {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}
