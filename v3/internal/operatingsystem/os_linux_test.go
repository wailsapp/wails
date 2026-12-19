//go:build linux && !android

package operatingsystem

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseOsRelease(t *testing.T) {
	unknown := OS{ID: "Unknown", Name: "Unknown", Version: "Unknown"}
	for _, test := range []struct {
		in   string
		want OS
	}{
		{"", unknown},
		{"garbage\n# comment\n", unknown},
		{"ID=\"Fedora\"\nNAME=\"Fedora Linux\"\nVERSION_ID=43\nVERSION=\"43 (W=x)\"\n",
			OS{ID: "fedora", Name: "Fedora Linux", Version: "43", Branding: "43 (W=x)"}},
		// CRLF input keeps the carriage return, which also defeats quote trimming.
		{"ID=\"arch\"\r\n", OS{ID: "arch\"\r", Name: "Unknown", Version: "Unknown"}},
		// Single quotes are not stripped.
		{"NAME='x'", OS{ID: "Unknown", Name: "'x'", Version: "Unknown"}},
	} {
		assert.Equal(t, test.want, *parseOsRelease(test.in), "%q", test.in)
	}
}

func TestInfo(t *testing.T) {
	info, err := Info()
	if _, statErr := os.Stat("/etc/os-release"); os.IsNotExist(statErr) {
		assert.EqualError(t, err, "unable to read system information")
		return
	}
	require.NoError(t, err)
	data, _ := os.ReadFile("/etc/os-release")
	assert.Equal(t, parseOsRelease(string(data)), info)
}
