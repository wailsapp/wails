package types

import (
	"fmt"
	"go/token"
	"strings"
)

// abiKind says how a parameter travels across the COM call boundary. The
// WebView2 IDL only uses a handful of shapes; anything else is rejected so a
// new SDK that introduces one fails generation instead of emitting a binding
// that corrupts the call.
type abiKind int

const (
	// One machine word on every architecture: integers up to 32 bits,
	// enums, handles, HRESULT.
	abiScalar abiKind = iota
	// BOOL: a 4-byte int, exposed to Go as bool.
	abiBool
	// LPCWSTR/LPWSTR: a *uint16, exposed to Go as string.
	abiString
	// A C double passed by value: needs a floating-point register on
	// arm64, so it goes through doublecall.CallFloats.
	abiDouble
	// A by-value aggregate (POINT, RECT, COREWEBVIEW2_COLOR,
	// EventRegistrationToken) or a 64-bit integer. Its call words differ
	// per architecture; see appendValueArg in abi_*.go.
	abiValue
	// A pointer to a single object, passed through unchanged.
	abiPointer
)

// externalStructs are by-value types that the IDL imports rather than
// declares. com.tmpl defines them with the C layout.
var externalStructs = map[string]bool{
	"POINT":                  true,
	"RECT":                   true,
	"EventRegistrationToken": true,
	"VARIANT":                true,
}

// externalInterfaces are COM interfaces used by the IDL but declared
// elsewhere. com.tmpl defines them.
var externalInterfaces = map[string]bool{
	"IUnknown":    true,
	"IStream":     true,
	"IDataObject": true,
}

// handleTypes are pointer-sized opaque handles defined in com.tmpl.
var handleTypes = map[string]bool{
	"HANDLE": true, "HBRUSH": true, "HCURSOR": true, "HICON": true,
	"HINSTANCE": true, "HMENU": true, "HMODULE": true, "HWND": true,
}

var scalarGoTypes = map[string]string{
	"UINT32":  "uint32",
	"INT32":   "int32",
	"DWORD":   "uint32",
	"UINT":    "uint32",
	"INT":     "int32",
	"int":     "int32",
	"BYTE":    "uint8",
	"HRESULT": "uintptr",
}

var wideGoTypes = map[string]string{
	"UINT64": "uint64",
	"INT64":  "int64",
}

func (l *Library) isEnum(name string) bool { return l.enumSet[name] }

func (l *Library) isInterface(name string) bool {
	return l.interfaces[name] != nil || l.forward[name] || externalInterfaces[name]
}

func (l *Library) isStruct(name string) bool {
	return l.structs[name] != nil || externalStructs[name]
}

// valueGoType returns the Go type used for an IDL type held by value, and
// how that value travels as a call argument.
func (l *Library) valueGoType(idlType string) (string, abiKind, error) {
	switch {
	case idlType == "BOOL":
		return "bool", abiBool, nil
	case idlType == "LPCWSTR" || idlType == "LPWSTR":
		return "string", abiString, nil
	case idlType == "double":
		return "float64", abiDouble, nil
	case scalarGoTypes[idlType] != "":
		return scalarGoTypes[idlType], abiScalar, nil
	case wideGoTypes[idlType] != "":
		return wideGoTypes[idlType], abiValue, nil
	case handleTypes[idlType], l.isEnum(idlType):
		return idlType, abiScalar, nil
	case l.isStruct(idlType):
		return idlType, abiValue, nil
	}
	return "", 0, fmt.Errorf("unsupported by-value type %q", idlType)
}

// storageGoType is the Go type for an IDL type as stored in memory (struct
// fields, out-parameter targets, array elements). Unlike valueGoType it keeps
// C layout: BOOL is a 4-byte int32 and strings stay *uint16.
func (l *Library) storageGoType(idlType string) (string, error) {
	switch idlType {
	case "BOOL", "HRESULT":
		return "int32", nil
	case "LPCWSTR", "LPWSTR":
		return "*uint16", nil
	}
	if l.isInterface(idlType) {
		return "", fmt.Errorf("interface %s held by value", idlType)
	}
	goType, _, err := l.valueGoType(idlType)
	return goType, err
}

