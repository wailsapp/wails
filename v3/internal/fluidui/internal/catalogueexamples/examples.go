// Package catalogueexamples supplies composed examples without making the root
// widget package depend on its visual-family wrappers.
package catalogueexamples

import (
	_ "embed"
	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	geomap "github.com/wailsapp/wails/v3/pkg/fluidui/maps"
)

//go:embed sample.pdf
var samplePDF []byte

func Examples() []gallery.ComponentExample {
	return []gallery.ComponentExample{
		{ComponentInfo: gallery.ComponentInfo{ID: "map", Name: "Map"}, Build: mapExample},
		{ComponentInfo: gallery.ComponentInfo{ID: "pdf", Name: "PDF viewer"}, Build: PDF},
		{ComponentInfo: gallery.ComponentInfo{ID: "time-picker", Name: "Time picker"}, Build: timeExample},
	}
}
func mapExample() (fluidui.Element, func(), error) {
	m := fluidui.NewMap("catalogue-map", fluidui.MapProps{Camera: geomap.Camera{Center: geomap.LatLng{Lat: 51.5074, Lng: -0.1278}, Zoom: 4}, Markers: []geomap.Marker{{ID: "london", Label: "London", Position: geomap.LatLng{Lat: 51.5074, Lng: -0.1278}}}, Label: "World map"})
	return m.Element.WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(440)}).AtSource(), m.Close, nil
}
func PDF() (fluidui.Element, func(), error) {
	viewer, err := fluidui.NewPDFViewerFromBytes("catalogue-pdf", samplePDF, fluidui.PDFViewerProps{Label: "Sample document", FitWidth: true})
	if err != nil {
		return fluidui.Element{}, nil, err
	}
	return viewer.Element.WithWidth(fluidui.Percent(100)).WithHeight(fluidui.Px(540)).AtSource(), nil, nil
}
func timeExample() (fluidui.Element, func(), error) {
	return fluidui.NewTimePicker(fluidui.TimePickerProps{}).ID("catalogue-time").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(220), Height: fluidui.TextPx(32)}).AtSource(), nil, nil
}
