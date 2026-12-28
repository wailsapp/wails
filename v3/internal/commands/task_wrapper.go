package commands

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"

	"github.com/google/shlex"
	"github.com/wailsapp/wails/v3/internal/buildwarnings"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/nsis"
	"github.com/wailsapp/wails/v3/internal/term"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

// runTaskFunc is a variable to allow mocking in tests
var runTaskFunc = RunTask

// validPlatforms for GOOS
var validPlatforms = map[string]bool{
	"windows": true,
	"darwin":  true,
	"linux":   true,
}

// rootDispatchTasks are the verbs that this wrapper routes through the
// top-level task in the generated root Taskfile, which dispatches to the
// platform-specific task via the GOOS variable (e.g. `build` -> `{{.GOOS}}:build`).
// For these we run the root task and pass GOOS as a variable, so user
// customisations in the root Taskfile are honoured for both native and
// cross-compilation builds. Only `build` and `package` go through this wrapper:
// the root Taskfile also defines a `run` dispatch task, but `run` is invoked by
// `wails3 dev` directly rather than through here. Verbs without a root task
// (e.g. `sign`, which only exists per-platform) always target the
// platform-specific task directly.
var rootDispatchTasks = map[string]bool{
	"build":   true,
	"package": true,
}

const (
	// mcpEnvVar enables the MCP service build tag when set to a truthy value.
	mcpEnvVar = "WAILS_MCP"
	// mcpBuildTag is the Go build tag that compiles in the MCP service.
	mcpBuildTag = "mcp"
	// puregoEnvVar selects the experimental CGO-free macOS and Linux backend
	// when set to a truthy value, so stock Taskfiles and `wails3 dev` use it
	// without edits.
	puregoEnvVar = "WAILS_PUREGO"
	// puregoBuildTag is the Go build tag that selects that backend.
	puregoBuildTag = "purego"
)

// envTags returns the build tags implied by environment variables.
func envTags() []string {
	var tags []string
	for _, e := range []struct{ name, tag string }{
		{mcpEnvVar, mcpBuildTag},
		{puregoEnvVar, puregoBuildTag},
	} {
		switch strings.ToLower(strings.TrimSpace(os.Getenv(e.name))) {
		case "1", "true", "on", "yes":
			tags = append(tags, e.tag)
		}
	}
	return tags
}

// mergeTags appends extra tags to a comma-separated tag list, skipping duplicates.
func mergeTags(tags string, extra ...string) string {
	existing := strings.Split(tags, ",")
	for _, tag := range extra {
		if !slices.Contains(existing, tag) {
			existing = append(existing, tag)
		}
	}
	return strings.Trim(strings.Join(existing, ","), ",")
}

func Build(buildFlags *flags.Build, otherArgs []string) error {
	if buildFlags.Plan && buildFlags.JSON {
		// The CLI footer would make otherwise valid Plan JSON impossible to
		// consume as a single machine-readable document.
		DisableFooter = true
	}
	return buildWithOperations(buildFlags, otherArgs, manifestCommandOperations{
		active: activeManifestProject,
		plan:   printManifestPlan,
		run:    runManifestPipeline,
		task:   wrapTask,
	})
}

type manifestCommandOperations struct {
	active func() (bool, error)
	plan   func(manifestRunOptions, bool) error
	run    func(manifestRunOptions) error
	task   func(string, []string) error
}

func buildWithOperations(buildFlags *flags.Build, otherArgs []string, operations manifestCommandOperations) error {
	if buildFlags.Jobs < 0 {
		return fmt.Errorf("--jobs must be zero or positive")
	}
	userTags := buildFlags.Tags
	buildFlags.Tags = mergeTags(buildFlags.Tags, envTags()...)
	if err := refuseGTK3(buildFlags.Tags, defaultProjectConfig); err != nil {
		return err
	}
	if buildFlags.JSON && !buildFlags.Plan {
		return fmt.Errorf("--json requires --plan")
	}
	active, err := operations.active()
	if err != nil {
		return err
	}
	if active {
		garbleArgs, err := shlex.Split(buildFlags.GarbleArgs)
		if err != nil {
			return fmt.Errorf("--garble-args: %w", err)
		}
		profile, err := manifestProfile(buildFlags.Profile, otherArgs)
		if err != nil {
			return err
		}
		targets, err := splitTargets(buildFlags.Targets)
		if err != nil {
			return err
		}
		formats := splitComma(buildFlags.Formats)
		if profile != "" && (buildFlags.Binaries != "" || buildFlags.SkipFrontend || buildFlags.SkipBindings || len(targets) > 0 || len(formats) > 0 || userTags != "" || buildFlags.Obfuscated || buildFlags.GarbleArgs != "") {
			return fmt.Errorf("named profile %q is a complete build request and does not accept artifact-affecting overrides", profile)
		}
		verb := "build"
		if len(formats) > 0 {
			verb = "package"
		}
		options := manifestRunOptions{SkipBuild: buildFlags.SkipBuild, Jobs: buildFlags.Jobs, Binaries: splitComma(buildFlags.Binaries), SkipFrontend: buildFlags.SkipFrontend, SkipBindings: buildFlags.SkipBindings, Verb: verb, Profile: profile, Targets: targets, Formats: formats, Force: buildFlags.Force, Obfuscated: buildFlags.Obfuscated, Tags: splitComma(buildFlags.Tags), GarbleArgs: garbleArgs}
		if buildFlags.Plan {
			return operations.plan(options, buildFlags.JSON)
		}
		return operations.run(options)
	}
	if buildFlags.SkipBuild {
		return fmt.Errorf("--skip-build requires an active YAML project")
	}
	if buildFlags.Tags != "" {
		otherArgs = append(otherArgs, "EXTRA_TAGS="+buildFlags.Tags)
	}
	if buildFlags.Obfuscated {
		otherArgs = append(otherArgs, "OBFUSCATED=true")
	}
	if buildFlags.GarbleArgs != "" {
		otherArgs = append(otherArgs, "GARBLE_ARGS="+buildFlags.GarbleArgs)
	}
	return operations.task("build", otherArgs)
}

