package appflags

import (
	"flag"
	"io"
	"testing"
)

func TestIsSetDistinguishesExplicitDefault(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want bool
	}{
		{"omitted", nil, false},
		{"other flag", []string{"--frames=2"}, false},
		{"equal default", []string{"--scale=2"}, true},
		{"separate argument", []string{"--scale", "2"}, true},
		{"different value", []string{"-scale=1.25"}, true},
		{"repeated", []string{"--scale=1", "--scale=2"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			flags := flag.NewFlagSet("demo", flag.ContinueOnError)
			flags.SetOutput(io.Discard)
			flags.Float64("scale", 2, "render density")
			flags.Int("frames", 0, "update limit")
			if err := flags.Parse(tc.args); err != nil {
				t.Fatal(err)
			}
			if got := IsSet(flags, "scale"); got != tc.want {
				t.Fatalf("explicit scale = %v, want %v", got, tc.want)
			}
		})
	}
}
