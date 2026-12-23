package constructor

import (
	"testing"

	"gopkg.in/yaml.v3"
)

// A project builds macOS or Linux without cgo where its target, or failing that its
// build, sets CGO_ENABLED to 0, the way Wake's planner reads it.
func TestTheSystemsBuiltWithoutCGo(t *testing.T) {
	cases := []struct {
		name, yaml    string
		darwin, linux bool
	}{
		{"nothing set", "build:\n  output: bin\n", false, false},
		{"the build", "build:\n  environment:\n    CGO_ENABLED: \"0\"\n", true, true},
		{"unquoted", "build:\n  environment:\n    CGO_ENABLED: 0\n", true, true},
		{"one target", "targets:\n  linux/amd64:\n    environment:\n      CGO_ENABLED: \"0\"\n", false, true},
		{"a target puts it back", "build:\n  environment:\n    CGO_ENABLED: \"0\"\ntargets:\n  darwin/arm64:\n    environment:\n      CGO_ENABLED: \"1\"\n", false, true},
		{"a target's environment replaces the build's", "build:\n  environment:\n    CGO_ENABLED: \"0\"\ntargets:\n  darwin/arm64:\n    environment:\n      FOO: bar\n", false, true},
	}
	for _, c := range cases {
		var document map[string]any
		if err := yaml.Unmarshal([]byte(c.yaml), &document); err != nil {
			t.Fatal(err)
		}
		got := manifestProject(document).GoOnly
		if got["darwin"] != c.darwin || got["linux"] != c.linux {
			t.Errorf("%s: Go only %v, want darwin %v and linux %v", c.name, got, c.darwin, c.linux)
		}
	}
}
