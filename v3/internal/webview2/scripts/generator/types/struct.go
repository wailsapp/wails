package types

import (
	"fmt"
	"io"
	"log"
	"text/template"
)

type StructDeclaration struct {
	Name   string
	Fields []*StructField

	// private
	decl *Declaration
}

func (d *StructDeclaration) Process(decl *Declaration) error {
	d.decl = decl
	for _, f := range d.Fields {
		goType, err := decl.library.storageGoType(f.Type)
		if err != nil {
			return fmt.Errorf("struct %s field %s: %w", d.Name, f.Name, err)
		}
		f.GoType = goType
	}
	return nil
}

func (d *StructDeclaration) Generate(packageName string, w io.Writer) error {
	data := struct {
		PackageName string
		Name        string
		Fields      []*StructField
	}{
		PackageName: packageName,
		Name:        d.Name,
		Fields:      d.Fields,
	}
	templateData, err := templates.ReadFile("templates/struct.tmpl")
	if err != nil {
		return err
	}
	tmpl, err := template.New("Struct").Parse(string(templateData))
	if err != nil {
		log.Fatalln(err)
	}
	return tmpl.Execute(w, &data)
}

type StructField struct {
	Type string
	Name string

	// Derived by Process with the C layout (BOOL is int32); excluded from the
	// parsed model.
	GoType string `json:"-"`
}
