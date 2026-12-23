package glyphmask

import (
	"fmt"
	"image"
	"math"
	"runtime"
	"slices"
	"sync"
	"unsafe"
)

// Variation selects a design coordinate using an OpenType axis tag.
type Variation struct {
	Tag   uint32
	Value float32
}

// Face owns an independent FreeType library and pinned copy of the font data.
// Close releases both. Operations on the same face are serialised.
type Face struct {
	mu      sync.Mutex
	api     *api
	library uintptr
	face    *faceRecord
	data    []byte
	pin     runtime.Pinner
	axes    []axis
	coords  []cLong
	size    cLong
}

func Open(data []byte, index int) (*Face, error) {
	if len(data) == 0 || int64(len(data)) > math.MaxInt32 || index < 0 || int64(index) > math.MaxInt32 {
		return nil, fmt.Errorf("invalid font data or face index")
	}
	a, err := loadAPI()
	if err != nil {
		return nil, err
	}
	f := &Face{api: a, data: slices.Clone(data)}
	f.pin.Pin(&f.data[0])
	if err := check("initialize", a.init(&f.library)); err != nil {
		f.Close()
		return nil, err
	}
	if err := check("open face", a.newFace(f.library, &f.data[0], cLong(len(f.data)), cLong(index), &f.face)); err != nil {
		f.Close()
		return nil, err
	}
	if err := f.loadAxes(); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func (f *Face) loadAxes() error {
	if f.face.flags&(1<<8) == 0 {
		return nil
	}
	var v *variations
	if err := check("variation axes", f.api.getVariations(f.face, &v)); err != nil {
		return err
	}
	defer f.api.doneVariations(f.library, v)
	if v == nil || v.count > 256 || v.count > 0 && v.axes == nil {
		return fmt.Errorf("invalid font variation axes")
	}
	f.axes = slices.Clone(unsafe.Slice(v.axes, int(v.count)))
	for i := range f.axes {
		f.axes[i].name = nil
	}
	return nil
}

func (f *Face) Close() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.face != nil {
		f.api.doneFace(f.face)
		f.face = nil
	}
	if f.library != 0 {
		f.api.done(f.library)
		f.library = 0
	}
	f.pin.Unpin()
	f.data, f.axes, f.coords = nil, nil, nil
}

func (f *Face) configure(size float64, values []Variation) error {
	coords := make([]cLong, len(f.axes))
	for i, axis := range f.axes {
		coords[i] = axis.defaultValue
		for _, value := range values {
			if value.Tag == uint32(axis.tag) {
				coords[i] = cLong(math.Round(min(float64(axis.maximum), max(float64(axis.minimum), float64(value.Value)*65536))))
			}
		}
	}
	if len(coords) > 0 && !slices.Equal(coords, f.coords) {
		if err := check("set variations", f.api.setVariations(f.face, uint32(len(coords)), &coords[0])); err != nil {
			return err
		}
		f.coords, f.size = coords, 0
	}
	physicalSize := cLong(math.Round(size * 64))
	if f.size != physicalSize {
		if err := check("set size", f.api.setSize(f.face, 0, physicalSize, 72, 72)); err != nil {
			return err
		}
		f.size = physicalSize
	}
	return nil
}

// Rasterize returns a light-hinted coverage mask with bounds relative to the
// baseline. The phase is a quarter-pixel horizontal origin (0 through 3).
// Advances remain the caller's shaping result. A nil mask without an error
// means this glyph has no outline; callers retain their bitmap/color path.
func (f *Face) Rasterize(gid uint32, size float64, values []Variation, phase uint8) (*image.Alpha, error) {
	if !(size >= 1./64 && size <= 4096) || phase > 3 {
		return nil, fmt.Errorf("invalid glyph size or phase")
	}
	for _, value := range values {
		if math.IsNaN(float64(value.Value)) || math.IsInf(float64(value.Value), 0) {
			return nil, fmt.Errorf("invalid glyph variation")
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.face == nil {
		return nil, fmt.Errorf("font face is closed")
	}
	if uint64(gid) >= uint64(f.face.glyphs) {
		return nil, fmt.Errorf("glyph index %d out of range", gid)
	}
	if err := f.configure(size, values); err != nil {
		return nil, err
	}
	delta := vector{x: cLong(phase) * 16}
	f.api.setTransform(f.face, nil, &delta)
	// NO_BITMAP | TARGET_LIGHT keeps horizontal layout unhinted while aligning
	// vertical stems/heights. Embedded colour glyphs are handled by the caller.
	if err := check("load glyph", f.api.load(f.face, gid, 8|1<<16)); err != nil {
		return nil, err
	}
	slot := f.face.glyph
	if slot.format != 0x6f75746c {
		return nil, nil
	} // FT_GLYPH_FORMAT_OUTLINE
	if err := check("render glyph", f.api.render(slot, 0)); err != nil {
		return nil, err
	}
	return copyMask(slot.bitmap, int(slot.left), -int(slot.top))
}

func copyMask(bitmap bitmap, left, top int) (*image.Alpha, error) {
	if bitmap.width == 0 || bitmap.rows == 0 {
		return image.NewAlpha(image.Rectangle{}), nil
	}
	stride := int64(bitmap.pitch)
	if stride < 0 {
		stride = -stride
	}
	if bitmap.width > 8192 || bitmap.rows > 8192 || stride < int64(bitmap.width) || stride > 1<<20 || bitmap.buffer == nil || bitmap.mode != 2 || bitmap.grays != 256 {
		return nil, fmt.Errorf("invalid greyscale glyph bitmap")
	}
	mask := image.NewAlpha(image.Rect(left, top, left+int(bitmap.width), top+int(bitmap.rows)))
	for row := 0; row < int(bitmap.rows); row++ {
		source := unsafe.Slice((*byte)(unsafe.Add(bitmap.buffer, row*int(bitmap.pitch))), int(bitmap.width))
		copy(mask.Pix[row*mask.Stride:], source)
	}
	return mask, nil
}
