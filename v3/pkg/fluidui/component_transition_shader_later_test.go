package fluidui

import (
	"errors"
	"strings"
	"testing"
)

// TestACustomShaderSetBeforeTheGPUIsCheckedWhenItIs: a window's first content is built
// before its GPU can compile, so a custom transition in it is taken, then compiled when
// the host installs the validator. One that does not compile becomes a fade, and says so.
func TestACustomShaderSetBeforeTheGPUIsCheckedWhenItIs(t *testing.T) {
	app := NewUI()
	defer app.Close()
	custom := func(source string) ComponentTransitionSpec {
		return ComponentTransitionSpec{Effect: TransitionCustom, Timing: Transition{Duration: .5}, Shader: &TransitionShader{Name: source, Source: source}}
	}
	for _, id := range []string{"good", "bad"} {
		if err := app.Add(&Widget{ID: id, Kind: FlexKind}); err != nil {
			t.Fatal(err)
		}
		if err := app.ConfigureComponentTransition(id, custom(id)); err != nil {
			t.Fatalf("%s before the GPU is ready: %v", id, err)
		}
	}
	err := app.SetTransitionShaderValidator(func(shader *TransitionShader) error {
		if shader.Source == "bad" {
			return errors.New("does not compile")
		}
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), `"bad"`) || strings.Contains(err.Error(), `"good"`) {
		t.Fatalf("validating what was set before: %v", err)
	}
	if got := app.byID["good"].ComponentTransition.Effect; got != TransitionCustom {
		t.Fatalf("a shader that compiles became %q", got)
	}
	if got := app.byID["bad"].ComponentTransition; got.Effect != TransitionFade || got.Shader != nil {
		t.Fatalf("a shader that does not compile stayed %+v", got)
	}
	// From now on a shader is compiled as it is set.
	if err := app.ConfigureComponentTransition("good", custom("bad")); err == nil {
		t.Fatal("a shader set after the validator was not compiled")
	}
}
