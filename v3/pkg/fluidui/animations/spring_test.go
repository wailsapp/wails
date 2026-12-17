package animations

import (
	"math"
	"testing"
)

func TestSpringReachesTarget(t *testing.T) {
	s := NewSpringSolver(SpringDefault(), 0, 100, 0)
	value, velocity := s.Sample(s.Duration())
	near(t, value, 100, .5)
	if math.Abs(velocity) > 1 {
		t.Fatalf("velocity at rest = %v", velocity)
	}
	if !s.Settled(s.Duration()) {
		t.Fatal("spring should be settled at its reported duration")
	}
}

func TestSpringUnderdampedOvershoots(t *testing.T) {
	s := NewSpringSolver(SpringGentle(), 0, 100, 0)
	peak := 0.0
	for i := 0; i <= 120; i++ {
		v, _ := s.Sample(float64(i) / 120 * 1.5)
		peak = math.Max(peak, v)
	}
	if peak <= 100.5 {
		t.Fatalf("gentle spring peak = %v, want overshoot", peak)
	}
}

func TestSpringCriticalAndOverdampedDoNotOvershoot(t *testing.T) {
	critical := Spring{Stiffness: 100, Damping: 20, Mass: 1}
	over := Spring{Stiffness: 100, Damping: 60, Mass: 1}
	for name, spring := range map[string]Spring{"critical": critical, "over": over} {
		s := NewSpringSolver(spring, 0, 100, 0)
		for i := 0; i <= 600; i++ {
			v, _ := s.Sample(float64(i) / 120)
			if v > 100.5 {
				t.Fatalf("%s spring overshot to %v", name, v)
			}
		}
	}
}

func TestSpringVelocityCarry(t *testing.T) {
	// A spring started with positive velocity should move towards the target
	// faster than one started from rest.
	rest := NewSpringSolver(SpringDefault(), 0, 100, 0)
	moving := NewSpringSolver(SpringDefault(), 0, 100, 800)
	a, _ := rest.Sample(.05)
	b, _ := moving.Sample(.05)
	if b <= a {
		t.Fatalf("velocity carry did not advance the spring: rest=%v moving=%v", a, b)
	}
}

func TestSpringsNormalizeBadSettings(t *testing.T) {
	s := NewSpringSolver(Spring{Stiffness: -1, Damping: math.NaN(), Mass: 0, Velocity: math.Inf(1), RestDelta: -2}, 0, 1, math.NaN())
	v, _ := s.Sample(.1)
	if math.IsNaN(v) || math.IsInf(v, 0) {
		t.Fatalf("normalised spring produced %v", v)
	}
}
