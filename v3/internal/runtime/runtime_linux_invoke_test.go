//go:build linux && !android

package runtime

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInvokeShim(t *testing.T) {
	assert.Equal(t, "window._wails.invoke=function(msg){window.webkit.messageHandlers.external.postMessage(msg);};", invoke)
}
