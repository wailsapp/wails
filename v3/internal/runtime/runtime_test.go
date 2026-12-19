package runtime

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCore(t *testing.T) {
	const head = `window._wails=window._wails||{};window._wails.flags=window._wails.flags||{};window.wails=window.wails||{};`
	const tail = `Promise.resolve().then(function(){window.dispatchEvent(new Event("wails:runtime-config-ready"));});`
	bare := Core(nil)
	assert.Equal(t, head+invoke+environment+tail, bare)
	assert.Equal(t, bare, Core(map[string]any{}))
	assert.Equal(t, head+`window._wails.flags={"a":1,"b":"\u003c/script\u003e"};`+invoke+environment+tail,
		Core(map[string]any{"b": "</script>", "a": 1}))
	// Flags that cannot be marshalled are dropped as a whole.
	assert.Equal(t, bare, Core(map[string]any{"a": 1, "bad": func() {}}))
	assert.True(t, strings.HasPrefix(bare, head))
}
