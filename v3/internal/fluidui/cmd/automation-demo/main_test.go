package main

import "testing"

func TestRehearsalScaleFactoryPreservesViewportAndPublishesOnSuccess(t *testing.T) {
	for _, automatic := range []bool{false, true} {
		game, err := newRehearsalGame(1.25, automatic, 3)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(game.Renderer.Close)
		wantScale := 1.25
		if automatic {
			wantScale = 0
		}
		if game.RenderScale != wantScale || game.Width != rehearsalWidth || game.Height != rehearsalHeight {
			t.Fatalf("incorrect initial scale policy or viewport: scale=%g size=%dx%d", game.RenderScale, game.Width, game.Height)
		}
		previous := game.GPUFrame()
		next, err := game.ResizeRendererWithScale(rehearsalWidth, rehearsalHeight, 2)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(next.Close)
		current := game.GPUFrame()
		if current == previous || current.Bounds().Dx() != rehearsalWidth*2 || current.Bounds().Dy() != rehearsalHeight*2 || next.Scale() != 2 {
			t.Fatal("factory did not publish the replacement at the requested density")
		}
		if _, err := game.ResizeRendererWithScale(0, rehearsalHeight, 2); err == nil || game.GPUFrame() != current {
			t.Fatal("failed allocation replaced the last successful GPU target")
		}
	}
}
