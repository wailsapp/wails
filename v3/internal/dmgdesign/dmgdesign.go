// Package dmgdesign is how a macOS disk image's window looks: its size, where the app
// and the Applications folder sit in it, and what is behind them. Constructor's
// designer writes a design to a file, and packaging reads it as the disk image's
// template, so the two agree here on every number. It imports nothing but the standard
// library: Constructor links it.
//
// Finder measures an icon's position from the top left of the window's content, which
// starts under the title bar, to the icon's centre. A design keeps positions that way,
// and they go to Finder as they are. The window's height includes the title bar, so
// the content is TitleBar shorter than the window: that is the one place the bar is
// allowed for, and the designer draws the same.
package dmgdesign

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	// File is where a project keeps its design, and what its manifest names as the disk
	// image's template.
	File = "build/darwin/dmg.json"
	// Picture is where a picture someone chose for the background is kept.
	Picture = "build/darwin/dmg-background.png"
	// GradientPicture is the picture a gradient is drawn into. It is made from the
	// design, so it is never the picture someone chose.
	GradientPicture = "build/darwin/dmg-gradient.png"

	// TitleBar is the height of a Finder window's title bar.
	TitleBar = 28

	DefaultWidth    = 540
	DefaultHeight   = 380
	DefaultIconSize = 96
	DefaultTextSize = 12
	DefaultColor    = "#ffffff"

	MinWindow   = 200
	MaxWindow   = 4000
	MinIconSize = 32
	MaxIconSize = 256
	MinTextSize = 10
	MaxTextSize = 16

	// labelGap is between an icon and its name, as Finder leaves it.
	labelGap = 4
)

// The kinds of background.
const (
	Solid    = "solid"
	Gradient = "gradient"
	Image    = "image"
)

// The ways a gradient can run, from its first colour to its second.
const (
	Down      = "top-to-bottom"
	Across    = "left-to-right"
	DownRight = "top-left-to-bottom-right"
	DownLeft  = "top-right-to-bottom-left"
)

// Point is an icon's centre, from the top left of the window's content.
type Point struct{ X, Y int }

// Look is the background as the designer edits it. Packaging does not read it.
type Look struct {
	Type      string `json:"type"`
	Color     string `json:"color,omitempty"`
	From      string `json:"from,omitempty"`
	To        string `json:"to,omitempty"`
	Direction string `json:"direction,omitempty"`
	Image     string `json:"image,omitempty"`
}

// Design is a disk image's window.
type Design struct {
	WindowWidth, WindowHeight int
	IconSize, TextSize        int
	App, Applications         Point
	// Background is a picture in the project, for an image or a gradient. A solid
	// colour has none, and BackgroundColor instead.
	Background      string
	BackgroundColor string
	Look            Look
	// Other is what else the file says, such as the volume's icon, kept as it is.
	Other map[string]json.RawMessage
}

// DefaultPositions is where the two icons go in a window nobody has arranged: a row
// a little above the middle of the content, which leaves room for the names.
func DefaultPositions(width, height int) (app, applications Point) {
	y := height/2 - 26
	if y < 0 {
		y = height / 2
	}
	return Point{width * 28 / 100, y}, Point{width * 72 / 100, y}
}

// Default is the window a disk image has without a design.
func Default() Design {
	d := Design{WindowWidth: DefaultWidth, WindowHeight: DefaultHeight, IconSize: DefaultIconSize, TextSize: DefaultTextSize, BackgroundColor: DefaultColor}
	d.App, d.Applications = DefaultPositions(d.WindowWidth, d.WindowHeight)
	d.Look = Look{Type: Solid, Color: DefaultColor, From: "#f8fafc", To: "#cbd5e1", Direction: Down}
	return d
}

// ContentHeight is the height of what is under the title bar.
func (d Design) ContentHeight() int { return max(1, d.WindowHeight-TitleBar) }

// LabelHeight is the room an icon's name takes under it.
func (d Design) LabelHeight() int { return labelGap + d.TextSize + d.TextSize/2 }

// Clamp keeps an icon, and its name, inside the window.
func (d Design) Clamp(p Point) Point {
	half := d.IconSize / 2
	return Point{within(p.X, half, d.WindowWidth-half), within(p.Y, half, d.ContentHeight()-half-d.LabelHeight())}
}

// within keeps a value between two others, or halfway when there is no room between.
func within(value, least, most int) int {
	if most < least {
		return (least + most) / 2
	}
	return min(max(value, least), most)
}

