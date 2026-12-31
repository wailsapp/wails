//go:build !production

package fluidui

import "testing"

// RebuildForTest plays wails3 dev for tests outside the package: each call of next
// starts the next build, and said is what the developer has been told.
func RebuildForTest(t *testing.T) (next func(), said func() string) {
	b := newRebuildBroker(t)
	return b.next, b.said
}
