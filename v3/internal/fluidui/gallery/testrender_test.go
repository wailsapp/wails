package gallery

import "github.com/wailsapp/wails/v3/internal/fluidui/testrender"

// testRenderer draws nothing: it lays out and measures text as a window does. The
// reference build swaps in the CPU renderer, which has pixels.
var testRenderer = testrender.New
