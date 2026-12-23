// Command fluidui provides one entry point for the scoped-state developer checks.
// It deliberately has no windowing imports: model tests run without a display.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "fluidui:", err)
		os.Exit(1)
	}
}

type runner struct {
	root        string
	out, stderr io.Writer
}

type options struct {
	live    bool
	capture string
	count   int
}

func run(args []string, out, stderr io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: fluidui check | test [-live] [-capture file.png] | bench [-live] [-count 5]")
	}
	if args[0] != "check" && args[0] != "test" && args[0] != "bench" {
		return fmt.Errorf("unknown command %q; expected check, test, or bench", args[0])
	}
	opts, err := parseOptions(args[0], args[1:], stderr)
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := moduleRoot(cwd)
	if err != nil {
		return err
	}
	if err := prerequisites(root); err != nil {
		return err
	}
	r := runner{root, out, stderr}
	switch args[0] {
	case "check":
		return r.check()
	case "test":
		return r.test(opts)
	default:
		return r.bench(opts)
	}
}

func parseOptions(name string, args []string, stderr io.Writer) (options, error) {
	opts := options{count: 5}
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	if name != "check" {
		flags.BoolVar(&opts.live, "live", false, "also run on a verified hardware renderer")
	}
	if name == "test" {
		flags.StringVar(&opts.capture, "capture", "", "save the live selftest PNG")
	}
	if name == "bench" {
		flags.IntVar(&opts.count, "count", 5, "independent repetitions")
	}
	if err := flags.Parse(args); err != nil {
		return opts, err
	}
	if flags.NArg() != 0 {
		return opts, fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	if opts.count < 1 || opts.count > 100 {
		return opts, fmt.Errorf("count must be between 1 and 100")
	}
	if opts.capture != "" && !opts.live {
		return opts, fmt.Errorf("-capture requires -live")
	}
	return opts, nil
}

func (r runner) check() error {
	fmt.Fprintf(r.out, "Module: %s\nPrepared dependencies: present\nToolchain: ", r.root)
	if err := r.command("version"); err != nil {
		return err
	}
	if err := displayAvailable(); err != nil {
		fmt.Fprintln(r.out, "Live display:", err)
	} else {
		fmt.Fprintln(r.out, "Live display: available to attempt startup; hardware has not been verified")
	}
	fmt.Fprintln(r.out, "Use fluidui test for model checks; add -live for synthetic input and verified hardware capture.")
	return nil
}

func (r runner) test(opts options) error {
	if err := r.command("test", "-buildvcs=false", "-count=1", "./reactive", "./binding", "./uitest", "./examples/reactive-counter/app", "./bench/updates", "./cmd/fluidui"); err != nil {
		return fmt.Errorf("model checks failed: %w", err)
	}
	fmt.Fprintln(r.out, "PASS model: scoped state, binding lifetime, synthetic interaction, and workload parity")
	if !opts.live {
		fmt.Fprintln(r.out, "NOT RUN live: GPU rendering, OS input, IME, and screen-reader acceptance are not model checks")
		return nil
	}
	if err := displayAvailable(); err != nil {
		return fmt.Errorf("live test requested: %w", err)
	}
	child := []string{"run", "-buildvcs=false", "./examples/reactive-counter", "-selftest"}
	if opts.capture != "" {
		path, err := filepath.Abs(opts.capture)
		if err != nil {
			return err
		}
		child = append(child, "-capture", path)
	}
	if err := r.command(child...); err != nil {
		return fmt.Errorf("live GPU scenario failed: %w", err)
	}
	fmt.Fprintln(r.out, "PASS live: synthetic interaction, verified hardware, changed pixels, and retained/full-frame agreement; OS input and accessibility acceptance remain separate")
	return nil
}

func (r runner) bench(opts options) error {
	if err := r.command("test", "-buildvcs=false", "./bench/updates", "-run=^$", "-bench=.", "-benchmem", fmt.Sprintf("-count=%d", opts.count)); err != nil {
		return err
	}
	if !opts.live {
		fmt.Fprintln(r.out, "CPU-only benchmark: no renderer or GPU timings measured")
		return nil
	}
	if err := displayAvailable(); err != nil {
		return fmt.Errorf("live benchmark requested: %w", err)
	}
	for i := range opts.count {
		modes := []string{"imperative", "reactive"}
		if i%2 == 1 {
			modes[0], modes[1] = modes[1], modes[0]
		}
		for _, mode := range modes {
			if err := r.command("run", "-buildvcs=false", "./bench/live", "-mode", mode); err != nil {
				return err
			}
		}
	}
	fmt.Fprintln(r.out, "Live timings measure CPU updates and drawing submission, not GPU execution or input latency.")
	return nil
}

func (r runner) command(args ...string) error {
	cmd := exec.Command("go", args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = r.root, r.out, r.stderr
	return cmd.Run()
}

func moduleRoot(dir string) (string, error) {
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil {
			for line := range strings.SplitSeq(string(data), "\n") {
				line, _, _ = strings.Cut(line, "//")
				fields := strings.Fields(line)
				if len(fields) == 2 && fields[0] == "module" &&
					(fields[1] == "github.com/wailsapp/wails/v3/internal/fluidui" || fields[1] == `"github.com/wailsapp/wails/v3/internal/fluidui"`) {
					return dir, nil
				}
			}
			return "", fmt.Errorf("nearest module at %s is not the fluidui module", dir)
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("run fluidui inside the fluidui module")
		}
		dir = parent
	}
}

func prerequisites(root string) error {
	if _, err := exec.LookPath("go"); err != nil {
		return err
	}
	return nil
}

func displayAvailable() error {
	if (runtime.GOOS == "linux" || runtime.GOOS == "freebsd" || runtime.GOOS == "netbsd") && os.Getenv("DISPLAY") == "" {
		return fmt.Errorf("DISPLAY is unset; this Ebitengine desktop host needs an X11/XWayland display")
	}
	return nil
}
