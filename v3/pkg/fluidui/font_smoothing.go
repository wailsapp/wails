package fluidui

// FontSmoothing chooses how heavily text is drawn. It changes only the weight of the
// strokes, not the font, its size or where the glyphs go.
type FontSmoothing uint8

const (
	// FontSmoothingAntialiased draws each glyph's coverage as it is. It matches
	// what browsers draw on macOS with -webkit-font-smoothing: antialiased, the
	// setting VS Code and many web apps use. This is the default.
	FontSmoothingAntialiased FontSmoothing = iota
	// FontSmoothingMacOS thickens glyphs the way macOS's own font smoothing does
	// for native apps, and for Safari and Chrome by default: light text on a dark
	// background gains the most, and larger text a little more than small. It is
	// fitted to what macOS 27 draws with Inter, to within about 2% of the ink at
	// 2x and 4% at 1x; it is the same on every platform.
	FontSmoothingMacOS
)

// Valid reports whether s is one of the defined smoothing modes.
func (s FontSmoothing) Valid() bool { return s <= FontSmoothingMacOS }
