package pipeline

import "strings"

// productNameSymbol is what a native application reads its product name from, where
// main.go only has the name the project was created with.
const productNameSymbol = "github.com/wailsapp/wails/v3/internal/fluidui/wailsui.productName"

// productNameFlags are the linker's flags for a product name. Go splits -ldflags on
// spaces and honours quotes with no escapes, so a name holding both kinds of quote goes
// without: main.go's name is the fallback.
func productNameFlags(name string) []string {
	switch {
	case name == "":
		return nil
	case !strings.Contains(name, "'"):
		return []string{"-X", "'" + productNameSymbol + "=" + name + "'"}
	case !strings.Contains(name, `"`):
		return []string{"-X", `"` + productNameSymbol + "=" + name + `"`}
	}
	return nil
}
