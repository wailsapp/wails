package main

import (
	"flag"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func commandForTest(t *testing.T, args ...string) (*flag.FlagSet, error) {
	t.Helper()
	previousFlags, previousArgs := flag.CommandLine, os.Args
	defer func() { flag.CommandLine, os.Args = previousFlags, previousArgs }()
	flags := flag.NewFlagSet("liquid-glass", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flag.CommandLine, os.Args = flags, append([]string{"liquid-glass"}, args...)
	return flags, runAtScale(1)
}

func TestCommandRejectsInvalidDimensionsBeforeOpeningWindow(t *testing.T) {
	for _, args := range [][]string{
		{"-width=639"}, {"-width=2401"}, {"-height=519"}, {"-height=1601"},
		{"-scale=0.49"}, {"-scale=2.01"}, {"-scale=NaN"}, {"-scale=+Inf"}, {"-scale=-Inf"},
		{"-frames=-1"}, {"unexpected"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			_, err := commandForTest(t, append([]string{"-scene=invalid"}, args...)...)
			if err == nil || !strings.Contains(err.Error(), "invalid arguments") {
				t.Fatalf("expected argument validation error, got %v", err)
			}
		})
	}
}

func TestCaptureRejectsRunTooShortForAFrame(t *testing.T) {
	_, err := commandForTest(t, "-scene=invalid", "-capture=unused.png", "-frames=1")
	if err == nil || !strings.Contains(err.Error(), "capture requires at least 2 updates") {
		t.Fatalf("one-update capture did not fail validation: %v", err)
	}
}

func TestGlassRunRequiresExplicitBoundedSoftwareForCapture(t *testing.T) {
	for _, args := range [][]string{
		{"--capture=unused.png"},
		{"--software"},
		{"--software", "--frames=601"},
	} {
		_, err := commandForTest(t, args...)
		if err == nil || !strings.Contains(err.Error(), "--software") {
			t.Fatalf("invalid capture/software request %v reached graphics initialization: %v", args, err)
		}
	}
}

func TestCommandHelpAndAnimationFlags(t *testing.T) {
	if _, err := commandForTest(t, "--help"); err != nil {
		t.Fatalf("help must succeed without opening a window: %v", err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "false"},
		{[]string{"--animate"}, "true"},
		{[]string{"--animate=false"}, "false"},
	} {
		flags, err := commandForTest(t, append([]string{"--scene=invalid"}, tc.args...)...)
		if err == nil || !strings.Contains(err.Error(), "scene must be") {
			t.Fatalf("animation flag rejected: %v", err)
		}
		if got := flags.Lookup("animate").Value.String(); got != tc.want {
			t.Fatalf("animation = %s, want %s", got, tc.want)
		}
	}
	if _, err := commandForTest(t, "--animate=invalid"); err == nil {
		t.Fatal("invalid animation value must fail before opening a window")
	}
}

func TestCommandOpticalDimensions(t *testing.T) {
	for _, optical := range []struct{ name, preset string }{{"thickness", "11"}, {"bevel-radius", "9"}} {
		for _, bad := range []string{"NaN", "+Inf", "-Inf", "-1", "0.49", "64.01"} {
			_, err := commandForTest(t, "--scene=invalid", "--"+optical.name+"="+bad)
			if err == nil || !strings.Contains(err.Error(), "invalid --"+optical.name) {
				t.Fatalf("%s=%s must fail before opening a window: %v", optical.name, bad, err)
			}
		}
		for _, value := range []string{"0", ".5", "64"} {
			flags, err := commandForTest(t, "--scene=invalid", "--"+optical.name+"="+value)
			if err == nil || !strings.Contains(err.Error(), "scene must be") {
				t.Fatalf("valid %s=%s rejected: %v", optical.name, value, err)
			}
			want := value
			if value == "0" {
				want = optical.preset
			} else if value == ".5" {
				want = "0.5"
			}
			if got := flags.Lookup(optical.name).Value.String(); got != want {
				t.Fatalf("effective %s=%s, want %s", optical.name, got, want)
			}
		}
	}
}

func TestCommandSaturation(t *testing.T) {
	for _, bad := range []string{"NaN", "+Inf", "-Inf", "-2", "-1.01", "-.5", "3.01"} {
		_, err := commandForTest(t, "--scene=invalid", "--saturation="+bad)
		if err == nil || !strings.Contains(err.Error(), "invalid --saturation") {
			t.Fatalf("saturation=%s must fail before opening a window: %v", bad, err)
		}
	}
	for _, value := range []string{"", "-1", "0", "1.85", "3"} {
		args := []string{"--scene=invalid"}
		want := "-1"
		if value != "" {
			args = append(args, "--saturation="+value)
			want = value
		}
		flags, err := commandForTest(t, args...)
		if err == nil || !strings.Contains(err.Error(), "scene must be") {
			t.Fatalf("valid saturation=%s rejected: %v", value, err)
		}
		if got := flags.Lookup("saturation").Value.String(); got != want {
			t.Fatalf("saturation=%s, want %s", got, want)
		}
	}
}

func TestCommandAcceptsBoundariesAndBoundsDefaultCapture(t *testing.T) {
	for _, tc := range []struct {
		args   []string
		frames string
	}{
		{[]string{"-width=640", "-height=520", "-scale=.5"}, "0"},
		{[]string{"-width=2400", "-height=1600", "-scale=2", "-frames=1"}, "1"},
		{[]string{"-software", "-capture=unused.png"}, "8"},
		{[]string{"-software", "-capture=unused.png", "-frames=12"}, "12"},
	} {
		// Invalid scene stops after flag validation and before backend allocation.
		args := append([]string{"-scene=invalid"}, tc.args...)
		flags, err := commandForTest(t, args...)
		if err == nil || !strings.Contains(err.Error(), "scene must be") {
			t.Fatalf("valid boundaries rejected: %v", err)
		}
		if got := flags.Lookup("frames").Value.String(); got != tc.frames {
			t.Fatalf("capture update limit = %s, want %s", got, tc.frames)
		}
	}
}

func TestDiagnosticFileCreatesParentsAndPropagatesErrors(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "nested", "metrics.json")
	if err := writeFile(path, []byte("{}\n")); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "{}\n" {
		t.Fatalf("diagnostic output = %q, %v", data, err)
	}
	if err := writeFile(filepath.Join(path, "child.json"), nil); err == nil {
		t.Fatal("a file used as a parent directory must return an error")
	}
	if err := writeFile(root, nil); err == nil {
		t.Fatal("a directory used as an output file must return an error")
	}
}

func TestPNGExportRoundTripAndErrors(t *testing.T) {
	root := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(1, 1, color.RGBA{R: 255, A: 255})
	path := filepath.Join(root, "capture", "frame.png")
	if err := writePNG(img, path); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoded, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds() != img.Bounds() || color.RGBAModel.Convert(decoded.At(1, 1)) != img.At(1, 1) {
		t.Fatal("PNG export altered image dimensions or pixels")
	}
	for _, badPath := range []string{root, filepath.Join(path, "child.png")} {
		if err := writePNG(img, badPath); err == nil {
			t.Fatalf("invalid capture path %q returned no error", badPath)
		}
	}
}
