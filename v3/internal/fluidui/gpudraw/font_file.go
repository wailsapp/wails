package gpudraw

import (
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
)

// mappedFontSize is the size from which a font file is mapped. The fonts a system has for
// emoji and for Chinese, Japanese and Korean are 10 to 200 MB, and a label needs a few
// kilobytes of one. Mapped, the system reads the pages that are used and can drop them
// again, where a copy is the application's memory for as long as it runs.
const mappedFontSize = 1 << 20

type fontFileKey struct {
	path     string
	size     int64
	modified time.Time
}

// mappedFonts are the files mapped so far. A mapping is never undone, since the tables of
// a font, and pictures of its glyphs, are parts of it. That costs addresses and no memory,
// and a font loaded again finds its mapping here.
var mappedFonts struct {
	sync.Mutex
	files map[fontFileKey][]byte
}

type mappedFont struct{ opentype.MemoryResource }

func (mappedFont) Close() error { return nil }

// openFontFile opens a font to read its tables from, mapping it if it is large. A file
// that cannot be mapped is read as any other is.
func openFontFile(path string) (fontFileResource, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() < mappedFontSize || int64(int(info.Size())) != info.Size() {
		return file, nil
	}
	key := fontFileKey{path, info.Size(), info.ModTime()}
	mappedFonts.Lock()
	defer mappedFonts.Unlock()
	data, ok := mappedFonts.files[key]
	if !ok {
		if data, err = mapFile(file, int(info.Size())); err != nil {
			return file, nil
		}
		if mappedFonts.files == nil {
			mappedFonts.files = make(map[fontFileKey][]byte)
		}
		mappedFonts.files[key] = data
	}
	_ = file.Close() // a mapping outlives the file it was made from
	return mappedFont{opentype.NewMemoryResource(data)}, nil
}
