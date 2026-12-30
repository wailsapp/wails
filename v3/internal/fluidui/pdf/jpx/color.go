// Copyright 2025 go-jpeg2000 Authors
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

package jpx

import "image"

// applyRCT applies the inverse reversible color transform (ITU-T T.800 G.2).
func applyRCT(y, cb, cr [][]int32) (r, g, b [][]int32) {
	height := len(y)
	if height == 0 {
		return nil, nil, nil
	}
	width := len(y[0])
	r = make([][]int32, height)
	g = make([][]int32, height)
	b = make([][]int32, height)
	for row := 0; row < height; row++ {
		r[row] = make([]int32, width)
		g[row] = make([]int32, width)
		b[row] = make([]int32, width)
		for col := 0; col < width; col++ {
			yy := y[row][col]
			cbv := cb[row][col]
			crv := cr[row][col]
			gv := yy - ((cbv + crv) >> 2)
			r[row][col] = crv + gv
			g[row][col] = gv
			b[row][col] = cbv + gv
		}
	}
	return r, g, b
}

// applyICT applies the inverse irreversible color transform (ITU-T T.800 G.2).
func applyICT(y, cb, cr [][]float64) (r, g, b [][]float64) {
	height := len(y)
	if height == 0 {
		return nil, nil, nil
	}
	width := len(y[0])
	r = make([][]float64, height)
	g = make([][]float64, height)
	b = make([][]float64, height)
	const (
		crToR = 1.402
		cbToG = -0.344136
		crToG = -0.714136
		cbToB = 1.772
	)
	for row := 0; row < height; row++ {
		r[row] = make([]float64, width)
		g[row] = make([]float64, width)
		b[row] = make([]float64, width)
		for col := 0; col < width; col++ {
			yy := y[row][col]
			cbv := cb[row][col]
			crv := cr[row][col]
			r[row][col] = crv*crToR + yy
			g[row][col] = cbv*cbToG + (crv*crToG + yy)
			b[row][col] = cbv*cbToB + yy
		}
	}
	return r, g, b
}

func clampToUint8(v int32) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

func clampFloat(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v + 0.5)
}

func getComponentSample(comp [][]int32, x, y, outWidth, outHeight int) int32 {
	compHeight := len(comp)
	if compHeight == 0 {
		return 0
	}
	compWidth := len(comp[0])
	if compWidth == 0 {
		return 0
	}
	compY, compX := y, x
	if compHeight < outHeight {
		compY = y * compHeight / outHeight
	}
	if compWidth < outWidth {
		compX = x * compWidth / outWidth
	}
	if compY >= compHeight {
		compY = compHeight - 1
	}
	if compX >= compWidth {
		compX = compWidth - 1
	}
	return comp[compY][compX]
}

func convertToRGBA(components [][][]int32, width, height int, bitDepths []int, signed []bool, reversible bool) *image.RGBA {
	_ = signed
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	getBitDepth := func(c int) int {
		if c < len(bitDepths) && bitDepths[c] > 0 {
			return bitDepths[c]
		}
		return 8
	}
	getOffset := func(c int) int32 {
		return int32(1 << (getBitDepth(c) - 1))
	}
	if len(components) == 1 || len(components) == 2 {
		gray := components[0]
		bitDepth := getBitDepth(0)
		offset := getOffset(0)
		maxVal := int32((1 << bitDepth) - 1)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				val := getComponentSample(gray, x, y, width, height) + offset
				if bitDepth != 8 {
					val = (val*255 + maxVal/2) / maxVal
				}
				g := clampToUint8(val)
				idx := img.PixOffset(x, y)
				img.Pix[idx], img.Pix[idx+1], img.Pix[idx+2], img.Pix[idx+3] = g, g, g, 255
			}
		}
		return img
	}
	var rComp, gComp, bComp [][]int32
	if reversible && sameShape(components[0], components[1]) && sameShape(components[0], components[2]) {
		rComp, gComp, bComp = applyRCT(components[0], components[1], components[2])
	} else {
		rComp, gComp, bComp = components[0], components[1], components[2]
	}
	rBits, gBits, bBits := getBitDepth(0), getBitDepth(1), getBitDepth(2)
	rOff, gOff, bOff := getOffset(0), getOffset(1), getOffset(2)
	rMax, gMax, bMax := int32((1<<rBits)-1), int32((1<<gBits)-1), int32((1<<bBits)-1)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			rv := getComponentSample(rComp, x, y, width, height) + rOff
			gv := getComponentSample(gComp, x, y, width, height) + gOff
			bv := getComponentSample(bComp, x, y, width, height) + bOff
			if rBits != 8 {
				rv = (rv*255 + rMax/2) / rMax
			}
			if gBits != 8 {
				gv = (gv*255 + gMax/2) / gMax
			}
			if bBits != 8 {
				bv = (bv*255 + bMax/2) / bMax
			}
			idx := img.PixOffset(x, y)
			img.Pix[idx], img.Pix[idx+1], img.Pix[idx+2], img.Pix[idx+3] = clampToUint8(rv), clampToUint8(gv), clampToUint8(bv), 255
		}
	}
	return img
}

func sameShape(a, b [][]int32) bool {
	if len(a) == 0 || len(b) == 0 || len(a) != len(b) || len(a[0]) != len(b[0]) {
		return false
	}
	return true
}

func convertToRGBAFloat(components [][][]float64, width, height int, bitDepths []int, signed []bool) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	getBitDepth := func(c int) int {
		if c < len(bitDepths) && bitDepths[c] > 0 {
			return bitDepths[c]
		}
		return 8
	}
	getOffsetAndScale := func(c int) (float64, float64) {
		bitDepth := getBitDepth(c)
		offset := float64(uint(1) << (bitDepth - 1))
		scale := 1.0
		if bitDepth != 8 {
			scale = 255.0 / float64((uint(1)<<uint(bitDepth))-1)
		}
		return offset, scale
	}
	if len(components) == 1 {
		gray := components[0]
		offset, scale := getOffsetAndScale(0)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				g := clampFloat((gray[y][x] + offset) * scale)
				idx := img.PixOffset(x, y)
				img.Pix[idx], img.Pix[idx+1], img.Pix[idx+2], img.Pix[idx+3] = g, g, g, 255
			}
		}
		return img
	}
	if len(components) >= 3 {
		bitDepth := getBitDepth(0)
		yOffset := float64(uint(1) << uint(bitDepth-1))
		yComp := components[0]
		yShifted := make([][]float64, len(yComp))
		for i := range yComp {
			yShifted[i] = make([]float64, len(yComp[i]))
			for j := range yComp[i] {
				yShifted[i][j] = yComp[i][j] + yOffset
			}
		}
		rComp, gComp, bComp := applyICT(yShifted, components[1], components[2])
		rScale := 1.0
		gScale := 1.0
		bScale := 1.0
		if getBitDepth(0) != 8 {
			rScale = 255.0 / float64((uint(1)<<uint(getBitDepth(0)))-1)
		}
		if getBitDepth(1) != 8 {
			gScale = 255.0 / float64((uint(1)<<uint(getBitDepth(1)))-1)
		}
		if getBitDepth(2) != 8 {
			bScale = 255.0 / float64((uint(1)<<uint(getBitDepth(2)))-1)
		}
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				idx := img.PixOffset(x, y)
				img.Pix[idx] = clampFloat(rComp[y][x] * rScale)
				img.Pix[idx+1] = clampFloat(gComp[y][x] * gScale)
				img.Pix[idx+2] = clampFloat(bComp[y][x] * bScale)
				img.Pix[idx+3] = 255
			}
		}
	}
	return img
}
