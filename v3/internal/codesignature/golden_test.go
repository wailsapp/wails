package codesignature

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The detail of encoding/asn1 errors belongs to the Go release, not this package.
var asn1Detail = regexp.MustCompile(`(asn1: (structure|syntax) error).*`)

// assertGolden compares got with testdata/golden/name, ignoring CRLF
// differences. Set UPDATE_GOLDEN=1 to rewrite the file.
func assertGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", "golden", name)
	got = asn1Detail.ReplaceAllString(strings.ReplaceAll(got, "\r\n", "\n"), "$1")
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(got), 0o644))
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, strings.ReplaceAll(string(want), "\r\n", "\n"), got)
}
