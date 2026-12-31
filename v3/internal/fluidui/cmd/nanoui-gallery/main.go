package main

import (
	"log"
	"os"

	"github.com/wailsapp/wails/v3/internal/fluidui/internal/nanouiexamples"
)

func main() {
	if err := nanouiexamples.Run(nanouiexamples.Gallery()); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
