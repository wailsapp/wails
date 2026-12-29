package operatingsystem

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOSEncoding(t *testing.T) {
	o := &OS{ID: "i", Name: "n", Version: "v", Branding: "b"}
	assert.Equal(t, []any{"ID", "i", "Name", "n", "Version", "v", "Branding", "b"}, o.AsLogSlice())
	data, err := json.Marshal(o)
	require.NoError(t, err)
	assert.Equal(t, `{"ID":"i","Name":"n","Version":"v","Branding":"b"}`, string(data))
}
