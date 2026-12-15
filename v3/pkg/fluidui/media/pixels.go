package media

// copyBGRA respects native row padding and reuses the destination allocation.
func copyBGRA(dst, src []byte, width, height, stride int) {
	for y := range height {
		d, s := dst[y*width*4:(y+1)*width*4], src[y*stride:y*stride+width*4]
		for x := 0; x < len(d); x += 4 {
			d[x], d[x+1], d[x+2], d[x+3] = s[x+2], s[x+1], s[x], s[x+3]
		}
	}
}

// GStreamer's RGBA format has straight alpha; the renderer consumes premultiplied pixels.
func premultiplyVideoRGBA(pixels []byte) {
	for i := 0; i+3 < len(pixels); i += 4 {
		a := uint32(pixels[i+3])
		if a == 255 {
			continue
		}
		pixels[i] = byte((uint32(pixels[i])*a + 127) / 255)
		pixels[i+1] = byte((uint32(pixels[i+1])*a + 127) / 255)
		pixels[i+2] = byte((uint32(pixels[i+2])*a + 127) / 255)
	}
}
