package syntaxscan

import (
	"math/rand"
	"strconv"
	"strings"
	"testing"
)

func TestIndexAnyMatchesGo(t *testing.T) {
	r := rand.New(rand.NewSource(4))
	for length := 0; length < 300; length++ {
		for alignment := 0; alignment < 32; alignment++ {
			buffer := make([]byte, length+alignment)
			r.Read(buffer)
			s := string(buffer)[alignment:]
			for _, delimiters := range [][3]byte{{0, 1, 255}, {'"', '\\', '\n'}, {'*', '*', '*'}} {
				got, want := IndexAny(s, delimiters[0], delimiters[1], delimiters[2]), indexAnyGo(s, delimiters[0], delimiters[1], delimiters[2])
				if got != want {
					t.Fatalf("length=%d alignment=%d got=%d want=%d", length, alignment, got, want)
				}
			}
		}
	}
	for length := 0; length < 96; length++ {
		for at := 0; at <= length; at++ {
			for _, c := range []byte{'"', '\\', '\n'} {
				s := strings.Repeat("a", at) + string(c) + strings.Repeat("a", length-at)
				if got := IndexAny(s, '"', '\\', '\n'); got != at {
					t.Fatalf("match at %d: %d", at, got)
				}
			}
		}
	}
}

var scanResult int

func BenchmarkScan(b *testing.B) {
	for _, size := range []int{8, 32, 256, 4096} {
		s := strings.Repeat("x", size) + "\""
		for _, test := range []struct {
			name string
			scan func(string, byte, byte, byte) int
		}{{"Assembly", IndexAny}, {"Go", indexAnyGo}} {
			b.Run(test.name+"/"+strconv.Itoa(size), func(b *testing.B) {
				b.SetBytes(int64(len(s)))
				b.ReportAllocs()
				for b.Loop() {
					scanResult = test.scan(s, '"', '\\', '\n')
				}
			})
		}
	}
}
