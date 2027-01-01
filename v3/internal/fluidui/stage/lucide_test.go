package stage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

type lucideCase struct {
	Name                       string
	Size, Stroke, X, Y, Offset float64
	Absolute                   bool
	Alpha                      uint8
}
type lucidePage struct {
	ID              string
	Width, Height   int
	Scale           float64
	Ink, Background [3]uint8
	Entries         []lucideCase
}
type lucideDifference struct {
	Name, Page                                               string
	Size, Stroke, RelativeError, MeanChannel, PhysicalStroke float64
	Absolute                                                 bool
	Alpha                                                    uint8
}

func TestLucideMatchesBrowser(t *testing.T) {
	dir := os.Getenv("FLUIDUI_LUCIDE_REFERENCE")
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" || dir == "" {
		t.Skip("generate reference/capture-lucide.mjs and set FLUIDUI_NATIVE_TESTS=1 FLUIDUI_LUCIDE_REFERENCE=/absolute/reference/directory")
	}
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Version string
		Pages   []lucidePage
	}
	if err = json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Version != lucide.Version || len(manifest.Pages) == 0 {
		t.Fatal("empty or mismatched Lucide reference")
	}
	var differences []lucideDifference
	for _, page := range manifest.Pages {
		w, h := int(math.Round(float64(page.Width)*page.Scale)), int(math.Round(float64(page.Height)*page.Scale))
		b, err := gpudraw.New(w, h, page.Scale, "../assets/Inter.ttf")
		if err != nil {
			t.Fatal(err)
		}
		r, err := fluidui.NewGPURenderer(uihost.Key{}, w, h, page.Scale, fluidui.NeutralLight(), b)
		if err != nil {
			t.Fatal(err)
		}
		bg := color.NRGBA{page.Background[0], page.Background[1], page.Background[2], 255}
		b.Clear(bg)
		for _, c := range page.Entries {
			icon, ok := lucide.Lookup(c.Name)
			if !ok {
				t.Fatalf("missing %s", c.Name)
			}
			ink := color.NRGBA{page.Ink[0], page.Ink[1], page.Ink[2], c.Alpha}
			if err = r.DrawIcon(fluidui.Rect{X: c.X, Y: c.Y, W: c.Size, H: c.Size}, icon, fluidui.IconOptions{Color: ink, StrokeWidth: c.Stroke, AbsoluteStrokeWidth: c.Absolute}); err != nil {
				t.Fatal(err)
			}
		}
		actual := image.NewRGBA(image.Rect(0, 0, w, h))
		b.Image().ReadPixels(actual.Pix)
		if b.Stats().TextureUploads != 0 {
			t.Fatal("icons uploaded a CPU raster image")
		}
		file, err := os.Open(filepath.Join(dir, "browser-"+page.ID+".png"))
		if err != nil {
			t.Fatal(err)
		}
		reference, err := png.Decode(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		if reference.Bounds() != actual.Bounds() {
			t.Fatal("reference size mismatch")
		}
		output, err := os.Create(filepath.Join(dir, "gpu-"+page.ID+".png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(output, actual)
		output.Close()
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range page.Entries {
			cell := image.Rect(int(float64(i%16*64)*page.Scale), int(float64(i/16*64)*page.Scale), int(float64(i%16*64+64)*page.Scale), int(float64(i/16*64+64)*page.Scale))
			delta, signal := 0., 0.
			for y := cell.Min.Y; y < cell.Max.Y; y++ {
				for x := cell.Min.X; x < cell.Max.X; x++ {
					a := color.NRGBAModel.Convert(actual.At(x, y)).(color.NRGBA)
					z := color.NRGBAModel.Convert(reference.At(x, y)).(color.NRGBA)
					aa, zz := [3]uint8{a.R, a.G, a.B}, [3]uint8{z.R, z.G, z.B}
					for ch := range 3 {
						delta += math.Abs(float64(aa[ch]) - float64(zz[ch]))
						signal += math.Abs(float64(zz[ch]) - float64(page.Background[ch]))
					}
				}
			}
			if signal == 0 {
				t.Fatalf("blank browser icon %s", c.Name)
			}
			physicalStroke := c.Stroke * page.Scale
			if !c.Absolute {
				physicalStroke *= c.Size / 24
			}
			differences = append(differences, lucideDifference{c.Name, page.ID, c.Size, c.Stroke, delta / signal, delta / float64(cell.Dx()*cell.Dy()*3), physicalStroke, c.Absolute, c.Alpha})
		}
		r.Close()
	}
	sort.Slice(differences, func(i, j int) bool { return differences[i].RelativeError > differences[j].RelativeError })
	summary, _ := json.MarshalIndent(differences, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "differences.json"), summary, 0644); err != nil {
		t.Fatal(err)
	}
	for _, d := range differences[:min(12, len(differences))] {
		t.Logf("%s/%s size=%g stroke=%g alpha=%d abs=%v error=%.3f%% mean=%.4f", d.Page, d.Name, d.Size, d.Stroke, d.Alpha, d.Absolute, d.RelativeError*100, d.MeanChannel)
	}
	// Compare error against painted signal, never against the mostly empty
	// atlas. Thin hairlines tolerate more relative AA error because almost all
	// their pixels are partial coverage; thick/default strokes have a tighter gate.
	for _, d := range differences {
		limit := .15
		if d.PhysicalStroke < 2 {
			limit = .25
		}
		if d.RelativeError > limit {
			t.Errorf("%s", fmt.Sprintf("%s/%s: %.2f%% coverage-normalized error exceeds %.0f%%", d.Page, d.Name, d.RelativeError*100, limit*100))
		}
	}
}

func TestLucideGPUCacheAndLayers(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	b, err := gpudraw.New(128, 128, 2, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 128, 128, 2, fluidui.NeutralLight(), b)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ink := color.NRGBA{R: 80, G: 120, B: 240, A: 255}
	box := fluidui.Rect{X: 16, Y: 16, W: 32, H: 32}
	draw := func() {
		if err := r.DrawIcon(box, lucide.Palette, fluidui.IconOptions{Color: ink}); err != nil {
			t.Fatal(err)
		}
	}
	pixels := func() []byte { p := make([]byte, 128*128*4); b.Image().ReadPixels(p); return p }
	b.Clear(color.NRGBA{})
	draw()
	first := pixels()
	b.Clear(color.NRGBA{})
	b.ResetStats()
	draw()
	second := pixels()
	if !bytes.Equal(first, second) {
		t.Fatal("warm cache changed icon")
	}
	if b.Stats().DrawCalls != 1 || b.Stats().TextureUploads != 0 {
		t.Fatalf("warm icon should be one GPU texture submission: %+v", b.Stats())
	}
	b.Clear(color.NRGBA{})
	b.Clip(fluidui.Rect{X: 0, Y: 0, W: 32, H: 64}, 0, func() { r.WithOpacity(.5, draw) })
	clipped := pixels()
	for y := 0; y < 128; y++ {
		for x := 0; x < 128; x++ {
			i := (y*128 + x) * 4
			if x >= 64 && clipped[i+3] != 0 {
				t.Fatal("icon escaped ancestor clip")
			}
			if x < 64 && math.Abs(float64(clipped[i+3])-float64(first[i+3])*.5) > 1.5 {
				t.Fatal("opacity layer changed icon coverage")
			}
		}
	}
	// Exercise eviction and per-backend lifetime isolation. One layer has a
	// queued icon while another exceeds the 256-entry cache bound.
	layer, err := b.NewLayer(128, 128)
	if err != nil {
		t.Fatal(err)
	}
	defer layer.Close()
	layer.(fluidui.IconBackend).DrawIcon(box, lucide.Heart, 2, ink)
	for i := 0; i < 270; i++ {
		b.Clear(color.NRGBA{})
		if err := r.DrawIcon(box, lucide.Search, fluidui.IconOptions{StrokeWidth: 2 + float64(i)/1000}); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.DrawLayer(layer, fluidui.Rect{W: 128, H: 128}, fluidui.Rect{W: 64, H: 64}); err != nil {
		t.Fatal(err)
	}
	_ = pixels()
	if b.Stats().TextureUploads != 0 {
		t.Fatal("icon cache uploaded CPU pixels")
	}
}

func BenchmarkLucideWarm(b *testing.B) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		b.Skip("native GPU benchmark")
	}
	backend, err := gpudraw.New(128, 128, 2, "../assets/Inter.ttf")
	if err != nil {
		b.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 128, 128, 2, fluidui.NeutralLight(), backend)
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()
	bounds := fluidui.Rect{X: 12, Y: 12, W: 24, H: 24}
	_ = r.DrawIcon(bounds, lucide.Search, fluidui.IconOptions{})
	r.Flush()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = r.DrawIcon(bounds, lucide.Search, fluidui.IconOptions{})
		r.Flush()
	}
}
