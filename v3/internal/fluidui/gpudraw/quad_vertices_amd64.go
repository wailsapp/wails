//go:build !purego

package gpudraw

import "github.com/wailsapp/wails/v3/internal/fluidui/gpu"

// SSE2 is available on every amd64 CPU. The kernel only writes four vertices;
// allocation, clipping and all pointer ownership stay in Go.
//
//go:noescape
func writeQuadVertices(out *[4]gpu.Vertex, destination, source *[4][2]float64, rgba *[4]float32, custom *[4]float64)

// Pack the filtered texture's local coordinates in the same pass, rather than
// overwriting the constant custom fields after packing all four vertices.
//
//go:noescape
func writeFilteredQuadVertices(out *[4]gpu.Vertex, destination, source *[4][2]float64, rgba *[4]float32, origin *[2]float64)
