package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"

	"github.com/wailsapp/wails/v3/internal/fluidui/systemprefs"
)

func init() { runtime.LockOSThread() }
func main() {
	p, err := systemprefs.Read()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err = p.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err = json.NewEncoder(os.Stdout).Encode(p); err != nil {
		panic(err)
	}
}
