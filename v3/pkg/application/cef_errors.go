//go:build cef && !server && (darwin || windows || linux)

package application

import (
	"errors"
	"math"
)

var errCefInitFailed = errors.New("cef: cef_initialize failed")

// CEF expresses zoom as a logarithmic level where each step is a factor of
// 1.2; Wails' public API uses a linear zoom factor.
func zoomLevelToFactor(level float64) float64 {
	return math.Pow(1.2, level)
}

func zoomFactorToLevel(factor float64) float64 {
	if factor <= 0 {
		return 0
	}
	return math.Log(factor) / math.Log(1.2)
}
