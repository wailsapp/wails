package gpudraw

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

func TestMotionBatchRetainsOrderAndStaticSeeds(t *testing.T) {
	samples := make([]fluidui.MotionSample, 64)
	for i := range samples {
		samples[i] = fluidui.MotionSample{X: float64(i) / 64, Color: color.NRGBA{R: uint8(i), A: 255}}
	}
	batch := newMotionBatch(samples, true)
	order := make([]uint32, len(samples))
	for i := range order {
		order[i] = uint32(len(order) - 1 - i)
	}
	if !batch.order(order) {
		t.Fatal("valid order rejected")
	}
	at := 0
	for _, index := range order {
		span := batch.spans[index]
		for first := span.first; first < span.end; first += 4 {
			for _, want := range [6]uint32{first, first + 1, first + 2, first + 1, first + 3, first + 2} {
				if batch.indices[at] != want {
					t.Fatal("primitive order changed")
				}
				at++
			}
		}
	}
	if len(batch.vertices) > 131072 {
		t.Fatal("motion exceeded a single batch")
	}
	if batch.order([]uint32{uint32(len(samples))}) {
		t.Fatal("out-of-range particle accepted")
	}
	for _, count := range []int{12000, 16384} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			dense := newMotionBatch(make([]fluidui.MotionSample, count), true)
			if len(dense.vertices) > 131072 {
				t.Fatal("dense motion exceeded a single batch")
			}
		})
	}
}

func TestMotionMeshReleasedOnClose(t *testing.T) {
	backend, err := New(32, 32, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	backend.motion = newMotionBatch(make([]fluidui.MotionSample, 64), true)
	backend.Close()
	if backend.motion != nil {
		t.Fatal("closed backend retained particle mesh and seeds")
	}
}
