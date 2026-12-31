// Copyright 2020 The Ebiten Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package testing

import (
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

type game struct {
	m    *testing.M
	code int
}

func (g *game) Update() error {
	g.code = g.m.Run()
	return gpu.Termination
}

func (*game) Draw(*gpu.Image) {
}

func (*game) Layout(int, int) (int, int) {
	return 320, 240
}

func MainWithRunLoop(m *testing.M) {
	// FluidUI: these tests draw on a GPU through a window. On a Linux or BSD machine
	// with no display (a CI runner, an SSH session) there is none to open, so the
	// package is skipped there unless FLUIDUI_NATIVE_TESTS=1 insists.
	if noDisplay() && os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		fmt.Fprintln(os.Stderr, "skipping GPU tests: no display (set FLUIDUI_NATIVE_TESTS=1 to run them anyway)")
		os.Exit(0)
	}
	// Run an Ebiten process so that (*Image).At is available.
	g := &game{
		m:    m,
		code: 1,
	}
	if err := gpu.RunGame(g); err != nil {
		panic(err)
	}
	if g.code != 0 {
		os.Exit(g.code)
	}
}

// noDisplay reports a Unix desktop session with neither an X11 nor a Wayland display.
func noDisplay() bool {
	switch runtime.GOOS {
	case "linux", "freebsd", "netbsd", "openbsd":
		return os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == ""
	}
	return false
}
