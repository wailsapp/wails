package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
)

func configureMotionWorkload(demo *gallery.MotionDemo, shape string, particles int, trails bool) error {
	if err := demo.SetShape(shape); err != nil {
		return err
	}
	limit := 4096
	if demo.Field.Shape == "wails" {
		limit = 16384
	}
	if particles != 0 && (particles < 64 || particles > limit) {
		return fmt.Errorf("--particles must be 0 or 64–%d for %s", limit, demo.Field.Shape)
	}
	if particles != 0 {
		demo.Field.Count = particles
	}
	demo.Field.Trails = trails
	return nil
}
