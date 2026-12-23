// compare measures pixel differences against an upstream browser reference.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

type Result struct {
	Region            string  `json:"region"`
	Pixels            int     `json:"pixels"`
	Different         int     `json:"different"`
	DifferentFraction float64 `json:"different_fraction"`
	MeanChannelError  float64 `json:"mean_channel_error"`
}

func read(path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	return img
}

func compare(a, b image.Image, region image.Rectangle, name string) Result {
	r := Result{Region: name, Pixels: region.Dx() * region.Dy()}
	var sum uint64
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			ac := color.NRGBAModel.Convert(a.At(x, y)).(color.NRGBA)
			bc := color.NRGBAModel.Convert(b.At(x, y)).(color.NRGBA)
			if ac != bc {
				r.Different++
			}
			sum += uint64(abs(int(ac.R)-int(bc.R)) + abs(int(ac.G)-int(bc.G)) + abs(int(ac.B)-int(bc.B)) + abs(int(ac.A)-int(bc.A)))
		}
	}
	if r.Pixels > 0 {
		r.DifferentFraction = float64(r.Different) / float64(r.Pixels)
		r.MeanChannelError = float64(sum) / float64(r.Pixels*4)
	}
	return r
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func main() {
	view := flag.String("view", "controls", "controls, groups, selection, scroll, variety, content, media, calendar, command, sheet, alertdialog, structure, otp, inputgroup, hovercard, buttongroup, combobox, contextmenu, overlays, dialog or menus reference scene")
	actual := flag.String("actual", "artifacts/go-light.png", "Go PNG")
	expected := flag.String("expected", "artifacts/browser-light.png", "browser PNG")
	output := flag.String("report", "artifacts/fidelity-light.json", "JSON report")
	tolerance := flag.Float64("tolerance", .01, "maximum fraction of differing pixels (0 for exact comparison)")
	logicalWidth := flag.Int("logical-width", 772, "logical viewport width for comparison regions")
	logicalHeight := flag.Int("logical-height", 636, "logical viewport height for comparison regions")
	flag.Parse()
	if *logicalWidth <= 0 || *logicalHeight <= 0 {
		log.Fatal("logical viewport must be positive")
	}
	if math.IsNaN(*tolerance) || *tolerance < 0 || *tolerance > 1 {
		log.Fatal("tolerance must be between 0 and 1")
	}
	a, b := read(*actual), read(*expected)
	if a.Bounds() != b.Bounds() {
		log.Fatal("image dimensions differ")
	}
	results := []Result{compare(a, b, a.Bounds(), "entire image")}
	// Gallery regions include borders, shadows and text, rather than only flat interiors.
	regions := []struct {
		name   string
		bounds image.Rectangle
	}{
		{"buttons", image.Rect(28, 76, 744, 122)}, {"checkboxes and switches", image.Rect(28, 168, 744, 198)},
		{"inputs", image.Rect(28, 244, 744, 290)}, {"slider", image.Rect(28, 334, 376, 366)},
		{"progress", image.Rect(28, 396, 744, 414)}, {"badges", image.Rect(28, 436, 456, 468)},
		{"card", image.Rect(28, 490, 744, 610)},
	}
	if *view == "groups" {
		regions = []struct {
			name   string
			bounds image.Rectangle
		}{
			{"tabs", image.Rect(28, 76, 344, 172)},
			{"radio group", image.Rect(28, 204, 508, 234)},
			{"accordion", image.Rect(28, 252, 376, 436)},
			{"textareas", image.Rect(396, 246, 744, 478)},
			{"card", image.Rect(28, 490, 744, 610)},
		}
	} else if *view == "selection" {
		regions = []struct {
			name   string
			bounds image.Rectangle
		}{
			{"triggers", image.Rect(28, 96, 744, 140)},
			{"open select", image.Rect(24, 208, 260, 406)},
			{"card", image.Rect(28, 490, 744, 610)},
		}
	} else if *view == "content" {
		regions = []struct {
			name   string
			bounds image.Rectangle
		}{
			{"keyboard hints and spinners", image.Rect(28, 86, 468, 116)},
			{"empty states", image.Rect(28, 140, 744, 380)},
			{"items", image.Rect(28, 390, 744, 478)},
			{"card", image.Rect(28, 490, 744, 610)},
		}
	} else if *view == "command" || *view == "structure" || *view == "otp" || *view == "inputgroup" || *view == "hovercard" || *view == "buttongroup" || *view == "combobox" || *view == "contextmenu" {
		regions = []struct {
			name   string
			bounds image.Rectangle
		}{{"left components", image.Rect(28, 88, 376, 454)}, {"right components", image.Rect(396, 88, 744, 454)}, {"card", image.Rect(28, 490, 744, 610)}}
	} else if *view == "sheet" || *view == "alertdialog" {
		regions = []struct {
			name   string
			bounds image.Rectangle
		}{{"modal panel", image.Rect(128, 0, 772, 636)}}
	} else if *view == "calendar" {
		regions = []struct {
			name   string
			bounds image.Rectangle
		}{
			{"single calendar", image.Rect(28, 88, 284, 388)},
			{"range calendar", image.Rect(296, 88, 552, 388)},
			{"date picker", image.Rect(562, 88, 744, 142)},
			{"card", image.Rect(28, 490, 744, 610)},
		}
	} else if *view == "media" {
		regions = []struct {
			name   string
			bounds image.Rectangle
		}{
			{"avatars and alpha", image.Rect(28, 72, 330, 144)},
			{"object fitting", image.Rect(28, 170, 360, 282)},
			{"aspect ratio", image.Rect(396, 88, 724, 276)},
			{"carousels", image.Rect(28, 302, 724, 482)},
			{"card", image.Rect(28, 490, 744, 610)},
		}
	} else if *view == "scroll" || *view == "variety" || *view == "overlays" || *view == "dialog" || *view == "menus" {
		regions = []struct {
			name   string
			bounds image.Rectangle
		}{
			{"components", image.Rect(24, 60, 748, 488)}, {"card", image.Rect(28, 490, 744, 610)},
		}
	} else if *view != "controls" {
		log.Fatalf("unknown gallery view %q", *view)
	}
	for _, region := range regions {
		sx, sy := float64(a.Bounds().Dx())/float64(*logicalWidth), float64(a.Bounds().Dy())/float64(*logicalHeight)
		box := region.bounds
		box = image.Rect(int(math.Round(float64(box.Min.X)*sx)), int(math.Round(float64(box.Min.Y)*sy)), int(math.Round(float64(box.Max.X)*sx)), int(math.Round(float64(box.Max.Y)*sy)))
		results = append(results, compare(a, b, box.Intersect(a.Bounds()), region.name))
	}
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err = os.WriteFile(*output, append(data, '\n'), 0644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d/%d pixels differ (%.4f%%); tolerance: %.2f%%; report: %s\n", results[0].Different, results[0].Pixels, results[0].DifferentFraction*100, *tolerance*100, *output)
	if results[0].DifferentFraction > *tolerance {
		os.Exit(1)
	}
}
