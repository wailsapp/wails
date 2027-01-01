package pipeline

import (
	"slices"

	"github.com/wailsapp/wails/v3/internal/wake/events"
)

// SkipError is what a Handler returns for a step that cannot happen here and costs
// the build nothing else, as an installer does when its compiler is missing. What
// needs the step stands down with it, the rest carries on, and the build succeeds.
type SkipError struct{ Reason string }

func (e *SkipError) Error() string { return e.Reason }

// Skip stands a step down, saying why in words for the person running the build.
func Skip(reason string) error { return &SkipError{Reason: reason} }

// SkipChecker is a Handler that can say a step would stand down, without doing any of
// it, so that a plan can show that before the build.
type SkipChecker interface {
	WouldSkip(Node) string
}

// StepOf is how a node is described outside Wake.
func StepOf(node Node) events.Step {
	step := events.Step{ID: string(node.Key), Kind: string(node.Kind), Label: node.Label, Scope: string(node.Scope), Output: node.Output}
	switch spec := node.Spec.(type) {
	case CompileSpec:
		step.Target = spec.TargetOS + "/" + spec.TargetArch
	case PackageSpec:
		step.Target = spec.TargetOS + "/" + spec.TargetArch
		if node.Kind == PackageArtifact {
			step.Format = spec.Format
		}
	case SignSpec:
		step.Target = spec.TargetOS + "/" + spec.TargetArch
	case AssetsSpec:
		step.Target = spec.TargetOS + "/" + spec.TargetArch
	}
	if step.Target == "" && node.Artifact.Target.OS != "" {
		step.Target = node.Artifact.Target.OS + "/" + node.Artifact.Target.Arch
	}
	for _, dependency := range node.Dependencies {
		step.DependsOn = append(step.DependsOn, string(dependency))
	}
	return step
}

// planSteps says what a plan will do, in the order of its keys.
func planSteps(plan Plan) []events.Step {
	steps := make([]events.Step, 0, len(plan.Nodes))
	for _, node := range plan.Nodes {
		steps = append(steps, StepOf(node))
	}
	slices.SortFunc(steps, func(left, right events.Step) int {
		if left.ID < right.ID {
			return -1
		}
		return 1
	})
	return steps
}
