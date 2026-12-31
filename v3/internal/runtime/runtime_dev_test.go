//go:build !production

package runtime

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEnvironmentDebug(t *testing.T) {
	assert.Contains(t, environment, `"Debug":true};`)
}
