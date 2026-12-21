// Command fluidui-maps is a runnable city explorer built on the native FluidUI map
// widget. Type a city name; local cities appear immediately and a live Photon
// search refines the list. Press Enter (or Go) to animate to the choice.
//
// From fluidui/:
//
//	CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-maps
//	CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-maps -offline -city Tokyo
//
// The shared/maps package owns the projection, camera, tile cache, geocoders and
// HTML serialiser. This command is only the native host and application wiring.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	geomap "github.com/wailsapp/wails/v3/pkg/fluidui/maps"
)

const (
	windowWidth    = 1220
	windowHeight   = 800
	quickCities    = "Tokyo|Paris|New York|Cape Town|Sydney|Reykjavik"
	searchDebounce = 240 * time.Millisecond
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

type app struct {
	ui      *fluidui.UI
	mapView *fluidui.Map
	index   *geomap.CityIndex
	session *geomap.SearchSession

	options map[string]geomap.Place
	query   string
	place   geomap.Place
	offline bool

	debounceMu sync.Mutex
	debounce   *time.Timer
	closed     bool

	status      *fluidui.Widget
	infoName    *fluidui.Widget
	infoDetail  *fluidui.Widget
	infoCoords  *fluidui.Widget
	searchState *fluidui.Widget
}

type appOptions struct {
	TileProvider geomap.TileProvider
	Offline      bool
}

func newApp(options appOptions) (*app, error) {
	a := &app{ui: fluidui.NewUI(), index: geomap.NewCityIndex(geomap.BuiltinCities()), options: map[string]geomap.Place{}, offline: options.Offline}
	a.ui.SetSkin(borealis.Skin())
	provider := options.TileProvider
	if provider == nil {
		provider = geomap.NewOSMProvider(geomap.OpenStreetMap())
	}
	a.mapView = fluidui.NewMap("map", fluidui.MapProps{
		Camera: geomap.Camera{
			Center: geomap.LatLng{Lat: 24, Lng: 8}, Zoom: 2.2,
			MinZoom: 1, MaxZoom: 18, TileSize: 256,
		},
		TileSource:   geomap.OpenStreetMap(),
		TileProvider: provider,
		Label:        "World map",
		Description:  "Drag to pan, scroll to zoom, and use the city search to fly to a place.",
		OnViewportChange: func(camera geomap.Camera) {
			a.updateViewportInfo(camera)
		},
	})
	if !options.Offline {
		a.session = geomap.NewSearchSession(geomap.NewPhotonGeocoder(geomap.PhotonOptions{
			Language:  "en",
			UserAgent: "FluidUIMapsExample/0.1 (+https://github.com/wailsapp/wails)",
		}))
	}

	title := fluidui.NewText("FluidUI Atlas", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("title")
	subtitle := fluidui.Text("OpenStreetMap tiles, live city autocomplete and a shared native/HTML renderer.").ID("subtitle").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	headerCopy := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 3, Grow: 1, MinWidth: fluidui.Px(0)}, title, subtitle).ID("header-copy")
	mode := fluidui.Text("Live Photon search").ID("mode").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	if options.Offline {
		mode.Widget.Text = "Offline city index"
	}
	header := fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 12, NoShrink: true}, headerCopy, mode).ID("header")

	search := fluidui.NewCombobox(fluidui.ComboboxProps{
		Placeholder: "Type a city, e.g. Tokyo, Paris or Cape Town…",
		Options: fluidui.ComboboxOptions{
			Options:       a.featuredOptions(),
			AutoHighlight: true,
			ShowClear:     true,
			MaxHeight:     340,
		},
		OnQueryChange: func(query string) { a.queryChanged(query) },
		OnCommit: func(selection fluidui.ComboboxSelection) {
			if selection.Value != "" {
				a.commitSelection(selection.Value, selection.Text)
			}
		},
	}).ID("city-search")
	search.Widget.Flex = &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.Px(38), NoShrink: true}
	goButton := fluidui.Button("Go").ID("go").OnClick(a.goToFirstMatch)
	searchRow := fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 10, NoShrink: true}, search, goButton).ID("search-row")

	// The search field's popup is anchored, so it remains visible over the map.
	mapElement := a.mapView.Element
	mapElement.Widget.Parent = ""
	mapElement.Widget.Flex = &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}
	status := fluidui.Text("Pick a city to begin.").ID("status").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	a.status = status.Widget
	infoName := fluidui.NewText("World view", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("info-name")
	a.infoName = infoName.Widget
	infoDetail := fluidui.Text("Search for a city, then press Enter to fly there.").ID("info-detail").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	a.infoDetail = infoDetail.Widget
	infoCoords := fluidui.Text("No place selected").ID("info-coords").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	a.infoCoords = infoCoords.Widget
	searchState := fluidui.Text("Local city index ready.").ID("search-state").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	a.searchState = searchState.Widget

	details := fluidui.NewCard(fluidui.CardProps{
		Title:       "Selected place",
		Description: "The shared camera fit frames city bounds when available.",
	}, infoName, infoDetail, infoCoords, searchState).ID("details")

	quick := fluidui.NewCard(fluidui.CardProps{
		Title:       "Quick picks",
		Description: "Try a name, or jump straight to a well-known city.",
	}, quickPickRow(a)).ID("quick")

	about := fluidui.NewCard(fluidui.CardProps{
		Title:       "Shared map stack",
		Description: "One implementation, two renderers.",
	}, fluidui.NewText("Tiles © OpenStreetMap contributors (ODbL). The native canvas and the HTML serialiser both consume shared/maps.", fluidui.TextProps{Truncate: true}).ID("about-copy")).ID("about")

	sidebar := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(300), NoShrink: true}, details, quick, about).ID("sidebar")
	body := fluidui.NewFlex(fluidui.FlexStyle{Gap: 14, Grow: 1, MinHeight: fluidui.Px(0)}, mapElement, sidebar).ID("body")

	footer := fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 10, NoShrink: true},
		status,
		fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID("footer-space"),
		fluidui.Text("Enter commits · Esc closes · drag/scroll the map").ID("footer-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})).ID("footer")

	root := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Padding: fluidui.AllEdges(20), Gap: 12,
		Width: fluidui.Percent(100), Height: fluidui.Percent(100),
	}, header, searchRow, body, footer).ID("app")
	root.Widget.OnStep = a.monitor
	if err := a.ui.AddTree(root); err != nil {
		return nil, err
	}
	return a, nil
}

