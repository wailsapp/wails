//go:build production

package runtime

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEnvironmentProduction(t *testing.T) {
	assert.Contains(t, environment, `"Debug":false};`)
}
