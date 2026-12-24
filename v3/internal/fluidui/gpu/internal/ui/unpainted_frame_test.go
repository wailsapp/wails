package ui

import "testing"

type reportingTestGame struct {
	directScreenTestGame
	due bool
}

func (g *reportingTestGame) PaintDue() bool { return g.due }

func TestOnlyAFrameThatPaintsNothingIsNotPresented(t *testing.T) {
	screen, resized := &Image{}, &Image{}
	for name, c := range map[string]struct {
		unpainted unpaintedFrame
		due       bool
		presented *Image
		skip      bool
		ask       bool
	}{
		"nothing new":              {unpaintedSkips, false, screen, true, false},
		"something new":            {unpaintedSkips, true, screen, false, false},
		"host needs a picture":     {unpaintedPresents, false, screen, false, false},
		"first frame":              {unpaintedSkips, false, nil, false, false},
		"window changed size":      {unpaintedSkips, false, resized, false, false},
		"poll, nothing new":        {unpaintedPolls, false, screen, true, false},
		"poll, something new":      {unpaintedPolls, true, screen, true, true},
		"poll, window has changed": {unpaintedPolls, false, resized, true, true},
	} {
		t.Run(name, func(t *testing.T) {
			game := &reportingTestGame{directScreenTestGame{direct: true}, c.due}
			ctx := &context{game: game, directScreen: true, screen: screen, presented: c.presented, unpainted: c.unpainted}
			skip, err := ctx.skipsPresent()
			if err != nil || skip != c.skip || ctx.paintDue != c.ask {
				t.Fatalf("skip=%v ask=%v err=%v, want skip=%v ask=%v", skip, ctx.paintDue, err, c.skip, c.ask)
			}
			// A frame is counted unless it is left for the host to ask for.
			if drawn := game.draws == 1; drawn != (c.skip && !c.ask) {
				t.Fatalf("drew %d times", game.draws)
			}
		})
	}
	// A game that cannot say always paints.
	ctx := &context{game: &directScreenTestGame{direct: true}, directScreen: true, screen: screen, presented: screen, unpainted: unpaintedSkips}
	if skip, _ := ctx.skipsPresent(); skip {
		t.Fatal("skipped the frame of a game that does not report")
	}
}