// Normalize brings every number into what Finder and the designer can show.
func (d Design) Normalize() Design {
	d.WindowWidth = within(d.WindowWidth, MinWindow, MaxWindow)
	d.WindowHeight = within(d.WindowHeight, MinWindow, MaxWindow)
	d.IconSize = within(d.IconSize, MinIconSize, MaxIconSize)
	d.TextSize = within(d.TextSize, MinTextSize, MaxTextSize)
	d.App, d.Applications = d.Clamp(d.App), d.Clamp(d.Applications)
	switch d.Look.Type {
	case Gradient, Image:
	default:
		d.Look.Type = Solid
	}
	switch d.Look.Direction {
	case Down, Across, DownRight, DownLeft:
	default:
		d.Look.Direction = Down
	}
	fallback := Default().Look
	d.Look.Color = validColor(d.Look.Color, fallback.Color)
	d.Look.From = validColor(d.Look.From, fallback.From)
	d.Look.To = validColor(d.Look.To, fallback.To)
	return d
}

func validColor(value, fallback string) string {
	if c, err := ParseColor(value); err == nil {
		return FormatColor(c)
	}
	return fallback
}

// Snap moves a dragged icon onto the middle of the window, or into line with the other
// icon, when it is within reach of one. It says which lines it took, for drawing them.
func (d Design) Snap(p, other Point, reach int) (snapped Point, vertical, horizontal bool) {
	near := func(value int, targets ...int) (int, bool) {
		best, found := value, false
		for _, target := range targets {
			if distance := abs(value - target); distance <= reach && (!found || distance < abs(value-best)) {
				best, found = target, true
			}
		}
		return best, found
	}
	p.X, vertical = near(p.X, d.WindowWidth/2, other.X)
	p.Y, horizontal = near(p.Y, d.ContentHeight()/2, other.Y)
	return p, vertical, horizontal
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

// ParseColor reads #rrggbb, or #rgb.
func ParseColor(text string) (color.NRGBA, error) {
	hex := strings.TrimPrefix(strings.TrimSpace(text), "#")
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) != 6 {
		return color.NRGBA{}, fmt.Errorf("%q is not a colour like #1a2b3c", text)
	}
	value, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return color.NRGBA{}, fmt.Errorf("%q is not a colour like #1a2b3c", text)
	}
	return color.NRGBA{uint8(value >> 16), uint8(value >> 8), uint8(value), 255}, nil
}

// FormatColor writes a colour as #rrggbb.
func FormatColor(c color.NRGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// GradientImage draws a gradient for a window: the content's size across, and the
// window's down. The gradient ends at the foot of the content, and its last colour
// goes on below, so that a title bar shorter than TitleBar shows no gap.
func (d Design) GradientImage() *image.RGBA {
	from, _ := ParseColor(d.Look.From)
	to, _ := ParseColor(d.Look.To)
	width, height, content := d.WindowWidth, d.WindowHeight, d.ContentHeight()
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	along := func(position, length int) float64 {
		if length <= 1 {
			return 0
		}
		return min(1, float64(position)/float64(length-1))
	}
	mix := func(a, b uint8, t float64) uint8 { return uint8(float64(a)*(1-t) + float64(b)*t + 0.5) }
	for y := range height {
		for x := range width {
			var t float64
			switch d.Look.Direction {
			case Across:
				t = along(x, width)
			case DownRight:
				t = (along(x, width) + along(y, content)) / 2
			case DownLeft:
				t = (along(width-1-x, width) + along(y, content)) / 2
			default:
				t = along(y, content)
			}
			picture.SetRGBA(x, y, color.RGBA{mix(from.R, to.R, t), mix(from.G, to.G, t), mix(from.B, to.B, t), 255})
		}
	}
	return picture
}

// Load reads a design. What the file leaves out is as Default has it, with the icons
// where a window of its size has them.
func Load(path string) (Design, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Design{}, err
	}
	return Parse(data)
}

