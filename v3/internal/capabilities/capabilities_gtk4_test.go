//go:build linux && !gtk3 && !android

package capabilities

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewCapabilities(t *testing.T) {
	assert.Equal(t, Capabilities{HasNativeDrag: true, GTKVersion: 4, WebKitVersion: "6.0"}, NewCapabilities())
}
