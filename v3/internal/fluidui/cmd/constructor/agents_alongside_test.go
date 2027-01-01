package main

import (
	"errors"
	"image"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type countingAutomation struct {
	updates, captures, failures int
	wants, changed, owns        bool
}

func (c *countingAutomation) Update(*fluidui.UI) bool        { c.updates++; return c.changed }
func (c *countingAutomation) NeedsFrame(time.Time) bool      { return c.wants }
func (c *countingAutomation) Capture(*image.RGBA, time.Time) { c.captures++ }
func (c *countingAutomation) CaptureFailed(error)            { c.failures++ }
func (c *countingAutomation) OwnsPointer() bool              { return c.owns }

// Opening the agent server must not starve the automation the window already had, such
// as WAILS_FLUIDUI_MCP's: both are updated, and each gets the frames it asks for.
func TestTheAgentServerRunsAlongsideTheWindowsAutomation(t *testing.T) {
	agent := &countingAutomation{}
	if alongside(nil, agent) != agent {
		t.Fatal("with nothing before it, the agent's automation is the window's")
	}
	before := &countingAutomation{changed: true, wants: true, owns: true}
	both := alongside(before, agent)
	if !both.Update(nil) || before.updates != 1 || agent.updates != 1 {
		t.Fatalf("both should update, and a change in either redraws: %+v %+v", before, agent)
	}
	if !both.NeedsFrame(time.Now()) {
		t.Fatal("a frame one of them wants is needed")
	}
	both.Capture(image.NewRGBA(image.Rect(0, 0, 1, 1)), time.Now())
	if before.captures != 1 || agent.captures != 0 {
		t.Fatalf("only the one that asked gets the frame: %+v %+v", before, agent)
	}
	both.CaptureFailed(errors.New("too big"))
	if before.failures != 1 || agent.failures != 1 {
		t.Fatal("both hear that a capture failed")
	}
	if owner, ok := both.(interface{ OwnsPointer() bool }); !ok || !owner.OwnsPointer() {
		t.Fatal("either may hold the pointer")
	}
}
