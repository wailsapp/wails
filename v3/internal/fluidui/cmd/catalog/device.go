package main

import (
	"encoding/json"
	"log"
	"os"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpuexport"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
)

type catalogGame struct {
	*stage.Stage
	policy *gpudevice.Policy
	device gpudevice.Info
}

func (g *catalogGame) Update() error {
	if !g.device.Verified {
		device, err := g.policy.Verify()
		if err != nil {
			return err
		}
		g.device = device
		log.Printf("Catalog GPU: %s", device.String())
	}
	return g.Stage.Update()
}

type captureEvidence struct {
	Device      gpudevice.Info `json:"device"`
	PixelWidth  int            `json:"pixel_width"`
	PixelHeight int            `json:"pixel_height"`
	Readbacks   int            `json:"readbacks"`
}

func writeCapture(path string, source *gpu.Image, device gpudevice.Info) error {
	if err := gpuexport.WritePNG(path, source, device); err != nil {
		return err
	}
	bounds := source.Bounds()
	evidence := captureEvidence{Device: device, PixelWidth: bounds.Dx(), PixelHeight: bounds.Dy(), Readbacks: 1}
	data, err := json.MarshalIndent(evidence, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path+".json", append(data, '\n'), 0644)
}
