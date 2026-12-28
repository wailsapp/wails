package types

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"slices"
	"strings"
	"text/template"
)

type InterfaceDeclaration struct {
	Header    *InterfaceHeader
	Name      string
	BaseClass string
	Methods   []*InterfaceMethod

	// Derived by Process; excluded from the parsed model.
	decl         *Declaration
	InvokeMethod *InterfaceMethod `json:"-"`
	includes     []string
}

func (d *InterfaceDeclaration) Process(decl *Declaration) error {
	d.decl = decl

	// A forward-declared base is accepted so partial IDL (the fixtures) still
	// generates; a full SDK without the base's definition fails the compile
	// gate (TestCommittedBindingsCompile).
	if d.BaseClass != "IUnknown" && !decl.library.isInterface(d.BaseClass) {
		return fmt.Errorf("interface %s derives from undeclared %s", d.Name, d.BaseClass)
	}
	seen := map[string]bool{d.Name: true}
	for base := d.BaseClass; base != "IUnknown"; {
		if seen[base] {
			return fmt.Errorf("interface %s has cyclic inheritance through %s", d.Name, base)
		}
		seen[base] = true
		parent := decl.library.interfaces[base]
		if parent == nil {
			break
		}
		base = parent.BaseClass
	}
	for _, method := range d.Methods {
		err := method.Process(d)
		if err != nil {
			return err
		}
		if string(method.Name) == "Invoke" && d.InvokeMethod == nil {
			d.InvokeMethod = method
		}
	}
	d.addImport(`"unsafe"`)
	return nil
}

// IsHandler reports whether the interface is a Go-implemented callback: its
// only method is Invoke.
func (d *InterfaceDeclaration) IsHandler() bool {
	return len(d.Methods) == 1 && d.Methods[0] == d.InvokeMethod
}

// ParentVtbl is the vtable struct this interface's vtable extends. Embedding
// it keeps every inherited slot at its COM index (wailsapp/wails#6129).
func (d *InterfaceDeclaration) ParentVtbl() string {
	return d.BaseClass + "Vtbl"
}

// Root is the first interface of this one's inheritance chain below
// IUnknown: the type a caller already holds when it asks for a newer
// version, so QueryInterface helpers hang off it.
func (d *InterfaceDeclaration) Root() string {
	current := d
	for current.BaseClass != "IUnknown" {
		parent := current.decl.library.interfaces[current.BaseClass]
		if parent == nil {
			return current.Name
		}
		current = parent
	}
	return current.Name
}

func (d *InterfaceDeclaration) addImport(path string) {
	if !slices.Contains(d.includes, path) {
		d.includes = append(d.includes, path)
	}
}

func (d *InterfaceDeclaration) Generate(packageName string, w io.Writer) error {
	// Render the bodies first: they register the imports the header lists.
	var body bytes.Buffer
	if err := d.generateInvoke(&body); err != nil {
		return err
	}
	if err := d.generateInterfaceMethods(&body); err != nil {
		return err
	}
	if err := d.generateVtbl(packageName, w); err != nil {
		return err
	}
	_, err := body.WriteTo(w)
	return err
}

func (d *InterfaceDeclaration) generateVtbl(packageName string, w io.Writer) error {
	data := struct {
		PackageName     string
		Name            string
		Methods         []*InterfaceMethod
		HasInvokeMethod bool
		Includes        []string
		ParentVtbl      string
		Root            string
		Header          *InterfaceHeader
	}{
		PackageName:     packageName,
		Header:          d.Header,
		Name:            d.Name,
		Methods:         d.Methods,
		HasInvokeMethod: d.HasInvokeMethod(),
		Includes:        d.includes,
		ParentVtbl:      d.ParentVtbl(),
		Root:            d.Root(),
	}
	if data.Root == d.Name {
		data.Root = ""
	}
	mustTemplate("Interface Vtbl", "interfacevtbl.tmpl", &data, w)
	return nil
}

