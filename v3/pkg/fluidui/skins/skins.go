// Package skins names the looks a view can choose. Every family is the same
// widgets with a different skin and themes, so preview and runtime share this.
package skins

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The family names used by theme.family in a view file.
const (
	Borealis  = "borealis"
	Australis = "australis"
)

// Family is a skin and its light and dark themes.
type Family struct {
	Name        string
	Skin        fluidui.Skin
	Light, Dark fluidui.Theme
}

// australisSkin is the toolkit's built-in paint and default motion, marked
// reusable between frames as it is when no skin is installed.
type australisSkin struct{ fluidui.DefaultSkin }

// PaintsOnlyFromArguments marks the paint as reusable (fluidui.PureSkin).
func (australisSkin) PaintsOnlyFromArguments() {}

// Lookup finds a family by name. An empty name is Borealis, the default look.
func Lookup(name string) (Family, bool) {
	switch name {
	case "", Borealis:
		return Family{Borealis, borealis.Skin(), borealis.Light(), borealis.Dark()}, true
	case Australis:
		return Family{Australis, australisSkin{}, fluidui.NeutralLight(), fluidui.NeutralDark()}, true
	}
	return Family{}, false
}
