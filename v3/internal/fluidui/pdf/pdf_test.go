package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"os"
	"strings"
	"testing"
)

// buildTestPDF creates a valid one-page PDF with standard Helvetica text and a
// blue filled rectangle. The xref offsets are computed from the actual object
// bytes so the test exercises the production parser, not a fixture shortcut.
func buildTestPDF() []byte {
	content := "BT /F1 24 Tf 50 140 Td (Hello PDF) Tj ET\n0 0 1 rg 50 50 120 40 re f\n"
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 200] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(content), content),
	}
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects)+1)
	for i, obj := range objects {
		offsets[i+1] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", len(objects)+1)
	buf.WriteString("0000000000 65535 f \n")
	for i := 1; i <= len(objects); i++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return buf.Bytes()
}

func TestSyntheticPDFParsesAndRenders(t *testing.T) {
	doc, err := OpenBytes(buildTestPDF())
	if err != nil {
		t.Fatal(err)
	}
	if doc.PageCount() != 1 {
		t.Fatalf("page count = %d", doc.PageCount())
	}
	w, h, err := doc.PageSize(0)
	if err != nil || w != 300 || h != 200 {
		t.Fatalf("page size = %vx%v, %v", w, h, err)
	}
	img, err := doc.RenderPage(0, 72)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 300 || img.Bounds().Dy() != 200 {
		t.Fatalf("render size = %v", img.Bounds())
	}
	rgba, ok := img.(*image.RGBA)
	if !ok {
		t.Fatalf("render type = %T", img)
	}
	// The rectangle occupies PDF y=50..90, which maps to image y=110..150.
	if c := rgba.RGBAAt(100, 130); c.B < 200 || c.R > 40 || c.G > 40 {
		t.Fatalf("rectangle pixel = %v", c)
	}
	dark := 0
	for y := 0; y < img.Bounds().Dy(); y += 2 {
		for x := 0; x < img.Bounds().Dx(); x += 2 {
			if rgba.RGBAAt(x, y) != (color.RGBA{255, 255, 255, 255}) {
				dark++
			}
		}
	}
	if dark < 50 {
		t.Fatalf("rendered page is nearly blank (%d non-white samples)", dark)
	}
}

func TestRealPDFRenders(t *testing.T) {
	path := "../../v3/internal/setupwizard/assets/apple-sdk-license.pdf"
	if _, err := os.Stat(path); err != nil {
		t.Skipf("real PDF fixture unavailable: %v", err)
	}
	doc, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer doc.Close()
	if doc.PageCount() < 2 {
		t.Fatalf("page count = %d", doc.PageCount())
	}
	w, h, err := doc.PageSize(0)
	if err != nil || w <= 0 || h <= 0 {
		t.Fatalf("page size = %vx%v, %v", w, h, err)
	}
	img, err := doc.RenderPage(0, 72)
	if err != nil {
		t.Fatal(err)
	}
	rgba := img.(*image.RGBA)
	ink := 0
	for y := 0; y < rgba.Bounds().Dy(); y += 3 {
		for x := 0; x < rgba.Bounds().Dx(); x += 3 {
			if rgba.RGBAAt(x, y) != (color.RGBA{255, 255, 255, 255}) {
				ink++
			}
		}
	}
	if ink < 500 {
		t.Fatalf("real page rendered too little ink: %d", ink)
	}
}

func TestPDFRejectsNonPDFAndMissingFile(t *testing.T) {
	if _, err := OpenBytes([]byte("nope")); err == nil || !strings.Contains(err.Error(), "not a PDF") {
		t.Fatalf("non-PDF error = %v", err)
	}
	if _, err := Open("/does/not/exist.pdf"); err == nil {
		t.Fatal("missing file accepted")
	}
}
