package webview2

// This test parses the package sources (so it runs on any GOOS, even though
// the COM wrappers themselves are windows-only) and verifies that every
// derived ICoreWebView2* vtable struct embeds its parent's vtable, so method
// slots line up with the real COM vtable layout. See wailsapp/wails#6129.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

type vtblInfo struct {
	embeds []string // embedded struct types, in order
	fields int      // directly declared (named) vtable slots
}

func parseVtbls(t *testing.T) map[string]*vtblInfo {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*vtblInfo{}
	fset := token.NewFileSet()
	for _, e := range entries {
		n := e.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, n, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", n, err)
		}
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, sp := range gd.Specs {
				ts, ok := sp.(*ast.TypeSpec)
				if !ok || !strings.HasSuffix(ts.Name.Name, "Vtbl") {
					continue
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					continue
				}
				info := &vtblInfo{}
				for _, fl := range st.Fields.List {
					if len(fl.Names) == 0 {
						if id, ok := fl.Type.(*ast.Ident); ok {
							info.embeds = append(info.embeds, id.Name)
						}
						continue
					}
					info.fields += len(fl.Names)
				}
				out[ts.Name.Name] = info
			}
		}
	}
	return out
}

// slots returns the total number of pointer-sized vtable slots of the named
// vtable struct, following embedded parents.
func slots(t *testing.T, all map[string]*vtblInfo, name string) int {
	t.Helper()
	if name == "IUnknownVtbl" {
		return 3
	}
	v, ok := all[name]
	if !ok {
		t.Fatalf("vtable %s not found", name)
	}
	n := v.fields
	for _, e := range v.embeds {
		n += slots(t, all, e)
	}
	return n
}

var coreWebView2N = regexp.MustCompile(`^ICoreWebView2_(\d+)Vtbl$`)

// TestVtableInheritanceChain checks that every vtable extends exactly one
// other declared vtable, without cycles, so inherited slots keep their COM
// index. Which parent each interface has comes from the IDL and is pinned by
// the generator's determinism gate; here the ICoreWebView2_N chain, whose
// layout is relied on most, is also checked explicitly.
func TestVtableInheritanceChain(t *testing.T) {
	all := parseVtbls(t)
	if len(all) < 200 {
		t.Fatalf("only found %d vtables; parsing is broken", len(all))
	}
	for name, v := range all {
		if name == "IUnknownVtbl" {
			continue
		}
		if len(v.embeds) != 1 || all[v.embeds[0]] == nil {
			t.Errorf("%s embeds %v, want exactly one declared vtable", name, v.embeds)
			continue
		}
		seen := map[string]bool{}
		for current := name; current != "IUnknownVtbl"; current = all[current].embeds[0] {
			if seen[current] || all[current] == nil || len(all[current].embeds) != 1 {
				t.Errorf("%s has a broken inheritance chain at %s", name, current)
				break
			}
			seen[current] = true
		}
		if m := coreWebView2N.FindStringSubmatch(name); m != nil {
			n, _ := strconv.Atoi(m[1])
			want := "ICoreWebView2_" + strconv.Itoa(n-1) + "Vtbl"
			if n == 2 {
				want = "ICoreWebView2Vtbl"
			}
			if v.embeds[0] != want {
				t.Errorf("%s embeds %s, want %s", name, v.embeds[0], want)
			}
		}
	}
}

func TestICoreWebView2VtableSlots(t *testing.T) {
	all := parseVtbls(t)

	// Methods added by each ICoreWebView2_N, N = 2..27, per the WebView2 IDL.
	// ICoreWebView2 itself adds 58 on top of IUnknown's 3.
	added := map[int]int{
		2: 7, 3: 5, 4: 4, 5: 2, 6: 1, 7: 1, 8: 7, 9: 9, 10: 2, 11: 3, 12: 3,
		13: 1, 14: 3, 15: 4, 16: 3, 17: 1, 18: 2, 19: 2, 20: 1, 21: 1, 22: 2,
		23: 1, 24: 2, 25: 3, 26: 2, 27: 2,
	}
	total := 3 + 58
	if got := slots(t, all, "ICoreWebView2Vtbl"); got != total {
		t.Fatalf("ICoreWebView2Vtbl has %d slots, want %d", got, total)
	}
	for n := 2; n <= 27; n++ {
		total += added[n]
		name := "ICoreWebView2_" + strconv.Itoa(n) + "Vtbl"
		if got := slots(t, all, name); got != total {
			t.Errorf("%s has %d slots, want %d", name, got, total)
		}
	}

	// Anchors from the issue: _2 ends at slot count 68, _3 at 73, and _22 at
	// 125 total with its first own method at index 123.
	for name, want := range map[string]int{
		"ICoreWebView2_2Vtbl":  68,
		"ICoreWebView2_3Vtbl":  73,
		"ICoreWebView2_22Vtbl": 125,
	} {
		if got := slots(t, all, name); got != want {
			t.Errorf("%s has %d slots, want %d", name, got, want)
		}
	}
	if got := slots(t, all, "ICoreWebView2_21Vtbl"); got != 123 {
		t.Errorf("AddWebResourceRequestedFilterWithRequestSourceKinds would be at slot %d, want 123", got)
	}
}
