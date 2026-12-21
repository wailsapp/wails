package fluidui

import "testing"

func TestTabsCarryAToolbarAfterTheirTabs(t *testing.T) {
	app := NewUI()
	ran := false
	tabs := idTabs("t").Tab("a", "Threads").Tab("b", "Console").TabsToolbar(idButton("resume", "Resume").OnClick(func() { ran = true }).Size(80, 28)).WithBounds(Rect{W: 600, H: 200})
	if err := app.AddTree(tabs); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 600, H: 200}); err != nil {
		t.Fatal(err)
	}
	resume, console := app.worldBounds(app.byID["resume"]), app.worldBounds(app.byID["t::tab:b"])
	if resume.X < console.X+console.W || resume.Y > console.Y+console.H || resume.Y+resume.H < console.Y {
		t.Fatalf("the toolbar at %v is not after the last tab %v in the strip", resume, console)
	}
	app.PointerDown(resume.X+4, resume.Y+4)
	app.PointerUp(resume.X+4, resume.Y+4)
	if !ran {
		t.Fatal("the toolbar's button did nothing")
	}
}
