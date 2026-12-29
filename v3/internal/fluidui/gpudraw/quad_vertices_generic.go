//go:build !amd64 || purego

package gpudraw

import "github.com/wailsapp/wails/v3/internal/fluidui/gpu"

func writeQuadVertices(out *[4]gpu.Vertex, destination, source *[4][2]float64, rgba *[4]float32, custom *[4]float64) {
	writeQuadVerticesGo(out, destination, source, rgba, custom)
}

func writeFilteredQuadVertices(out *[4]gpu.Vertex, destination, source *[4][2]float64, rgba *[4]float32, origin *[2]float64) {
	writeFilteredQuadVerticesGo(out, destination, source, rgba, origin)
}
