package constructor

import (
	"fmt"
	"image/color"
	"math"
	"regexp"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Constructor's name sits beside the Wails logo. As that plays, this draws itself as its
// file does: guides come up, each letter's outline is traced, and it fills. The file loops,
// and a title bar should not, so this ends on the finished word, and asks for no frames.
const (
	navWordmark = "editor:wordmark"

	wordmarkHeight = 14.6 // its capitals as tall as the Wails lettering
	wordmarkWidth  = wordmarkHeight * wordmarkViewW / wordmarkViewH
	wordmarkGap    = 14.
	wordmarkLift   = .9 // so their tops and feet line up, on the traffic lights' centre

	// The part of the file's 1200 by 280 that is drawn on: the guides' extent.
	wordmarkViewX, wordmarkViewY = 104., 50.
	wordmarkViewW, wordmarkViewH = 1000., 180.

	// The file's timeline, in percent of its loop, and what a percent is here: the last
	// letter finishes filling just as the Wails logo finishes.
	wordmarkPercent    = logoDone / 46.5
	wordmarkStagger    = .65
	wordmarkTraceAt    = 4.
	wordmarkTraced     = 22.
	wordmarkFillAt     = 27.
	wordmarkFilled     = 40.
	wordmarkGuidesIn   = 6.
	wordmarkGuidesAt   = 26.
	wordmarkGuidesEnd  = 46.
	wordmarkGuideAlpha = .5
)

var (
	wordmarkLetters = regexp.MustCompile(`class="letter"[^>]*\bd="([^"]*)"`)
	wordmarkGuides  = regexp.MustCompile(`(?s)class="guides".*?</g>`)
	wordmarkPath    = regexp.MustCompile(`\bd="([^"]*)"`)
)

const wordmarkLetterCount = 11

type wordmarkArt struct {
	width, height int
	dark          bool
	ink           color.NRGBA
	letters       []fluidui.VectorPath
	guides        []fluidui.VectorPath
	fills         []*fluidui.Bitmap // each letter, so that each can come up in its turn
	whole         *fluidui.Bitmap   // all of them, which is all a frame needs at rest
}

func parseWordmark() (letters, guides []fluidui.VectorPath, err error) {
	svg := assets.ConstructorBlueprintSVG
	found := wordmarkLetters.FindAllStringSubmatch(svg, -1)
	if len(found) != wordmarkLetterCount {
		return nil, nil, fmt.Errorf("wordmark: %d letters, not %d", len(found), wordmarkLetterCount)
	}
	for _, match := range found {
		path, err := fluidui.ParseVectorPath(match[1])
		if err != nil {
			return nil, nil, err
		}
		letters = append(letters, path)
	}
	for _, match := range wordmarkPath.FindAllStringSubmatch(wordmarkGuides.FindString(svg), -1) {
		path, err := fluidui.ParseVectorPath(match[1])
		if err != nil {
			return nil, nil, err
		}
		guides = append(guides, path)
	}
	return letters, guides, nil
}

func wordmarkView() fluidui.Rect {
	return fluidui.Rect{X: wordmarkViewX, Y: wordmarkViewY, W: wordmarkViewW, H: wordmarkViewH}
}

func buildWordmark(width, height int, dark bool, ink color.NRGBA) (*wordmarkArt, error) {
	letters, guides, err := parseWordmark()
	if err != nil {
		return nil, err
	}
	art := &wordmarkArt{width: width, height: height, dark: dark, ink: ink, letters: letters, guides: guides}
	layers := make([]fluidui.VectorLayer, len(letters))
	for i, letter := range letters {
		layers[i] = fluidui.VectorLayer{Path: letter, Color: ink}
		fill, err := fluidui.RasterizeVector(width, height, wordmarkView(), 0, layers[i])
		if err != nil {
			return nil, err
		}
		art.fills = append(art.fills, fill)
	}
	if art.whole, err = fluidui.RasterizeVector(width, height, wordmarkView(), 0, layers...); err != nil {
		return nil, err
	}
	return art, nil
}

// wordmarkTrace is how much of letter i's outline is drawn at t seconds, from 0 to 1, and
// wordmarkFill how much of it is filled.
func wordmarkTrace(i int, t float64) float64 {
	from := (wordmarkTraceAt + float64(i)*wordmarkStagger) * wordmarkPercent
	return logoEased(cubicBezier(.25, .1, .25, 1), t, from, (wordmarkTraced-wordmarkTraceAt)*wordmarkPercent)
}

func wordmarkFill(i int, t float64) float64 {
	from := (wordmarkFillAt + float64(i)*wordmarkStagger) * wordmarkPercent
	return logoEased(cubicBezier(.25, .1, .25, 1), t, from, (wordmarkFilled-wordmarkFillAt)*wordmarkPercent)
}

// wordmarkGuidesShown is how much of the guides show: up, held, and gone at the end.
func wordmarkGuidesShown(t float64) float64 {
	percent := t / wordmarkPercent
	switch {
	case percent < wordmarkGuidesIn:
		return clampUnit(percent / wordmarkGuidesIn)
	case percent < wordmarkGuidesAt:
		return 1
	}
	return 1 - clampUnit((percent-wordmarkGuidesAt)/(wordmarkGuidesEnd-wordmarkGuidesAt))
}

func (e *Editor) paintWordmark(r *fluidui.Renderer, b fluidui.Rect) {
	if b.W <= 0 || b.H <= 0 {
		return
	}
	width, height := int(math.Ceil(b.W*r.Scale())), int(math.Ceil(b.H*r.Scale()))
	dark, ink := e.Theme.Dark, e.Theme.Foreground
	if art := e.wordmark; art == nil || art.width != width || art.height != height || art.dark != dark || art.ink != ink {
		built, err := buildWordmark(width, height, dark, ink)
		if err != nil {
			e.Status = err.Error()
			return
		}
		e.wordmark = built
	}
	art := e.wordmark
	t := e.logoTime()
	pixel := 1 / r.Scale()
	whole := fluidui.Rect{X: math.Round(b.X/pixel) * pixel, Y: math.Round(b.Y/pixel) * pixel, W: float64(width) * pixel, H: float64(height) * pixel}
	if t >= logoDone {
		_ = r.DrawBitmap(whole, art.whole, fluidui.ImageFill, 0)
		return
	}
	k := whole.W / wordmarkViewW
	place := func(x, y float64) (float64, float64) {
		return whole.X + (x-wordmarkViewX)*k, whole.Y + (y-wordmarkViewY)*k
	}
	line := &logoArt{}
	if shown := wordmarkGuidesShown(t); shown > 0 {
		guide := color.NRGBA{0xbb, 0x34, 0x3b, 255}
		if art.dark {
			guide = color.NRGBA{0xee, 0x73, 0x78, 255}
		}
		r.WithOpacity(shown*wordmarkGuideAlpha, func() {
			for _, path := range art.guides {
				for _, part := range path.Portion(0, 1) {
					line.line(r, onePerPixel(part, place, pixel), .8*k, guide)
				}
			}
		})
	}
	for i, letter := range art.letters {
		fill := wordmarkFill(i, t)
		if trace := wordmarkTrace(i, t); trace > 0 && fill < 1 {
			r.WithOpacity(1-fill, func() {
				for _, part := range letter.Portion(0, trace) {
					line.line(r, onePerPixel(part, place, pixel), 1.2*k, art.ink)
				}
			})
		}
		if fill > 0 {
			r.WithOpacity(fill, func() { _ = r.DrawBitmap(whole, art.fills[i], fluidui.ImageFill, 0) })
		}
	}
}