func zeroValue(goType string, l *Library, idlType string) string {
	switch {
	case strings.HasPrefix(goType, "*"), strings.HasPrefix(goType, "[]"):
		return "nil"
	case goType == "string":
		return `""`
	case goType == "bool":
		return "false"
	case goType == "float64":
		return "0"
	case l.isStruct(idlType):
		return goType + "{}"
	}
	return "0"
}

// goIdent makes an IDL parameter name safe to use as a Go identifier.
func goIdent(name string) string {
	// Generated locals end in "__" (hr__, args__), so a parameter that does
	// too is renamed rather than shadowing one.
	if token.IsKeyword(name) || name == "i" || strings.HasSuffix(name, "__") {
		return name + "_"
	}
	return name
}

// callArg is one parameter of a generated method, after classification.
type callArg struct {
	param *Param

	// Go signature
	goName string
	goType string // input type, or result type for outputs
	output bool
	hidden bool // array count: derived from the slice, not a Go parameter

	kind    abiKind
	setup   []string // statements before the call
	word    string   // the call word, when kind != abiValue
	value   string   // the by-value Go expression, when kind == abiValue
	pointer bool     // word references Go memory that must stay alive
	result  string   // expression returned on success (outputs)
	after   []string // statements after a successful call (outputs)
	zero    string   // value returned on failure (outputs)
}

func pointerDepth(p *Param) int { return len(p.Pointer) }

func isCountParam(p *Param) bool {
	name := strings.ToLower(p.Name)
	return p.Type == "UINT32" && (name == "count" || name == "length" || strings.HasSuffix(name, "count"))
}

func sizeIs(p *Param) string {
	if p.Direction == nil || !strings.HasPrefix(p.Direction.Retval, "size_is(") {
		return ""
	}
	return strings.TrimSuffix(strings.TrimPrefix(p.Direction.Retval, "size_is("), ")")
}

// classifyParams resolves every parameter of m into a callArg, pairing array
// pointers with their element counts.
func (m *InterfaceMethod) classifyParams() ([]*callArg, error) {
	l := m.decl.decl.library
	args := make([]*callArg, len(m.Params))
	for index, p := range m.Params {
		args[index] = &callArg{param: p, goName: goIdent(p.Name), output: p.IsOutputParam()}
	}
	byName := func(name string) *callArg {
		for _, a := range args {
			if a.param.Name == name {
				return a
			}
		}
		return nil
	}

	for index, a := range args {
		if a.kind != 0 || a.setup != nil || a.hidden || a.word != "" {
			continue // already handled as part of an array pair
		}
		p := a.param
		depth := pointerDepth(p)
		local := "_" + p.Name

		// Arrays: an element count paired with a pointer to the elements.
		var count *callArg
		if name := sizeIs(p); name != "" {
			count = byName(name)
			if count == nil {
				return nil, fmt.Errorf("%s: size_is(%s) names no parameter", p.Name, name)
			}
			wantDepth := 0
			if count.output {
				wantDepth = 1
			}
			if count.param.Type != "UINT32" || pointerDepth(count.param) != wantDepth {
				return nil, fmt.Errorf("%s: size_is(%s) count must be a UINT32 (or [out] UINT32*)", p.Name, name)
			}
		} else if index > 0 && isCountParam(args[index-1].param) && args[index-1].output == a.output {
			prev := args[index-1].param
			arrayDepth := 1
			if l.isInterface(p.Type) {
				arrayDepth = 2
			}
			if a.output {
				arrayDepth++
			}
			// Without size_is, pair only when the names say so: xCount with
			// x, or a bare count/length with an interface or string array
			// or an [out] array. A plain object pointer stays a pointer.
			prevName := strings.ToLower(prev.Name)
			named := prevName == strings.ToLower(p.Name)+"count"
			bare := prevName == "count" || prevName == "length"
			elementOK := l.isInterface(p.Type) || p.Type == "LPCWSTR" || p.Type == "LPWSTR" || a.output
			if depth == arrayDepth && (!a.output || pointerDepth(prev) == 1) && (named || (bare && elementOK)) {
				count = args[index-1]
			}
		}
		if count != nil {
			if count.hidden {
				return nil, fmt.Errorf("%s: count %s is already the length of another array", p.Name, count.param.Name)
			}
			if err := m.classifyArray(a, count, local); err != nil {
				return nil, err
			}
			continue
		}

		if !a.output {
			if err := classifyInput(l, a, depth, local); err != nil {
				return nil, err
			}
			continue
		}
		if err := classifyOutput(l, a, depth, local); err != nil {
			return nil, err
		}
	}

	return args, nil
}

