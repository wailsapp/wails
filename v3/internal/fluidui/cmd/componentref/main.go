// Command componentref writes the FluidUI component reference: one page per
// entry in package componentref, with a picture of its example in the light
// and dark Borealis themes, the example's source, and the package ui API it
// uses.
//
// Run it from v3 with a display:
//
//	go run ./internal/fluidui/cmd/componentref
//
// It needs cwebp on PATH for the pictures. -only button,dialog writes just
// those pages, and -no-pictures leaves the pictures as they are.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/componentref"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() error {
	capture := flag.String("capture", "", "draw this entry's example to -out and exit (used by the writer itself)")
	out := flag.String("out", "", "PNG file for -capture")
	dark := flag.Bool("dark", false, "with -capture, use the dark theme")
	docs := flag.String("docs", "../docs/mpress", "the mpress site to write into")
	uiDir := flag.String("ui", "pkg/fluidui", "package fluidui's directory, for its documentation")
	only := flag.String("only", "", "comma-separated entry IDs to write; all when empty")
	noPictures := flag.Bool("no-pictures", false, "write the pages without drawing the pictures again")
	guides := flag.Bool("guides", false, "draw only the guides' pictures, such as the layout diagrams")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flag.Args())
	}
	if *capture != "" {
		if *out == "" {
			return fmt.Errorf("-capture needs -out")
		}
		return captureEntry(*capture, *dark, *out)
	}
	if *guides {
		for _, e := range componentref.Guides() {
			if *only != "" && !slices.Contains(strings.Split(*only, ","), e.ID) {
				continue
			}
			if err := pictureIn(*docs, guidePictureDir, e.ID); err != nil {
				return err
			}
		}
		return nil
	}
	var ids []string
	if *only != "" {
		ids = strings.Split(*only, ",")
	}
	return write(writeOptions{Docs: *docs, UI: *uiDir, Only: ids, Pictures: !*noPictures})
}
