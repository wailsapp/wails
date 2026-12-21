package gallery

import (
	_ "embed"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// samplePDF is Visit Wales's brochure This is Wales, drawn by the PDF viewer, which parses and
// rasterises it in Go.
//
//go:embed sample.pdf
var samplePDF []byte

// SamplePDF returns the sample document, so other FluidUI packages can show it
// without keeping a second copy of the file.
func SamplePDF() []byte { return samplePDF }

func (d *Demo) pdfSection() fluidui.Element {
	var viewer fluidui.Element
	if pdf, err := fluidui.NewPDFViewerFromBytes("catalogue-pdf", samplePDF, fluidui.PDFViewerProps{Label: "Sample document", FitWidth: true}); err != nil {
		viewer = fluidui.NewText(err.Error(), fluidui.TextProps{Truncate: true}).ID("catalogue-pdf-error")
	} else {
		viewer = pdf.Element.WithWidth(fluidui.Percent(100)).WithHeight(fluidui.Px(540))
	}
	return section("pdf", "PDF viewer", "Pages, thumbnails and native zoom", 760, 640, viewer)
}
