package maps

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/png"
	"strconv"
	"strings"
)

// HTMLTheme is the appearance of the script-free HTML and software renderers.
type HTMLTheme struct {
	Background, Placeholder, PlaceholderBorder       color.NRGBA
	Marker, MarkerSelected, MarkerBorder, MarkerText color.NRGBA
	LabelBackground, LabelBorder                     color.NRGBA
	AttributionBackground, AttributionText           color.NRGBA
	Radius, FontSize                                 float64
	FontFamily                                       string
}

// DarkHTMLTheme is the FluidUI navy map palette.
func DarkHTMLTheme() HTMLTheme {
	return HTMLTheme{
		Background:            color.NRGBA{R: 27, G: 38, B: 62, A: 255},
		Placeholder:           color.NRGBA{R: 35, G: 48, B: 77, A: 255},
		PlaceholderBorder:     color.NRGBA{R: 52, G: 68, B: 102, A: 255},
		Marker:                color.NRGBA{R: 74, G: 93, B: 240, A: 255},
		MarkerSelected:        color.NRGBA{R: 255, G: 92, B: 138, A: 255},
		MarkerBorder:          color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		MarkerText:            color.NRGBA{R: 244, G: 246, B: 251, A: 255},
		LabelBackground:       color.NRGBA{R: 27, G: 38, B: 62, A: 235},
		LabelBorder:           color.NRGBA{R: 71, G: 93, B: 139, A: 255},
		AttributionBackground: color.NRGBA{R: 27, G: 38, B: 62, A: 210},
		AttributionText:       color.NRGBA{R: 216, G: 224, B: 240, A: 255},
		Radius:                14, FontSize: 12,
		FontFamily: "Manrope, Inter, sans-serif",
	}
}

// LightHTMLTheme is the FluidUI warm-cream map palette.
func LightHTMLTheme() HTMLTheme {
	return HTMLTheme{
		Background:            color.NRGBA{R: 243, G: 239, B: 232, A: 255},
		Placeholder:           color.NRGBA{R: 233, G: 226, B: 215, A: 255},
		PlaceholderBorder:     color.NRGBA{R: 217, G: 206, B: 190, A: 255},
		Marker:                color.NRGBA{R: 184, G: 134, B: 43, A: 255},
		MarkerSelected:        color.NRGBA{R: 213, G: 82, B: 103, A: 255},
		MarkerBorder:          color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		MarkerText:            color.NRGBA{R: 43, G: 39, B: 35, A: 255},
		LabelBackground:       color.NRGBA{R: 255, G: 253, B: 250, A: 240},
		LabelBorder:           color.NRGBA{R: 225, G: 216, B: 201, A: 255},
		AttributionBackground: color.NRGBA{R: 255, G: 253, B: 250, A: 225},
		AttributionText:       color.NRGBA{R: 90, G: 82, B: 70, A: 255},
		Radius:                14, FontSize: 12,
		FontFamily: "Manrope, Inter, sans-serif",
	}
}

// HTMLOptions configures the standalone HTML and software map renderers.
// Tiles may be nil; missing tiles become neutral placeholder cells, which keeps
// offline documents and tests deterministic.
type HTMLOptions struct {
	Width, Height   int
	Theme           HTMLTheme
	Title           string
	Tiles           map[TileID]image.Image
	HideAttribution bool
}

func (o HTMLOptions) normalized(scene Scene) HTMLOptions {
	if o.Width <= 0 {
		o.Width = int(scene.Camera.Width + .5)
	}
	if o.Width <= 0 {
		o.Width = 960
	}
	if o.Height <= 0 {
		o.Height = int(scene.Camera.Height + .5)
	}
	if o.Height <= 0 {
		o.Height = 600
	}
	if o.Theme.FontSize <= 0 {
		o.Theme = DarkHTMLTheme()
	}
	if o.Theme.FontFamily == "" {
		o.Theme.FontFamily = "sans-serif"
	}
	if strings.TrimSpace(o.Title) == "" {
		o.Title = "FluidUI map"
	}
	return o
}