func quickPickRow(a *app) fluidui.Element {
	names := strings.Split(quickCities, "|")
	buttons := make([]fluidui.Element, 0, len(names))
	for _, name := range names {
		name := name
		id := "quick-" + strings.ToLower(strings.ReplaceAll(name, " ", "-"))
		buttons = append(buttons, fluidui.Button(name).ID(id).OnClick(func() {
			a.selectByName(name)
		}))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 6}, buttons...).ID("quick-row")
}

func (a *app) featuredOptions() []fluidui.ComboboxOption {
	names := strings.Split(quickCities, "|")
	options := make([]fluidui.ComboboxOption, 0, len(names))
	for _, name := range names {
		for _, place := range a.index.Places() {
			if place.Name == name {
				a.options[place.ID] = place
				options = append(options, fluidui.ComboboxOption{Value: place.ID, Text: place.DisplayLabel()})
				break
			}
		}
	}
	return options
}

func (a *app) queryChanged(query string) {
	a.query = strings.TrimSpace(query)
	local := a.index.Matches(a.query, 8)
	a.applySuggestions(local)
	if a.query == "" {
		a.applyOptions(a.featuredOptions())
		a.setSearchState("Local city index ready.")
		return
	}
	a.setSearchState(fmt.Sprintf("%d local match(es), searching…", len(local)))
	a.scheduleRemote(a.query)
}

func (a *app) scheduleRemote(query string) {
	if a.session == nil {
		return
	}
	a.debounceMu.Lock()
	defer a.debounceMu.Unlock()
	if a.closed {
		return
	}
	if a.debounce != nil {
		a.debounce.Stop()
	}
	a.debounce = time.AfterFunc(searchDebounce, func() {
		a.session.Query(query, 8)
	})
}

// monitor polls the live geocoder and merges its result with local matches. It
// runs on the UI goroutine, so updating the combobox is safe.
func (a *app) monitor(ui *fluidui.UI, w *fluidui.Widget) bool {
	if a.session == nil || a.closed {
		return false
	}
	state, ok := a.session.Poll()
	if !ok {
		return false
	}
	if strings.TrimSpace(state.Query) != a.query {
		return false
	}
	if state.Err != nil {
		a.setSearchState("Live search unavailable; showing local cities.")
		return true
	}
	merged := geomap.MergePlaces(a.index.Matches(a.query, 8), state.Results)
	a.applySuggestions(merged)
	a.setSearchState(fmt.Sprintf("%d result(s) · local + Photon", len(merged)))
	return true
}

