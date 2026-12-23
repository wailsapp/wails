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

// This file contains scalar inverse wavelet synthesis. JPEG 2000 uses the
// reversible 5/3 filter for lossless codestreams and the irreversible 9/7
// filter for lossy codestreams (ITU-T T.800 Annex F).

// WaveletType indicates the wavelet filter used.
type WaveletType int

const (
	Wavelet53 WaveletType = iota
	Wavelet97
)

const (
	lift97Alpha   float64 = -1.586134342059924
	lift97Beta    float64 = -0.052980118572961
	lift97Gamma   float64 = 0.882911075530934
	lift97Delta   float64 = 0.443506852043971
	lift97K       float64 = 1.230174104914001
	lift97TwoInvK float64 = 2.0 / 1.230174104914001
)

// ResBounds holds resolution-level bounds for DWT synthesis. X0 and Y0 are
// image-space origins used to determine lifting parity for tiles at odd
// coordinates.
type ResBounds struct {
	Width, Height int
	X0, Y0        int
}

func split53(n, phase int) (sn, dn int) {
	if phase == 0 {
		return (n + 1) / 2, n / 2
	}
	return n / 2, (n + 1) / 2
}

// synthesize1D53 performs the inverse 5/3 transform on data laid out as
// [low | high]. phase selects which sample parity starts the signal.
func synthesize1D53(data []int32, phase int) {
	n := len(data)
	if n <= 1 {
		if n == 1 && phase == 1 {
			data[0] /= 2
		}
		return
	}
	sn, dn := split53(n, phase)
	if sn == 0 || dn == 0 {
		if phase == 1 && sn == 0 && dn == 1 {
			data[0] /= 2
		}
		return
	}
	low := make([]int32, sn)
	high := make([]int32, dn)
	copy(low, data[:sn])
	copy(high, data[sn:sn+dn])

	clamp := func(v, max int) int {
		if v < 0 {
			return 0
		}
		if v > max {
			return max
		}
		return v
	}
	// Inverse update: low-pass samples are corrected by neighbouring
	// high-pass samples.
	for i := 0; i < sn; i++ {
		var a, b int
		if phase == 0 {
			a, b = i-1, i
		} else {
			a, b = i, i+1
		}
		low[i] -= (high[clamp(a, dn-1)] + high[clamp(b, dn-1)] + 2) >> 2
	}
	// Inverse predict: high-pass samples are corrected by neighbouring
	// low-pass samples.
	for i := 0; i < dn; i++ {
		var a, b int
		if phase == 0 {
			a, b = i, i+1
		} else {
			a, b = i-1, i
		}
		high[i] += (low[clamp(a, sn-1)] + low[clamp(b, sn-1)]) >> 1
	}
	interleave53(data, low, high, phase)
}

func interleave53(dst []int32, low, high []int32, phase int) {
	sn, dn := len(low), len(high)
	minN := sn
	if dn < minN {
		minN = dn
	}
	if phase == 0 {
		for i := 0; i < minN; i++ {
			dst[2*i], dst[2*i+1] = low[i], high[i]
		}
		for i := dn; i < sn; i++ {
			dst[2*i] = low[i]
		}
		for i := sn; i < dn; i++ {
			dst[2*i+1] = high[i]
		}
		return
	}
	for i := 0; i < minN; i++ {
		dst[2*i], dst[2*i+1] = high[i], low[i]
	}
	for i := dn; i < sn; i++ {
		dst[2*i+1] = low[i]
	}
	for i := sn; i < dn; i++ {
		dst[2*i] = high[i]
	}
}

func liftStep97(target, neighbor []float64, coeff float64, phase int) {
	if len(target) == 0 || len(neighbor) == 0 {
		return
	}
	start := 0
	if phase == 1 {
		target[0] -= coeff * (neighbor[0] + neighbor[0])
		start = 1
	}
	clamp := func(v int) int {
		if v < 0 {
			return 0
		}
		if v >= len(neighbor) {
			return len(neighbor) - 1
		}
		return v
	}
	for i := start; i < len(target); i++ {
		var a, b int
		if phase == 0 {
			a, b = i, i+1
		} else {
			a, b = i-1, i
		}
		target[i] -= coeff * (neighbor[clamp(a)] + neighbor[clamp(b)])
	}
}