// HTML serializes a rendered scene as a standalone, script-free HTML document.
// Tiles are embedded as data URLs so the document has no external image
// dependencies and can be painted by ASMR, a browser or a screenshot tool.
func HTML(scene Scene, options HTMLOptions) (string, error) {
	options = options.normalized(scene)
	theme := options.Theme
	title := html.EscapeString(options.Title)

	var builder strings.Builder
	builder.WriteString("<!doctype html>\n<html><head><meta charset=\"utf-8\"><title>")
	builder.WriteString(title)
	builder.WriteString("</title><style>")
	builder.WriteString(htmlMapCSS(theme))
	builder.WriteString("</style></head><body><div id=\"fluidui-map\" class=\"am-map\" data-fluidui-map=\"")
	builder.WriteString(strconv.Itoa(len(scene.Tiles)))
	builder.WriteString("\" data-fluidui-zoom=\"")
	builder.WriteString(cssFloat(scene.Camera.Zoom))
	builder.WriteString("\" style=\"width:")
	builder.WriteString(strconv.Itoa(options.Width))
	builder.WriteString("px;height:")
	builder.WriteString(strconv.Itoa(options.Height))
	builder.WriteString("px;background:")
	builder.WriteString(cssColor(theme.Background))
	builder.WriteString("\">")

	dataURLs := make(map[TileID]string, len(options.Tiles))
	for _, tile := range scene.Tiles {
		rect := Rect{
			X: tile.Rect.X, Y: tile.Rect.Y,
			// Half a pixel of overlap hides fractional-zoom seams.
			W: tile.Rect.W + .5, H: tile.Rect.H + .5,
		}
		img := options.Tiles[tile.ID]
		if img == nil {
			builder.WriteString("<div class=\"am-tile am-placeholder\" data-tile=\"")
			builder.WriteString(html.EscapeString(tile.ID.String()))
			builder.WriteString("\" style=\"")
			builder.WriteString(cssRect(rect))
			builder.WriteString("\"></div>")
			continue
		}
		dataURL, ok := dataURLs[tile.ID]
		if !ok {
			encoded, err := tileDataURL(img)
			if err != nil {
				return "", fmt.Errorf("encode map tile %s: %w", tile.ID, err)
			}
			dataURL = encoded
			dataURLs[tile.ID] = dataURL
		}
		builder.WriteString("<img class=\"am-tile\" data-tile=\"")
		builder.WriteString(html.EscapeString(tile.ID.String()))
		builder.WriteString("\" alt=\"\" draggable=\"false\" src=\"")
		builder.WriteString(dataURL)
		builder.WriteString("\" style=\"")
		builder.WriteString(cssRect(rect))
		builder.WriteString("\">")
	}

	for _, marker := range scene.Markers {
		if !marker.Visible {
			continue
		}
		pin := theme.Marker
		if marker.Marker.Kind == MarkerSelected {
			pin = theme.MarkerSelected
		}
		size := 18.0
		if marker.Marker.Kind == MarkerSelected {
			size = 22.0
		}
		x, y := marker.Point.X, marker.Point.Y
		builder.WriteString("<div id=\"map-marker-")
		builder.WriteString(html.EscapeString(marker.Marker.ID))
		builder.WriteString("\" class=\"am-marker\" data-marker=\"")
		builder.WriteString(html.EscapeString(marker.Marker.ID))
		builder.WriteString("\" style=\"left:")
		builder.WriteString(cssFloat(x - size/2))
		builder.WriteString("px;top:")
		builder.WriteString(cssFloat(y - size/2))
		builder.WriteString("px;width:")
		builder.WriteString(cssFloat(size))
		builder.WriteString("px;height:")
		builder.WriteString(cssFloat(size))
		builder.WriteString("px;background:")
		builder.WriteString(cssColor(pin))
		builder.WriteString("\"></div>")
		label := strings.TrimSpace(marker.Marker.DisplayLabel())
		if label != "" {
			builder.WriteString("<div id=\"map-marker-label-")
			builder.WriteString(html.EscapeString(marker.Marker.ID))
			builder.WriteString("\" class=\"am-marker-label\" style=\"left:")
			builder.WriteString(cssFloat(x + size/2 + 6))
			builder.WriteString("px;top:")
			builder.WriteString(cssFloat(y - 11))
			builder.WriteString("px;\">")
			builder.WriteString(html.EscapeString(label))
			builder.WriteString("</div>")
		}
	}

	if !options.HideAttribution && scene.Attribution != "" {
		builder.WriteString("<div id=\"map-attribution\" class=\"am-attribution\">")
		if scene.AttributionURL != "" {
			builder.WriteString("<a href=\"")
			builder.WriteString(html.EscapeString(scene.AttributionURL))
			builder.WriteString("\" rel=\"noopener\">")
			builder.WriteString(html.EscapeString(scene.Attribution))
			builder.WriteString("</a>")
		} else {
			builder.WriteString(html.EscapeString(scene.Attribution))
		}
		builder.WriteString("</div>")
	}

	builder.WriteString("</div></body></html>")
	return builder.String(), nil
}