func (a *app) applySuggestions(places []geomap.Place) {
	options := make([]fluidui.ComboboxOption, 0, len(places))
	for _, place := range places {
		a.options[place.ID] = place
		options = append(options, fluidui.ComboboxOption{Value: place.ID, Text: place.DisplayLabel()})
	}
	a.applyOptions(options)
}

func (a *app) applyOptions(options []fluidui.ComboboxOption) {
	if err := a.ui.SetComboboxOptions("city-search", options); err != nil {
		log.Printf("map search options: %v", err)
	}
}

func (a *app) setSearchState(text string) {
	if a.searchState != nil {
		a.searchState.Text = text
	}
}

func (a *app) commitSelection(value, text string) {
	place, ok := a.options[value]
	if !ok {
		place, ok = a.index.Lookup(value)
	}
	if !ok {
		a.setSearchState("Could not resolve " + text + ".")
		return
	}
	a.selectPlace(place)
}

func (a *app) selectByName(name string) {
	for _, place := range a.index.Places() {
		if strings.EqualFold(place.Name, name) {
			a.selectPlace(place)
			return
		}
	}
	a.setSearchState("No local city named " + name + ".")
}

func (a *app) goToFirstMatch() {
	if a.query == "" {
		a.selectByName("Tokyo")
		return
	}
	places := a.index.Matches(a.query, 8)
	if len(places) == 0 && a.session != nil {
		if state := a.session.State(); len(state.Results) > 0 {
			places = state.Results
		}
	}
	if len(places) == 0 {
		a.setSearchState("No city matched " + a.query + ".")
		return
	}
	a.selectPlace(places[0])
}

func (a *app) selectPlace(place geomap.Place) {
	a.place = place
	if a.status != nil {
		a.status.Text = "Flying to " + place.Name + "…"
	}
	a.mapView.FlyToPlace(place)
	_ = a.mapView.SetMarkers([]geomap.Marker{{
		ID:       "selection",
		Position: place.LatLng,
		Label:    place.Name,
		Kind:     geomap.MarkerSelected,
	}})
	if a.infoName != nil {
		a.infoName.Text = place.Name
	}
	if a.infoDetail != nil {
		a.infoDetail.Text = place.DisplayLabel()
	}
	if a.infoCoords != nil {
		a.infoCoords.Text = fmt.Sprintf("%.4f, %.4f · %s", place.LatLng.Lat, place.LatLng.Lng, place.Type)
	}
	a.setSearchState("Selected via " + selectedSource(place))
}

func selectedSource(place geomap.Place) string {
	if strings.HasPrefix(place.ID, "osm:") {
		return "OpenStreetMap / Photon"
	}
	return "local city index"
}

func (a *app) updateViewportInfo(camera geomap.Camera) {
	if a.status == nil {
		return
	}
	a.status.Text = fmt.Sprintf("%.4f, %.4f · zoom %.2f", camera.Center.Lat, camera.Center.Lng, camera.Zoom)
}

func (a *app) close() {
	a.debounceMu.Lock()
	a.closed = true
	if a.debounce != nil {
		a.debounce.Stop()
	}
	a.debounceMu.Unlock()
	if a.session != nil {
		a.session.Close()
	}
	a.mapView.Close()
}

