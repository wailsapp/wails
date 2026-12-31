// Package assets contains portable fonts embedded by fluidui.
package assets

import (
	"embed"
	"unsafe"
)

// Fonts lets GPU applications use Inter without a filesystem, including on web
// and mobile. Its licence is distributed alongside Inter.ttf in this directory.
//
//go:embed Inter.ttf
var Fonts embed.FS

// inter is the file in Fonts, which the program holds once.
//
//go:embed Inter.ttf
var inter string

// Inter is the bundled Inter without a copy of it, so it must not be written to.
func Inter() []byte { return unsafe.Slice(unsafe.StringData(inter), len(inter)) }

// ConstructorBlueprintSVG is Constructor's wordmark, whose shapes the title bar draws.
//
//go:embed constructor-blueprint.svg
var ConstructorBlueprintSVG string

// WailsLogoAnimatedSVG is the logo that plays as Constructor opens.
//
//go:embed wails-logo-animated-v5.svg
var WailsLogoAnimatedSVG string

// WailsLogoSVG is the original Wails artwork, and WailsLogoPoints the particle
// positions generated from it.
//
//go:embed wails-logo-white-text.svg
var WailsLogoSVG string

//go:embed wails-logo-particles.bin
var WailsLogoPoints []byte

// Media holds the sample images shown by the gallery.
//
//go:embed media/*.png
var Media embed.FS

// Manrope is the variable primary face used by the FluidUI component library.
// Embedding it keeps native FluidUI apps independent of their launch directory.
//
//go:embed Manrope.ttf
var Manrope []byte

// ManropeOFL is the licence for the embedded Manrope face.
//
//go:embed Manrope-OFL.txt
var ManropeOFL []byte

// IoskeleyMonoTermRegular and IoskeleyMonoTermSemiBold are the bundled default
// monospace faces used by code and terminal components.
//
//go:embed IoskeleyMonoTerm-Regular.ttf
var IoskeleyMonoTermRegular []byte

//go:embed IoskeleyMonoTerm-SemiBold.ttf
var IoskeleyMonoTermSemiBold []byte
