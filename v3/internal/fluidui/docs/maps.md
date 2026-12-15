# Maps

FluidUI includes a module of OpenStreetMap-backed map primitives. One shared
implementation feeds two renderers:

- [`fluidui.NewMap`](../fluidui/map.go) / [`fluidui.NewMap`](../../../pkg/fluidui/map_widget.go) draws the
  scene natively through the FluidUI canvas. Tiles load asynchronously, pan and
  zoom are retained interactions, and city fly-to is animated.
- [`maps.HTML`](../../../pkg/fluidui/maps/html.go) serializes the same scene as a
  script-free HTML document. The optional
  [ASMR integration](../integrations/asmr/map.go) renders that document with the
  HTML renderer, including embedded tile data URLs and markers.

Renderer-neutral values and algorithms live in [`shared/maps`](../../../pkg/fluidui/maps), while presentation
stays with the host. The native painter, the HTML serializer and the software
renderer consume the same tile placements and marker points.

## Run the city example

The runnable example is a city explorer: type a name, choose from autocomplete,
press **Enter** and the map animates to the place.

```sh
cd fluidui
CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-maps
```

- Local autocomplete from the bundled city index is immediate.
- A live [Photon](https://photon.komoot.io/) search refines the list after a short
  debounce. Photon is built on OpenStreetMap data.
- `Enter`, a result click, the **Go** button or a quick pick commits the choice.
  `Map.FlyToPlace` frames the place's bounds when the provider supplies them and
  falls back to a kind-specific zoom otherwise.
- Start offline and deterministic with synthetic tiles:
  ```sh
  CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-maps -offline -city Tokyo
  ```
- Capture a bounded native frame (waits for visible tiles):
  ```sh
  CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-maps \
    -city Tokyo -capture ../captures/fluidui-map-tokyo.png
  ```
- Render the same city through ASMR's HTML renderer:
  ```sh
  cd integrations/asmr
  python3 prepare.py --asmr ../../../asmr
  CGO_ENABLED=0 go run ./cmd/map-html -city Tokyo -out tokyo.png -html tokyo.html
  ```

## Shared layer

`shared/maps` has no FluidUI, ASMR or Wails dependency.

| Concern | API |
| --- | --- |
| Geographic coordinates | `LatLng`, `NormalizeLng`, `Bounds` |
| Web Mercator | `ProjectWorld`, `UnprojectWorld`, `Project`, `Unproject`, `TileForLatLng`, `TileBounds` |
| Camera | `Camera`, `ScreenPoint`, `LocationAt`, `PanBy`, `SetZoomAt`, `FitBounds`, `ViewBounds` |
| Fly-to interpolation | `CameraTween`, `CameraForPlace` |
| Slippy tiles | `TileID`, `TileSource`, `OpenStreetMap`, `TileSource.URL` |
| Loading and caching | `TileLoader`, `TileProvider`, `OSMProvider`, `ImageTiles` |
| Scene building | `Scene`, `BuildScene`, `Marker`, `TilePlacement` |
| Geocoding | `Geocoder`, `PhotonGeocoder`, `CityIndex`, `BuiltinCities`, `MergePlaces` |
| Async search | `SearchSession` |
| Software renderer | `Render`, `EncodePNG` |
| HTML renderer | `HTML`, `HTMLOptions`, `DarkHTMLTheme`, `LightHTMLTheme` |

A camera is immutable; methods return copies. `Camera.Normalized` clamps the
center, zoom and viewport, so a zero value is safe. A scene chooses the tile
level with `floor(zoom)`, repeats the world at low zoom, wraps tiles across the
antimeridian, and reports placements in screen coordinates:

```go
camera := geomap.Camera{
    Center: geomap.LatLng{Lat: 48.8566, Lng: 2.3522},
    Zoom: 11, Width: 900, Height: 600,
    MinZoom: 1, MaxZoom: 18, TileSize: 256,
}
scene := geomap.BuildScene(camera, []geomap.Marker{
    {ID: "paris", Position: camera.Center, Label: "Paris", Kind: geomap.MarkerSelected},
}, geomap.OpenStreetMap())
for _, tile := range scene.Tiles {
    fmt.Println(tile.ID, tile.Rect, tile.URL)
}
```

`CameraTween.At(progress)` follows the shorter longitude path. Hosts apply their
own easing; the native widget uses the shared motion system's `EaseInOut`.

### Tiles, caching and policy

`TileLoader` is a bounded, deduplicating in-memory cache. `Request` starts a
background fetch; `Poll` or `Version` reports completed work for repaint
scheduling; `Fetch` is the synchronous path for static HTML. The OSM provider:

- identifies itself with a configurable `User-Agent` (default `FluidUIMaps/0.1`),
- limits each response to 8 MiB and 2048x2048 decoded pixels,
- keeps tiles in memory for the session and retries failures after a delay.

The native map warms one tile beyond each viewport edge, followed by the next
higher zoom level over that area. Visible tiles load first; warming waits until
they have images or a recorded error and uses at most two background slots.
The default native cache holds 384 tiles. A smaller host-provided cache limits
the warm set, with edge tiles prioritized over zoom children. Tile IDs are
deduplicated across wrapped worlds, latitude stays within the tile grid, and
warming stops at the source/camera maximum zoom. Static HTML exports still
request only their visible tiles.

Native tile and marker placements are translated from map-local coordinates
to the widget's bounds before painting. This keeps the bottom and right edges
covered when the map is placed below a header or beside a sidebar; the clip
rectangle alone does not translate the scene. See #417.

Applications must follow the
[OSM tile usage policy](https://operations.osmfoundation.org/policies/tiles/):
keep the attribution visible, cache tiles, identify the app, do not mirror or
bulk-download the service, and use your own tile server for heavy traffic.
OpenStreetMap data is © OpenStreetMap contributors under the
[ODbL](https://www.openstreetmap.org/copyright). The default map draws the
attribution inside the canvas and the HTML document includes it as a link.

### Geocoding

`PhotonGeocoder` parses Photon-compatible GeoJSON, including `extent` bounds and
country codes, and de-duplicates repeated OSM IDs. `CityIndex` is an
accent-insensitive local index over `BuiltinCities`: typing `sao paulo` matches
`São Paulo`, and `zurich` matches `Zürich`. `MergePlaces` combines instant local
matches with network results while preserving local order.

`SearchSession` runs the latest query, cancels stale requests, discards late
responses and exposes results through `Poll`. It does not debounce; the example
waits 240 ms after the last keystroke before calling it. Public Photon instances
have fair-use limits; production applications should self-host or license an
endpoint.

## Native map

```go
import (
    "github.com/wailsapp/wails/v3/pkg/fluidui"
    "github.com/wailsapp/wails/v3/pkg/fluidui"
    geomap "github.com/wailsapp/wails/v3/pkg/fluidui/maps"
)

m := fluidui.NewMap("map", fluidui.MapProps{
    Camera: geomap.Camera{Center: geomap.LatLng{Lat: 24, Lng: 8}, Zoom: 2.2},
    TileSource: geomap.OpenStreetMap(),
    OnViewportChange: func(camera geomap.Camera) {
        log.Printf("%s", camera)
    },
})
m.Element.Widget.Flex = &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}
if err := view.AddTree(m.Element); err != nil {
    return err
}
defer m.Close()

m.FlyToPlace(geomap.Place{
    ID: "tokyo", Name: "Tokyo", LatLng: geomap.LatLng{Lat: 35.6762, Lng: 139.6503}, Type: "city",
})
```

`MapProps` also accepts `TileProvider` (override HTTP for tests or offline use),
`TileLoader`, `Markers`, `Interaction`, `Style`, `HideControls`,
`HideAttribution`, `OnMarkerClick` and `FlyDuration`. The camera width and
height come from layout.

Controller methods: `Camera`, `State`, `Scene`, `SetCamera`, `CenterOn`,
`SetZoom`, `ZoomIn`, `ZoomOut`, `FlyToCamera`, `FlyToPlace`, `SetMarkers`,
`AddMarker`, `Markers`, `ClearMarkers`, `FitMarkers`, `Close`.

Interactions:

- drag to pan; wheel scroll zooms around the cursor; double-click zooms;
- the top-right controls zoom in, zoom out and fit markers;
- `+`/`=` and `-` zoom, arrow keys pan, `Home`/`0` fit, `Enter` centers the
  selected/visible marker, `Escape` cancels a fly-to;
- the canvas is an accessible group whose label includes the center, zoom and
  marker summary.

Tiles paint as they arrive; missing tiles show a placeholder and a bounded
status chip. A map with no network still pans, searches the local city index and
shows markers, which is what `-offline` exercises. Each `Map` owns its loader by
default; use `Close` before shutting down the host.

## HTML renderer

```go
scene := geomap.BuildScene(camera, markers, geomap.OpenStreetMap())
tiles := asmrui.FetchMapTiles(ctx, provider, scene) // helper in the ASMR integration
document, err := geomap.HTML(scene, geomap.HTMLOptions{
    Width: 1000, Height: 640,
    Theme: geomap.DarkHTMLTheme(),
    Tiles: tiles,
})
```

The document contains absolutely positioned tile images as PNG data URLs, CSS
markers and labels, and an attribution link. It uses only the CSS subset ASMR
implements; there is no JavaScript and no external image request. Missing tiles
become placeholder cells, so the output is deterministic. `Render` composes the
same scene into an `image.RGBA` for static exports and pixel tests; it draws no
text.

The optional ASMR package wraps this for the HTML host:

- `asmrui.MapHTML(scene, options) ([]byte, error)`
- `asmrui.MapDocument(scene, options) (*asmr.Document, error)`
- `asmrui.RenderMap(scene, options) (*asmr.Document, *image.RGBA, error)`
- `asmrui.SaveMapPNG(path, scene, options) error`
- `asmrui.FetchMapTiles(ctx, provider, scene) map[geomap.TileID]image.Image`

## Verification

```sh
cd fluidui
CGO_ENABLED=0 go test ../../pkg/fluidui/maps/ -count=1
CGO_ENABLED=0 go test . -run 'TestMap' -count=1
CGO_ENABLED=0 go test ./examples/fluidui-maps/ -count=1
cd integrations/asmr && CGO_ENABLED=0 go test -run 'TestMap' -count=1
```

The shared tests cover projection round-trips, antimeridian wrapping, camera
anchors and fitting, tween paths, tile loading/retry/eviction, Photon parsing,
local ranking, search sessions, HTML escaping/data URLs and software-render
pixels. The native tests cover mounting, layout, tile arrival, pointer pan,
cursor-anchored wheel zoom, keyboard input, fly-to and marker clicks. The example
test types `Tok`, verifies the Tokyo autocomplete and presses Enter. The ASMR
test paints embedded tiles and marker labels through the actual HTML renderer.

## Limits

- Raster OSM tiles only; vector styles and labels from a tile style engine are
  not implemented.
- No rotation, tilt, terrain shading, clustering, routing or distance/area
  measurement.
- The native page does not open the attribution URL; hosts can add a handler if
  they expose link activation.
- HTML maps are static. Interactive pan/zoom/search belongs to the native map or
  a host that supplies its own scripting.
- Place labels come from the geocoder; tile labels are baked into the raster.

## Integration provenance

[FluidUI #416](https://github.com/wailsapp/wails/issues/416) tracks the import
from completed DSH commits `9f7e6c804` and `bcd516a97`. The upstream import
includes the standalone easing module, renderer Clip/Stroke helpers and zoom
key mappings required by the map. Map color helpers retain the source behavior
without requiring the Flow widget. No ASMR engine or browser source changed.

The city explorer, standard FluidUI app and optional map HTML command build on
macOS. The native city explorer was launched with Sydney selected. DSH reported
focused tests, race checks and native/HTML captures; those test reports are
source evidence, and tests were not rerun for this import.
