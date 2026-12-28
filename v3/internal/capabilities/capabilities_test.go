package capabilities

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAsBytes(t *testing.T) {
	assert.Equal(t, `{"HasNativeDrag":false,"GTKVersion":0,"WebKitVersion":""}`, string(Capabilities{}.AsBytes()))
	assert.Equal(t, `{"HasNativeDrag":true,"GTKVersion":4,"WebKitVersion":"6.0"}`,
		string(Capabilities{HasNativeDrag: true, GTKVersion: 4, WebKitVersion: "6.0"}.AsBytes()))
}
