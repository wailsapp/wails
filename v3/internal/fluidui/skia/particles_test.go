//go:build linux || darwin || windows

package skia

import (
	"bytes"
	"math"
	"testing"
)

func drawParticleReference(s *Surface, particles []Particle) {
	for _, p := range particles {
		if p.Flags&ParticleTrail != 0 {
			alpha := uint32(float64(p.Color>>24) * .2)
			s.Line([][2]float64{p.TrailEnd, p.Trail, {p.X, p.Y}}, p.Radius*1.35, p.Color&0xffffff|alpha<<24)
		}
		if p.Flags&ParticleGlow != 0 {
			radius := p.Radius * 2.8
			s.Fill(Box{p.X - radius, p.Y - radius, radius * 2, radius * 2}, radius, p.Color&0xffffff|28<<24)
		}
		s.Fill(Box{p.X - p.Radius, p.Y - p.Radius, p.Radius * 2, p.Radius * 2}, p.Radius, p.Color)
	}
}

func TestParticleBatchMatchesIndividualDraws(t *testing.T) {
	batched := imageTestSurface(t, 96, 64)
	reference := imageTestSurface(t, 96, 64)
	if batched.api.DrawParticles == nil {
		t.Skip("rebuild local Skia library for particle batch ABI")
	}
	particles := []Particle{
		{X: 20.37, Y: 20.45, Radius: 4.7, Color: 0xffffffff, Trail: [2]float64{18.24, 14.25}, TrailEnd: [2]float64{10.54, 11.15}, Flags: ParticleTrail | ParticleGlow},
		{X: 24.78, Y: 21.49, Radius: 5.3, Color: 0xffdf0000, Trail: [2]float64{30.14, 16.18}, TrailEnd: [2]float64{43.57, 5.76}, Flags: ParticleTrail | ParticleGlow},
		{X: 50.89, Y: 23.27, Radius: 6.25, Color: 0xff0000ff, Flags: ParticleGlow},
		{X: 49.74, Y: 26.97, Radius: 4.31, Color: 0x80ffffff, Flags: ParticleGlow},
		{X: 3.24, Y: 3.35, Radius: 3.54, Color: 0xffdf0000},
	}
	for _, scale := range []float64{1, 1.25} {
		batched.Clear(0xff071016)
		reference.Clear(0xff071016)
		batched.Clip(Box{0, 0, 96, 64}, 9, func() {
			batched.At(0, 0, scale, func() {
				if err := batched.DrawParticles(particles); err != nil {
					t.Fatal(err)
				}
			})
		})
		reference.Clip(Box{0, 0, 96, 64}, 9, func() {
			reference.At(0, 0, scale, func() { drawParticleReference(reference, particles) })
		})
		got, want := batched.Image(), reference.Image()
		if !bytes.Equal(got.Pix, want.Pix) {
			for y := 0; y < 64; y++ {
				for x := 0; x < 96; x++ {
					if got.RGBAAt(x, y) != want.RGBAAt(x, y) {
						t.Fatalf("batch changed scale %g pixel (%d,%d): %v vs %v", scale, x, y, got.RGBAAt(x, y), want.RGBAAt(x, y))
					}
				}
			}
		}
	}
	// Callers may immediately mutate/release the source batch.
	particles[0].Color = 0xff00ff00
	if err := batched.DrawParticles(particles[:1]); err != nil {
		t.Fatal(err)
	}
	if got := batched.Image().RGBAAt(20, 20); got.G != 255 || got.R != 0 || got.B != 0 {
		t.Fatalf("batch retained old particle data: %v", got)
	}
}

func TestParticleBatchValidationAndOptionalABI(t *testing.T) {
	s := imageTestSurface(t, 4, 4)
	if s.api.DrawParticles == nil {
		t.Skip("rebuild local Skia library for particle batch ABI")
	}
	if err := s.DrawParticles(nil); err != nil {
		t.Fatal(err)
	}
	for _, p := range []Particle{
		{Radius: 0}, {Radius: -1}, {Radius: 1, X: math.NaN()}, {Radius: 1, Y: math.Inf(1)},
		{Radius: 1, Trail: [2]float64{1e9, 0}}, {Radius: 1, Flags: 8},
	} {
		if err := s.DrawParticles([]Particle{p}); err == nil {
			t.Fatalf("accepted invalid particle: %+v", p)
		}
	}
	if err := s.DrawParticles(make([]Particle, 16385)); err == nil {
		t.Fatal("accepted an unbounded particle batch")
	}
	api := s.api.DrawParticles
	s.api.DrawParticles = nil
	if err := s.DrawParticles([]Particle{{Radius: 1}}); err == nil {
		t.Fatal("missing optional ABI did not request fallback")
	}
	s.api.DrawParticles = api
	s.Close()
	if err := s.DrawParticles([]Particle{{Radius: 1}}); err == nil {
		t.Fatal("accepted closed destination")
	}
}
