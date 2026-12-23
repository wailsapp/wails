// layoutprobe exchanges JSON layouts with the browser oracle without loading a native renderer.
package main

import (
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"log"
	"os"
)

func main() {
	var input struct {
		Viewport fluidui.Rect
		Widgets  []fluidui.Widget
	}
	if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil {
		log.Fatal(err)
	}
	app := fluidui.NewUI()
	for i := range input.Widgets {
		w := &input.Widgets[i]
		if w.Kind == fluidui.ImageKind {
			// Image oracle fixtures encode native pixel dimensions in Bounds.
			// Clear them after making the asset so layout must read its metadata.
			var err error
			w.Image, err = fluidui.NewBitmap(image.NewRGBA(image.Rect(0, 0, int(w.Bounds.W), int(w.Bounds.H))))
			if err != nil {
				log.Fatal(err)
			}
			w.Bounds.W, w.Bounds.H = 0, 0
		}
		if err := app.Add(w); err != nil {
			log.Fatal(err)
		}
	}
	if err := app.Layout(input.Viewport); err != nil {
		log.Fatal(err)
	}
	result := make(map[string]fluidui.Rect, len(input.Widgets))
	for _, w := range input.Widgets {
		result[w.ID], _ = app.Bounds(w.ID)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Fatal(err)
	}
}
