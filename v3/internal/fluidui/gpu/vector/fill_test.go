// Copyright 2026 The Ebitengine Authors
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

package vector_test

import (
	"bytes"
	"image/color"
	"runtime"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/vector"
)

// waitForEmptyFillPathsStates waits until the pending fill states of collected images are released.
func waitForEmptyFillPathsStates(t *testing.T) bool {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for {
		runtime.GC()
		if vector.FillPathsStateCount() == 0 && vector.CallbackTokenCount() == 0 {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(time.Millisecond)
	}
}

func TestFillPathDoesNotRetainDestination(t *testing.T) {
	// Images that other tests left behind might still be registered. Wait for them to be released.
	if !waitForEmptyFillPathsStates(t) {
		t.Skip("the states of the other tests are not released")
	}

	func() {
		dst := gpu.NewImage(16, 16)
		var path vector.Path
		path.MoveTo(0, 0)
		path.LineTo(16, 0)
		path.LineTo(16, 16)
		path.Close()
		op := &vector.DrawPathOptions{}
		op.ColorScale.ScaleWithColor(color.White)
		vector.FillPath(dst, &path, nil, op)

		if got, want := vector.FillPathsStateCount(), 1; got != want {
			t.Errorf("vector.FillPathsStateCount(): got: %d, want: %d", got, want)
		}
		if got, want := vector.CallbackTokenCount(), 1; got != want {
			t.Errorf("vector.CallbackTokenCount(): got: %d, want: %d", got, want)
		}

		runtime.KeepAlive(dst)
	}()

	// The destination image is no longer used. The states must be released after the image is collected.
	if !waitForEmptyFillPathsStates(t) {
		t.Errorf("the states must be released after the destination image is collected: fill paths states: %d, callback tokens: %d", vector.FillPathsStateCount(), vector.CallbackTokenCount())
	}
}

func TestStencilFanReturnsToOrigin(t *testing.T) {
	draw := func(collapsed bool) []byte {
		dst := gpu.NewImage(24, 24)
		defer dst.Dispose()
		var path vector.Path
		path.MoveTo(12, 12)
		path.LineTo(2, 12)
		if collapsed {
			path.QuadTo(1, 4, 2, 12)
			path.QuadTo(2, 12, 12, 2)
		} else {
			path.LineTo(12, 2)
		}
		path.LineTo(12, 12)
		path.LineTo(22, 12)
		path.LineTo(12, 22)
		vector.FillPath(dst, &path, nil, &vector.DrawPathOptions{AntiAlias: true})
		pixels := make([]byte, 24*24*4)
		dst.ReadPixels(pixels)
		return pixels
	}
	want, got := draw(false), draw(true)
	if !bytes.Equal(want, got) || got[(9*24+9)*4+3] == 0 || got[(15*24+15)*4+3] == 0 {
		t.Fatal("collapsed edges changed stencil coverage")
	}
}
