package releasenotes

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRenderWithAndWithoutColour(t *testing.T) {
	plain := Render("# Title\n\n- item\n", true)
	assert.Contains(t, plain, "# Title")
	assert.Contains(t, plain, "• item")
	assert.NotContains(t, plain, "\x1b[")
	// The automatic style depends on whether stdout is a terminal.
	assert.Contains(t, Render("**bold**", false), "bold")
}