func (d *InterfaceDeclaration) GetBaseClass() string {
	if d.BaseClass == "IUnknown" {
		return ""
	}
	return d.BaseClass
}

func (d *InterfaceDeclaration) generateInvoke(w io.Writer) error {
	if d.InvokeMethod == nil {
		return nil
	}
	params, err := d.InvokeMethod.callbackParams()
	if err != nil {
		return fmt.Errorf("%s: %w", d.Name, err)
	}
	var raw, goParams, convert []string
	for _, p := range params {
		raw = append(raw, p.Name+" "+p.RawType)
		goParams = append(goParams, p.Name+" "+p.GoType)
		convert = append(convert, p.Convert)
	}
	data := struct {
		Name         string
		InvokeMethod *InterfaceMethod
		Declaration  *InterfaceDeclaration
		RawInputs    string
		GoInputs     string
		Arguments    string
	}{
		Declaration:  d,
		Name:         d.Name,
		InvokeMethod: d.InvokeMethod,
		RawInputs:    strings.Join(raw, ", "),
		GoInputs:     strings.Join(goParams, ", "),
		Arguments:    strings.Join(convert, ", "),
	}
	mustTemplate("Interface Invoke", "interfaceInvoke.tmpl", &data, w)
	return nil
}

func (d *InterfaceDeclaration) HasInvokeMethod() bool {
	return d.InvokeMethod != nil
}

func mustTemplate(templateName string, filename string, data interface{}, w io.Writer) {
	templateData, err := templates.ReadFile("templates/" + filename)
	if err != nil {
		log.Fatal(err)
	}
	tmpl, err := template.New(templateName).Parse(string(templateData))
	if err != nil {
		log.Fatal(err)
	}
	err = tmpl.Execute(w, data)
	if err != nil {
		log.Fatal(err)
	}
}

func (d *InterfaceDeclaration) generateInterfaceMethods(w io.Writer) error {
	if d.IsHandler() {
		return nil
	}
	for _, method := range d.Methods {
		body, err := method.generateBody(d.Name)
		if err != nil {
			return err
		}
		if _, err := io.WriteString(w, body); err != nil {
			return err
		}
	}
	return nil
}

type InterfaceMethod struct {
	Prop       *Prop
	ReturnType string
	Name       InterfaceMethodName
	Params     []*Param

	// Derived by Process; excluded from the parsed model.
	GoMethodName  string `json:"-"`
	ProcessedName string `json:"-"`
	decl          *InterfaceDeclaration
}

func (m *InterfaceMethod) Process(decl *InterfaceDeclaration) error {
	m.decl = decl
	// Generate Go Method name
	goMethodName := strings.TrimPrefix(decl.Name, "ICoreWebView2")
	goMethodName = strings.TrimSuffix(goMethodName, "Handler")
	goMethodName = strings.TrimSuffix(goMethodName, "Event")
	m.GoMethodName = goMethodName

	m.ProcessedName = string(m.Name)
	if m.Prop != nil {
		m.ProcessedName = string(*m.Prop) + m.ProcessedName
	}
	return nil
}

type InterfaceHeader struct {
	UUID *UUID
}

func (h *InterfaceHeader) AsString() string {
	uuid := *h.UUID
	return string(`"{` + uuid + `}"`)
}

type InterfaceMethodName string

func (m *InterfaceMethodName) Capture(values []string) error {
	if len(values) == 0 {
		return nil
	}
	result := values[0]
	if strings.HasPrefix(values[0], "add_") {
		result = "Add" + result[4:]
	}
	if strings.HasPrefix(values[0], "remove_") {
		result = "Remove" + result[7:]
	}
	*m = InterfaceMethodName(result)
	return nil
}

type Prop string

func (p *Prop) Capture(values []string) error {
	if len(values) == 0 {
		return nil
	}
	result := strings.Title(values[0][4:])
	*p = Prop(result)
	return nil
}
