package pdf

import "image"

// decodeJPX and decodeJBIG2 keep the image filter chain uniform; the actual
// codecs live in codecs_jpx.go and codecs_jbig2.go.
func decodeJPX(data []byte) image.Image { return decodeJPXData(data) }

func decodeJBIG2(data []byte, w, h int, parm *Object, p *parser) image.Image {
	return decodeJBIG2Data(data, w, h, parm, p)
}
