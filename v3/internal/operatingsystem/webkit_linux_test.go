//go:build linux && !android && (cgo || purego)

package operatingsystem

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWebkitVersion(t *testing.T) {
	v := WebkitVersion{2, 40, 1}
	assert.Equal(t, "v2.40.1", v.String())
	for _, tc := range []struct {
		major, minor, micro int
		want                bool
	}{
		{2, 40, 1, true}, {2, 40, 0, true}, {2, 40, 2, false}, {2, 39, 9, true},
		{2, 41, 0, false}, {1, 99, 99, true}, {3, 0, 0, false},
	} {
		assert.Equal(t, tc.want, v.IsAtLeast(tc.major, tc.minor, tc.micro), "%+v", tc)
	}
	assert.NotZero(t, GetWebkitVersion().Major)
}
