//go:build !windows || !amd64

package windows

import (
	"errors"
	"testing"
)

func TestUnsupportedHostReturnsError(t *testing.T) {
	if adapter, err := New(1); adapter != nil || !errors.Is(err, ErrUnsupported) {
		t.Fatalf("New=%v,%v", adapter, err)
	}
}
