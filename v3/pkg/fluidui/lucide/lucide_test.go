package lucide

import (
	"math"
	"testing"
)

func TestCatalogRoundTrips(t *testing.T) {
	count := 0
	previous := ""
	for icon := range All() {
		count++
		if icon.Name() <= previous {
			t.Fatalf("catalogue order at %s", icon.Name())
		}
		previous = icon.Name()
		got, ok := Lookup(icon.Name())
		if !ok || got != icon {
			t.Fatalf("lookup %s", icon.Name())
		}
		elements := 0
		for p := range icon.Elements() {
			elements++
			first := true
			for c := range p.Commands() {
				if first && c.Op != MoveTo {
					t.Fatalf("%s starts without moveto", icon.Name())
				}
				first = false
				if c.Op > ClosePath {
					t.Fatalf("%s: invalid op", icon.Name())
				}
				for _, n := range c.Args {
					if math.IsNaN(float64(n)) || math.IsInf(float64(n), 0) {
						t.Fatalf("nonfinite %s", icon.Name())
					}
				}
			}
			if first {
				t.Fatalf("empty path in %s", icon.Name())
			}
		}
		if elements == 0 {
			t.Fatalf("empty icon %s", icon.Name())
		}
	}
	if count != 1866 || Version != "1.51.0" {
		t.Fatalf("review catalogue upgrade: %d / %s", count, Version)
	}
	for _, name := range []string{"", "missing", "Search", "alert-circle"} {
		if _, ok := Lookup(name); ok {
			t.Fatalf("unexpected canonical name %q", name)
		}
	}
	if Invalid.Valid() || Icon(65535).Valid() || Invalid.Name() != "" {
		t.Fatal("invalid icon contract")
	}
}

func TestCommandsAreImmutableCopies(t *testing.T) {
	for p := range Check.Elements() {
		for c := range p.Commands() {
			c.Args[0] = -999
			break
		}
		for c := range p.Commands() {
			if c.Args[0] != 20 {
				t.Fatal("catalogue mutated")
			}
			break
		}
	}
	count := 0
	for range All() {
		count++
		break
	}
	if count != 1 {
		t.Fatal("iterator did not stop")
	}
}