func run() error {
	dark := flag.Bool("dark", true, "start with the FluidUI dark theme")
	offline := flag.Bool("offline", false, "use synthetic map tiles and the local city index only")
	city := flag.String("city", "", "start framed on a built-in city (for example Tokyo)")
	search := flag.String("search", "", "prefill the city search and open its suggestions")
	capture := flag.String("capture", "", "write one GPU-rendered PNG and exit")
	frames := flag.Int("frames", 0, "exit after a bounded number of updates")
	scaleFlag := flag.Float64("scale", 0, "physical pixels per logical pixel; zero follows the monitor")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flag.Args())
	}
	if *frames < 0 {
		return fmt.Errorf("frames must not be negative")
	}
	if *capture != "" && *frames == 0 {
		*frames = 300
	}

	options := appOptions{Offline: *offline}
	if *offline {
		options.TileProvider = geomap.TileProviderFunc(func(_ context.Context, id geomap.TileID) (image.Image, error) {
			return syntheticTile(id), nil
		})
	}
	a, err := newApp(options)
	if err != nil {
		return err
	}
	defer a.close()

	theme := borealis.Light()
	if *dark {
		theme = borealis.Dark()
	}
	scale := *scaleFlag
	if scale <= 0 {
		scale = stage.DefaultRenderScale()
	}
	width, height := int(math.Ceil(float64(windowWidth)*scale)), int(math.Ceil(float64(windowHeight)*scale))
	backend, err := gpudraw.NewWithOptions(width, height, scale, gpudraw.Options{FontData: assets.Manrope, SystemFonts: true})
	if err != nil {
		return err
	}
	defer backend.Close()
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, width, height, scale, theme, backend)
	if err != nil {
		return err
	}
	renderer.Font = "Manrope"
	a.ui.MeasureWidget = renderer.MeasureWidget
	game := &stage.Stage{
		UI:         a.ui,
		Renderer:   renderer,
		Width:      windowWidth,
		Height:     windowHeight,
		OnDemand:   true,
		FrameLimit: *frames,
		GPUFrame:   func() *gpu.Image { return backend.Image() },
	}
	defer game.Close()
	if err := a.ui.Layout(fluidui.Rect{W: windowWidth, H: windowHeight}); err != nil {
		return err
	}
	if *city != "" {
		// Layout supplies the viewport width used by the shared camera fit.
		a.selectByName(*city)
	}
	if *search != "" {
		if err := a.ui.SetComboboxQuery("city-search", *search); err != nil {
			return err
		}
		if err := a.ui.OpenCombobox("city-search"); err != nil {
			return err
		}
		a.ui.FocusWidget("city-search::input")
	}

	var captureErr error
	captured := false
	if *capture != "" {
		game.FrameObserver = func(metrics stage.FrameMetrics) {
			if captured || metrics.Draw < 20 {
				return
			}
			// Let every visible OSM tile arrive before a static capture; keep a
			// bounded fallback for an offline or blocked network.
			state := a.mapView.State()
			if state.ReadyTiles < state.VisibleTiles && metrics.Draw < 240 {
				return
			}
			captured = true
			captureErr = saveFrame(backend.Image(), *capture)
		}
	}

	gpu.SetWindowSize(windowWidth, windowHeight)
	gpu.SetWindowSizeLimits(980, 700, 1920, 1200)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	stage.SyncToDisplay()
	gpu.SetWindowTitle("FluidUI Atlas · OpenStreetMap")
	if *frames > 0 {
		gpu.SetRunnableOnUnfocused(true)
	}
	runErr := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{
		GraphicsLibrary: graphicsLibrary(),
		InitUnfocused:   *capture != "",
	})
	if runErr == nil && game.DrawCount == 0 {
		runErr = errors.New("the map app ended without drawing a frame")
	}
	if runErr == nil && backend.Stats().DrawCalls == 0 {
		runErr = errors.New("the map app ended without GPU draw submissions")
	}
	if *capture != "" && !captured {
		captureErr = errors.New("no map frame was available for capture")
	}
	return errors.Join(runErr, captureErr)
}

// syntheticTile renders a deterministic offline tile so the map remains useful
// without network access and tests never need the OSM tile service.
func syntheticTile(id geomap.TileID) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 256, 256))
	base := color.NRGBA{R: 32, G: 47, B: 73, A: 255}
	if (id.X+id.Y)%2 == 0 {
		base = color.NRGBA{R: 37, G: 54, B: 82, A: 255}
	}
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			img.Set(x, y, base)
		}
	}
	grid := color.NRGBA{R: 64, G: 82, B: 116, A: 255}
	for i := 0; i < 256; i += 64 {
		for y := 0; y < 256; y++ {
			img.Set(i, y, grid)
		}
		for x := 0; x < 256; x++ {
			img.Set(x, i, grid)
		}
	}
	return img
}

func graphicsLibrary() gpu.GraphicsLibrary {
	switch runtime.GOOS {
	case "darwin":
		return gpu.GraphicsLibraryMetal
	case "windows":
		return gpu.GraphicsLibraryDirectX
	default:
		return gpu.GraphicsLibraryOpenGL
	}
}

func saveFrame(frame *gpu.Image, path string) error {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	pixels := image.NewRGBA(frame.Bounds())
	frame.ReadPixels(pixels.Pix)
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(file, pixels); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