func classifyInput(l *Library, a *callArg, depth int, local string) error {
	p := a.param
	switch depth {
	case 0:
		goType, kind, err := l.valueGoType(p.Type)
		if err != nil {
			return fmt.Errorf("%s: %w", p.Name, err)
		}
		a.goType, a.kind = goType, kind
		switch kind {
		case abiScalar:
			a.word = "uintptr(" + a.goName + ")"
		case abiBool:
			a.setup = []string{
				"var " + local + " int32",
				"if " + a.goName + " {",
				"\t" + local + " = 1",
				"}",
			}
			a.word = "uintptr(" + local + ")"
		case abiString:
			a.setup = []string{
				local + ", err__ := UTF16PtrFromString(" + a.goName + ")",
				"if err__ != nil {",
				"\treturn {{zeros}}err__",
				"}",
			}
			a.word = "uintptr(unsafe.Pointer(" + local + "))"
			a.pointer = true
		case abiDouble:
			a.value = a.goName
		case abiValue:
			if _, _, floats := l.layout(p.Type); floats && l.isStruct(p.Type) {
				// arm64 passes such a struct in floating-point registers,
				// which appendValueArg does not do.
				return fmt.Errorf("%s: by-value floating-point struct %s is not supported", p.Name, p.Type)
			}
			a.value = a.goName
		}
		return nil
	case 1:
		if p.Type == "LPCWSTR" || p.Type == "LPWSTR" || p.Type == "BOOL" {
			return fmt.Errorf("%s: unsupported [in] %s*", p.Name, p.Type)
		}
		if l.isInterface(p.Type) {
			a.goType = "*" + p.Type
		} else {
			goType, err := l.storageGoType(p.Type)
			if err != nil {
				return fmt.Errorf("%s: %w", p.Name, err)
			}
			a.goType = "*" + goType
		}
		a.kind = abiPointer
		a.word = "uintptr(unsafe.Pointer(" + a.goName + "))"
		a.pointer = true
		return nil
	}
	return fmt.Errorf("%s: unsupported [in] %s%s", p.Name, p.Type, p.Pointer)
}

func classifyOutput(l *Library, a *callArg, depth int, local string) error {
	p := a.param
	a.kind = abiPointer
	a.pointer = true
	switch {
	case depth == 2 && l.isInterface(p.Type):
		a.goType = "*" + p.Type
		a.setup = []string{"var " + a.goName + " *" + p.Type}
		a.word = "uintptr(unsafe.Pointer(&" + a.goName + "))"
		a.result = a.goName
	case depth == 1 && (p.Type == "LPWSTR" || p.Type == "LPCWSTR"):
		a.goType = "string"
		a.setup = []string{"var " + local + " *uint16"}
		a.word = "uintptr(unsafe.Pointer(&" + local + "))"
		a.after = []string{
			a.goName + " := UTF16PtrToString(" + local + ")",
			"CoTaskMemFree(unsafe.Pointer(" + local + "))",
		}
		a.result = a.goName
	case depth == 1 && p.Type == "BOOL":
		a.goType = "bool"
		a.setup = []string{"var " + local + " int32"}
		a.word = "uintptr(unsafe.Pointer(&" + local + "))"
		a.result = local + " != 0"
	case depth == 1 && !l.isInterface(p.Type):
		goType, err := l.storageGoType(p.Type)
		if err != nil {
			return fmt.Errorf("%s: %w", p.Name, err)
		}
		a.goType = goType
		a.setup = []string{"var " + a.goName + " " + goType}
		a.word = "uintptr(unsafe.Pointer(&" + a.goName + "))"
		a.result = a.goName
	case depth == 2 && !l.isInterface(p.Type) && p.Type != "LPWSTR" && p.Type != "LPCWSTR":
		// A pointer into memory the callee owns (e.g. SharedBuffer's
		// buffer); it is returned as is and must not be freed.
		goType, err := l.storageGoType(p.Type)
		if err != nil {
			return fmt.Errorf("%s: %w", p.Name, err)
		}
		a.goType = "*" + goType
		a.setup = []string{"var " + a.goName + " *" + goType}
		a.word = "uintptr(unsafe.Pointer(&" + a.goName + "))"
		a.result = a.goName
	default:
		return fmt.Errorf("%s: unsupported [out] %s%s", p.Name, p.Type, p.Pointer)
	}
	a.zero = zeroValue(a.goType, l, p.Type)
	return nil
}

