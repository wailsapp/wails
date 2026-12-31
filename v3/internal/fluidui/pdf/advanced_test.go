package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"testing"
)

func buildObjectsPDF(objects []string) []byte {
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

func renderTestPage(t *testing.T, doc *Document) *image.RGBA {
	t.Helper()
	img, err := doc.RenderPage(0, 72)
	if err != nil {
		t.Fatal(err)
	}
	return img.(*image.RGBA)
}

func TestPathClippingAndEvenOddFill(t *testing.T) {
	content := "0 0 1 rg 0 0 300 200 re f\n" +
		"q 0 0 150 200 re W n 1 0 0 rg 0 0 300 200 re f Q\n" +
		"0 1 0 rg 150 0 100 100 re 180 0 80 100 re f*\n"
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 200] /Resources << >> /Contents 4 0 R >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(content), content),
	}
	doc, err := OpenBytes(buildObjectsPDF(objects))
	if err != nil {
		t.Fatal(err)
	}
	rgba := renderTestPage(t, doc)
	if c := rgba.RGBAAt(20, 100); c.R < 200 || c.G > 40 || c.B > 40 {
		t.Fatalf("inside clip = %v, want red", c)
	}
	if c := rgba.RGBAAt(200, 100); c.B < 200 || c.R > 40 || c.G > 40 {
		t.Fatalf("outside clip = %v, want blue", c)
	}
	// The two green rectangles overlap from x=180..250. Even-odd leaves the
	// overlap unpainted, so the blue background remains visible there.
	if c := rgba.RGBAAt(200, 150); c.B < 150 {
		t.Fatalf("even-odd overlap = %v, want the blue background", c)
	}
	if c := rgba.RGBAAt(160, 150); c.G < 150 || c.R > 40 {
		t.Fatalf("even-odd first rectangle = %v, want green", c)
	}
}

func TestRotatedGlyphRun(t *testing.T) {
	content := "BT /F1 32 Tf 0 1 -1 0 100 40 Tm (Rotated) Tj ET\n"
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 200] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(content), content),
	}
	doc, err := OpenBytes(buildObjectsPDF(objects))
	if err != nil {
		t.Fatal(err)
	}
	rgba := renderTestPage(t, doc)
	dark := 0
	minX, maxX, minY, maxY := 300, 0, 200, 0
	for y := 0; y < 200; y++ {
		for x := 0; x < 300; x++ {
			if r, g, b, _ := rgba.At(x, y).RGBA(); r < 40000 && g < 40000 && b < 40000 {
				dark++
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if dark < 100 {
		t.Fatalf("rotated text produced %d dark pixels", dark)
	}
	// A 90-degree counter-clockwise text matrix paints above and to the left
	// of its origin; an upright run would paint to the right of x=100.
	if maxX > 110 {
		t.Fatalf("rotated run extends to x=%d, want <= 110", maxX)
	}
	if minY > 60 || maxY-minY < 50 {
		t.Fatalf("rotated run vertical extent = %d..%d", minY, maxY)
	}
}

func TestAxialAndRadialShading(t *testing.T) {
	for _, fixture := range []string{"axial-shading.pdf", "radial-shading.pdf", "mesh-shading.pdf", "freeform-mesh-shading.pdf", "coons-patch-shading.pdf", "tensor-patch-shading.pdf"} {
		t.Run(fixture, func(t *testing.T) {
			doc, err := Open("testdata/" + fixture)
			if err != nil {
				t.Fatal(err)
			}
			rgba := renderTestPage(t, doc)
			nonWhite := 0
			for y := 0; y < 200; y += 2 {
				for x := 0; x < 300; x += 2 {
					if c := rgba.RGBAAt(x, y); c.R != 255 || c.G != 255 || c.B != 255 {
						nonWhite++
					}
				}
			}
			if nonWhite < 5000 {
				t.Fatalf("shading painted only %d sampled pixels", nonWhite)
			}
		})
	}
	doc, err := Open("testdata/axial-shading.pdf")
	if err != nil {
		t.Fatal(err)
	}
	rgba := renderTestPage(t, doc)
	left := rgba.RGBAAt(5, 100)
	right := rgba.RGBAAt(295, 100)
	if left.B < 180 || right.R < 180 {
		t.Fatalf("axial endpoints left=%v right=%v", left, right)
	}
}

func TestCFFType1CFontRenders(t *testing.T) {
	doc, err := Open("testdata/cff-type1c.pdf")
	if err != nil {
		t.Fatal(err)
	}
	rgba := renderTestPage(t, doc)
	dark := 0
	for y := 30; y < 70; y++ {
		for x := 40; x < 260; x++ {
			if r, g, b, _ := rgba.At(x, y).RGBA(); r < 50000 && g < 50000 && b < 50000 {
				dark++
			}
		}
	}
	if dark < 100 {
		t.Fatalf("CFF text produced only %d dark pixels", dark)
	}
}

func TestEmbeddedImageFilters(t *testing.T) {
	for _, tc := range []struct {
		fixture string
		check   func(*image.RGBA) bool
	}{
		{"ccitt-image.pdf", func(img *image.RGBA) bool {
			dark := 0
			for y := 45; y < 100; y++ {
				for x := 50; x < 203; x++ {
					if c := img.RGBAAt(x, y); c.R < 128 {
						dark++
					}
				}
			}
			return dark > 100
		}},
		{"jpx-image.pdf", func(img *image.RGBA) bool {
			left, right := img.RGBAAt(70, 100), img.RGBAAt(230, 100)
			return left.R > 150 && left.B < 100 && right.B > 150 && right.R < 100
		}},
		{"jbig2-image.pdf", func(img *image.RGBA) bool {
			dark := 0
			for y := 20; y < 180; y += 2 {
				for x := 60; x < 240; x += 2 {
					if c := img.RGBAAt(x, y); c.R < 128 {
						dark++
					}
				}
			}
			return dark > 50
		}},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			doc, err := Open("testdata/" + tc.fixture)
			if err != nil {
				t.Fatal(err)
			}
			if !tc.check(renderTestPage(t, doc)) {
				t.Fatalf("%s did not render expected image content", tc.fixture)
			}
		})
	}
}

