package pdf

import (
	"bytes"
	"image"

	"github.com/wailsapp/wails/v3/internal/fluidui/pdf/jpx"
)

// decodeJPXData decodes JPEG 2000 codestream and JP2 container images through
// the in-repository jpx decoder.
func decodeJPXData(data []byte) image.Image {
	if len(data) == 0 {
		return nil
	}
	img, err := jpx.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return img
}