// classifyArray handles a counted array: [in] T* with a count, which becomes
// a Go slice parameter, and [out] UINT32* count + [out] T** items, which
// becomes a Go slice result with the CoTaskMem allocations freed.
func (m *InterfaceMethod) classifyArray(a, count *callArg, local string) error {
	l := m.decl.decl.library
	p := a.param
	count.hidden = true
	count.kind = abiScalar
	elemIsInterface := l.isInterface(p.Type)
	elemIsString := p.Type == "LPCWSTR" || p.Type == "LPWSTR"

	if !a.output {
		if count.output {
			return fmt.Errorf("%s: [in] array with [out] count", p.Name)
		}
		count.word = "uintptr(len(" + a.goName + "))"
		a.kind = abiPointer
		a.pointer = true
		switch {
		case elemIsString && pointerDepth(p) == 1:
			a.goType = "[]string"
			a.setup = []string{
				local + " := make([]*uint16, len(" + a.goName + "))",
				"for k__, s__ := range " + a.goName + " {",
				"\tp__, err__ := UTF16PtrFromString(s__)",
				"\tif err__ != nil {",
				"\t\treturn {{zeros}}err__",
				"\t}",
				"\t" + local + "[k__] = p__",
				"}",
			}
			a.word = "uintptr(unsafe.Pointer(unsafe.SliceData(" + local + ")))"
		case elemIsInterface && pointerDepth(p) == 2:
			a.goType = "[]*" + p.Type
			a.word = "uintptr(unsafe.Pointer(unsafe.SliceData(" + a.goName + ")))"
		default:
			return fmt.Errorf("%s: unsupported [in] array of %s%s", p.Name, p.Type, p.Pointer)
		}
		return nil
	}

	if !count.output || pointerDepth(count.param) != 1 {
		return fmt.Errorf("%s: [out] array needs an [out] UINT32* count", p.Name)
	}
	countLocal := "_" + count.param.Name
	count.setup = []string{"var " + countLocal + " uint32"}
	count.word = "uintptr(unsafe.Pointer(&" + countLocal + "))"
	count.pointer = true
	a.kind = abiPointer
	a.pointer = true

	var elemStorage, convert string
	switch {
	case elemIsString && pointerDepth(p) == 2:
		a.goType, elemStorage = "[]string", "*uint16"
		convert = "UTF16PtrToString(item__)\n\tCoTaskMemFree(unsafe.Pointer(item__))"
	case elemIsInterface && pointerDepth(p) == 3:
		a.goType, elemStorage = "[]*"+p.Type, "*"+p.Type
		convert = "item__"
	case pointerDepth(p) == 2:
		goType, err := l.storageGoType(p.Type)
		if err != nil {
			return fmt.Errorf("%s: %w", p.Name, err)
		}
		a.goType, elemStorage = "[]"+goType, goType
		convert = "item__"
	default:
		return fmt.Errorf("%s: unsupported [out] array of %s%s", p.Name, p.Type, p.Pointer)
	}
	a.setup = []string{"var " + local + " *" + elemStorage}
	a.word = "uintptr(unsafe.Pointer(&" + local + "))"
	lines := []string{
		a.goName + " := make(" + a.goType + ", " + countLocal + ")",
		"if " + local + " != nil {",
		"\tfor k__, item__ := range unsafe.Slice(" + local + ", " + countLocal + ") {",
	}
	if strings.Contains(convert, "\n") {
		first, rest, _ := strings.Cut(convert, "\n")
		lines = append(lines, "\t\t"+a.goName+"[k__] = "+first, "\t"+rest)
	} else {
		lines = append(lines, "\t\t"+a.goName+"[k__] = "+convert)
	}
	lines = append(lines,
		"\t}",
		"\tCoTaskMemFree(unsafe.Pointer("+local+"))",
		"}",
	)
	a.after = lines
	a.result = a.goName
	a.zero = "nil"
	return nil
}

