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
	// Reserve the final size so mounting the viewer never moves another section.
	// Defer even opening the document: construction starts a page render.
	slot := fluidui.FlexColumn().ID("catalogue-pdf-slot").WithWidth(fluidui.Percent(100)).WithHeight(fluidui.Px(540))
	slot.Widget.OnStepPending = func() bool { return d.UI.InView(slot.Widget.ID) }
	slot.Widget.OnStep = func(ui *fluidui.UI, w *fluidui.Widget) bool {
		if !ui.InView(w.ID) {
			return false
		}
		// Flush after Update finishes walking the widget tree. Keep the viewer
		// mounted thereafter so navigating away preserves its page and zoom.
		w.OnStep, w.OnStepPending = nil, nil
		ui.Post(func() {
			pdf, err := fluidui.NewPDFViewerFromBytes("catalogue-pdf", samplePDF, fluidui.PDFViewerProps{Label: "Sample document", FitWidth: true})
			if err == nil {
				err = ui.AddChildTree(w.ID, pdf.Element.WithWidth(fluidui.Percent(100)).WithHeight(fluidui.Percent(100)))
			}
			if err != nil {
				if addErr := ui.AddChildTree(w.ID, fluidui.NewText(err.Error(), fluidui.TextProps{Truncate: true}).ID("catalogue-pdf-error")); addErr != nil {
					d.status(addErr.Error())
				}
			}
		})
		return false
	}
	return section("pdf", "PDF viewer", "Pages, thumbnails and native zoom", 760, 640, slot)
}