// Parse is Load for a file already read.
func Parse(data []byte) (Design, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return Design{}, err
	}
	d := Default()
	number := func(key string, target *int) (bool, error) {
		value, ok := raw[key]
		if !ok {
			return false, nil
		}
		delete(raw, key)
		var parsed float64
		if err := json.Unmarshal(value, &parsed); err != nil {
			return false, fmt.Errorf("%s: %s is not a number", key, value)
		}
		*target = int(parsed)
		return true, nil
	}
	text := func(key string, target *string) error {
		value, ok := raw[key]
		if !ok {
			return nil
		}
		delete(raw, key)
		if err := json.Unmarshal(value, target); err != nil {
			return fmt.Errorf("%s: %s is not text", key, value)
		}
		return nil
	}
	for _, field := range []struct {
		key    string
		target *int
	}{{"window_width", &d.WindowWidth}, {"window_height", &d.WindowHeight}, {"icon_size", &d.IconSize}, {"text_size", &d.TextSize}} {
		if _, err := number(field.key, field.target); err != nil {
			return Design{}, err
		}
	}
	app, applications := DefaultPositions(d.WindowWidth, d.WindowHeight)
	for _, field := range []struct {
		key    string
		target *int
	}{{"app_x", &app.X}, {"app_y", &app.Y}, {"applications_x", &applications.X}, {"applications_y", &applications.Y}} {
		if _, err := number(field.key, field.target); err != nil {
			return Design{}, err
		}
	}
	d.App, d.Applications = app, applications
	d.BackgroundColor = ""
	if err := text("background", &d.Background); err != nil {
		return Design{}, err
	}
	if err := text("background_color", &d.BackgroundColor); err != nil {
		return Design{}, err
	}
	if value, ok := raw["design"]; ok {
		delete(raw, "design")
		var kept struct {
			Background Look `json:"background"`
		}
		if err := json.Unmarshal(value, &kept); err != nil {
			return Design{}, fmt.Errorf("design: %w", err)
		}
		d.Look = kept.Background
	} else {
		// A file someone wrote by hand says what it shows, and not how it was made.
		switch {
		case d.Background != "":
			d.Look.Type, d.Look.Image = Image, d.Background
		case d.BackgroundColor != "":
			d.Look.Color = d.BackgroundColor
		}
	}
	if len(raw) > 0 {
		d.Other = raw
	}
	return d.Normalize(), nil
}

// Settle makes what packaging reads follow the look: the picture for an image or a
// gradient, and the colour otherwise.
func (d Design) Settle() Design {
	d = d.Normalize()
	d.Background, d.BackgroundColor = "", ""
	switch d.Look.Type {
	case Gradient:
		d.Background = GradientPicture
	case Image:
		d.Background = d.Look.Image
	}
	if d.Background == "" {
		d.BackgroundColor = d.Look.Color
	}
	return d
}

// Encode writes a design as its file.
func (d Design) Encode() ([]byte, error) {
	d = d.Settle()
	values := map[string]any{}
	for key, value := range d.Other {
		values[key] = value
	}
	values["window_width"], values["window_height"] = d.WindowWidth, d.WindowHeight
	values["icon_size"], values["text_size"] = d.IconSize, d.TextSize
	values["app_x"], values["app_y"] = d.App.X, d.App.Y
	values["applications_x"], values["applications_y"] = d.Applications.X, d.Applications.Y
	if d.Background != "" {
		values["background"] = d.Background
	} else {
		values["background_color"] = d.BackgroundColor
	}
	values["design"] = map[string]any{"background": d.Look}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(values); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// Save writes a design into a project, and the picture of its gradient if it has one.
// file is the design's path in the project, with forward slashes.
func (d Design) Save(project, file string) error {
	d = d.Settle()
	if d.Look.Type == Gradient {
		var out bytes.Buffer
		if err := png.Encode(&out, d.GradientImage()); err != nil {
			return err
		}
		if err := writeFile(filepath.Join(project, filepath.FromSlash(GradientPicture)), out.Bytes()); err != nil {
			return err
		}
	}
	data, err := d.Encode()
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(project, filepath.FromSlash(file)), data)
}

// writeFile replaces a file whole, so that a build never reads half of one.
func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	staged, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(staged.Name())
	if _, err := staged.Write(data); err != nil {
		staged.Close()
		return err
	}
	if err := staged.Close(); err != nil {
		return err
	}
	if err := os.Chmod(staged.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(staged.Name(), path)
}

// References is the project's files a design's file names, which a build has to
// notice changing as much as the file itself.
func References(data []byte) []string {
	var raw map[string]any
	if json.Unmarshal(data, &raw) != nil {
		return nil
	}
	var files []string
	for _, key := range []string{"background", "volume_icon", "file_icon"} {
		if value, ok := raw[key].(string); ok && value != "" {
			files = append(files, value)
		}
	}
	// Files to add are written as name=path, with commas between.
	if value, ok := raw["files"].(string); ok {
		for _, item := range strings.Split(value, ",") {
			if _, path, found := strings.Cut(item, "="); found && strings.TrimSpace(path) != "" {
				files = append(files, strings.TrimSpace(path))
			}
		}
	}
	return files
}
