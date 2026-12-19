package commands

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/generator"
	"github.com/wailsapp/wails/v3/internal/generator/config"
	"github.com/wailsapp/wails/v3/internal/term"
)

func GenerateBindings(options *flags.GenerateBindingsOptions, patterns []string) error {
	var environment []string
	if os.Getenv("GOOS") == "" && selectsAndroidOnHost(options) {
		environment = androidBindingsEnvironment()
	}
	return generateBindingsWithEnvironment(options, patterns, environment)
}

// androidBindingsEnvironment loads packages in the Android build context, with
// the non-cgo stubs, so that host platform files are not mixed with Android
// files and no NDK is needed. The architecture is always arm64: it is the only
// one for which the go command loads an Android application without cgo.
func androidBindingsEnvironment() []string {
	return append(os.Environ(), "GOOS=android", "GOARCH=arm64", "CGO_ENABLED=0")
}

// selectsAndroidOnHost reports whether the packages would load with the android
// tag while the target is the host. The go command gives the answer, in the
// directory of the packages: it has its own rules for the value of -tags, and
// can have tags and a target in its settings.
func selectsAndroidOnHost(options *flags.GenerateBindingsOptions) bool {
	buildFlags, err := options.BuildFlags()
	if err != nil {
		return false
	}
	args := append([]string{"list", "-f", "{{context.GOOS}}{{range context.BuildTags}}\n{{.}}{{end}}"}, buildFlags...)
	probe := func(environment []string) ([]string, error) {
		command := exec.Command("go", append(args, "unsafe")...)
		command.Dir, command.Env = options.PackageDirectory, environment
		output, err := command.Output()
		return strings.Split(strings.TrimSpace(string(output)), "\n"), err
	}
	// Loading the packages reports an error of the go command.
	context, err := probe(nil)
	if err != nil || context[0] != runtime.GOOS || !slices.Contains(context[1:], "android") {
		return false
	}
	// Some flags, such as -race, are not possible for Android without cgo.
	_, err = probe(androidBindingsEnvironment())
	return err == nil
}

func generateBindingsWithEnvironment(options *flags.GenerateBindingsOptions, patterns, environment []string) error {
	DisableFooter = true

	if options.Silent {
		term.DisableOutput()
		defer term.EnableOutput()
	} else if options.Verbose {
		term.EnableDebug()
		defer term.DisableDebug()
	}

	if !underWake() {
		term.Header("Generate Bindings")
	}

	if len(patterns) == 0 {
		// No input pattern, load package from current directory.
		patterns = []string{"."}
	}

	// Compute absolute path of output directory.
	absPath, err := filepath.Abs(options.OutputDirectory)
	if err != nil {
		return err
	}

	// When clean mode is active and we're writing real files, generate bindings
	// into a dot-prefixed sibling temp directory first, then sync the result
	// into the output directory file by file. This prevents chokidar (used by
	// Vite) from entering a rename-event loop caused by rapid directory
	// delete+recreate, which would otherwise cause the node process to leak
	// memory at ~2-6 MB/s.
	// Dot-prefixed directories are ignored by chokidar's default glob pattern,
	// so no spurious HMR events fire during file generation.
	generationDir := absPath
	swapped := false
	if options.Clean && !options.DryRun {
		if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
			return fmt.Errorf("failed to create bindings parent directory: %w", err)
		}
		tmpDir, err := os.MkdirTemp(filepath.Dir(absPath), ".bindings-tmp-")
		if err != nil {
			return fmt.Errorf("failed to create temp directory for bindings: %w", err)
		}
		generationDir = tmpDir
		defer func() {
			if !swapped {
				_ = os.RemoveAll(tmpDir)
			}
		}()
	} else if options.Clean {
		if err := os.RemoveAll(absPath); err != nil {
			return fmt.Errorf("failed to clean output directory: %w", err)
		}
	}

	// Initialise file creator.
	var creator config.FileCreator
	if !options.DryRun {
		creator = config.DirCreator(generationDir)
	}

	// Under a wake build, forward progress to the build UI as wire events rather
	// than drawing a competing spinner; otherwise use the interactive spinner.
	var logger config.Logger
	var spinner term.Spinner
	if underWake() {
		logger = newWakeLogger()
	} else {
		spinner = term.StartSpinner("Initialising...")
		logger = spinner.Logger()
	}

	// Initialise and run generator.
	stats, err := generator.NewGenerator(
		options,
		creator,
		logger,
	).WithEnvironment(environment).Generate(patterns...)

	summary := fmt.Sprintf(
		"Processed: %s, %s, %s, %s, %s, %s in %s.",
		pluralise(stats.NumPackages, "Package"),
		pluralise(stats.NumServices, "Service"),
		pluralise(stats.NumMethods, "Method"),
		pluralise(stats.NumEnums, "Enum"),
		pluralise(stats.NumModels, "Model"),
		pluralise(stats.NumEvents, "Event"),
		stats.Elapsed().String(),
	)

	if underWake() {
		logger.Infof("%s", summary)
		logger.Infof("Output directory: %s", absPath)
	} else {
		term.StopSpinner(spinner)
		term.Infof("%s", summary)
		term.Infof("Output directory: %s", absPath)
	}

	// Process generator error.
	if err != nil {
		var report *generator.ErrorReport
		switch {
		case errors.Is(err, generator.ErrNoPackages):
			// Convert to warning message.
			term.Warning(err)
		case errors.As(err, &report):
			if report.HasErrors() {
				// Report error count.
				return err
			} else if report.HasWarnings() {
				// Report warning count.
				term.Warning(report)
			}
		default:
			// Report error.
			return err
		}
	}

	// Sync the generated output into place. Files are updated individually
	// rather than swapping the whole directory: on Windows, deleting or
	// renaming over the output directory fails with "Access is denied" while
	// a file watcher (e.g. Vite's dev server) holds it open (#5515).
	if !swapped && generationDir != absPath {
		if err := syncDirs(generationDir, absPath); err != nil {
			return fmt.Errorf("failed to install new bindings at %q: %w; the bindings directory may be partially updated; rerun the command to retry", absPath, err)
		}
		swapped = true
	}

	return nil
}

func pluralise(number int, word string) string {
	if number == 1 {
		return fmt.Sprintf("%d %s", number, word)
	}
	return fmt.Sprintf("%d %ss", number, word)
}
