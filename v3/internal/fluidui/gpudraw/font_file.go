package gpudraw

import (
	"os"
	"strconv"
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
)

// A fallback for a single emoji or CJK character can be tens of MiB.
// Mapping large files lets the OS fetch and reclaim just the pages in use.
const mappedFontSize = 1 << 20

// Glyph images and tables may outlive both a renderer and its FontCache.
// Unmapping on eviction would invalidate those slices. Bound the total
// address space we lend to fonts, including replaced files, and switch to
// ordinary seekable reads when full. Small address spaces get a lower limit.
var mappedFonts = fontMappings{remaining: mappedFontBudget()}

func mappedFontBudget() int64 {
	if strconv.IntSize == 32 {
		return 64 << 20
	}
	return 512 << 20
}

type fontMappings struct {
	mu        sync.Mutex
	files     map[string]fontMapping
	remaining int64
}

type fontMapping struct {
	info os.FileInfo
	data []byte
}

type mappedFont struct{ opentype.MemoryResource }

func (mappedFont) Close() error { return nil }

func openFontFile(path string) (fontFileResource, error) {
	return mappedFonts.open(path)
}

func (m *fontMappings) open(path string) (fontFileResource, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() < mappedFontSize {
		return file, nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	// An atomic replacement can preserve both length and timestamp.
	entry, ok := m.files[path]
	if !ok || !os.SameFile(entry.info, info) || info.Size() != entry.info.Size() || !info.ModTime().Equal(entry.info.ModTime()) {
		if info.Size() > m.remaining {
			return file, nil
		}
		data, err := mapFile(file, int(info.Size()))
		if err != nil {
			return file, nil
		}
		if m.files == nil {
			m.files = make(map[string]fontMapping)
		}
		entry = fontMapping{info: info, data: data}
		m.files[path] = entry
		m.remaining -= info.Size()
	}
	_ = file.Close()
	return mappedFont{opentype.NewMemoryResource(entry.data)}, nil
}
