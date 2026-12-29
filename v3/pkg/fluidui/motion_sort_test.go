package fluidui

import (
	"image/color"
	"math/rand"
	"reflect"
	"slices"
	"testing"
)

func TestMotionDepthPermutationMatchesFullParticleSort(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for _, count := range []int{0, 1, 2, 3, 64, 1800, 12000, 16384} {
		particles := make([]motionParticle, count)
		for i := range particles {
			particles[i] = motionParticle{
				index: i, depth: float64(rng.Intn(32)) / 16, radius: rng.Float64(),
				point: [2]float64{rng.Float64(), rng.Float64()}, trail: [2]float64{rng.Float64(), rng.Float64()},
				color: color.NRGBA{R: byte(i), G: byte(i >> 8), A: 255},
			}
		}
		rng.Shuffle(count, func(i, j int) { particles[i], particles[j] = particles[j], particles[i] })
		want := slices.Clone(particles)
		slices.SortFunc(want, func(a, b motionParticle) int {
			if a.depth < b.depth {
				return -1
			}
			if a.depth > b.depth {
				return 1
			}
			return a.index - b.index
		})
		sortMotionParticles(particles)
		if !reflect.DeepEqual(particles, want) {
			t.Fatalf("compact depth sort changed particle data or stable depth/index ordering at %d particles", count)
		}
	}
}