func Package(options *flags.Package, otherArgs []string) error {
	return packageWithOperations(options, otherArgs, manifestCommandOperations{
		active: activeManifestProject,
		run:    runManifestPipeline,
		task:   wrapTask,
	})
}

func packageWithOperations(options *flags.Package, otherArgs []string, operations manifestCommandOperations) error {
	// A native project's formats live in wails.yaml, and this is what makes them.
	if features.WakeEnabled() && !nativeProject(defaultProjectConfig) {
		term.Warning("wails3 package is deprecated; use wails3 build with a profile or --formats")
	}
	if err := refuseGTK3(options.Tags, defaultProjectConfig); err != nil {
		return err
	}
	active, err := operations.active()
	if err != nil {
		return err
	}
	if active {
		if len(otherArgs) > 0 {
			return fmt.Errorf("manifest packages do not accept Task variables: %s", strings.Join(otherArgs, ", "))
		}
		targets, err := splitTargets(options.Targets)
		if err != nil {
			return err
		}
		return operations.run(manifestRunOptions{SkipBuild: options.SkipBuild, Verb: "package", Profile: options.Profile, Targets: targets, Formats: splitComma(options.Formats), Force: options.Force, Tags: splitComma(mergeTags(options.Tags, envTags()...))})
	}
	if options.SkipBuild {
		return fmt.Errorf("--skip-build requires an active YAML project")
	}
	if tags := mergeTags(options.Tags, envTags()...); tags != "" {
		otherArgs = append(otherArgs, "EXTRA_TAGS="+tags)
	}
	return operations.task("package", otherArgs)
}

func SignWrapper(options *flags.SignWrapper, otherArgs []string) error {
	return signWithOperations(options, otherArgs, manifestCommandOperations{
		active: activeManifestProject,
		run:    runManifestPipeline,
		task:   wrapTask,
	})
}

func signWithOperations(options *flags.SignWrapper, otherArgs []string, operations manifestCommandOperations) error {
	// A native project signs what wails3 package made, as its signing in wails.yaml says.
	if features.WakeEnabled() && !nativeProject(defaultProjectConfig) {
		term.Warning("wails3 sign is deprecated; select signing in a profile and use wails3 build")
	}
	active, err := operations.active()
	if err != nil {
		return err
	}
	if active {
		if len(otherArgs) > 0 {
			return fmt.Errorf("manifest signing does not accept Task variables: %s", strings.Join(otherArgs, ", "))
		}
		targets, err := splitTargets(options.Targets)
		if err != nil {
			return err
		}
		return operations.run(manifestRunOptions{Verb: "sign", Profile: options.Profile, Targets: targets, Formats: splitComma(options.Formats), Tags: envTags()})
	}
	return operations.task("sign", otherArgs)
}

func manifestProfile(flagValue string, args []string) (string, error) {
	if len(args) == 0 {
		return flagValue, nil
	}
	if len(args) > 1 {
		return "", fmt.Errorf("FluidUI project builds accept at most one profile")
	}
	if len(args) == 1 && !strings.Contains(args[0], "=") {
		if flagValue != "" {
			return "", fmt.Errorf("profile may be specified either positionally or with --profile, not both")
		}
		return args[0], nil
	}
	return "", fmt.Errorf("FluidUI project builds do not accept Task variables (%s); use a profile name, --targets, or --formats", args[0])
}

func activeManifestProject() (bool, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return false, err
	}
	return activeManifestProjectAt(cwd)
}

