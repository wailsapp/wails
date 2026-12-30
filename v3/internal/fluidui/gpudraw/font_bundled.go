package gpudraw

import (
	"fmt"
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
)

// The bundled fonts are parsed once for the process, when something is first drawn in
// them. Their tables never change, so every window shares them and has only its own
// shaping state and glyph caches. An interface with no code in it never reads the
// monospace faces.
var (
	bundledInter    = bundledFont("Inter", assets.Inter)
	bundledMono     = bundledFont("Ioskeley Mono Term", func() []byte { return assets.IoskeleyMonoTermRegular })
	bundledMonoBold = bundledFont("Ioskeley Mono Term SemiBold", func() []byte { return assets.IoskeleyMonoTermSemiBold })
)

func bundledFont(name string, data func() []byte) func() (*font.Font, error) {
	return sync.OnceValues(func() (*font.Font, error) {
		loader, err := opentype.NewLoader(opentype.NewMemoryResource(data()))
		if err != nil {
			return nil, fmt.Errorf("read bundled %s: %w", name, err)
		}
		parsed, err := font.NewFont(loader)
		if err != nil {
			return nil, fmt.Errorf("parse bundled %s: %w", name, err)
		}
		return parsed, nil
	})
}

func bundledSource(load func() (*font.Font, error)) (*text.GoTextFaceSource, error) {
	parsed, err := load()
	if err != nil {
		return nil, err
	}
	return text.NewGoTextFaceSourceFromFont(parsed)
}

// monoSource is the monospace face for a weight. A bundled face is read as it is first
// asked for.
func (f *fontCache) monoSource(bold bool) *text.GoTextFaceSource {
	source, load := &f.mono, bundledMono
	if bold {
		source, load = &f.monoBold, bundledMonoBold
	}
	if *source == nil {
		loaded, err := bundledSource(load)
		if err != nil { // The fonts are part of the program, and a test parses them.
			loaded = f.source
		} else if f.hinted != nil {
			data := assets.IoskeleyMonoTermRegular
			if bold {
				data = assets.IoskeleyMonoTermSemiBold
			}
			if err := f.hinted.add(loaded, data, 0); err != nil && f.hinted.err == nil {
				f.hinted.err = err
			}
		}
		*source = loaded
	}
	return *source
}
