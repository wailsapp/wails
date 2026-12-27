package fluidui

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMarkdownImagesLoadAndRespectBounds(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 400, 200))
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "wide.png"), encoded.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	data := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	ui := NewUI()
	view, err := ui.AddMarkdownView(MarkdownViewOptions{ID: "images", Text: "![wide](wide.png) ![inline](" + data + ") ![unsafe](javascript:alert(1)) ![missing](missing.png)", Images: MarkdownImageOptions{BaseDir: directory, MaxWidth: 200, MaxHeight: 200}})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	if got := len(view.Images()); got != 4 {
		t.Fatalf("initial images=%d", got)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := view.WaitForImages(ctx); err != nil {
		t.Fatal(err)
	}
	ui.Update(0)
	if err := ui.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	images := view.Images()
	if images[0].Bitmap == nil || images[0].Bounds.W != 200 || images[0].Bounds.H != 100 {
		t.Fatalf("local image=%+v", images[0])
	}
	if images[1].Bitmap == nil || images[1].Bounds.W != 200 || images[1].Bounds.H != 100 {
		t.Fatalf("data image=%+v", images[1])
	}
	for _, index := range []int{2, 3} {
		if images[index].Bitmap != nil || images[index].Err == nil || images[index].Alt == "" {
			t.Fatalf("failed image=%+v", images[index])
		}
	}
	if err := ui.Layout(Rect{W: 160, H: 400}); err != nil {
		t.Fatal(err)
	}
	if got := view.Images()[0].Bounds.W; got != 200 || view.layout == nil {
		t.Fatalf("resize lost the bounded image layout: width=%g layout=%v", got, view.layout)
	}
}

func TestMarkdownMaxWidthShowsAnImageThatLoadedBetweenLayouts(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewNRGBA(image.Rect(0, 0, 40, 20))); err != nil {
		t.Fatal(err)
	}
	ui := NewUI()
	var view *MarkdownView
	message := idNewMarkdownView("md", MarkdownViewOptions{Text: "![dot](data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes()) + ")", AutoHeight: true}).Into(&view)
	if err := ui.AddTree(idNewMessageScroller("chat", MessageScrollerOptions{MaxWidth: 300, Messages: []Element{message}}).Size(640, 300)); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 640, H: 300}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := view.WaitForImages(ctx); err != nil {
		t.Fatal(err)
	}
	// No Update in between, so nothing has marked the view dirty.
	if err := ui.Layout(Rect{W: 640, H: 300}); err != nil {
		t.Fatal(err)
	}
	if images := view.Images(); len(images) != 1 || images[0].Bitmap == nil {
		t.Fatalf("the loaded image is not shown: %+v", images)
	}
}