func TestShadingImageArtifact(t *testing.T) {
	// Keep one visual artifact in the test package's temp dir only when asked.
	if os.Getenv("PDF_ARTIFACT") == "" {
		t.Skip("set PDF_ARTIFACT=1 to write /tmp/pdf-shading.png")
	}
	doc, err := Open("testdata/axial-shading.pdf")
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Create("/tmp/pdf-shading.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, renderTestPage(t, doc)); err != nil {
		t.Fatal(err)
	}
}

func TestInlineImageRenders(t *testing.T) {
	doc, err := Open("testdata/inline-image.pdf")
	if err != nil {
		t.Fatal(err)
	}
	rgba := renderTestPage(t, doc)
	cases := []struct {
		x, y int
		want string
	}{
		{75, 75, "red"},
		{125, 75, "green"},
		{75, 125, "blue"},
		{125, 125, "white"},
	}
	for _, tc := range cases {
		c := rgba.RGBAAt(tc.x, tc.y)
		switch tc.want {
		case "red":
			if c.R < 180 || c.G > 80 || c.B > 80 {
				t.Fatalf("inline %s at %d,%d = %v", tc.want, tc.x, tc.y, c)
			}
		case "green":
			if c.G < 180 || c.R > 80 || c.B > 80 {
				t.Fatalf("inline %s at %d,%d = %v", tc.want, tc.x, tc.y, c)
			}
		case "blue":
			if c.B < 180 || c.R > 80 || c.G > 80 {
				t.Fatalf("inline %s at %d,%d = %v", tc.want, tc.x, tc.y, c)
			}
		case "white":
			if c.R < 180 || c.G < 180 || c.B < 180 {
				t.Fatalf("inline %s at %d,%d = %v", tc.want, tc.x, tc.y, c)
			}
		}
	}
}

func TestFillAndStrokePathOperators(t *testing.T) {
	content := "5 w 1 0 0 rg 0 0 1 RG 50 50 100 100 re B\n"
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 200] /Resources << >> /Contents 4 0 R >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(content), content),
	}
	doc, err := OpenBytes(buildObjectsPDF(objects))
	if err != nil {
		t.Fatal(err)
	}
	rgba := renderTestPage(t, doc)
	// PDF y=50..150 maps to image y=50..150. The interior is red and the
	// stroke is blue.
	center := rgba.RGBAAt(100, 100)
	if center.R < 200 || center.G > 40 || center.B > 40 {
		t.Fatalf("B fill = %v, want red", center)
	}
	edge := rgba.RGBAAt(50, 100)
	if edge.B < 150 || edge.R > 80 {
		t.Fatalf("B stroke = %v, want blue", edge)
	}
}
