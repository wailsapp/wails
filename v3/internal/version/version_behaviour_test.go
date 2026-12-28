package version

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/internal/debug"
)

func TestDevAndReleaseVersions(t *testing.T) {
	original := debug.LocalModulePath
	t.Cleanup(func() { debug.LocalModulePath = original })
	embedded := strings.TrimSpace(versionString)

	debug.LocalModulePath = "/some/checkout"
	assert.True(t, IsDev())
	assert.Equal(t, "v3.0.0-dev", String())
	assert.Equal(t, embedded, LatestStable())

	debug.LocalModulePath = ""
	assert.False(t, IsDev())
	assert.Equal(t, embedded, String())
	assert.Regexp(t, `^v3\.\d+\.\d+`, embedded)
}