func activeManifestProjectAt(root string) (bool, error) {
	// Within the experiment, the native manifest is the cutover marker. Once it exists,
	// Taskfiles are completely ignored—even when the manifest is invalid—so a
	// configuration error can never silently execute a different build path.
	_, _, err := manifest.Discover(root)
	if errors.Is(err, manifest.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !features.WakeEnabled() {
		return false, fmt.Errorf("wails.yaml found: this project has migrated to Wake; set WAILS_EXP_USE_WAKE=1 (Taskfile fallback is disabled)")
	}
	return true, nil
}

func splitTarget(target string) (string, string, error) {
	if target == "" {
		return "", "", nil
	}
	parts := strings.Split(target, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("target must be platform/architecture, got %q", target)
	}
	if !slices.Contains([]string{"windows", "darwin", "linux", "ios", "android"}, parts[0]) {
		return "", "", fmt.Errorf("unsupported target platform %q", parts[0])
	}
	if !slices.Contains([]string{"amd64", "arm64", "386", "arm", "universal"}, parts[1]) {
		return "", "", fmt.Errorf("unsupported target architecture %q", parts[1])
	}
	if parts[1] == "universal" && !slices.Contains([]string{"darwin", "android"}, parts[0]) {
		return "", "", fmt.Errorf("universal target is only valid for darwin or android")
	}
	return parts[0], parts[1], nil
}

func splitTargets(value string) ([]pipeline.Target, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	items := splitComma(value)
	targets := make([]pipeline.Target, 0, len(items))
	for _, item := range items {
		goos, goarch, err := splitTarget(item)
		if err != nil {
			return nil, err
		}
		targets = append(targets, pipeline.Target{OS: goos, Arch: goarch})
	}
	return targets, nil
}

func splitComma(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	var result []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	return result
}

func wrapTask(action string, otherArgs []string) error {
	// Match the banner other wails3 commands print; the footer is restored by
	// leaving DisableFooter at its default so printFooter runs on exit.
	term.Header(title(action))

	// Packaging finds makensis by name, and winget installs it off PATH.
	if folder := nsis.Folder(); folder != "" && nativeProject(defaultProjectConfig) {
		os.Setenv("PATH", folder+string(os.PathListSeparator)+os.Getenv("PATH"))
	}

	// Create a per-invocation warnings file so subprocess commands (e.g.
	// wails3 tool has-cc) can append deprecation notices that we collect
	// and print after the task finishes.
	if f, err := os.CreateTemp("", "wails-build-warnings-*"); err == nil {
		f.Close()
		prev, hadPrev := os.LookupEnv(buildwarnings.EnvVar)
		os.Setenv(buildwarnings.EnvVar, f.Name())
		defer func() {
			buildwarnings.FlushAndPrint()
			if hadPrev {
				os.Setenv(buildwarnings.EnvVar, prev)
			} else {
				os.Unsetenv(buildwarnings.EnvVar)
			}
		}()
	}

	goos := os.Getenv("GOOS")
	if goos == "" {
		goos = runtime.GOOS
	}
	goarch := os.Getenv("GOARCH")
	if goarch == "" {
		goarch = runtime.GOARCH
	}

	var remainingArgs []string

	for _, arg := range otherArgs {
		switch {
		case strings.HasPrefix(arg, "GOOS="):
			goos = strings.TrimPrefix(arg, "GOOS=")
		case strings.HasPrefix(arg, "GOARCH="):
			goarch = strings.TrimPrefix(arg, "GOARCH=")
		default:
			remainingArgs = append(remainingArgs, arg)
		}
	}

	// Use the platform-specific task for verbs without a root dispatcher.
	platformTaskName := action
	if validPlatforms[goos] {
		platformTaskName = goos + ":" + action
	}

	// Pass GOOS/ARCH through as Taskfile variables. The root build/package/run
	// tasks dispatch on {{.GOOS}}, so running the root task (rather than the
	// platform-prefixed one) means any customisations in the root Taskfile are
	// honoured, for both native and cross-compilation builds. Verbs without a
	// root task (e.g. `sign`) still target the platform task directly. See #5615.
	remainingArgs = append(remainingArgs, "GOOS="+goos, "ARCH="+goarch)

	taskName := platformTaskName
	if rootDispatchTasks[action] {
		taskName = action
	}

	newArgs := []string{"wails3", "task", taskName}
	newArgs = append(newArgs, remainingArgs...)
	os.Args = newArgs
	return runTaskFunc(&RunTaskOptions{Name: taskName}, remainingArgs)
}

// title capitalises an action ("build" -> "Build") for the command banner.
func title(action string) string {
	if action == "" {
		return action
	}
	return strings.ToUpper(action[:1]) + action[1:]
}
