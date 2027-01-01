package font

import (
	"bytes"
	"os"
	"testing"

	ot "github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
)

func TestDescribePreservesMemoryResource(t *testing.T) {
	data, err := os.ReadFile("../../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	original := bytes.Clone(data)
	loader, err := ot.NewLoader(ot.NewMemoryResource(data))
	if err != nil {
		t.Fatal(err)
	}
	first, _ := Describe(loader, nil)
	second, _ := Describe(loader, nil)
	if !bytes.Equal(data, original) || first != second {
		t.Fatalf("Describe mutated its font, first description %+v, second %+v", first, second)
	}
}