func htmlMapCSS(theme HTMLTheme) string {
	return fmt.Sprintf(`html,body{margin:0;padding:0;background:%s;font-family:%s;font-size:%gpx}
.am-map{position:relative;overflow:hidden;box-sizing:border-box;border-radius:%gpx}
.am-tile{position:absolute;display:block;border:0;padding:0}
.am-placeholder{box-sizing:border-box;background:%s;border:1px solid %s}
.am-marker{position:absolute;border-radius:50%%;box-sizing:border-box;border:3px solid %s;box-shadow:0 2px 7px rgba(0,0,0,.35)}
.am-marker-label{position:absolute;padding:4px 8px;border-radius:7px;background:%s;border:1px solid %s;color:%s;font-size:%gpx;font-weight:600;line-height:15px;white-space:nowrap}
.am-attribution{position:absolute;right:8px;bottom:8px;padding:3px 7px;border-radius:6px;background:%s;color:%s;font-size:10px;line-height:14px}
.am-attribution a{color:%s;text-decoration:none}
`,
		cssColor(theme.Background), theme.FontFamily, theme.FontSize, theme.Radius,
		cssColor(theme.Placeholder), cssColor(theme.PlaceholderBorder), cssColor(theme.MarkerBorder),
		cssColor(theme.LabelBackground), cssColor(theme.LabelBorder), cssColor(theme.MarkerText), theme.FontSize-1,
		cssColor(theme.AttributionBackground), cssColor(theme.AttributionText), cssColor(theme.AttributionText))
}

func cssRect(rect Rect) string {
	return "left:" + cssFloat(rect.X) + "px;top:" + cssFloat(rect.Y) + "px;width:" +
		cssFloat(rect.W) + "px;height:" + cssFloat(rect.H) + "px"
}

func cssFloat(value float64) string {
	return strconv.FormatFloat(value, 'f', 2, 64)
}

func cssColor(value color.NRGBA) string {
	if value.A == 255 {
		return "rgb(" + strconv.Itoa(int(value.R)) + "," + strconv.Itoa(int(value.G)) + "," +
			strconv.Itoa(int(value.B)) + ")"
	}
	return "rgba(" + strconv.Itoa(int(value.R)) + "," + strconv.Itoa(int(value.G)) + "," +
		strconv.Itoa(int(value.B)) + "," + strconv.FormatFloat(float64(value.A)/255, 'f', 3, 64) + ")"
}

func tileDataURL(img image.Image) (string, error) {
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buffer.Bytes()), nil
}
