package fluidui

import (
	"math"

	geomap "github.com/wailsapp/wails/v3/pkg/fluidui/maps"
)

// preloadTiles warms a bounded neighbourhood only after visible requests have
// settled. Background loads use at most two slots, leaving room for navigation.
func (m *Map) preloadTiles(scene geomap.Scene, visible []geomap.TileID) {
	loader := m.options.Loader
	if len(visible) == 0 || loader.Ready(visible)+loader.Failed(visible) < len(visible) {
		return
	}
	limit := loader.Options().MaxTiles
	if len(visible) >= limit {
		return
	}
	ids := mapPreloadIDs(scene, m.options.Source, limit)
	parallel := min(2, max(0, loader.Options().Parallel-1))
	if loader.Options().Parallel == 1 {
		parallel = 1
	}
	for _, id := range ids {
		if loader.Loading() >= parallel {
			break
		}
		loader.Request(id)
	}
}

// mapPreloadIDs returns edge tiles first, then next-level children of visible
// tiles and finally children of the edge ring. The visible set counts against
// the cache budget so repeatedly warming a view cannot churn its own cache.
func mapPreloadIDs(scene geomap.Scene, source geomap.TileSource, limit int) []geomap.TileID {
	visible := scene.TileIDs()
	if len(visible) == 0 || len(visible) >= limit {
		return nil
	}
	seen := make(map[geomap.TileID]bool, limit)
	for _, id := range visible {
		seen[id] = true
	}
	var preload []geomap.TileID
	add := func(id geomap.TileID) {
		if id.Valid() && !seen[id] && len(seen) < limit {
			seen[id] = true
			preload = append(preload, id)
		}
	}
	z := visible[0].Z
	camera := scene.Camera
	margin := float64(source.Normalized().TileSize) * math.Exp2(camera.Zoom-float64(z))
	camera.Width += 2 * margin
	camera.Height += 2 * margin
	ring := geomap.BuildScene(camera, nil, source).TileIDs()
	for _, id := range ring {
		add(id)
	}
	if z+1 > source.Normalized().MaxZoom || float64(z+1) > math.Ceil(scene.Camera.MaxZoom) {
		return preload
	}
	for _, group := range [][]geomap.TileID{visible, ring} {
		for _, parent := range group {
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					add(geomap.TileID{Z: z + 1, X: parent.X*2 + x, Y: parent.Y*2 + y})
				}
			}
		}
	}
	return preload
}
