package gpudraw

import "github.com/wailsapp/wails/v3/internal/fluidui/gpu"

func writeQuadVerticesGo(out *[4]gpu.Vertex, destination, source *[4][2]float64, rgba *[4]float32, custom *[4]float64) {
	r, g, b, a := rgba[0], rgba[1], rgba[2], rgba[3]
	c0, c1, c2, c3 := float32(custom[0]), float32(custom[1]), float32(custom[2]), float32(custom[3])
	for i := range out {
		v := &out[i]
		v.DstX, v.DstY = float32(destination[i][0]), float32(destination[i][1])
		v.SrcX, v.SrcY = float32(source[i][0]), float32(source[i][1])
		v.ColorR, v.ColorG, v.ColorB, v.ColorA = r, g, b, a
		v.Custom0, v.Custom1, v.Custom2, v.Custom3 = c0, c1, c2, c3
	}
}

func writeFilteredQuadVerticesGo(out *[4]gpu.Vertex, destination, source *[4][2]float64, rgba *[4]float32, origin *[2]float64) {
	r, g, b, a := rgba[0], rgba[1], rgba[2], rgba[3]
	x, y := origin[0], origin[1]
	for i := range out {
		v := &out[i]
		v.DstX, v.DstY = float32(destination[i][0]), float32(destination[i][1])
		v.SrcX, v.SrcY = float32(source[i][0]), float32(source[i][1])
		v.ColorR, v.ColorG, v.ColorB, v.ColorA = r, g, b, a
		v.Custom0, v.Custom3 = 0, 0
		v.Custom1, v.Custom2 = float32(source[i][0]-x), float32(source[i][1]-y)
	}
}