func synthesize1D97(data []float64, phase int) {
	n := len(data)
	if n <= 1 {
		return
	}
	sn, dn := split53(n, phase)
	if sn == 0 || dn == 0 {
		return
	}
	low := make([]float64, sn)
	high := make([]float64, dn)
	copy(low, data[:sn])
	copy(high, data[sn:sn+dn])
	for i := range low {
		low[i] *= lift97K
	}
	for i := range high {
		high[i] *= lift97TwoInvK
	}
	liftStep97(low, high, lift97Delta, 1-phase)
	liftStep97(high, low, lift97Gamma, phase)
	liftStep97(low, high, lift97Beta, 1-phase)
	liftStep97(high, low, lift97Alpha, phase)

	minN := sn
	if dn < minN {
		minN = dn
	}
	if phase == 0 {
		for i := 0; i < minN; i++ {
			data[2*i], data[2*i+1] = low[i], high[i]
		}
		for i := dn; i < sn; i++ {
			data[2*i] = low[i]
		}
		for i := sn; i < dn; i++ {
			data[2*i+1] = high[i]
		}
		return
	}
	for i := 0; i < minN; i++ {
		data[2*i], data[2*i+1] = high[i], low[i]
	}
	for i := dn; i < sn; i++ {
		data[2*i+1] = low[i]
	}
	for i := sn; i < dn; i++ {
		data[2*i] = high[i]
	}
}

// Synthesize2D_53 performs the inverse 5/3 transform using level dimensions
// derived from width, height and levels.
func Synthesize2D_53(coeffs [][]int32, width, height, levels int) {
	if levels < 1 {
		return
	}
	resDims := make([]ResBounds, levels+1)
	resDims[0] = ResBounds{Width: ceilShift(width, levels), Height: ceilShift(height, levels)}
	for i := 1; i <= levels; i++ {
		resDims[i] = ResBounds{Width: ceilShift(width, levels-i), Height: ceilShift(height, levels-i)}
	}
	Synthesize2D_53_WithDims(coeffs, resDims)
}

// Synthesize2D_53_WithDims performs the inverse 5/3 transform using explicit
// resolution bounds.
func Synthesize2D_53_WithDims(coeffs [][]int32, resDims []ResBounds) {
	levels := len(resDims) - 1
	if levels < 1 {
		return
	}
	for level := levels; level >= 1; level-- {
		res := resDims[levels-level+1]
		w, h := res.Width, res.Height
		casH, casV := parity(res.X0), parity(res.Y0)
		for y := 0; y < h && y < len(coeffs); y++ {
			if w <= len(coeffs[y]) {
				synthesize1D53(coeffs[y][:w], casH)
			}
		}
		if h == 0 || w == 0 {
			continue
		}
		col := make([]int32, h)
		for x := 0; x < w; x++ {
			for y := 0; y < h && y < len(coeffs); y++ {
				col[y] = coeffs[y][x]
			}
			synthesize1D53(col, casV)
			for y := 0; y < h && y < len(coeffs); y++ {
				coeffs[y][x] = col[y]
			}
		}
	}
}

// Synthesize2D_97 performs the inverse 9/7 transform using level dimensions
// derived from width, height and levels.
func Synthesize2D_97(coeffs [][]float64, width, height, levels int) {
	if levels < 1 {
		return
	}
	resDims := make([]ResBounds, levels+1)
	resDims[0] = ResBounds{Width: ceilShift(width, levels), Height: ceilShift(height, levels)}
	for i := 1; i <= levels; i++ {
		resDims[i] = ResBounds{Width: ceilShift(width, levels-i), Height: ceilShift(height, levels-i)}
	}
	Synthesize2D_97_WithDims(coeffs, resDims)
}

// Synthesize2D_97_WithDims performs the inverse 9/7 transform using explicit
// resolution bounds.
func Synthesize2D_97_WithDims(coeffs [][]float64, resDims []ResBounds) {
	levels := len(resDims) - 1
	if levels < 1 {
		return
	}
	for level := levels; level >= 1; level-- {
		res := resDims[levels-level+1]
		w, h := res.Width, res.Height
		casH, casV := parity(res.X0), parity(res.Y0)
		for y := 0; y < h && y < len(coeffs); y++ {
			if w <= len(coeffs[y]) {
				synthesize1D97(coeffs[y][:w], casH)
			}
		}
		if h == 0 || w == 0 {
			continue
		}
		col := make([]float64, h)
		for x := 0; x < w; x++ {
			for y := 0; y < h && y < len(coeffs); y++ {
				col[y] = coeffs[y][x]
			}
			synthesize1D97(col, casV)
			for y := 0; y < h && y < len(coeffs); y++ {
				coeffs[y][x] = col[y]
			}
		}
	}
}

func parity(v int) int {
	if v < 0 {
		return 1
	}
	return v & 1
}

func ceilShift(v, shift int) int {
	if shift <= 0 {
		return v
	}
	return (v + (1 << uint(shift)) - 1) >> uint(shift)
}
