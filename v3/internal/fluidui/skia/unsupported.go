//go:build !linux && !darwin && !windows

package skia

import (
	"errors"
	"image"
)

var errUnsupported = errors.New("Skia reference rendering is unavailable on this platform; use the GPU renderer")

// Surface cannot be constructed on these platforms. Keeping the optional CPU
// contract available lets the shared GPU renderer compile without loading Skia.
// Constructors always return an error; there is no silent rendering fallback.
type Surface struct{ unavailableSurface }

type unavailableSurface interface {
	Profile() Profile
	ResolveColor(uint32) Color
	NewSibling(int, int) (*Surface, error)
	Close()
	Image() *image.RGBA
	Clear(uint32)
	Scale(float64)
	RoundedRect(float32, float32, float32, float32, float32, uint32)
	Fill(Box, float64, uint32)
	Border(Box, float64, float64, uint32)
	InverseFill(Box, float64, uint32)
	Clip(Box, float64, func())
	Outside(Box, float64, func())
	Opacity(float64, func())
	FloatLayer(Box, func())
	Composited(float64, func())
	Portal(func())
	Line([][2]float64, float64, uint32)
	Polygon([][2]float64, uint32)
	Shadow(Box, float64, float64, uint32)
	At(float64, float64, float64, func())
	WithColor(uint32, Color, func())
	Hairlines([][2][2]float64, float64, uint32)
	CSSOklch(float64, float64, float64) Color
	SetPalette(map[uint32]Color)
	FontReady(string) error
	FontReadyData(string, []byte) error
	WithTextDirection(bool, func())
	MeasureText(string, string, string, float64, int) (float64, float64)
	Text(Box, string, string, string, float64, int, uint32, bool)
	WithGrayscale(func())
	WithTracking(float64, func())
	DrawParticles([]Particle) error
	DrawSurface(*Surface, Box, Box) error
	DrawRGBA([]byte, int, int, int, Box, Box) error
}

func New(string, int, int) (*Surface, error)                     { return nil, errUnsupported }
func NewWithProfile(string, int, int, Profile) (*Surface, error) { return nil, errUnsupported }

const LibraryName = ""

func DefaultProfile() Profile { return ChromiumLinux }

// Options mirrors the native options so cross-platform code compiles. Creating a
// Skia surface on this platform always fails with an error; the browser renders
// through the GPU backend.
type Options struct {
	Library, FontFile string
	// Profile defaults to DefaultProfile().
	Profile Profile
}

// DefaultLibrary is empty: there is no Skia library on this platform.
func DefaultLibrary() string { return "" }