// generateBody emits the Go method for m. It is the single place that knows
// how arguments map onto call words.
func (m *InterfaceMethod) generateBody(receiver string) (string, error) {
	if m.ReturnType != "HRESULT" {
		return "", fmt.Errorf("method %s returns %s, not HRESULT", m.Name, m.ReturnType)
	}
	args, err := m.classifyParams()
	if err != nil {
		return "", fmt.Errorf("%s.%s: %w", receiver, m.ProcessedName, err)
	}

	var inputs, resultTypes, zeros, results []string
	hasDouble, needsBuilder := false, false
	for _, a := range args {
		switch {
		case a.hidden:
		case a.output:
			resultTypes = append(resultTypes, a.goType)
			zeros = append(zeros, a.zero)
			results = append(results, a.result)
		default:
			inputs = append(inputs, a.goName+" "+a.goType)
		}
		if a.kind == abiDouble {
			hasDouble, needsBuilder = true, true
		}
		if a.kind == abiValue {
			needsBuilder = true
		}
	}
	if err := m.checkArm64Limits(args); err != nil {
		return "", fmt.Errorf("%s.%s: %w", receiver, m.ProcessedName, err)
	}
	zeroPrefix := ""
	if len(zeros) > 0 {
		zeroPrefix = strings.Join(zeros, ", ") + ", "
	}
	resultTypes = append(resultTypes, "error")
	returns := strings.Join(resultTypes, ", ")
	if len(resultTypes) > 1 {
		returns = "(" + returns + ")"
	}

	var b strings.Builder
	line := func(indent int, s string) {
		b.WriteString(strings.Repeat("\t", indent))
		b.WriteString(strings.ReplaceAll(s, "{{zeros}}", zeroPrefix))
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "\nfunc (i *%s) %s(%s) %s {\n", receiver, m.ProcessedName, strings.Join(inputs, ", "), returns)
	for _, a := range args {
		for _, s := range a.setup {
			line(1, s)
		}
	}

	vtblEntry := "i.Vtbl." + m.ProcessedName
	switch {
	case needsBuilder:
		m.decl.addImport(`"runtime"`)
		line(1, "// By-value aggregates, doubles and 64-bit integers do not map one-to-one")
		line(1, "// onto call words on every architecture; comArgs lays them out.")
		line(1, "var args__ comArgs")
		line(1, "defer args__.release()")
		line(1, "args__.ptr(unsafe.Pointer(i))")
		for _, a := range args {
			switch {
			case a.kind == abiDouble:
				line(1, "args__.float("+a.value+")")
			case a.kind == abiValue:
				line(1, "args__.value(unsafe.Pointer(&"+a.value+"), unsafe.Sizeof("+a.value+"))")
			case a.pointer:
				line(1, "args__.ptr(unsafe.Pointer("+strings.TrimSuffix(strings.TrimPrefix(a.word, "uintptr(unsafe.Pointer("), "))")+"))")
			default:
				line(1, "args__.word("+a.word+")")
			}
		}
		if hasDouble {
			m.decl.addImport(doublecallImport)
			line(1, "hr__ := doublecall.CallFloats(uintptr("+vtblEntry+"), args__.words, args__.floatAt)")
		} else {
			line(1, "hr__, _, _ := "+vtblEntry+".Call(args__.words...)")
		}
		line(1, "runtime.KeepAlive(i)")
	default:
		line(1, "hr__, _, _ := "+vtblEntry+".Call(")
		line(2, "uintptr(unsafe.Pointer(i)),")
		for _, a := range args {
			line(2, a.word+",")
		}
		line(1, ")")
	}
	m.decl.addImport(`"syscall"`)
	line(1, "if int32(hr__) < 0 {")
	line(2, "return "+zeroPrefix+"syscall.Errno(uint32(hr__))")
	line(1, "}")
	for _, a := range args {
		for _, s := range a.after {
			line(1, s)
		}
	}
	line(1, "return "+strings.Join(append(results, "nil"), ", "))
	b.WriteString("}\n")
	return b.String(), nil
}

const doublecallImport = `"github.com/wailsapp/wails/v3/internal/webview2/pkg/doublecall"`

// callbackParam describes one argument of a handler's Invoke as seen by the
// native caller (raw) and by the Go implementation (Go).
type callbackParam struct {
	Name    string
	RawType string
	GoType  string
	Convert string // expression converting the raw argument for the Go impl
}

