package generator

import (
	"strings"
	"testing"
)

// Signatures the arm64 call paths cannot marshal must fail generation.
func TestArm64LimitsRejected(t *testing.T) {
	for want, method := range map[string]string{
		"exceed doublecall's four": "HRESULT M([in] double a, [in] double b, [in] double c, [in] double d, [in] double e);",
		"exceed doublecall's eight": "HRESULT M([in] UINT32 a, [in] UINT32 b, [in] UINT32 c, [in] UINT32 d, [in] UINT32 e, " +
			"[in] UINT32 f, [in] UINT32 g, [in] UINT32 h, [in] double v);",
		"straddle x7": "HRESULT M([in] UINT32 a, [in] UINT32 b, [in] UINT32 c, [in] UINT32 d, [in] UINT32 e, [in] UINT32 f, [in] RECT r);",
	} {
		idl := `[uuid(26d34152-879f-4065-bea2-3daa2cfadfb8), version(1.0)]
library WebView2 {
[uuid(76eceacb-0462-4d94-ac83-423a6793775e), object, pointer_default(unique)]
interface ICoreWebView2Limits : IUnknown {
  ` + method + `
}
}`
		_, err := ParseIDL([]byte(idl))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want it to mention %q", method, err, want)
		}
	}
}

func generateOne(t *testing.T, decls string) (map[string]string, error) {
	t.Helper()
	files, err := ParseIDL([]byte(`[uuid(26d34152-879f-4065-bea2-3daa2cfadfb8), version(1.0)]
library WebView2 {
` + decls + `
}`))
	out := map[string]string{}
	for _, f := range files {
		out[f.FileName] = f.Content.String()
	}
	return out, err
}

const ifaceHeader = "[uuid(76eceacb-0462-4d94-ac83-423a6793775e), object, pointer_default(unique)]\n"

// A by-value struct of only doubles travels in FP registers on arm64, which
// the bindings do not do. The IDL reader already refuses non-integer struct
// fields; abi.go rejects such a struct again should the reader learn them.
func TestFloatStructByValueRejected(t *testing.T) {
	_, err := generateOne(t, `typedef struct SCALE { double X; double Y; } SCALE;
`+ifaceHeader+`interface ICoreWebView2Scale : IUnknown { HRESULT Put([in] SCALE s); }`)
	if err == nil {
		t.Fatal("a by-value floating-point struct generated bindings")
	}
}

// Parameter names that match generated locals must still produce code that
// compiles.
func TestGeneratedNamesDoNotCollide(t *testing.T) {
	out, err := generateOne(t, ifaceHeader+`interface ICoreWebView2Names : IUnknown {
  HRESULT M([in] LPCWSTR err, [in] UINT32 hr, [in] LPCWSTR args, [out, retval] UINT32* k);
}`)
	if err != nil {
		t.Fatal(err)
	}
	names := out["ICoreWebView2Names.go"]
	for _, want := range []string{"_err, err__ := UTF16PtrFromString(err)", "uintptr(hr)", "hr__, _, _ :="} {
		if !strings.Contains(names, want) {
			t.Errorf("missing %q in:\n%s", want, names)
		}
	}
}

// A count followed by an unrelated single-object pointer is not an array.
func TestCountPairingNeedsMatchingNames(t *testing.T) {
	out, err := generateOne(t, ifaceHeader+`interface ICoreWebView2Region : IUnknown {
  HRESULT SetRegion([in] UINT32 pointCount, [in] RECT* bounds);
  HRESULT SetOrigins([in] UINT32 originsCount, [in] LPCWSTR* origins);
}`)
	if err != nil {
		t.Fatal(err)
	}
	src := out["ICoreWebView2Region.go"]
	for _, want := range []string{"SetRegion(pointCount uint32, bounds *RECT) error", "SetOrigins(origins []string) error"} {
		if !strings.Contains(src, want) {
			t.Errorf("missing %q in:\n%s", want, src)
		}
	}
}

// Two arrays sized by one count would pass only the second slice's length.
func TestSharedArrayCountRejected(t *testing.T) {
	_, err := generateOne(t, ifaceHeader+`interface ICoreWebView2Shared : IUnknown {
  HRESULT M([in] UINT32 count, [in, size_is(count)] LPCWSTR* a, [in, size_is(count)] LPCWSTR* b);
}`)
	if err == nil || !strings.Contains(err.Error(), "already the length") {
		t.Fatalf("err = %v, want a shared-count error", err)
	}
}

// Cyclic inheritance must fail instead of looping while resolving the root.
func TestCyclicInheritanceRejected(t *testing.T) {
	_, err := generateOne(t, ifaceHeader+`interface ICoreWebView2A : ICoreWebView2B { HRESULT M(); }
`+ifaceHeader+`interface ICoreWebView2B : ICoreWebView2A { HRESULT N(); }`)
	if err == nil || !strings.Contains(err.Error(), "cyclic") {
		t.Fatalf("err = %v, want a cyclic-inheritance error", err)
	}
}

// A size_is count narrower than UINT32 would truncate the slice length.
func TestNarrowSizeIsCountRejected(t *testing.T) {
	_, err := generateOne(t, ifaceHeader+`interface ICoreWebView2Narrow : IUnknown {
  HRESULT M([in] BYTE n, [in, size_is(n)] LPCWSTR* items);
}`)
	if err == nil || !strings.Contains(err.Error(), "must be a UINT32") {
		t.Fatalf("err = %v, want a count-type error", err)
	}
}

// Parameters spelled like generated locals are renamed.
func TestDoubleUnderscoreParamRenamed(t *testing.T) {
	out, err := generateOne(t, ifaceHeader+`interface ICoreWebView2Under : IUnknown {
  HRESULT M([in] LPCWSTR text, [in] UINT32 hr__);
}`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out["ICoreWebView2Under.go"], "hr___ uint32") {
		t.Errorf("hr__ was not renamed:\n%s", out["ICoreWebView2Under.go"])
	}
}
