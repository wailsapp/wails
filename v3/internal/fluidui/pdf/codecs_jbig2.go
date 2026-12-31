package pdf

import (
	"bytes"
	"image"

	jbig2 "github.com/wailsapp/wails/v3/internal/fluidui/pdf/jbig2"
)

// decodeJBIG2Data decodes the headerless JBIG2 segment stream used by the PDF
// JBIG2Decode filter. The optional /JBIG2Globals stream supplies shared symbol
// dictionaries and must be concatenated logically by the decoder.
func decodeJBIG2Data(data []byte, w, h int, parm *Object, p *parser) image.Image {
	if len(data) == 0 {
		return nil
	}
	var globals []byte
	if parm != nil && parm.kind == objDict {
		if g := p.resolve(parm.dict["JBIG2Globals"]); g != nil && g.kind == objStream {
			if b, err := p.streamData(g); err == nil {
				globals = b
			}
		}
	}
	dec, err := jbig2.NewDecoderEmbedded(bytes.NewReader(data), globals)
	if err != nil {
		// Some producers include a full JBIG2 file header despite the PDF
		// convention. Accept that shape too.
		if full, fullErr := jbig2.NewDecoderWithGlobals(bytes.NewReader(data), globals); fullErr == nil {
			dec = full
		} else {
			return nil
		}
	}
	img, err := dec.Decode()
	if err != nil {
		return nil
	}
	return img
}
