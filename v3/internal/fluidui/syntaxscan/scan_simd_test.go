//go:build (amd64 || arm64) && !purego

package syntaxscan

import (
	"math/rand"
	"strings"
	"testing"
)

// Exercise the assembly entry directly as well as the normal short-prefix
// dispatcher. This includes inputs that the dispatcher handles entirely in Go.
func TestSIMDMatchesGo(t *testing.T) {
	rng := rand.New(rand.NewSource(64))
	for length := 0; length < 300; length++ {
		for alignment := 0; alignment < 32; alignment++ {
			buffer := make([]byte, length+alignment)
			rng.Read(buffer)
			s := string(buffer)[alignment:]
			a, b, c := byte(rng.Intn(256)), byte(rng.Intn(256)), byte(rng.Intn(256))
			if got, want := indexAnySIMD(s, a, b, c), indexAnyGo(s, a, b, c); got != want {
				t.Fatalf("length=%d alignment=%d got=%d want=%d", length, alignment, got, want)
			}
		}
	}
	for at := 0; at < 96; at++ {
		// All three delimiters occur: return the first match, whichever vector
		// half contains it, rather than the first delimiter argument's match.
		for _, suffix := range []string{"abc", "bca", "cab"} {
			s := strings.Repeat("x", at) + suffix + strings.Repeat("x", 32)
			if got := indexAnySIMD(s, 'a', 'b', 'c'); got != at {
				t.Fatalf("first match=%d got=%d suffix=%q", at, got, suffix)
			}
		}
	}
}
