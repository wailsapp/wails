//go:build (amd64 || arm64) && !purego

package syntaxscan

// IndexAny returns the first of three delimiter bytes, or len(s). Check a small
// prefix in Go: source strings often close immediately even in long lines.
func IndexAny(s string, a, b, c byte) int {
	prefix := min(8, len(s))
	i := indexAnyGo(s[:prefix], a, b, c)
	if i < prefix {
		return i
	}
	if len(s)-prefix < 16 {
		return prefix + indexAnyGo(s[prefix:], a, b, c)
	}
	return prefix + indexAnySIMD(s[prefix:], a, b, c)
}

//go:noescape
func indexAnySIMD(s string, a, b, c byte) int
