//go:build (amd64 || arm64) && !purego

package syntaxscan

import "testing"

func TestSIMDDoesNotReadPastPage(t *testing.T) {
	testScannerGuardPage(t, indexAnySIMD)
}