func (m *InterfaceMethod) callbackParams() ([]callbackParam, error) {
	l := m.decl.decl.library
	var result []callbackParam
	for _, p := range m.Params {
		name := goIdent(p.Name)
		if p.IsOutputParam() {
			return nil, fmt.Errorf("Invoke %s: [out] parameters are not supported", p.Name)
		}
		switch depth := pointerDepth(p); {
		case depth == 1 && l.isInterface(p.Type):
			result = append(result, callbackParam{name, "*" + p.Type, "*" + p.Type, name})
		case depth == 0 && (p.Type == "LPCWSTR" || p.Type == "LPWSTR"):
			result = append(result, callbackParam{name, "*uint16", "string", "UTF16PtrToString(" + name + ")"})
		case depth == 0 && p.Type == "BOOL":
			result = append(result, callbackParam{name, "int32", "bool", name + " != 0"})
		case depth == 0 && p.Type == "HRESULT":
			// Only the low 32 bits of the register are defined (AAPCS64
			// leaves the rest unspecified), so read it as 32 bits.
			result = append(result, callbackParam{name, "uint32", "uintptr", "uintptr(" + name + ")"})
		case depth == 0:
			goType, kind, err := l.valueGoType(p.Type)
			if err != nil || kind != abiScalar {
				return nil, fmt.Errorf("Invoke %s: unsupported callback type %s", p.Name, p.Type)
			}
			result = append(result, callbackParam{name, goType, goType, name})
		default:
			return nil, fmt.Errorf("Invoke %s: unsupported callback type %s%s", p.Name, p.Type, p.Pointer)
		}
	}
	return result, nil
}

// layout returns the C size and alignment of an IDL type held by value on
// a 64-bit target, and whether it is made only of floating-point members (a
// homogeneous floating-point aggregate when it is a struct).
func (l *Library) layout(idlType string) (size, align uintptr, floats bool) {
	switch idlType {
	case "RECT":
		return 16, 4, false
	case "POINT":
		return 8, 4, false
	case "EventRegistrationToken", "UINT64", "INT64":
		return 8, 8, false
	case "double":
		return 8, 8, true
	case "float":
		return 4, 4, true
	case "VARIANT":
		return 24, 8, false
	case "BYTE":
		return 1, 1, false
	case "LPWSTR", "LPCWSTR":
		return 8, 8, false
	}
	if handleTypes[idlType] {
		return 8, 8, false
	}
	if st := l.structs[idlType]; st != nil {
		size, align, floats = 0, 1, len(st.Fields) > 0
		for _, f := range st.Fields {
			fs, fa, ff := l.layout(f.Type)
			size = (size + fa - 1) &^ (fa - 1)
			size += fs
			align = max(align, fa)
			floats = floats && ff
		}
		size = (size + align - 1) &^ (align - 1)
		return size, align, floats
	}
	return 4, 4, false // 32-bit integers, BOOL, enums
}

func (l *Library) valueSize(idlType string) uintptr {
	size, _, _ := l.layout(idlType)
	return size
}

// checkArm64Limits rejects signatures that the arm64 call paths would
// marshal wrongly: doublecall's trampoline loads at most eight integer and
// four floating-point registers, and AAPCS64 moves a two-register aggregate
// entirely to the stack when only x7 is left, which SyscallN's word list
// cannot express. No WebView2 method comes close today; failing here keeps a
// future one from silently corrupting the call.
func (m *InterfaceMethod) checkArm64Limits(args []*callArg) error {
	l := m.decl.decl.library
	words, doubles := 1, 0 // the interface pointer
	for _, a := range args {
		switch {
		case a.kind == abiDouble:
			doubles++
		case a.kind == abiValue:
			size := l.valueSize(a.param.Type)
			n := 1
			if size > 8 && size <= 16 {
				n = 2
			}
			if n == 2 && words == 7 {
				return fmt.Errorf("arm64: 16-byte %s would straddle x7 and the stack", a.param.Name)
			}
			words += n
		default:
			words++
		}
	}
	if doubles > 4 {
		return fmt.Errorf("arm64: %d double arguments exceed doublecall's four", doubles)
	}
	if doubles > 0 && words > 8 {
		return fmt.Errorf("arm64: %d integer words exceed doublecall's eight", words)
	}
	return nil
}
