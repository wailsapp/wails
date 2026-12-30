package commands

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/wailsapp/wails/v3/internal/appbundle"
	"github.com/wailsapp/wails/v3/internal/appimage"
	"github.com/wailsapp/wails/v3/internal/artifactsum"
	"github.com/wailsapp/wails/v3/internal/buildmeta"
	"github.com/wailsapp/wails/v3/internal/bundlearchive"
	"github.com/wailsapp/wails/v3/internal/dev"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/installerbuild"
	"github.com/wailsapp/wails/v3/internal/nsis"
	"github.com/wailsapp/wails/v3/internal/packagesign"
	"github.com/wailsapp/wails/v3/internal/report"
	"github.com/wailsapp/wails/v3/internal/report/pulse"
	"github.com/wailsapp/wails/v3/internal/setupbuild"
	"github.com/wailsapp/wails/v3/internal/signingconfig"
	"github.com/wailsapp/wails/v3/internal/targetconfig"
	"github.com/wailsapp/wails/v3/internal/term"
	"github.com/wailsapp/wails/v3/internal/version"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/internal/wake/events"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/packagetemplate"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
	"github.com/wailsapp/wails/v3/internal/windowspackage"
	"golang.org/x/mod/modfile"
	"gopkg.in/yaml.v3"
)

type manifestRunOptions struct {
	SkipBuild                           bool
	Jobs                                int
	Binaries                            []string
	SkipFrontend, SkipBindings          bool
	Context                             context.Context
	Verb, Profile, TargetOS, TargetArch string
	Loaded                              *manifest.Loaded
	Targets                             []pipeline.Target
	Formats                             []string
	Environment                         []string
	Development, Force, Obfuscated      bool
	Debug                               bool // with Development: built for a debugger
	Tags                                []string
	GarbleArgs                          []string
	// Hook hears everything that happens in the build. With none, a tool that asked
	// for the wire protocol gets it on stdout.
	Hook events.Hook
}

type manifestPipelineRun = dev.BuildResult

type manifestPlanOutput struct {
	SchemaVersion int                     `json:"schema_version"`
	Request       manifestPlanRequest     `json:"request"`
	Operations    []manifestPlanOperation `json:"operations"`
	Artifacts     []manifestPlanArtifact  `json:"artifacts"`
}

type manifestPlanRequest struct {
	Command   string                 `json:"command"`
	Profile   string                 `json:"profile,omitempty"`
	Targets   []string               `json:"targets"`
	Formats   []string               `json:"formats,omitempty"`
	Compilers []manifestPlanCompiler `json:"compilers"`
}

type manifestPlanCompiler struct {
	CGOEnabled string   `json:"cgo_enabled"`
	Binary     string   `json:"binary"`
	Package    string   `json:"package"`
	Target     string   `json:"target"`
	Toolchain  string   `json:"toolchain"`
	Tags       []string `json:"tags"`
	Obfuscated bool     `json:"obfuscated"`
	GarbleArgs []string `json:"garble_args,omitempty"`
}

type manifestPlanOperation struct {
	ID        string               `json:"id"`
	Kind      string               `json:"kind"`
	Label     string               `json:"label,omitempty"`
	Target    string               `json:"target,omitempty"`
	Format    string               `json:"format,omitempty"`
	Stage     string               `json:"stage"`
	Scope     string               `json:"scope"`
	Decision  string               `json:"decision"`
	Reason    string               `json:"reason,omitempty"`
	Cache     string               `json:"cache"`
	DependsOn []string             `json:"depends_on,omitempty"`
	Output    string               `json:"output,omitempty"`
	Origins   []manifestPlanOrigin `json:"origins,omitempty"`
	Inputs    []manifestPlanInput  `json:"inputs,omitempty"`
}

type manifestPlanInput struct {
	Label    string `json:"label"`
	Snapshot string `json:"snapshot"`
}

type manifestPlanOrigin struct {
	Field  string `json:"field"`
	Source string `json:"source"`
}

type manifestPlanArtifact struct {
	Target    string `json:"target"`
	Format    string `json:"format"`
	Kind      string `json:"kind"`
	Path      string `json:"path"`
	Signed    bool   `json:"signed"`
	Notarized bool   `json:"notarized"`
}

func runManifestPipeline(options manifestRunOptions) error {
	_, err := runManifestPipelineResult(options)
	return err
}

func runManifestPipelineResult(options manifestRunOptions) (manifestPipelineRun, error) {
	started := time.Now()
	root, loaded, plan, err := resolveManifestPlan(options)
	if err != nil {
		return manifestPipelineRun{}, err
	}
	hook := options.Hook
	if hook == nil && wireRequested() {
		hook = events.Emitter(os.Stdout)
	}
	var reporter report.Reporter
	switch output := dev.OutputFrom(options.Context); {
	case output != nil:
		reporter = output.BuildReporter(dev.Generation(options.Context))
	case hook != nil:
		// The hook is told everything, and has the terminal to itself.
		reporter = report.Nop{}
	default:
		reporter = pulse.New(os.Stdout, report.Normal)
		term.Header(strings.ToUpper(options.Verb[:1]) + options.Verb[1:])
	}
	reporter.BuildStart(options.Verb, plan.Target, len(plan.Nodes))
	ctx := options.Context
	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancel()
		ctx, cancel = cancelOnStdinEnd(ctx)
		defer cancel()
	}
	handler := &manifestHandler{root: root, config: loaded.Config, environment: options.Environment}
	results, err := (pipeline.Executor{Handler: handler}).Execute(ctx, plan, pipeline.ExecuteOptions{Root: root, Workers: options.Jobs, Force: options.Force, Reporter: reporter, Hook: hook})
	if err != nil {
		if errors.Is(err, context.Canceled) {
			reporter.BuildCanceled(time.Since(started))
			return manifestPipelineRun{Plan: plan, Results: results}, err
		}
		reporter.BuildEnd(time.Since(started), false)
		return manifestPipelineRun{Plan: plan, Results: results}, report.MarkReported(err)
	}
	resultKeys := make([]string, 0, len(results))
	for key := range results {
		resultKeys = append(resultKeys, string(key))
	}
	sort.Strings(resultKeys)
	var linuxPackages []pipeline.PackageSpec
	for _, rawKey := range resultKeys {
		key := pipeline.NodeKey(rawKey)
		node := plan.Nodes[key]
		result := results[key]
		if spec, ok := node.Spec.(pipeline.PackageSpec); ok && spec.TargetOS == "linux" {
			linuxPackages = append(linuxPackages, spec)
		}
		if result.Output != "" && !node.Artifact.Empty() {
			reporter.Artifact(report.Artifact{Path: filepath.Join(root, filepath.FromSlash(result.Output)), Kind: node.Artifact.DisplayKind()})
		}
	}
	reporter.BuildEnd(time.Since(started), true)
	if hook == nil {
		// The terminal shows what a step says only while it runs, and nothing of a step
		// that did not have to.
		have, lack := handler.webKitNotices(ctx, linuxPackages...)
		for _, notice := range have {
			term.Info(notice)
		}
		for _, notice := range append(lack, handler.oldProgramPathNotices(linuxPackages...)...) {
			term.Warning(notice)
		}
	}
	return manifestPipelineRun{Plan: plan, Results: results}, nil
}

func resolveManifestPlan(options manifestRunOptions) (string, *manifest.Loaded, pipeline.Plan, error) {
	return resolveManifestPlanWithOperations(options, manifestPlanOperations{
		getwd: os.Getwd,
		load:  manifest.Load,
		plan: func(config manifest.Config, request pipeline.Request) (pipeline.Plan, error) {
			return pipeline.PlanBuildForCurrentHost(config, request, manifestCredentialNames(config)...)
		},
	})
}

func manifestCredentialNames(config manifest.Config) []string {
	platforms := []manifest.SigningPlatform{config.Signing.Windows, config.Signing.Darwin, config.Signing.Linux, config.Signing.IOS, config.Signing.Android}
	result := make([]string, 0, len(platforms)*2)
	for _, platform := range platforms {
		if platform.Credential != "" {
			result = append(result, platform.Credential)
		}
		if platform.NotarizationCredential != "" {
			result = append(result, platform.NotarizationCredential)
		}
	}
	return result
}

type manifestPlanOperations struct {
	getwd func() (string, error)
	load  func(string, string) (*manifest.Loaded, error)
	plan  func(manifest.Config, pipeline.Request) (pipeline.Plan, error)
}

func resolveManifestPlanWithOperations(options manifestRunOptions, operations manifestPlanOperations) (string, *manifest.Loaded, pipeline.Plan, error) {
	root, err := operations.getwd()
	if err != nil {
		return "", nil, pipeline.Plan{}, err
	}
	loaded := options.Loaded
	if loaded == nil {
		loaded, err = operations.load(root, options.Profile)
		if err != nil {
			return "", nil, pipeline.Plan{}, err
		}
	}
	if loaded.Config.Root != "" {
		root = loaded.Config.Root
	}
	var signingTargets []string
	if options.Verb == "sign" && loaded.Config.Selected.Name == "" {
		for _, target := range options.Targets {
			signingTargets = append(signingTargets, target.OS)
		}
		if len(signingTargets) == 0 {
			signingTargets = []string{chooseString(options.TargetOS != "", options.TargetOS, runtime.GOOS)}
		}
	}
	resolved := loaded.Config
	// The user's defaults for deploy targets are for native projects.
	if resolved.Project.Native {
		resolved, err = targetconfig.ApplyDefaults(resolved)
		if err != nil {
			return "", nil, pipeline.Plan{}, err
		}
	}
	resolved, err = signingconfig.ApplyDefaults(resolved, signingTargets...)
	if err != nil {
		return "", nil, pipeline.Plan{}, err
	}
	loadedCopy := *loaded
	loadedCopy.Config = resolved
	loaded = &loadedCopy
	environment := environmentValues(mergeEnvironment(os.Environ(), options.Environment))
	plan, err := operations.plan(loaded.Config, pipeline.Request{SkipBuild: options.SkipBuild, CGOEnabled: environment["CGO_ENABLED"], CC: environment["CC"], Binaries: options.Binaries, SkipFrontend: options.SkipFrontend, SkipBindings: options.SkipBindings, Verb: options.Verb, TargetOS: options.TargetOS, TargetArch: options.TargetArch, Targets: options.Targets, Formats: options.Formats, Development: options.Development, Debug: options.Debug, ExtraTags: options.Tags, GarbleArgs: options.GarbleArgs, Obfuscated: options.Obfuscated})
	if err != nil {
		return "", nil, pipeline.Plan{}, err
	}
	return root, loaded, plan, nil
}

func printManifestPlan(options manifestRunOptions, asJSON bool) error {
	root, loaded, plan, err := resolveManifestPlan(options)
	if err != nil {
		return err
	}
	ctx := options.Context
	if ctx == nil {
		ctx = context.Background()
	}
	inspection, err := (pipeline.Executor{Handler: &manifestHandler{root: root, config: loaded.Config, environment: options.Environment}}).Inspect(ctx, plan, root)
	if err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(planOutput(plan, inspection))
	}
	document := planOutput(plan, inspection)
	fmt.Printf("Plan: %s\n", chooseString(document.Request.Profile != "", document.Request.Profile, "anonymous"))
	fmt.Printf("Manifest: %s\n", filepath.ToSlash(filepath.Join(".", manifest.Filename)))
	fmt.Printf("Targets: %s\n", strings.Join(document.Request.Targets, " · "))
	if len(document.Request.Formats) > 0 {
		fmt.Printf("Formats: %s\n", strings.Join(document.Request.Formats, " · "))
	}
	for _, compiler := range document.Request.Compilers {
		fmt.Printf("Compiler %s: toolchain=%s; CGO_ENABLED=%s; tags=%s; obfuscated=%s", compiler.Target, compiler.Toolchain, compiler.CGOEnabled, strings.Join(compiler.Tags, ", "), chooseString(compiler.Obfuscated, "yes", "no"))
		if len(compiler.GarbleArgs) > 0 {
			fmt.Printf("; garble args=%s", strings.Join(compiler.GarbleArgs, " "))
		}
		fmt.Println()
	}
	fmt.Println("STAGE\tSCOPE\tDECISION\tOUTPUT")
	for _, operation := range document.Operations {
		output := operation.Output
		if output == "" {
			output = operation.ID
		}
		fmt.Printf("%s\t%s\t%s\t%s\n", operation.Stage, operation.Scope, strings.ToUpper(operation.Decision), output)
	}
	fmt.Println("No files will be changed because --plan was used.")
	return nil
}

func planOutput(plan pipeline.Plan, inspections ...pipeline.Inspection) manifestPlanOutput {
	targets := make([]string, len(plan.Intent.Targets))
	var formats []string
	for index, intent := range plan.Intent.Targets {
		targets[index] = intent.Target.OS + "/" + intent.Target.Arch
		formats = appendUniqueStrings(formats, intent.Formats...)
	}
	sort.Strings(formats)
	result := manifestPlanOutput{SchemaVersion: 1, Request: manifestPlanRequest{Command: plan.Intent.Command, Profile: plan.Intent.Profile, Targets: targets, Formats: formats, Compilers: resolvedPlanCompilers(plan)}}
	keys := make([]string, 0, len(plan.Nodes))
	for key := range plan.Nodes {
		keys = append(keys, string(key))
	}
	sort.Strings(keys)
	for _, key := range keys {
		node := plan.Nodes[pipeline.NodeKey(key)]
		dependencies := make([]string, len(node.Dependencies))
		for index, dependency := range node.Dependencies {
			dependencies[index] = string(dependency)
		}
		decision := "run"
		if node.Cache != pipeline.CacheNever {
			decision = "cache-check"
		}
		var inputs []manifestPlanInput
		reason := ""
		if len(inspections) != 0 {
			if inspected, ok := inspections[0].Operations[node.Key]; ok {
				decision, reason = inspected.Decision, inspected.Reason
				inputs = make([]manifestPlanInput, len(inspected.Inputs))
				for index, input := range inspected.Inputs {
					inputs[index] = manifestPlanInput{Label: input.Label, Snapshot: input.Digest}
				}
			}
		}
		origins := make([]manifestPlanOrigin, len(node.Origins))
		for index, origin := range node.Origins {
			origins[index] = manifestPlanOrigin{Field: origin.Field, Source: formatPlanOrigin(origin.Origin)}
		}
		stage := planStage(node.Kind)
		output := node.Output
		if spec, ok := node.Spec.(pipeline.HookSpec); ok {
			stage = string(spec.Phase)
			output = spec.ScopeOutput
		}
		step := pipeline.StepOf(node)
		result.Operations = append(result.Operations, manifestPlanOperation{ID: key, Kind: string(node.Kind), Label: step.Label, Target: step.Target, Format: step.Format, Stage: stage, Scope: string(node.Scope), Decision: decision, Reason: reason, Cache: string(node.Cache), DependsOn: dependencies, Output: output, Origins: origins, Inputs: inputs})
	}
	for _, root := range plan.Artifacts {
		if artifact, ok := planArtifact(plan.Nodes[root]); ok {
			result.Artifacts = append(result.Artifacts, artifact)
		}
		result.Artifacts = append(result.Artifacts, associatedPlanArtifacts(plan.Nodes[root])...)
	}
	return result
}

func formatPlanOrigin(origin manifest.Origin) string {
	if origin.Kind == manifest.OriginDefault {
		return "default"
	}
	if origin.Range.Filename == "" {
		return string(origin.Kind)
	}
	if origin.Kind == manifest.OriginGlobal {
		return "global:" + filepath.ToSlash(origin.Range.Filename)
	}
	return fmt.Sprintf("%s:%d:%d", filepath.ToSlash(origin.Range.Filename), origin.Range.StartLine, origin.Range.StartColumn)
}

func planArtifact(node pipeline.Node) (manifestPlanArtifact, bool) {
	if node.Output == "" {
		return manifestPlanArtifact{}, false
	}
	switch spec := node.Spec.(type) {
	case pipeline.PublishSpec:
		identity := node.Artifact
		format := identity.Format
		if format == "" {
			format = string(identity.Kind)
		}
		return manifestPlanArtifact{Target: identity.Target.OS + "/" + identity.Target.Arch, Format: format, Kind: identity.DisplayKind(), Path: spec.Destination, Signed: identity.Signed, Notarized: identity.Notarized}, true
	case pipeline.SignSpec:
		return manifestPlanArtifact{Target: spec.TargetOS + "/" + spec.TargetArch, Format: node.Artifact.Format, Kind: node.Artifact.DisplayKind(), Path: node.Output, Signed: node.Artifact.Signed, Notarized: node.Artifact.Notarized}, true
	case pipeline.PackageSpec:
		return manifestPlanArtifact{Target: spec.TargetOS + "/" + spec.TargetArch, Format: spec.Format, Kind: node.Artifact.DisplayKind(), Path: node.Output}, true
	case pipeline.CompileSpec:
		return manifestPlanArtifact{Target: spec.TargetOS + "/" + spec.TargetArch, Format: "binary", Kind: node.Artifact.DisplayKind(), Path: node.Output}, true
	case pipeline.PrebuiltSpec:
		return manifestPlanArtifact{Target: spec.Target.OS + "/" + spec.Target.Arch, Format: "binary", Kind: node.Artifact.DisplayKind(), Path: node.Output}, true
	default:
		return manifestPlanArtifact{}, false
	}
}

func resolvedPlanCompilers(plan pipeline.Plan) []manifestPlanCompiler {
	result := make([]manifestPlanCompiler, 0, len(plan.Nodes))
	for _, node := range plan.Nodes {
		if node.Kind != pipeline.CompileApplication {
			continue
		}
		spec, ok := node.Spec.(pipeline.CompileSpec)
		if !ok {
			continue
		}
		result = append(result, manifestPlanCompiler{CGOEnabled: spec.CGOEnabled, Binary: filepath.Base(spec.Output), Package: executablePackage(spec.Package), Target: spec.TargetOS + "/" + spec.TargetArch, Toolchain: spec.Toolchain, Tags: append([]string(nil), spec.Tags...), Obfuscated: spec.Obfuscated, GarbleArgs: append([]string(nil), spec.GarbleArgs...)})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Target != result[j].Target {
			return result[i].Target < result[j].Target
		}
		return result[i].Binary < result[j].Binary
	})
	return result
}

func planStage(kind pipeline.NodeKind) string {
	switch kind {
	case pipeline.InstallFrontendDependencies:
		return "prepare"
	case pipeline.GenerateBindings, pipeline.GenerateViews, pipeline.GeneratePlatformAssets:
		return "generate"
	case pipeline.BuildFrontend:
		return "frontend"
	case pipeline.CompileApplication:
		return "compile"
	case pipeline.ImportBinary:
		return "import"
	case pipeline.MergeUniversalBinaries:
		return "assemble"
	case pipeline.AssembleApplication:
		return "assemble"
	case pipeline.PackageArtifact:
		return "package"
	case pipeline.SignArtifact:
		return "sign"
	case pipeline.PublishArtifact:
		return "publish"
	case pipeline.CollectArtifacts:
		return "collect"
	case pipeline.RunHook:
		return "hook"
	default:
		return "unknown"
	}
}

type manifestHandler struct {
	root        string
	config      manifest.Config
	environment []string
	sources     sync.Map // what webWindows found in the source of each program
}

var manifestHostOS = runtime.GOOS
var manifestLipo = ToolLipo
var manifestToolPackage = toolPackage
var manifestSign = Sign
var manifestPrepareDMGForSigning = prepareManifestDMGForSigning
var manifestAppImageCreate = appimage.CreateNative
var manifestAppImageIdentity = appimage.Options.RuntimeIdentity
var manifestDockerImageIdentity = func(ctx context.Context, runtime, image string) (string, error) {
	output, err := exec.CommandContext(ctx, runtime, "image", "inspect", "--format", "{{.Id}}", image).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

func (h *manifestHandler) Identity(ctx context.Context, node pipeline.Node) (string, error) {
	if node.Kind == pipeline.ImportBinary {
		spec, err := manifestNodeSpec[pipeline.PrebuiltSpec](node)
		if err != nil {
			return "", err
		}
		if _, err := h.prebuiltSource(spec); err != nil {
			return "", err
		}
	}
	var tools []string
	var externalIdentity string
	if executable, err := os.Executable(); err == nil {
		tools = append(tools, executable)
	}
	switch node.Kind {
	case pipeline.InstallFrontendDependencies, pipeline.BuildFrontend:
		manager, directory := h.config.Frontend.PackageManager, h.config.Frontend.Directory
		var arguments []string
		switch spec := node.Spec.(type) {
		case pipeline.InstallSpec:
			manager, directory, arguments = spec.Manager, spec.Directory, spec.Arguments
		case pipeline.FrontendSpec:
			manager, directory, arguments = spec.Manager, spec.Directory, spec.Arguments
		default:
			return "", fmt.Errorf("invalid frontend spec for %s", node.Kind)
		}
		if len(arguments) > 0 {
			manager = arguments[0]
		}
		if manager == "" {
			manager = h.config.Frontend.PackageManager
		}
		executable := manager
		if !filepath.IsAbs(executable) && strings.ContainsAny(executable, `/\`) {
			executable = filepath.Join(h.root, directory, executable)
		}
		path, err := exec.LookPath(executable)
		if err != nil {
			return "", fmt.Errorf("%s not found: %w", manager, err)
		}
		tools = append(tools, path)
		if manager == "npm" {
			if node, err := exec.LookPath("node"); err == nil {
				tools = append(tools, node)
			}
		}
	case pipeline.GenerateBindings, pipeline.CompileApplication:
		environment := h.environment
		if spec, ok := node.Spec.(pipeline.CompileSpec); ok {
			environment = declaredEnvironment(environment, spec.Environment)
		}
		var err error
		externalIdentity, err = goEnvironmentFileIdentity(environment)
		if err != nil {
			return "", err
		}
		names := []string{"go"}
		if node.Kind == pipeline.CompileApplication {
			spec, err := manifestNodeSpec[pipeline.CompileSpec](node)
			if err != nil {
				return "", err
			}
			names = compilerToolNames(spec)
			if spec.Toolchain == "docker" {
				image := spec.ContainerImage
				if image == "" {
					image = "wails-cross"
				}
				externalIdentity, err = manifestDockerImageIdentity(ctx, names[0], image)
				if err != nil {
					return "", fmt.Errorf("inspect wails-cross image identity: %w", err)
				}
			}
		}
		for _, name := range names {
			path, err := exec.LookPath(name)
			if err != nil {
				return "", fmt.Errorf("%s not found: %w", name, err)
			}
			tools = append(tools, path)
		}
	case pipeline.PackageArtifact:
		spec, err := manifestNodeSpec[pipeline.PackageSpec](node)
		if err != nil {
			return "", err
		}
		if err := h.nativePackageSkip(spec); err != nil {
			return "", err
		}
		if spec.Format == "appimage" {
			options, err := h.appImageOptions(ctx, spec)
			if err != nil {
				return "", err
			}
			externalIdentity, err = manifestAppImageIdentity(options, ctx)
			if err != nil {
				// Its runtime is downloaded, and the other packages need no such thing.
				if spec.Project.Native && ctx.Err() == nil {
					return "", pipeline.Skip("Could not be made. " + err.Error())
				}
				return "", fmt.Errorf("AppImage runtime identity: %w", err)
			}
		} else if spec.TargetOS == "linux" && spec.Project.Native {
			// The same program can have had a source that could not be read.
			windows, _ := h.webWindows(ctx, spec)
			if err := ctx.Err(); err != nil {
				return "", err
			}
			externalIdentity = "web-windows:" + strconv.FormatBool(len(windows) > 0)
		}
		paths, err := h.packageToolPaths(ctx, spec)
		if err != nil {
			return "", err
		}
		tools = append(tools, paths...)
	case pipeline.SignArtifact:
		// The signer is implemented by this CLI; its executable identity below
		// is the complete tool identity.
	case pipeline.RunHook:
		spec, err := manifestNodeSpec[pipeline.HookSpec](node)
		if err != nil {
			return "", err
		}
		script, err := manifest.ResolveProjectPath(h.root, "hook script", spec.Script, true)
		if err != nil {
			return "", err
		}
		if interpreter, err := manifestHookInterpreter(script); err != nil {
			return "", err
		} else if interpreter != "" {
			tools = append(tools, interpreter)
		}
	default:
		// Built-in handlers are identified by the running CLI below.
	}
	identity, err := toolIdentity(tools...)
	if err != nil {
		return "", err
	}
	hookRoot := ""
	if node.Kind == pipeline.RunHook {
		hookRoot = "|hook-root:" + filepath.Clean(h.root)
	}
	return "wails-" + version.String() + ":" + string(node.Kind) + "|" + identity + "|external:" + externalIdentity + "|env:" + relevantEnvironment(node, h.environment) + hookRoot, nil
}

// nativePackageSkip stands a native project's package down when this computer cannot
// make it: an installer with nothing to compile it, or an AppImage with no Linux to
// gather a runtime from. winget installs NSIS off PATH, so it is looked for there too.
func nativePackageSkip(spec pipeline.PackageSpec) error { return nativePackageSkipIn("", spec) }

func (h *manifestHandler) nativePackageSkip(spec pipeline.PackageSpec) error {
	return nativePackageSkipIn(h.root, spec)
}

// nativePackageSkipIn is nativePackageSkip for the project in root, whose installer
// script it can read. A Windows installer is made in Go unless the project asks for
// what only NSIS does; then it is NSIS's, and stands down without it.
func nativePackageSkipIn(root string, spec pipeline.PackageSpec) error {
	if spec.Project.Native && spec.Format == "appimage" && spec.GTKVersion != 0 && spec.Config.RuntimeRoot == "" && (manifestHostOS != "linux" || runtime.GOARCH != spec.TargetArch) {
		return pipeline.Skip(needsLinux)
	}
	if !spec.Project.Native || spec.Format != "nsis" {
		return nil
	}
	reason := nsisOnly(root, spec)
	if reason == "" {
		return nil
	}
	if folder := nsis.Folder(); folder != "" {
		os.Setenv("PATH", folder+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	if _, err := exec.LookPath("makensis"); err != nil {
		return pipeline.Skip(needsNSISBecause(reason))
	}
	return nil
}

// nsisOnly is why a project's installer has to be compiled by NSIS, or "" when the Go
// installer does it: that does what the stock script does, and nothing a project
// adds to NSIS. Wake generates the stock script each time, so a script of the
// project's own comes only as packages.nsis.template.
func nsisOnly(_ string, spec pipeline.PackageSpec) string {
	if !pipeline.NSISRequired(spec.Config) {
		return ""
	}
	switch {
	case spec.Config.Template != "":
		return "the project has an installer script of its own"
	case len(spec.Config.Defines) > 0:
		return "the project sets NSIS defines"
	case spec.Config.Language != "" && !strings.EqualFold(spec.Config.Language, "English"):
		return "its installer is in " + spec.Config.Language
	}
	return ""
}

// WouldSkip lets a plan show a step that will stand down.
func (h *manifestHandler) WouldSkip(node pipeline.Node) string {
	spec, ok := node.Spec.(pipeline.PackageSpec)
	if !ok {
		return ""
	}
	var stoodDown *pipeline.SkipError
	if errors.As(h.nativePackageSkip(spec), &stoodDown) {
		return stoodDown.Reason
	}
	return ""
}

func (h *manifestHandler) packageToolPaths(ctx context.Context, spec pipeline.PackageSpec) ([]string, error) {
	if spec.Format != "nsis" {
		return nil, nil
	}
	if err := h.nativePackageSkip(spec); err != nil {
		return nil, err
	}
	if spec.Project.Native && nsisOnly(h.root, spec) == "" {
		return nil, nil // the Go installer: Go is all it takes
	}
	path, err := exec.LookPath("makensis")
	if err != nil {
		return nil, fmt.Errorf("nsis packaging requires makensis: %w", err)
	}
	return []string{path}, nil
}

func compilerToolNames(spec pipeline.CompileSpec) []string {
	var names []string
	if spec.Toolchain == "docker" {
		runtime := spec.ContainerRuntime
		if runtime == "" {
			runtime = "docker"
		}
		names = []string{runtime}
	} else {
		names = []string{"go"}
		if spec.Obfuscated {
			names = append(names, "garble")
		}
		if spec.Toolchain == "zig" {
			names = append(names, "zig")
		}
	}
	if spec.UPXLevel > 0 {
		names = append(names, "upx")
	}
	return names
}

// Go also reads persistent settings written by go env -w. The filename alone
// is not enough: edits must invalidate compilation even when no variable changes.
func goEnvironmentFileIdentity(overrides []string) (string, error) {
	values := environmentValues(mergeEnvironment(os.Environ(), overrides))
	path := values["GOENV"]
	if path == "off" {
		return "goenv:off", nil
	}
	if path == "" {
		directory, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(directory, "go", "env")
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "goenv:missing", nil
	}
	if err != nil {
		return "", fmt.Errorf("read Go environment configuration: %w", err)
	}
	return fmt.Sprintf("goenv:%x", sha256.Sum256(data)), nil
}

func relevantEnvironment(node pipeline.Node, overrides []string) string {
	keys := []string{"PATH"}
	switch node.Kind {
	case pipeline.InstallFrontendDependencies:
		keys = append(keys, "CI", "NODE_ENV", "NPM_CONFIG_USERCONFIG", "NPM_CONFIG_REGISTRY", "PNPM_HOME", "YARN_CACHE_FOLDER")
	case pipeline.BuildFrontend:
		keys = append(keys, "CI", "NODE_ENV", "NPM_CONFIG_USERCONFIG", "NPM_CONFIG_REGISTRY", "PNPM_HOME", "YARN_CACHE_FOLDER")
		if spec, ok := node.Spec.(pipeline.FrontendSpec); ok && !spec.Production {
			keys = append(keys, "FRONTEND_DEVSERVER_URL", wailsVitePort)
		}
	case pipeline.GenerateBindings, pipeline.CompileApplication:
		keys = append(keys, "GOENV", "GOFLAGS", "GOTOOLCHAIN", "GOWORK", "GOROOT", "GOEXPERIMENT", "GOAMD64", "GOARM64", "GO386", "GOARM", "GOMIPS", "GOMIPS64", "GOPPC64", "GORISCV64", "GOWASM", "CGO_ENABLED", "CC", "CXX", "CGO_CFLAGS", "CGO_CPPFLAGS", "CGO_CXXFLAGS", "CGO_LDFLAGS")
		if spec, ok := node.Spec.(pipeline.CompileSpec); ok && !spec.Production {
			keys = append(keys, "FRONTEND_DEVSERVER_URL", wailsVitePort)
		}
	case pipeline.RunHook:
		values := environmentValues(mergeEnvironment(os.Environ(), overrides))
		all := make([]string, 0, len(values))
		for key, value := range values {
			if strings.HasPrefix(key, "WAILS_") {
				continue
			}
			all = append(all, key+"="+value)
		}
		sort.Strings(all)
		return strings.Join(all, "\x00")
	}
	values := make([]string, 0, len(keys))
	resolved := environmentValues(mergeEnvironment(os.Environ(), overrides))
	for _, key := range keys {
		if value, ok := resolved[key]; ok {
			values = append(values, key+"="+value)
		}
	}
	sort.Strings(values)
	return strings.Join(values, "\x00")
}

func environmentValues(environment []string) map[string]string {
	result := make(map[string]string, len(environment))
	for _, entry := range environment {
		if key, value, ok := strings.Cut(entry, "="); ok {
			result[key] = value
		}
	}
	return result
}

func (h *manifestHandler) Run(ctx context.Context, node pipeline.Node) (pipeline.RunResult, error) {
	switch node.Kind {
	case pipeline.ImportBinary:
		spec, err := manifestNodeSpec[pipeline.PrebuiltSpec](node)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		return h.importBinary(spec)
	case pipeline.InstallFrontendDependencies:
		spec, err := manifestNodeSpec[pipeline.InstallSpec](node)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		return h.install(ctx, spec)
	case pipeline.GenerateBindings:
		spec, err := manifestNodeSpec[pipeline.BindingsSpec](node)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		return h.bindings(spec, node.Output)
	case pipeline.GenerateViews:
		spec, err := manifestNodeSpec[pipeline.ViewsSpec](node)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		return h.views(spec)
	case pipeline.BuildFrontend:
		spec, err := manifestNodeSpec[pipeline.FrontendSpec](node)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		return h.frontend(ctx, spec)
	case pipeline.CompileApplication:
		spec, err := manifestNodeSpec[pipeline.CompileSpec](node)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		return h.compile(ctx, spec)
	case pipeline.MergeUniversalBinaries:
		spec, err := manifestNodeSpec[pipeline.MergeSpec](node)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		return h.mergeUniversal(spec)
	case pipeline.GeneratePlatformAssets:
		spec, err := manifestNodeSpec[pipeline.AssetsSpec](node)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		return h.assets(spec)
	case pipeline.AssembleApplication:
		spec, err := manifestNodeSpec[pipeline.PackageSpec](node)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		return h.packageArtifact(ctx, spec)
	case pipeline.PackageArtifact:
		spec, err := manifestNodeSpec[pipeline.PackageSpec](node)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		return h.packageArtifact(ctx, spec)
	case pipeline.SignArtifact:
		spec, err := manifestNodeSpec[pipeline.SignSpec](node)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		return h.sign(ctx, spec)
	case pipeline.PublishArtifact:
		spec, err := manifestNodeSpec[pipeline.PublishSpec](node)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		return h.publish(spec)
	case pipeline.CollectArtifacts:
		spec, err := manifestNodeSpec[pipeline.CollectSpec](node)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		return h.collect(spec)
	case pipeline.RunHook:
		spec, err := manifestNodeSpec[pipeline.HookSpec](node)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		return h.runHook(ctx, spec)
	default:
		return pipeline.RunResult{}, fmt.Errorf("wake: no handler for %s", node.Kind)
	}
}

func (h *manifestHandler) runHook(ctx context.Context, spec pipeline.HookSpec) (result pipeline.RunResult, resultErr error) {
	script, err := manifest.ResolveProjectPath(h.root, "hook script", spec.Script, true)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	directory := h.root
	if spec.Directory != "" {
		directory, err = manifest.ResolveProjectPath(h.root, "hook directory", spec.Directory, true)
		if err != nil {
			return pipeline.RunResult{}, err
		}
	}
	output := ""
	if spec.ScopeOutput != "" {
		output, err = hookScopeOutputPath(h.root, spec.ScopeOutput)
		if err != nil {
			return pipeline.RunResult{}, err
		}
	}
	contextFile, contextDirectory, err := h.writeHookContext(spec, directory, output)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	removeContext := true
	defer func() {
		if !removeContext {
			return
		}
		if resultErr != nil && ctx.Err() == nil {
			contextDisplay := filepath.ToSlash(contextFile)
			if relative, relativeErr := filepath.Rel(h.root, contextFile); relativeErr == nil {
				contextDisplay = filepath.ToSlash(relative)
			}
			resultErr = fmt.Errorf("%w (context retained at %s)", resultErr, contextDisplay)
			return
		}
		_ = os.RemoveAll(contextDirectory)
	}()
	environment := mergeEnvironment(os.Environ(), h.environment)
	environment = removeEnvironmentKeys(environment, legacyHookContextEnvironment...)
	environment = append(environment, hookContextFileEnvironment+"="+contextFile)
	name, arguments, err := manifestHookCommand(script)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	detail, runErr := runManifestCommandWithEnvironment(ctx, directory, environment, name, arguments...)
	if runErr != nil {
		return pipeline.RunResult{Detail: detail}, runErr
	}
	for _, declared := range spec.DeclaredOutputs {
		path, resolveErr := manifest.ResolveProjectPath(h.root, "hook declared output", declared, false)
		if resolveErr != nil {
			return pipeline.RunResult{Detail: detail}, resolveErr
		}
		info, statErr := os.Stat(path)
		if statErr != nil {
			return pipeline.RunResult{Detail: detail}, fmt.Errorf("hook %s did not produce declared output %s: %w", spec.Phase, declared, statErr)
		}
		if !info.Mode().IsRegular() && !info.IsDir() {
			return pipeline.RunResult{Detail: detail}, fmt.Errorf("hook %s produced unsupported output type at %s", spec.Phase, declared)
		}
	}
	if len(spec.DeclaredOutputs) > 0 {
		root, rootErr := manifest.HookOutputRoot(spec.DeclaredOutputs)
		if rootErr != nil {
			return pipeline.RunResult{Detail: detail}, rootErr
		}
		path, resolveErr := manifest.ResolveProjectPath(h.root, "hook output root", root, false)
		if resolveErr != nil {
			return pipeline.RunResult{Detail: detail}, resolveErr
		}
		if pathErr := rejectHookOutputSymlinks(h.root, path, spec.Phase); pathErr != nil {
			return pipeline.RunResult{Detail: detail}, pathErr
		}
		if walkErr := filepath.WalkDir(path, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("hook %s output contains unsupported symlink %s", spec.Phase, path)
			}
			info, infoErr := entry.Info()
			if infoErr != nil {
				return infoErr
			}
			if !info.IsDir() && !info.Mode().IsRegular() {
				return fmt.Errorf("hook %s output contains unsupported file type at %s", spec.Phase, path)
			}
			return nil
		}); walkErr != nil {
			return pipeline.RunResult{Detail: detail}, walkErr
		}
	}
	if err := os.RemoveAll(contextDirectory); err != nil {
		return pipeline.RunResult{Detail: detail}, fmt.Errorf("remove hook %s context: %w", spec.Phase, err)
	}
	removeContext = false
	return pipeline.RunResult{Detail: detail}, nil
}

func hookScopeOutputPath(projectRoot, value string) (string, error) {
	clean := filepath.ToSlash(filepath.Clean(strings.ReplaceAll(value, `\`, "/")))
	if clean != ".wails" && !strings.HasPrefix(clean, ".wails/") {
		return manifest.ResolveProjectPath(projectRoot, "hook output", value, false)
	}
	if filepath.IsAbs(filepath.FromSlash(clean)) || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("hook output must be project-relative, got %q", value)
	}
	resolvedRoot, err := filepath.EvalSymlinks(projectRoot)
	if err != nil {
		return "", err
	}
	candidate := filepath.Join(projectRoot, filepath.FromSlash(clean))
	ancestor := candidate
	for {
		if _, statErr := os.Lstat(ancestor); statErr == nil {
			break
		} else if !errors.Is(statErr, fs.ErrNotExist) {
			return "", statErr
		}
		parent := filepath.Dir(ancestor)
		if parent == ancestor {
			return "", fmt.Errorf("hook output %q has no existing project ancestor", value)
		}
		ancestor = parent
	}
	resolvedAncestor, err := filepath.EvalSymlinks(ancestor)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(resolvedRoot, resolvedAncestor)
	if err != nil {
		return "", err
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("hook output %q resolves outside the project", value)
	}
	return candidate, nil
}

func rejectHookOutputSymlinks(projectRoot, output string, phase manifest.HookPhase) error {
	relative, err := filepath.Rel(projectRoot, output)
	if err != nil {
		return err
	}
	current := filepath.Clean(projectRoot)
	for _, component := range strings.Split(relative, string(filepath.Separator)) {
		current = filepath.Join(current, component)
		info, statErr := os.Lstat(current)
		if statErr != nil {
			return statErr
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("hook %s output contains unsupported symlink %s", phase, current)
		}
	}
	return nil
}

func (h *manifestHandler) collect(spec pipeline.CollectSpec) (pipeline.RunResult, error) {
	for _, artifact := range spec.Artifacts {
		path, err := existingArtifactPathInsideProject(h.root, artifact.Path)
		if err != nil {
			return pipeline.RunResult{}, fmt.Errorf("collect artifact %s: %w", artifact.Key, err)
		}
		info, err := os.Stat(path)
		if err != nil {
			return pipeline.RunResult{}, fmt.Errorf("collect artifact %s: %w", artifact.Key, err)
		}
		if !info.Mode().IsRegular() && !info.IsDir() {
			return pipeline.RunResult{}, fmt.Errorf("collect artifact %s: unsupported file type", artifact.Key)
		}
	}
	if _, err := pipeline.WriteArtifactReceipt(h.root, spec.Receipt, spec.Artifacts); err != nil {
		return pipeline.RunResult{}, err
	}
	return pipeline.RunResult{Output: spec.Receipt, Detail: fmt.Sprintf("collected %d artifact(s)", len(spec.Artifacts))}, nil
}

func (h *manifestHandler) publish(spec pipeline.PublishSpec) (pipeline.RunResult, error) {
	if len(spec.Associated) != 0 {
		return h.publishAssociated(spec, os.Rename)
	}
	cleanSource := filepath.ToSlash(filepath.Clean(spec.Source))
	if cleanSource != ".wails" && !strings.HasPrefix(cleanSource, ".wails/") {
		return pipeline.RunResult{}, fmt.Errorf("publish source %q is not in the generated .wails workspace", spec.Source)
	}
	cleanDestination := filepath.ToSlash(filepath.Clean(spec.Destination))
	if cleanDestination == ".wails" || strings.HasPrefix(cleanDestination, ".wails/") {
		return pipeline.RunResult{}, fmt.Errorf("publish destination %q is inside the generated .wails workspace", spec.Destination)
	}
	source, err := existingArtifactPathInsideProject(h.root, spec.Source)
	if err != nil {
		return pipeline.RunResult{}, fmt.Errorf("publish source: %w", err)
	}
	destination, err := pathInsideProject(h.root, spec.Destination)
	if err != nil {
		return pipeline.RunResult{}, fmt.Errorf("publish destination: %w", err)
	}
	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return pipeline.RunResult{}, err
	}
	transaction, err := os.MkdirTemp(parent, ".wails-publish-*")
	if err != nil {
		return pipeline.RunResult{}, err
	}
	defer os.RemoveAll(transaction)
	staged := filepath.Join(transaction, "artifact")
	if err := copyManifestPath(source, staged); err != nil {
		return pipeline.RunResult{}, err
	}
	if err := replacePathTransactional(staged, destination); err != nil {
		return pipeline.RunResult{}, err
	}
	return pipeline.RunResult{Output: spec.Destination}, nil
}

func existingArtifactPathInsideProject(root, value string) (string, error) {
	if value == "" || !strings.HasPrefix(filepath.ToSlash(filepath.Clean(value)), ".wails/") {
		return existingPathInsideProject(root, value)
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(root, filepath.FromSlash(value)))
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(resolvedRoot, resolved)
	if err != nil {
		return "", err
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q resolves outside the project", value)
	}
	return resolved, nil
}

func manifestNodeSpec[T pipeline.NodeSpec](node pipeline.Node) (T, error) {
	spec, ok := node.Spec.(T)
	if !ok {
		var zero T
		return zero, fmt.Errorf("wake: %s node carries %T, expected %T", node.Kind, node.Spec, zero)
	}
	return spec, nil
}

func (h *manifestHandler) install(ctx context.Context, s pipeline.InstallSpec) (pipeline.RunResult, error) {
	directory, err := existingPathInsideProject(h.root, s.Directory)
	if err != nil {
		return pipeline.RunResult{}, fmt.Errorf("frontend directory: %w", err)
	}
	if len(s.Arguments) > 0 {
		output, err := runManifestCommand(ctx, directory, declaredEnvironment(h.environment, s.Environment), s.Arguments[0], s.Arguments[1:]...)
		return pipeline.RunResult{Detail: output}, err
	}
	args := []string{s.Command}
	if s.Manager == "npm" {
		args = append(args, "--no-audit", "--no-fund")
	}
	output, err := runPackageManager(ctx, directory, declaredEnvironment(h.environment, s.Environment), s.Manager, args...)
	return pipeline.RunResult{Detail: output}, err
}

// views keeps views_gen.go and the manifest true to the project's view files, which
// is what wails3 edit sync does, and brings in what data objects need.
func (h *manifestHandler) views(s pipeline.ViewsSpec) (pipeline.RunResult, error) {
	written, err := viewgen.Sync(filepath.Join(h.root, s.Directory))
	if err != nil {
		return pipeline.RunResult{}, err
	}
	if err := bringInDatabase(h.root); err != nil {
		return pipeline.RunResult{}, err
	}
	if len(written) == 0 {
		return pipeline.RunResult{}, nil
	}
	return pipeline.RunResult{Detail: "Updated " + strings.Join(written, ", ")}, nil
}

func (h *manifestHandler) bindings(s pipeline.BindingsSpec, output string) (pipeline.RunResult, error) {
	// GenerateBindings sets the process-wide footer flag; restore the caller's
	// value after using the legacy command adapter.
	previous := DisableFooter
	defer func() { DisableFooter = previous }()
	flagsString := ""
	if len(s.Tags) > 0 {
		flagsString = "-tags " + strings.Join(s.Tags, ",")
	}
	outputDirectory, err := pathInsideProject(h.root, output)
	if err != nil {
		return pipeline.RunResult{}, fmt.Errorf("bindings output: %w", err)
	}
	environment := h.environment
	if s.CGOEnabled != "" {
		environment = append(append([]string(nil), environment...), "CGO_ENABLED="+s.CGOEnabled)
	}
	err = generateBindingsWithEnvironment(&flags.GenerateBindingsOptions{PackageDirectory: filepath.Join(h.root, executablePackage(s.Package)), BuildFlagsString: flagsString, OutputDirectory: outputDirectory, ModelsFilename: s.Config.ModelsFilename, IndexFilename: s.Config.IndexFilename, TimeType: s.Config.TimeType, TS: s.Config.TypeScript, UseInterfaces: s.Config.Interfaces, Clean: true, Silent: true, Obfuscated: s.Obfuscated}, nil, mergeEnvironment(os.Environ(), environment))
	return pipeline.RunResult{}, err
}

func (h *manifestHandler) frontend(ctx context.Context, s pipeline.FrontendSpec) (pipeline.RunResult, error) {
	directory, err := existingPathInsideProject(h.root, s.Directory)
	if err != nil {
		return pipeline.RunResult{}, fmt.Errorf("frontend directory: %w", err)
	}
	if len(s.Arguments) > 0 {
		env := declaredEnvironment(h.environment, s.Environment)
		env = append(env, "PRODUCTION="+fmt.Sprint(s.Production))
		output, err := runManifestCommand(ctx, directory, env, s.Arguments[0], s.Arguments[1:]...)
		return pipeline.RunResult{Detail: output}, err
	}
	var args []string
	switch s.Manager {
	case "npm", "pnpm", "bun":
		args = []string{"run", s.Command}
	case "yarn":
		args = []string{s.Command}
	}
	if s.Manager == "npm" {
		args = append(args, "--silent")
	}
	env := declaredEnvironment(h.environment, s.Environment)
	env = append(env, "PRODUCTION="+fmt.Sprint(s.Production))
	output, err := runPackageManager(ctx, directory, env, s.Manager, args...)
	return pipeline.RunResult{Detail: output}, err
}

func (h *manifestHandler) compile(ctx context.Context, s pipeline.CompileSpec) (pipeline.RunResult, error) {
	if s.Toolchain == "docker" && s.TargetOS != "android" && s.TargetOS != "ios" {
		return h.compileDocker(ctx, s)
	}
	switch s.TargetOS {
	case "android":
		return h.compileAndroid(ctx, s)
	case "ios":
		return h.compileIOS(ctx, s)
	}
	output := filepath.Join(h.root, filepath.FromSlash(s.Output))
	tool, args := compileGoArgs(s)
	if s.TargetOS == "windows" && !s.Console {
		overlay, err := h.windowsResourceOverlay(s)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		args = append(args, "-overlay", overlay)
	}
	env, err := nativeCompileEnvironment(s, h.environment)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	compileRoot := h.root
	if s.TargetOS == "windows" && !s.Console {
		compileRoot, err = filepath.EvalSymlinks(h.root)
		if err != nil {
			return pipeline.RunResult{}, err
		}
	}
	var result string
	err = producePathTransactional(output, ".compile-output-*", func(staged string) error {
		var runErr error
		result, runErr = runManifestCommand(ctx, compileRoot, env, tool, append(args, "-o", staged, executablePackage(s.Package))...)
		if runErr == nil {
			runErr = h.compressExecutable(ctx, s, staged, &result)
		}
		return runErr
	})
	if err != nil && strings.Contains(result, "updates to go.mod needed") {
		return pipeline.RunResult{}, fmt.Errorf("go module files need maintenance; run `go mod tidy` manually: %w", err)
	}
	return pipeline.RunResult{Detail: result}, err
}

func nativeCompileEnvironment(s pipeline.CompileSpec, overrides []string) ([]string, error) {
	env := declaredEnvironment(overrides, s.Environment)
	env = append(env, "GOOS="+s.TargetOS, "GOARCH="+s.TargetArch)
	if s.CGOEnabled != "" {
		env = append(env, "CGO_ENABLED="+s.CGOEnabled)
	} else if s.TargetOS == "darwin" {
		env = append(env, "CGO_ENABLED=1")
	}
	if s.Toolchain == "zig" {
		triple, err := zigTarget(s.TargetOS, s.TargetArch)
		if err != nil {
			return nil, err
		}
		env = append(env, "CC=zig cc -target "+triple, "CXX=zig c++ -target "+triple)
		if s.CGOEnabled == "" {
			env = append(env, "CGO_ENABLED=1")
		}
	}
	if s.TargetOS == "darwin" && s.MinimumVersion != "" {
		minimumFlag := "-mmacosx-version-min=" + s.MinimumVersion
		env = append(env, "MACOSX_DEPLOYMENT_TARGET="+s.MinimumVersion, "CGO_CFLAGS="+minimumFlag, "CGO_LDFLAGS="+minimumFlag)
	}
	return env, nil
}

func zigTarget(targetOS, targetArch string) (string, error) {
	targets := map[string]string{
		"windows/amd64": "x86_64-windows-gnu",
		"windows/arm64": "aarch64-windows-gnu",
		"linux/amd64":   "x86_64-linux-gnu",
		"linux/arm64":   "aarch64-linux-gnu",
	}
	if target := targets[targetOS+"/"+targetArch]; target != "" {
		return target, nil
	}
	return "", fmt.Errorf("zig toolchain does not support %s/%s", targetOS, targetArch)
}

func (h *manifestHandler) compileDocker(ctx context.Context, s pipeline.CompileSpec) (pipeline.RunResult, error) {
	if manifestHostOS == "windows" {
		return pipeline.RunResult{}, fmt.Errorf("docker cross-compilation from Windows is not yet supported by the generated-workspace mount adapter")
	}
	output := filepath.Join(h.root, filepath.FromSlash(s.Output))
	tool, buildArgs := compileGoArgs(s)
	if s.TargetOS == "windows" && !s.Console {
		overlay, err := h.windowsResourceOverlay(s)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		buildArgs = append(buildArgs, "-overlay", overlay)
	}
	cc, cxx, err := dockerCompilers(s.TargetOS, s.TargetArch)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	runtime := s.ContainerRuntime
	if runtime == "" {
		runtime = "docker"
	}
	image := s.ContainerImage
	if image == "" {
		image = "wails-cross"
	}
	rootMount := h.root + ":" + h.root
	readOnlySuffix := ":ro"
	if runtime == "podman" {
		rootMount += ":Z"
		readOnlySuffix = ":ro,Z"
	}
	arguments := []string{"run", "--rm"}
	if s.TargetOS == "linux" {
		arguments = append(arguments, "--platform", "linux/"+s.TargetArch)
	}
	arguments = append(arguments, "-w", h.root, "-v", rootMount)
	for _, localRoot := range s.LocalRoots {
		arguments = append(arguments, "-v", localRoot+":"+localRoot+readOnlySuffix)
	}
	for _, value := range []string{"GOOS=" + s.TargetOS, "GOARCH=" + s.TargetArch, "CGO_ENABLED=1", "CC=" + cc, "CXX=" + cxx} {
		arguments = append(arguments, "-e", value)
	}
	environment := environmentValues(declaredEnvironment(h.environment, s.Environment))
	keys := make([]string, 0, len(environment))
	for key := range environment {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		arguments = append(arguments, "-e", key+"="+environment[key])
	}
	if s.CGOEnabled != "" {
		arguments = append(arguments, "-e", "CGO_ENABLED="+s.CGOEnabled)
	}
	if s.TargetOS == "darwin" && s.MinimumVersion != "" {
		arguments = append(arguments, "-e", "MACOSX_DEPLOYMENT_TARGET="+s.MinimumVersion)
	}
	arguments = append(arguments, "--entrypoint", tool, image)
	var result string
	err = producePathTransactional(output, ".docker-compile-output-*", func(staged string) error {
		commandArguments := append(append([]string(nil), arguments...), buildArgs...)
		commandArguments = append(commandArguments, "-o", staged, executablePackage(s.Package))
		var runErr error
		result, runErr = runManifestCommand(ctx, h.root, nil, runtime, commandArguments...)
		if runErr == nil {
			runErr = h.compressExecutable(ctx, s, staged, &result)
		}
		return runErr
	})
	if err != nil && strings.Contains(result, "updates to go.mod needed") {
		return pipeline.RunResult{}, fmt.Errorf("go module files need maintenance; run `go mod tidy` manually: %w", err)
	}
	return pipeline.RunResult{Detail: result}, err
}

func dockerCompilers(targetOS, targetArch string) (string, string, error) {
	if targetArch != "amd64" && targetArch != "arm64" {
		return "", "", fmt.Errorf("docker toolchain does not support %s/%s", targetOS, targetArch)
	}
	if targetOS == "linux" {
		return "gcc", "g++", nil
	}
	if targetOS == "windows" || targetOS == "darwin" {
		compiler := "zcc-" + targetOS + "-" + targetArch
		return compiler, compiler, nil
	}
	return "", "", fmt.Errorf("docker toolchain does not support %s/%s", targetOS, targetArch)
}

func (h *manifestHandler) mergeUniversal(s pipeline.MergeSpec) (pipeline.RunResult, error) {
	inputs := make([]string, len(s.Inputs))
	for index, input := range s.Inputs {
		inputs[index] = filepath.Join(h.root, filepath.FromSlash(input))
	}
	output := filepath.Join(h.root, filepath.FromSlash(s.Output))
	previous := DisableFooter
	defer func() { DisableFooter = previous }()
	err := producePathTransactional(output, ".universal-output-*", func(staged string) error {
		return manifestLipo(&flags.Lipo{Inputs: inputs, Output: staged})
	})
	return pipeline.RunResult{}, err
}

func compileGoArgs(s pipeline.CompileSpec) (string, []string) {
	tool := "go"
	args := []string{"build"}
	if s.Obfuscated {
		tool = "garble"
		args = append(append([]string{}, s.GarbleArgs...), "build")
	}
	if len(s.Tags) > 0 {
		args = append(args, "-tags", strings.Join(s.Tags, ","))
	}
	if s.TrimPath {
		args = append(args, "-trimpath")
	}
	if !s.VCSInfo {
		args = append(args, "-buildvcs=false")
	}
	if len(s.CompilerFlags) > 0 {
		args = append(args, "-gcflags", strings.Join(s.CompilerFlags, " "))
	}
	ld := append([]string{}, s.LinkerFlags...)
	if s.TargetOS == "windows" && !s.Console {
		ld = append(ld, "-H=windowsgui")
	}
	if s.Strip {
		ld = appendUniqueStrings(ld, "-w", "-s")
	}
	if len(ld) > 0 {
		args = append(args, "-ldflags", strings.Join(ld, " "))
	}
	return tool, args
}

func (h *manifestHandler) windowsResourceOverlay(s pipeline.CompileSpec) (string, error) {
	root, err := filepath.EvalSymlinks(h.root)
	if err != nil {
		return "", err
	}
	assets := filepath.Join(h.root, filepath.FromSlash(s.Assets), "windows")
	generated := filepath.Join(root, ".wails", "generated", "windows", s.TargetArch, filepath.Base(s.Output))
	syso := filepath.Join(generated, "wails_windows_"+s.TargetArch+".syso")
	moduleData, err := os.ReadFile(filepath.Join(h.root, "go.mod"))
	if err != nil {
		return "", err
	}
	modulePath := modfile.ModulePath(moduleData)
	if modulePath == "" {
		return "", fmt.Errorf("Windows resources require a module path in go.mod")
	}
	// Go's pack and CGo steps open .syso files directly, bypassing -overlay.
	// Keep the object in a real generated package and overlay only its import.
	virtual := filepath.Join(root, filepath.FromSlash(executablePackage(s.Package)), "wails_windows_resources.go")
	if _, err := os.Lstat(virtual); err == nil {
		return "", fmt.Errorf("Windows resource overlay would replace project file %s", virtual)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	data, err := json.Marshal(struct {
		Replace map[string]string `json:"Replace"`
	}{map[string]string{virtual: filepath.Join(generated, "overlay", "import.go")}})
	if err != nil {
		return "", err
	}
	overlay := filepath.Join(generated, "overlay.json")
	err = prepareGeneratedWorkspace(generated, ".windows-resource-stage-*", func(staged string) error {
		if err := GenerateSyso(&SysoOptions{Manifest: filepath.Join(assets, "wails.exe.manifest"), Info: filepath.Join(assets, "info.json"), Icon: filepath.Join(assets, "icon.ico"), Out: filepath.Join(staged, filepath.Base(syso)), Arch: s.TargetArch}); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(staged, "resources.go"), []byte("package wailsresources\n"), 0o644); err != nil {
			return err
		}
		relativeGenerated, err := filepath.Rel(root, generated)
		if err != nil {
			return err
		}
		importPath := modulePath + "/" + filepath.ToSlash(relativeGenerated)
		if err := os.MkdirAll(filepath.Join(staged, "overlay"), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(staged, "overlay", "import.go"), []byte(fmt.Sprintf("package main\nimport _ %q\n", importPath)), 0o644); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(staged, "overlay.json"), data, 0o644)
	})
	return overlay, err
}

func (h *manifestHandler) compileAndroid(ctx context.Context, s pipeline.CompileSpec) (pipeline.RunResult, error) {
	sdk := firstNonempty(os.Getenv("ANDROID_HOME"), os.Getenv("ANDROID_SDK_ROOT"))
	ndk := os.Getenv("ANDROID_NDK_HOME")
	if ndk == "" && sdk != "" {
		matches, _ := filepath.Glob(filepath.Join(sdk, "ndk", "*"))
		sort.Strings(matches)
		if len(matches) > 0 {
			ndk = matches[len(matches)-1]
		}
	}
	if ndk == "" {
		return pipeline.RunResult{}, fmt.Errorf("android NDK not found; set ANDROID_NDK_HOME or install an NDK under ANDROID_HOME")
	}
	hostTag := "linux-x86_64"
	switch manifestHostOS {
	case "darwin":
		hostTag = "darwin-x86_64"
	case "windows":
		hostTag = "windows-x86_64"
	}
	triple := "aarch64-linux-android"
	jni := "arm64-v8a"
	if s.TargetArch == "amd64" {
		triple = "x86_64-linux-android"
		jni = "x86_64"
	}
	if s.TargetArch != "arm64" && s.TargetArch != "amd64" {
		return pipeline.RunResult{}, fmt.Errorf("unsupported Android architecture %s", s.TargetArch)
	}
	minSDK := s.MinimumVersion
	if minSDK == "" {
		minSDK = "21"
	}
	toolchain := filepath.Join(ndk, "toolchains", "llvm", "prebuilt", hostTag, "bin")
	cc := filepath.Join(toolchain, triple+minSDK+"-clang")
	cxx := filepath.Join(toolchain, triple+minSDK+"-clang++")
	if manifestHostOS == "windows" {
		cc += ".cmd"
		cxx += ".cmd"
	}
	if _, err := os.Stat(cc); err != nil {
		return pipeline.RunResult{}, fmt.Errorf("android compiler not found: %s", cc)
	}
	output := filepath.Join(h.root, s.Output)
	s.Tags = appendUniqueStrings(s.Tags, "android")
	tool, args := compileGoArgs(s)
	args = append(args, "-buildmode=c-shared", "-overlay", filepath.Join(h.root, s.Assets, "android", "overlay.json"))
	env := []string{"GOOS=android", "GOARCH=" + s.TargetArch, "CGO_ENABLED=1", "CC=" + cc, "CXX=" + cxx, "WAILS_ANDROID_JNI=" + jni}
	var result string
	err := producePathTransactional(output, ".android-compile-output-*", func(staged string) error {
		var runErr error
		result, runErr = runManifestCommand(ctx, h.root, env, tool, append(args, "-o", staged, executablePackage(s.Package))...)
		if runErr == nil {
			runErr = h.compressExecutable(ctx, s, staged, &result)
		}
		return runErr
	})
	return pipeline.RunResult{Detail: result}, err
}

func (h *manifestHandler) compileIOS(ctx context.Context, s pipeline.CompileSpec) (pipeline.RunResult, error) {
	if manifestHostOS != "darwin" {
		return pipeline.RunResult{}, fmt.Errorf("iOS builds require macOS and Xcode")
	}
	destination := s.Destination
	if destination == "" {
		destination = "simulator"
	}
	sdk := "iphonesimulator"
	suffix := "-simulator"
	minFlag := "-mios-simulator-version-min="
	if destination == "device" {
		sdk = "iphoneos"
		suffix = ""
		minFlag = "-miphoneos-version-min="
	}
	sdkPath, err := commandOutput(ctx, h.root, "xcrun", "--sdk", sdk, "--show-sdk-path")
	if err != nil {
		return pipeline.RunResult{}, err
	}
	clang, err := commandOutput(ctx, h.root, "xcrun", "--sdk", sdk, "--find", "clang")
	if err != nil {
		return pipeline.RunResult{}, err
	}
	minimum := s.MinimumVersion
	if minimum == "" {
		minimum = "15.0"
	}
	target := s.TargetArch + "-apple-ios" + minimum + suffix
	output := filepath.Join(h.root, s.Output)
	s.Tags = appendUniqueStrings(s.Tags, "ios")
	tool, args := compileGoArgs(s)
	args = append(args, "-buildmode=c-archive", "-overlay", filepath.Join(h.root, s.Assets, "ios", "xcode", "overlay.json"))
	flags := "-isysroot " + sdkPath + " -target " + target + " " + minFlag + minimum
	env := []string{"GOOS=ios", "GOARCH=" + s.TargetArch, "CGO_ENABLED=1", "CC=" + clang, "CGO_CFLAGS=" + flags, "CGO_LDFLAGS=-isysroot " + sdkPath + " -target " + target}
	var result string
	err = producePathTransactional(output, ".ios-compile-output-*", func(staged string) error {
		var runErr error
		result, runErr = runManifestCommand(ctx, h.root, env, tool, append(args, "-o", staged, executablePackage(s.Package))...)
		if runErr == nil {
			runErr = h.compressExecutable(ctx, s, staged, &result)
		}
		return runErr
	})
	return pipeline.RunResult{Detail: result}, err
}

func commandOutput(ctx context.Context, dir, name string, args ...string) (string, error) {
	output, err := runManifestCommand(ctx, dir, nil, name, args...)
	if err != nil {
		return "", fmt.Errorf("%s: %s: %w", name, output, err)
	}
	return strings.TrimSpace(output), nil
}
func firstNonempty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func (h *manifestHandler) assets(s pipeline.AssetsSpec) (pipeline.RunResult, error) {
	output := filepath.Join(h.root, filepath.FromSlash(s.Directory))
	parent := filepath.Dir(output)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return pipeline.RunResult{}, err
	}
	tmp, err := os.MkdirTemp(parent, ".assets-*")
	if err != nil {
		return pipeline.RunResult{}, err
	}
	defer os.RemoveAll(tmp)
	options := &BuildAssetsOptions{Native: s.Project.Native, Dir: tmp, Name: s.Project.Name, BinaryName: s.Project.BinaryName, ProductName: s.Project.ProductName, ProductDescription: s.Project.Description, ProductVersion: s.Project.Version, ProductCompany: s.Project.CompanyName, ProductIdentifier: s.Project.Identifier, ProductCopyright: s.Project.Copyright, ProductComments: writtenComments(s.Project.Native, s.Project.Comments), Silent: true, Typescript: h.config.Frontend.Bindings.TypeScript, UseInterfaces: h.config.Frontend.Bindings.Interfaces}
	if err := GenerateBuildAssets(options); err != nil {
		return pipeline.RunResult{}, err
	}
	if s.Project.Icon != "" {
		source, err := existingPathInsideProject(h.root, s.Project.Icon)
		if err != nil {
			return pipeline.RunResult{}, fmt.Errorf("project.icon: %w", err)
		}
		icon := filepath.Join(tmp, "appicon.png")
		if err := copyManifestPath(source, icon); err != nil {
			return pipeline.RunResult{}, err
		}
		if err := GenerateIcons(&IconsOptions{Input: icon, WindowsFilename: filepath.Join(tmp, "windows", "icon.ico"), MacFilename: filepath.Join(tmp, "darwin", "icons.icns")}); err != nil {
			return pipeline.RunResult{}, err
		}
	}
	associations, err := h.stageAssociationIcons(tmp, s.TargetOS, s.Associations)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	configPath, err := writeGeneratedConfig(tmp, s.Project, associations, s.Protocols, s.BackgroundModes)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	if err := UpdateBuildAssets(&UpdateBuildAssetsOptions{
		Dir: tmp, Name: s.Project.Name, BinaryName: s.Project.BinaryName, Config: configPath, Silent: true,
		ProductName: s.Project.ProductName, ProductDescription: s.Project.Description,
		ProductVersion: s.Project.Version, ProductCompany: s.Project.CompanyName,
		ProductIdentifier: s.Project.Identifier, ProductCopyright: s.Project.Copyright,
		ProductComments: writtenComments(s.Project.Native, s.Project.Comments),
	}); err != nil {
		return pipeline.RunResult{}, err
	}
	staged, err := os.MkdirTemp(parent, ".assets-stage-*")
	if err != nil {
		return pipeline.RunResult{}, err
	}
	defer os.RemoveAll(staged)
	source := filepath.Join(tmp, s.TargetOS)
	if err := copyManifestPath(source, filepath.Join(staged, s.TargetOS)); err != nil {
		return pipeline.RunResult{}, err
	}
	_ = os.Remove(filepath.Join(staged, s.TargetOS, "Taskfile.yml"))
	if err := copyManifestPath(filepath.Join(tmp, "appicon.png"), filepath.Join(staged, "appicon.png")); err != nil {
		return pipeline.RunResult{}, err
	}
	resolvedConfig := filepath.Join(staged, "config.yml")
	if err := copyManifestPath(configPath, resolvedConfig); err != nil {
		return pipeline.RunResult{}, err
	}
	switch s.TargetOS {
	case "ios":
		xcode := filepath.Join(staged, "ios", "xcode")
		overlay := filepath.Join(xcode, "overlay.json")
		if err := IOSOverlayGen(&IOSOverlayGenOptions{Out: overlay, Config: resolvedConfig}); err != nil {
			return pipeline.RunResult{}, err
		}
		if err := rebaseGeneratedOverlay(overlay, staged, output); err != nil {
			return pipeline.RunResult{}, err
		}
		icon := filepath.Join(staged, "appicon.png")
		if h.config.Targets.IOS.Icon != "" {
			icon, err = existingPathInsideProject(h.root, h.config.Targets.IOS.Icon)
			if err != nil {
				return pipeline.RunResult{}, err
			}
		}
		if err := IOSXcodeGen(&IOSXcodeGenOptions{OutDir: xcode, Config: resolvedConfig, Icon: icon}); err != nil {
			return pipeline.RunResult{}, err
		}
	case "android":
		// Packaging stays unsigned; only the explicit signing stage may use credentials.
		if err := prepareUnsignedAndroidRelease(filepath.Join(staged, "android", "app", "build.gradle")); err != nil {
			return pipeline.RunResult{}, err
		}
		overlay := filepath.Join(staged, "android", "overlay.json")
		if err := AndroidOverlayGen(&AndroidOverlayGenOptions{Out: overlay, Config: resolvedConfig}); err != nil {
			return pipeline.RunResult{}, err
		}
		if err := rebaseGeneratedOverlay(overlay, staged, output); err != nil {
			return pipeline.RunResult{}, err
		}
	}
	// Apply generated settings before copying complete user replacements.
	if err := applyGeneratedTargetSettings(staged, s); err != nil {
		return pipeline.RunResult{}, err
	}
	if err := h.applyUserPlatformInputs(staged, s.TargetOS, s.Project.BinaryName); err != nil {
		return pipeline.RunResult{}, err
	}
	if err := h.applyMicrophoneMetadata(staged, s); err != nil {
		return pipeline.RunResult{}, err
	}
	if err := h.applyUserSigningInputs(staged, s.TargetOS); err != nil {
		return pipeline.RunResult{}, err
	}
	return pipeline.RunResult{}, replacePathTransactional(staged, output)
}

func rebaseGeneratedOverlay(overlayPath, stagedRoot, publishedRoot string) error {
	data, err := os.ReadFile(overlayPath)
	if err != nil {
		return err
	}
	var overlay struct {
		Replace map[string]string `json:"Replace"`
	}
	if err := json.Unmarshal(data, &overlay); err != nil {
		return fmt.Errorf("parse generated Go overlay: %w", err)
	}
	for virtual, generated := range overlay.Replace {
		relative, err := filepath.Rel(stagedRoot, generated)
		if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return fmt.Errorf("generated Go overlay replacement %q is outside staging root %q", generated, stagedRoot)
		}
		overlay.Replace[virtual] = filepath.Join(publishedRoot, relative)
	}
	data, err = json.MarshalIndent(overlay, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(overlayPath, data, 0o644)
}

// associationIconStem names the staged icon of the association at index, without its
// extension. Installers take the icon in by this name, not by the project's own.
func associationIconStem(index int) string { return fmt.Sprintf("association-%03d", index) }

func (h *manifestHandler) stageAssociationIcons(generatedRoot, targetOS string, associations []manifest.Association) ([]manifest.Association, error) {
	result := append([]manifest.Association(nil), associations...)
	for index := range result {
		if result[index].Icon == "" {
			continue
		}
		source, err := existingPathInsideProject(h.root, result[index].Icon)
		if err != nil {
			return nil, fmt.Errorf("file_associations[%q].icon: %w", result[index].Name, err)
		}
		stem := associationIconStem(index)
		switch targetOS {
		case "windows":
			destination := filepath.Join(generatedRoot, "windows", stem+".ico")
			if strings.EqualFold(filepath.Ext(source), ".ico") {
				err = copyManifestPath(source, destination)
			} else {
				err = GenerateIcons(&IconsOptions{Input: source, WindowsFilename: destination})
			}
			result[index].Icon = stem
		case "darwin":
			destination := filepath.Join(generatedRoot, "darwin", stem+".icns")
			if strings.EqualFold(filepath.Ext(source), ".icns") {
				err = copyManifestPath(source, destination)
			} else {
				err = GenerateIcons(&IconsOptions{Input: source, MacFilename: destination})
			}
			result[index].Icon = stem
		case "ios":
			name := stem + filepath.Ext(source)
			destination := filepath.Join(generatedRoot, "ios", "xcode", "main", name)
			err = copyManifestPath(source, destination)
			result[index].Icon = name
		case "linux":
			name := stem + filepath.Ext(source)
			destination := filepath.Join(generatedRoot, "linux", name)
			err = copyManifestPath(source, destination)
			result[index].Icon = name
		case "android":
			name := stem + filepath.Ext(source)
			destination := filepath.Join(generatedRoot, "android", "app", "src", "main", "assets", name)
			err = copyManifestPath(source, destination)
			result[index].Icon = name
		default:
			return nil, fmt.Errorf("file_associations[%q].icon: unsupported target %s", result[index].Name, targetOS)
		}
		if err != nil {
			return nil, fmt.Errorf("file_associations[%q].icon: %w", result[index].Name, err)
		}
	}
	return result, nil
}

func (h *manifestHandler) applyUserSigningInputs(assetsRoot, targetOS string) error {
	signing := manifestSigningPlatform(h.config.Signing, targetOS)
	if signing == nil {
		return fmt.Errorf("unsupported signing assets %q", targetOS)
	}
	for _, input := range []struct {
		field, source, name string
	}{
		{"entitlements", signing.Entitlements, "entitlements"},
		{"provisioning_profile", signing.ProvisioningProfile, "provisioning-profile"},
	} {
		if input.source == "" {
			continue
		}
		source, err := signingconfig.ResolvePath(h.root, *signing, input.field, input.source)
		if err != nil {
			return fmt.Errorf("signing.%s.%s: %w", targetOS, input.field, err)
		}
		destination := filepath.Join(assetsRoot, "signing", input.name+filepath.Ext(source))
		if err := copyManifestPath(source, destination); err != nil {
			return err
		}
	}
	return nil
}

func manifestSigningPlatform(signing manifest.Signing, targetOS string) *manifest.SigningPlatform {
	switch targetOS {
	case "windows":
		return &signing.Windows
	case "darwin":
		return &signing.Darwin
	case "linux":
		return &signing.Linux
	case "ios":
		return &signing.IOS
	case "android":
		return &signing.Android
	default:
		return nil
	}
}

func replacePathTransactional(staged, destination string) error {
	return replacePathTransactionalWithOperations(staged, destination, replacePathOperations{
		mkdirTemp: os.MkdirTemp,
		lstat:     os.Lstat,
		rename:    os.Rename,
		removeAll: os.RemoveAll,
	})
}

type replacePathOperations struct {
	mkdirTemp func(string, string) (string, error)
	lstat     func(string) (fs.FileInfo, error)
	rename    func(string, string) error
	removeAll func(string) error
}

func replacePathTransactionalWithOperations(staged, destination string, operations replacePathOperations) error {
	transaction, err := operations.mkdirTemp(filepath.Dir(destination), ".wails-replace-*")
	if err != nil {
		return err
	}
	defer operations.removeAll(transaction)
	previous := filepath.Join(transaction, "previous")
	hadPrevious := false
	if _, err := operations.lstat(destination); err == nil {
		if err := operations.rename(destination, previous); err != nil {
			return err
		}
		hadPrevious = true
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := operations.rename(staged, destination); err != nil {
		if hadPrevious {
			if rollbackErr := operations.rename(previous, destination); rollbackErr != nil {
				return errors.Join(err, fmt.Errorf("restore previous generated workspace: %w", rollbackErr))
			}
		}
		return err
	}
	return nil
}

func (h *manifestHandler) applyUserPlatformInputs(assetsRoot, targetOS, binaryName string) error {
	platform := manifestPlatform(h.config.Targets, targetOS)
	if platform == nil {
		return fmt.Errorf("unsupported platform assets %q", targetOS)
	}
	type replacement struct {
		field, source, destination string
	}
	var replacements []replacement
	switch targetOS {
	case "windows":
		replacements = []replacement{{"icon", platform.Icon, "windows/icon.ico"}, {"manifest", platform.Manifest, "windows/wails.exe.manifest"}}
	case "darwin":
		replacements = []replacement{{"icon", platform.Icon, "darwin/icons.icns"}, {"assets_car", platform.AssetsCar, "darwin/Assets.car"}, {"info_plist", platform.InfoPlist, "darwin/Info.plist"}}
	case "linux":
		replacements = []replacement{{"icon", platform.Icon, "appicon.png"}, {"desktop_entry", platform.DesktopEntry, filepath.Join("linux", binaryName+".desktop")}}
	case "ios":
		replacements = []replacement{{"icon", platform.Icon, "ios/icon.png"}, {"assets_car", platform.AssetsCar, "ios/xcode/main/Assets.car"}, {"info_plist", platform.InfoPlist, "ios/xcode/main/Info.plist"}}
	case "android":
		replacements = []replacement{{"manifest", platform.Manifest, "android/app/src/main/AndroidManifest.xml"}}
	}
	for _, item := range replacements {
		if item.source == "" {
			continue
		}
		source, err := existingPathInsideProject(h.root, item.source)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", targetOS, item.field, err)
		}
		if err := copyManifestPath(source, filepath.Join(assetsRoot, item.destination)); err != nil {
			return err
		}
	}
	return nil
}

func manifestPlatform(targets manifest.Targets, targetOS string) *manifest.Platform {
	switch targetOS {
	case "windows":
		return &targets.Windows
	case "darwin":
		return &targets.Darwin
	case "linux":
		return &targets.Linux
	case "ios":
		return &targets.IOS
	case "android":
		return &targets.Android
	default:
		return nil
	}
}

func applyGeneratedTargetSettings(output string, spec pipeline.AssetsSpec) error {
	if spec.TargetOS == "ios" {
		// packageIOS links the executable using project.binary_name. Keep the
		// bundle metadata in lockstep so Simulator and devices can install and
		// launch the generated app, before applying a complete user-owned Info.plist replacement.
		info := filepath.Join(output, "ios", "xcode", "main", "Info.plist")
		if err := replacePlistString(info, "CFBundleExecutable", spec.Project.BinaryName); err != nil {
			return err
		}
	}
	if spec.Project.BuildNumber > 0 {
		value := strconv.Itoa(spec.Project.BuildNumber)
		for _, path := range []string{
			filepath.Join(output, "darwin", "Info.plist"),
			filepath.Join(output, "ios", "xcode", "main", "Info.plist"),
		} {
			if err := replacePlistString(path, "CFBundleVersion", value); err != nil {
				return err
			}
		}
		gradle := filepath.Join(output, "android", "app", "build.gradle")
		if err := replaceGeneratedPattern(gradle, regexp.MustCompile(`(?m)^(\s*versionCode\s*(?:=\s*)?)\d+`), "${1}"+value); err != nil {
			return err
		}
		nsis := filepath.Join(output, "windows", "nsis", "project.nsi")
		if err := replaceGeneratedLiteral(nsis, `${INFO_PRODUCTVERSION}.0`, `${INFO_PRODUCTVERSION}.`+value); err != nil {
			return err
		}
	}
	if spec.TargetOS == "android" {
		gradle := filepath.Join(output, "android", "app", "build.gradle")
		for _, setting := range []struct {
			value   string
			pattern *regexp.Regexp
			format  string
		}{
			{spec.Project.Identifier, regexp.MustCompile(`(?m)^(\s*applicationId\s*(?:=\s*)?)["'][^"']*["']`), `${1}"%s"`},
			{spec.Project.Version, regexp.MustCompile(`(?m)^(\s*versionName\s*(?:=\s*)?)["'][^"']*["']`), `${1}"%s"`},
			{spec.MinimumVersion, regexp.MustCompile(`(?m)^(\s*minSdk\s*(?:=\s*)?)\d+`), `${1}%s`},
			{positiveIntString(spec.TargetSDK), regexp.MustCompile(`(?m)^(\s*targetSdk\s*(?:=\s*)?)\d+`), `${1}%s`},
		} {
			if setting.value == "" {
				continue
			}
			if err := replaceGeneratedPattern(gradle, setting.pattern, fmt.Sprintf(setting.format, setting.value)); err != nil {
				return err
			}
		}
	}
	if spec.MinimumVersion != "" {
		keys := map[string]string{"darwin": "LSMinimumSystemVersion", "ios": "MinimumOSVersion"}
		if key := keys[spec.TargetOS]; key != "" {
			path := filepath.Join(output, spec.TargetOS, "Info.plist")
			if spec.TargetOS == "ios" {
				path = filepath.Join(output, "ios", "xcode", "main", "Info.plist")
			}
			if err := replacePlistString(path, key, spec.MinimumVersion); err != nil {
				return err
			}
		}
	}
	return nil
}

func positiveIntString(value int) string {
	if value <= 0 {
		return ""
	}
	return strconv.Itoa(value)
}

func prepareUnsignedAndroidRelease(path string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	start := bytes.Index(data, []byte("    def keystoreFile ="))
	end := bytes.Index(data, []byte("    buildTypes {"))
	if start < 0 || end < start {
		return fmt.Errorf("generated Android signing configuration is not recognised")
	}
	data = append(append([]byte(nil), data[:start]...), data[end:]...)
	data = bytes.ReplaceAll(data, []byte("            signingConfig = hasKeystore ? signingConfigs.release : signingConfigs.debug"), []byte("            signingConfig = null // Signing is owned by the Wails signing stage."))
	return os.WriteFile(path, data, 0o644)
}

func replacePlistString(path, key, value string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	marker := "<key>" + key + "</key>"
	start := bytes.Index(data, []byte(marker))
	if start < 0 {
		return nil
	}
	afterMarker := data[start+len(marker):]
	stringStart := bytes.Index(afterMarker, []byte("<string>"))
	selfClosing := bytes.Index(afterMarker, []byte("<string/>"))
	if stringStart >= 0 && (selfClosing < 0 || stringStart < selfClosing) {
		stringStart += start + len(marker) + len("<string>")
		stringEnd := bytes.Index(data[stringStart:], []byte("</string>"))
		if stringEnd < 0 {
			return nil
		}
		stringEnd += stringStart
		result := append(append(append([]byte(nil), data[:stringStart]...), value...), data[stringEnd:]...)
		return os.WriteFile(path, result, 0o644)
	}
	if selfClosing < 0 {
		return nil
	}
	selfClosing += start + len(marker)
	result := append(append(append([]byte(nil), data[:selfClosing]...), []byte("<string>")...), value...)
	result = append(result, []byte("</string>")...)
	result = append(result, data[selfClosing+len("<string/>"):]...)
	return os.WriteFile(path, result, 0o644)
}

func replaceGeneratedPattern(path string, pattern *regexp.Regexp, replacement string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return os.WriteFile(path, pattern.ReplaceAll(data, []byte(replacement)), 0o644)
}

func replaceGeneratedLiteral(path, old, replacement string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return os.WriteFile(path, bytes.ReplaceAll(data, []byte(old), []byte(replacement)), 0o644)
}

func (h *manifestHandler) copyPackageReplacement(s pipeline.PackageSpec, destination string) error {
	source, err := existingPathInsideProject(h.root, s.Config.Template)
	if err != nil {
		return fmt.Errorf("package template: %w", err)
	}
	return packagetemplate.Copy(source, destination)
}

func packageStringOption(options map[string]any, name, fallback string) string {
	if value, ok := options[name].(string); ok && value != "" {
		return value
	}
	return fallback
}

func packageIntOption(options map[string]any, name string, fallback int) int {
	switch value := options[name].(type) {
	case int:
		return value
	case int64:
		return int(value)
	case float64:
		return int(value)
	default:
		return fallback
	}
}

func resolveDMGFiles(root, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	var resolved []string
	for _, item := range strings.Split(value, ",") {
		name, path, ok := strings.Cut(item, "=")
		if !ok || strings.TrimSpace(path) == "" {
			return "", fmt.Errorf("DMG files entry %q must be name=path", item)
		}
		path = strings.TrimSpace(path)
		path, err := existingPathInsideProject(root, path)
		if err != nil {
			return "", fmt.Errorf("DMG files path: %w", err)
		}
		resolved = append(resolved, strings.TrimSpace(name)+"="+path)
	}
	return strings.Join(resolved, ","), nil
}

func encodeDMGFiles(files map[string]string) string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	values := make([]string, 0, len(names))
	for _, name := range names {
		values = append(values, name+"="+files[name])
	}
	return strings.Join(values, ",")
}

func (h *manifestHandler) packageWorkspace(s pipeline.PackageSpec, elements ...string) string {
	profile := s.Profile
	if profile == "" {
		profile = "default"
	}
	target := strings.ReplaceAll(s.TargetOS+"/"+s.TargetArch, "/", "-")
	parts := []string{h.root, ".wails", "build", profile, target, "package", s.Format}
	if s.Development {
		parts = []string{h.root, ".wails", "dev", target, "package", s.Format}
	}
	return filepath.Join(append(parts, elements...)...)
}

func prepareGeneratedWorkspace(destination, pattern string, prepare func(string) error) error {
	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	staged, err := os.MkdirTemp(parent, pattern)
	if err != nil {
		return err
	}
	defer os.RemoveAll(staged)
	if err := prepare(staged); err != nil {
		return err
	}
	return replacePathTransactional(staged, destination)
}

func copyPathTransactional(source, destination, pattern string) error {
	return producePathTransactional(destination, pattern, func(staged string) error {
		return copyManifestPath(source, staged)
	})
}

func producePathTransactional(destination, pattern string, produce func(string) error) error {
	return produceNamedPathTransactional(destination, pattern, "artifact", produce)
}

func produceNamedPathTransactional(destination, pattern, name string, produce func(string) error) error {
	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	transaction, err := os.MkdirTemp(parent, pattern)
	if err != nil {
		return err
	}
	defer os.RemoveAll(transaction)
	staged := filepath.Join(transaction, name)
	if err := produce(staged); err != nil {
		return err
	}
	return replacePathTransactional(staged, destination)
}

func (h *manifestHandler) packageArtifact(ctx context.Context, s pipeline.PackageSpec) (pipeline.RunResult, error) {
	switch s.Format {
	case "app":
		if s.TargetOS == "ios" {
			return h.packageIOS(ctx, s, false)
		}
		return h.packageApp(ctx, s)
	case "dmg":
		return h.packageDMG(ctx, s)
	case "appimage":
		return h.packageAppImage(ctx, s)
	case "void":
		return h.packageVoid(ctx, s)
	case "deb", "rpm", "archlinux":
		return h.packageLinux(ctx, s)
	case "nsis":
		return h.packageNSIS(ctx, s)
	case "msix":
		return h.packageMSIX(ctx, s)
	case "ipa":
		return h.packageIOS(ctx, s, true)
	case "apk", "aab":
		return h.packageAndroid(ctx, s)
	default:
		return pipeline.RunResult{}, fmt.Errorf("unsupported package format %q", s.Format)
	}
}

func (h *manifestHandler) dmgOptions(s pipeline.PackageSpec) (*flags.ToolPackage, error) {
	return h.dmgOptionsWithRead(s, os.ReadFile)
}

func (h *manifestHandler) dmgOptionsWithRead(s pipeline.PackageSpec, readFile func(string) ([]byte, error)) (*flags.ToolPackage, error) {
	workspace := h.packageWorkspace(s)
	if err := os.MkdirAll(filepath.Dir(workspace), 0o755); err != nil {
		return nil, err
	}
	staged, err := os.MkdirTemp(filepath.Dir(workspace), ".dmg-stage-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(staged)

	values := map[string]any{}
	if s.Config.Template != "" {
		path := filepath.Join(staged, "dmg.json")
		if err := h.copyPackageReplacement(s, path); err != nil {
			return nil, err
		}
		data, err := readFile(path)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &values); err != nil {
			return nil, fmt.Errorf("parse rendered DMG template: %w", err)
		}
	}
	// The manifest cannot name a template and anything else, so with a template what
	// is here came from the person's defaults. A template is the project's word on how
	// the window looks, which a default for every project does not change: its size and
	// background are the template's alone, and a default fills in only an icon or the
	// files the template leaves out.
	designed := s.Config.Template != ""
	fill := func(key string, value any, look bool) {
		if _, has := values[key]; has && designed || designed && look {
			return
		}
		values[key] = value
	}
	if s.Config.Background != "" {
		fill("background", s.Config.Background, true)
	}
	if s.Config.VolumeIcon != "" {
		fill("volume_icon", s.Config.VolumeIcon, false)
	}
	if s.Config.FileIcon != "" {
		fill("file_icon", s.Config.FileIcon, false)
	}
	if len(s.Config.Files) > 0 {
		fill("files", encodeDMGFiles(s.Config.Files), false)
	}
	if s.Config.WindowWidth != 0 {
		fill("window_width", s.Config.WindowWidth, true)
	}
	if s.Config.WindowHeight != 0 {
		fill("window_height", s.Config.WindowHeight, true)
	}
	resolve := func(field, name, value string) (string, error) {
		if value == "" {
			return "", nil
		}
		source, err := h.packagePath(s, value)
		if err != nil {
			return "", fmt.Errorf("DMG %s: %w", field, err)
		}
		relative := filepath.Join("resources", name+filepath.Ext(source))
		if err := copyManifestPath(source, filepath.Join(staged, relative)); err != nil {
			return "", fmt.Errorf("DMG %s: %w", field, err)
		}
		return relative, nil
	}
	background, err := resolve("background", "background", packageStringOption(values, "background", ""))
	if err != nil {
		return nil, err
	}
	volumeIcon, err := resolve("volume_icon", "volume-icon", packageStringOption(values, "volume_icon", ""))
	if err != nil {
		return nil, err
	}
	fileIcon, err := resolve("file_icon", "file-icon", packageStringOption(values, "file_icon", ""))
	if err != nil {
		return nil, err
	}
	// A native project has the one icon: the disk image shows it, as its volume does.
	// It is generated, so it is not one of the project's own paths.
	if s.Project.Native {
		generated := filepath.Join(h.root, filepath.FromSlash(s.Assets), "darwin", "icons.icns")
		for _, icon := range []struct {
			chosen *string
			name   string
		}{{&volumeIcon, "volume-icon.icns"}, {&fileIcon, "file-icon.icns"}} {
			if *icon.chosen != "" {
				continue
			}
			*icon.chosen = filepath.Join("resources", icon.name)
			if err := copyManifestPath(generated, filepath.Join(staged, *icon.chosen)); err != nil {
				return nil, fmt.Errorf("DMG icon: %w", err)
			}
		}
	}
	var files []string
	if value := packageStringOption(values, "files", ""); value != "" {
		for index, item := range strings.Split(value, ",") {
			name, sourceValue, ok := strings.Cut(item, "=")
			if !ok || strings.TrimSpace(sourceValue) == "" {
				return nil, fmt.Errorf("DMG files entry %q must be name=path", item)
			}
			source, resolveErr := existingPathInsideProject(h.root, strings.TrimSpace(sourceValue))
			if resolveErr != nil {
				return nil, fmt.Errorf("DMG files path: %w", resolveErr)
			}
			relative := filepath.Join("resources", fmt.Sprintf("file-%03d%s", index, filepath.Ext(source)))
			if copyErr := copyManifestPath(source, filepath.Join(staged, relative)); copyErr != nil {
				return nil, fmt.Errorf("DMG files path: %w", copyErr)
			}
			files = append(files, strings.TrimSpace(name)+"="+relative)
		}
	}
	if err := replacePathTransactional(staged, workspace); err != nil {
		return nil, err
	}
	canonicalWorkspace, err := filepath.EvalSymlinks(workspace)
	if err != nil {
		return nil, err
	}
	ownedPath := func(relative string) string {
		if relative == "" {
			return ""
		}
		return filepath.Join(canonicalWorkspace, relative)
	}
	for index, file := range files {
		name, relative, _ := strings.Cut(file, "=")
		files[index] = name + "=" + ownedPath(relative)
	}
	return &flags.ToolPackage{
		Format: "dmg", ExecutableName: s.Project.BundleName(),
		Out:             filepath.Dir(filepath.Join(h.root, s.Output)),
		BackgroundImage: ownedPath(background),
		DmgVolumeIcon:   ownedPath(volumeIcon),
		DmgFileIcon:     ownedPath(fileIcon),
		DmgFiles:        strings.Join(files, ","),
		DmgWindowWidth:  packageIntOption(values, "window_width", 540),
		DmgWindowHeight: packageIntOption(values, "window_height", 380),
		DmgIconSize:     packageIntOption(values, "icon_size", 0),
		DmgTextSize:     packageIntOption(values, "text_size", 0),
		// A design places each icon by its centre. One it leaves out goes where it
		// always has.
		DmgAppPosition:          dmgPosition(values, "app_x", "app_y"),
		DmgApplicationsPosition: dmgPosition(values, "applications_x", "applications_y"),
		DmgBackgroundColor:      packageStringOption(values, "background_color", ""),
	}, nil
}

// dmgPosition is an icon's place in a design, as tool package takes it.
func dmgPosition(values map[string]any, x, y string) string {
	_, hasX := values[x]
	_, hasY := values[y]
	if !hasX || !hasY {
		return ""
	}
	return fmt.Sprintf("%d,%d", packageIntOption(values, x, 0), packageIntOption(values, y, 0))
}

func (h *manifestHandler) packageApp(ctx context.Context, s pipeline.PackageSpec) (pipeline.RunResult, error) {
	assets := filepath.Join(h.root, s.Assets, "darwin")
	binaries := map[string]string{s.Project.BinaryName: filepath.Join(h.root, s.Binary)}
	for _, companion := range s.Companions {
		binaries[companion.Name] = filepath.Join(h.root, companion.Path)
	}
	icon := ""
	if _, err := os.Stat(filepath.Join(assets, "icons.icns")); err == nil {
		icon = filepath.Join(assets, "icons.icns")
	}
	assetsCar := ""
	if _, err := os.Stat(filepath.Join(assets, "Assets.car")); err == nil {
		assetsCar = filepath.Join(assets, "Assets.car")
	}
	err := appbundle.Create(ctx, appbundle.Options{Output: filepath.Join(h.root, s.Output), InfoPlist: filepath.Join(assets, "Info.plist"), Icon: icon, Assets: assetsCar, Binaries: binaries, Prepare: func(ctx context.Context, staged string) error {
		icons, err := filepath.Glob(filepath.Join(assets, "association-*.icns"))
		if err != nil {
			return err
		}
		for _, source := range icons {
			if err := copyManifestPath(source, filepath.Join(staged, "Contents", "Resources", filepath.Base(source))); err != nil {
				return err
			}
		}
		return nil
	}})
	return pipeline.RunResult{}, err
}

func (h *manifestHandler) packageAppImage(ctx context.Context, s pipeline.PackageSpec) (pipeline.RunResult, error) {
	if err := h.nativePackageSkip(s); err != nil {
		return pipeline.RunResult{}, err
	}
	desktop, icon, buildDir, err := h.prepareAppImageInputs(s)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	options, err := h.appImageOptions(ctx, s)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	options.DesktopFile, options.Icon, options.WorkDir = desktop, icon, buildDir
	if err := manifestAppImageCreate(ctx, options); err != nil {
		// The other packages are already usable, so in a native project a failure
		// here costs only the AppImage.
		if s.Project.Native && ctx.Err() == nil {
			return pipeline.RunResult{}, pipeline.Skip("Could not be made. " + err.Error())
		}
		return pipeline.RunResult{}, err
	}
	if s.Config.Checksum {
		if err := artifactsum.Write(ctx, filepath.Join(h.root, s.Output)); err != nil {
			return pipeline.RunResult{}, err
		}
	}
	return pipeline.RunResult{}, nil
}

func (h *manifestHandler) prepareAppImageInputs(s pipeline.PackageSpec) (desktop, icon, buildDir string, err error) {
	buildDir = h.packageWorkspace(s)
	icon = filepath.Join(buildDir, s.Project.BinaryName+".png")
	desktop = filepath.Join(buildDir, s.Project.BinaryName+".desktop")
	iconSource := filepath.Join(h.root, s.Assets, "appicon.png")
	if s.Config.Icon != "" {
		iconSource, err = existingPathInsideProject(h.root, s.Config.Icon)
		if err != nil {
			return "", "", "", fmt.Errorf("package appimage icon: %w", err)
		}
	}
	err = prepareGeneratedWorkspace(buildDir, ".appimage-stage-*", func(staged string) error {
		if err := copyManifestPath(iconSource, filepath.Join(staged, filepath.Base(icon))); err != nil {
			return err
		}
		stagedDesktop := filepath.Join(staged, filepath.Base(desktop))
		if s.Config.DesktopEntry != "" {
			desktopSource, resolveErr := existingPathInsideProject(h.root, s.Config.DesktopEntry)
			if resolveErr != nil {
				return fmt.Errorf("package appimage desktop_entry: %w", resolveErr)
			}
			return copyManifestPath(desktopSource, stagedDesktop)
		}
		categories := "Utility;"
		if len(s.Config.Categories) > 0 {
			categories = strings.Join(s.Config.Categories, ";") + ";"
		}
		return generateDotDesktop(&DotDesktopOptions{OutputFile: stagedDesktop, Type: "Application", Name: s.Project.ProductName, Exec: s.Project.BinaryName, Icon: s.Project.BinaryName, Comment: s.Project.Description, Categories: categories, Version: "1.0"})
	})
	return desktop, icon, buildDir, err
}

func (h *manifestHandler) packageLinux(ctx context.Context, s pipeline.PackageSpec) (pipeline.RunResult, error) {
	config, err := h.prepareLinuxPackageConfig(ctx, s)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	packageRoot := h.packageWorkspace(s)
	if err := os.MkdirAll(packageRoot, 0o755); err != nil {
		return pipeline.RunResult{}, err
	}
	outDir, err := os.MkdirTemp(packageRoot, "linux-output-*")
	if err != nil {
		return pipeline.RunResult{}, err
	}
	defer os.RemoveAll(outDir)
	if err := toolPackage(&flags.ToolPackage{Format: s.Format, ExecutableName: s.Project.BinaryName, ConfigPath: config, Out: outDir}); err != nil {
		return pipeline.RunResult{}, err
	}
	return pipeline.RunResult{}, findAndMovePackage(outDir, s.Project.BinaryName, s.Format, filepath.Join(h.root, s.Output))
}

// updateDesktopProgramPath points a desktop entry at /usr/bin, where the package
// installs the program. Entries generated by earlier versions, which a project
// can keep as targets.linux.desktop_entry, start it from /usr/local/bin.
func updateDesktopProgramPath(path, binaryName string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	updated := withCurrentProgramPath(data, binaryName)
	if bytes.Equal(data, updated) {
		return nil
	}
	// The staged copy keeps the source's mode, which can be read-only.
	if err := os.Remove(path); err != nil {
		return err
	}
	return os.WriteFile(path, updated, 0o644)
}

func withCurrentProgramPath(entry []byte, binaryName string) []byte {
	// In quotes, a space is part of the path, so the name must end at the quote.
	name := regexp.QuoteMeta(binaryName)
	exec := regexp.MustCompile(`(?m)^(Exec[ \t]*=[ \t]*)(?:(")/usr/local/bin/(` + name + `")|/usr/local/bin/(` + name + `))(\s|$)`)
	updated := exec.ReplaceAll(entry, []byte("${1}${2}/usr/bin/${3}${4}${5}"))
	// TryExec has no quotes or arguments: the whole value is the path.
	tryExec := regexp.MustCompile(`(?m)^(TryExec[ \t]*=[ \t]*)/usr/local/bin/(` + name + `[ \t\r]*)$`)
	return tryExec.ReplaceAll(updated, []byte("${1}/usr/bin/${2}"))
}

func appendCompanionPackageContents(config map[string]any, root string, companions []pipeline.NamedBinary) {
	contents, _ := config["contents"].([]any)
	for _, binary := range companions {
		entry := map[string]any{"src": filepath.Join(root, binary.Path), "dst": "/usr/bin/" + binary.Name}
		setLinuxExecutableMode(entry)
		contents = append(contents, entry)
	}
	config["contents"] = contents
}

func setLinuxExecutableMode(entry map[string]any) {
	info, _ := entry["file_info"].(map[string]any)
	if info == nil {
		info = map[string]any{}
		entry["file_info"] = info
	}
	info["mode"] = 0o755
}

// setLinuxPackageDependencies keeps the stock dependencies of a package with a GUI, less
// WebKitGTK when webKit is false, and replaces them with what the project declares.
func setLinuxPackageDependencies(config map[string]any, spec pipeline.PackageSpec, webKit bool) {
	if spec.Config.Dependencies == nil && packageUsesWebView(spec) {
		if spec.Project.Native {
			applyFluidUILinuxGTKFloor(config)
		}
		if !webKit {
			removeLinuxWebKit(config)
		}
		return
	}
	config["depends"] = append([]string{}, spec.Config.Dependencies...)
	if overrides, ok := config["overrides"].(map[string]any); ok {
		if selected, ok := overrides[spec.Format].(map[string]any); ok {
			delete(selected, "depends")
		}
	}
}

// applyFluidUILinuxGTKFloor pins the default GTK 4 package dependency to >= 4.12
// for FluidUI (native) projects, matching the runtime floor required by the
// FluidUI Linux host.
func applyFluidUILinuxGTKFloor(config map[string]any) {
	replaceLinuxDependency(config, "libgtk-4-1", "libgtk-4-1 (>= 4.12)")
	overrides, ok := config["overrides"].(map[string]any)
	if !ok {
		return
	}
	if rpm, ok := overrides["rpm"].(map[string]any); ok {
		replaceLinuxDependency(rpm, "gtk4", "gtk4 >= 4.12")
	}
	if arch, ok := overrides["archlinux"].(map[string]any); ok {
		replaceLinuxDependency(arch, "gtk4", "gtk4>=4.12")
	}
}

// removeLinuxWebKit takes WebKitGTK out of the stock dependencies.
func removeLinuxWebKit(config map[string]any) {
	removeLinuxDependency(config, "libwebkitgtk-6.0-4")
	overrides, _ := config["overrides"].(map[string]any)
	if rpm, ok := overrides["rpm"].(map[string]any); ok {
		removeLinuxDependency(rpm, "webkitgtk6.0")
	}
	if arch, ok := overrides["archlinux"].(map[string]any); ok {
		removeLinuxDependency(arch, "webkitgtk-6.0")
	}
}

func removeLinuxDependency(section map[string]any, name string) {
	if deps, ok := section["depends"].([]any); ok {
		section["depends"] = slices.DeleteFunc(slices.Clone(deps), func(dep any) bool { return dep == name })
	}
}

func replaceLinuxDependency(section map[string]any, oldDep, newDep string) {
	switch deps := section["depends"].(type) {
	case []string:
		updated := make([]string, len(deps))
		copy(updated, deps)
		for i, dep := range updated {
			if dep == oldDep {
				updated[i] = newDep
			}
		}
		section["depends"] = updated
	case []any:
		updated := make([]any, len(deps))
		copy(updated, deps)
		for i, raw := range updated {
			if dep, ok := raw.(string); ok && dep == oldDep {
				updated[i] = newDep
			}
		}
		section["depends"] = updated
	}
}

func (h *manifestHandler) prepareLinuxPackageConfig(ctx context.Context, s pipeline.PackageSpec) (string, error) {
	workspace := h.packageWorkspace(s)
	configPath := filepath.Join(workspace, "nfpm.yaml")
	if s.Config.Template != "" {
		err := prepareGeneratedWorkspace(workspace, ".linux-package-stage-*", func(staged string) error {
			return h.copyPackageReplacement(s, filepath.Join(staged, "nfpm.yaml"))
		})
		return configPath, err
	}
	assets := filepath.Join(h.root, s.Assets)
	desktop := filepath.Join(workspace, s.Project.BinaryName+".desktop")
	source := filepath.Join(assets, "linux", "nfpm", "nfpm.yaml")
	data, err := os.ReadFile(source)
	if err != nil {
		return "", err
	}
	var config map[string]any
	if err := yaml.Unmarshal(data, &config); err != nil {
		return "", err
	}
	config["name"] = s.Project.BinaryName
	config["arch"] = s.TargetArch
	config["platform"] = "linux"
	config["version"] = s.Project.Version
	if s.Format == "archlinux" {
		// Arch ignores NFPM's extracted prerelease field. Supply the complete
		// native version explicitly; Debian/RPM's tilde sorts incorrectly here.
		version, _, _ := strings.Cut(s.Project.Version, "+")
		config["version"] = strings.ReplaceAll(version, "-", "")
		config["version_schema"] = "none"
	}
	if s.Config.Maintainer != "" {
		config["maintainer"] = s.Config.Maintainer
	}
	if s.Config.Section != "" {
		config["section"] = s.Config.Section
	}
	setLinuxPackageDependencies(config, s, h.packageBringsWebKit(ctx, s))
	// The template lists the hicolor icons by their path in the project
	// (./build/linux/icons/NxN.png). The project's own files are packaged when
	// it has them all; otherwise all of them are generated from appicon.png
	// and staged in the workspace.
	var hicolorIcons []map[string]any
	if contents, ok := config["contents"].([]any); ok {
		for _, raw := range contents {
			entry, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			source, _ := entry["src"].(string)
			switch {
			case strings.Contains(source, "/bin/"):
				entry["src"] = filepath.Join(h.root, s.Binary)
				setLinuxExecutableMode(entry)
			case strings.HasSuffix(source, "appicon.png"):
				entry["src"] = filepath.Join(assets, "appicon.png")
			case strings.HasSuffix(source, ".desktop"):
				entry["src"] = desktop
			case strings.Contains(filepath.ToSlash(source), "linux/icons/") && isLinuxIconFilename(filepath.Base(source)):
				hicolorIcons = append(hicolorIcons, entry)
			}
		}
	}
	generateIcons := false
	for _, entry := range hicolorIcons {
		source, _ := entry["src"].(string)
		own := filepath.Join(h.root, filepath.FromSlash(source))
		// Check every icon, so an error on a later one is not hidden by an
		// earlier missing one.
		info, err := os.Stat(own)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			generateIcons = true
		case err != nil:
			return "", fmt.Errorf("linux icon %s: %w", source, err)
		case !info.Mode().IsRegular():
			generateIcons = true
		}
	}
	var generatedIcons []string
	for _, entry := range hicolorIcons {
		source, _ := entry["src"].(string)
		if generateIcons {
			generatedIcons = append(generatedIcons, filepath.Base(source))
			entry["src"] = filepath.Join(workspace, "icons", filepath.Base(source))
		} else {
			entry["src"] = filepath.Join(h.root, filepath.FromSlash(source))
		}
	}
	appendCompanionPackageContents(config, h.root, s.Companions)
	if scripts, ok := config["scripts"].(map[string]any); ok {
		for name, raw := range scripts {
			path, ok := raw.(string)
			if ok {
				scripts[name] = filepath.Join(assets, "linux", "nfpm", "scripts", filepath.Base(path))
			}
		}
	}
	configuredScripts := map[string]string{
		"preinstall": s.Config.PreInstall, "postinstall": s.Config.PostInstall,
		"preremove": s.Config.PreRemove, "postremove": s.Config.PostRemove,
	}
	err = prepareGeneratedWorkspace(workspace, ".linux-package-stage-*", func(staged string) error {
		stagedDesktop := filepath.Join(staged, filepath.Base(desktop))
		generatedDesktop := filepath.Join(assets, "linux", s.Project.BinaryName+".desktop")
		if _, statErr := os.Stat(generatedDesktop); statErr == nil {
			if copyErr := copyManifestPath(generatedDesktop, stagedDesktop); copyErr != nil {
				return copyErr
			}
			if updateErr := updateDesktopProgramPath(stagedDesktop, s.Project.BinaryName); updateErr != nil {
				return updateErr
			}
		} else if generateErr := generateDotDesktop(&DotDesktopOptions{OutputFile: stagedDesktop, Type: "Application", Name: s.Project.ProductName, Exec: s.Project.BinaryName, Icon: s.Project.BinaryName, Comment: s.Project.Description, Categories: "Utility;", Version: "1.0"}); generateErr != nil {
			return generateErr
		}
		if err := generateLinuxHicolorIcons(assets, filepath.Join(staged, "icons"), generatedIcons); err != nil {
			return err
		}
		if len(configuredScripts) > 0 {
			scripts, _ := config["scripts"].(map[string]any)
			if scripts == nil {
				scripts = map[string]any{}
				config["scripts"] = scripts
			}
			names := make([]string, 0, len(configuredScripts))
			for name := range configuredScripts {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				configured := configuredScripts[name]
				if configured == "" {
					continue
				}
				source, resolveErr := existingPathInsideProject(h.root, configured)
				if resolveErr != nil {
					return fmt.Errorf("package %s %s: %w", s.Format, name, resolveErr)
				}
				finalDestination := filepath.Join(workspace, "scripts", name+filepath.Ext(source))
				stagedDestination := filepath.Join(staged, "scripts", name+filepath.Ext(source))
				if copyErr := copyManifestPath(source, stagedDestination); copyErr != nil {
					return copyErr
				}
				scripts[name] = finalDestination
			}
		}
		resolved, marshalErr := yaml.Marshal(config)
		if marshalErr != nil {
			return marshalErr
		}
		return os.WriteFile(filepath.Join(staged, "nfpm.yaml"), resolved, 0o644)
	})
	return configPath, err
}

// generateLinuxHicolorIcons makes the named hicolor icons (such as
// 16x16.png) in dir from the generated appicon.png.
func generateLinuxHicolorIcons(assets, dir string, names []string) error {
	if len(names) == 0 {
		return nil
	}
	sizes := make([]int, 0, len(names))
	for _, name := range names {
		size, err := strconv.Atoi(strings.SplitN(name, "x", 2)[0])
		if err != nil {
			return fmt.Errorf("linux icon %s: %w", name, err)
		}
		sizes = append(sizes, size)
	}
	icon, err := os.ReadFile(filepath.Join(assets, "appicon.png"))
	if err != nil {
		return fmt.Errorf("linux icons: %w", err)
	}
	return generateLinuxIcons(icon, sizes, dir)
}

func (h *manifestHandler) packageNSIS(ctx context.Context, s pipeline.PackageSpec) (pipeline.RunResult, error) {
	if err := h.nativePackageSkip(s); err != nil {
		return pipeline.RunResult{}, err
	}
	// Only a FluidUI project's installer is made in Go; a web project's is NSIS's, as before.
	if s.Project.Native && nsisOnly(h.root, s) == "" {
		result, err := h.packageSetup(ctx, s)
		if !errors.Is(err, setupbuild.ErrNoGoInstaller) {
			return result, err
		}
		// A project on a toolkit from before the Go installer makes it with NSIS, as it
		// did then, or goes without it.
		if _, look := exec.LookPath("makensis"); look != nil {
			if s.Project.Native {
				return pipeline.RunResult{}, pipeline.Skip(needsNSISBecause("the project's toolkit is older than the Go installer"))
			}
			return pipeline.RunResult{}, fmt.Errorf("nsis packaging requires makensis: %w", err)
		}
	}
	dir, _, err := h.prepareNSISWorkspace(s)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	info, err := buildmeta.Parse(s.Project.Version)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	options := installerbuild.Options{Script: filepath.Join(dir, "project.nsi"), Output: filepath.Join(h.root, s.Output), Arch: s.TargetArch, Scope: s.Config.InstallScope, Primary: installerbuild.File{Name: s.Project.BinaryName + ".exe", Path: filepath.Join(h.root, s.Binary)}, Version: &info, Defines: s.Config.Defines, SkipWebView2: !packageNeedsWebView2(s), Language: s.Config.Language, InstallDirectory: s.Config.Directory, Shortcuts: s.Config.Shortcuts, Compression: s.Config.Compression}
	if s.Config.License != "" {
		options.License, err = h.packagePath(s, s.Config.License)
		if err != nil {
			return pipeline.RunResult{}, fmt.Errorf("package nsis license: %w", err)
		}
	}
	for _, binary := range s.Companions {
		options.Companions = append(options.Companions, installerbuild.File{Name: binary.Name, Path: filepath.Join(h.root, binary.Path)})
	}
	var detail string
	err = installerbuild.Create(ctx, options, func(ctx context.Context, directory string, args []string) error {
		var runErr error
		environment := installerbuild.CompilerEnvironment(runtime.GOOS, mergeEnvironment(os.Environ(), h.environment))
		detail, runErr = runManifestCommandWithEnvironment(ctx, directory, environment, "makensis", args...)
		return runErr
	})
	return pipeline.RunResult{Detail: detail}, err
}

// Custom templates retain their existing runtime contract. Stock packages need
// a webview runtime whenever any packaged executable may create a Wails window.
func packageUsesWebView(spec pipeline.PackageSpec) bool {
	if spec.Config.Template != "" || spec.Project.Kind != "cli" && spec.Project.Kind != "server" {
		return true
	}
	for _, companion := range spec.Companions {
		if companion.Kind != "cli" && companion.Kind != "server" {
			return true
		}
	}
	return false
}

// needsNSIS says what a native project's installer needs. A Pipeline shows the first
// sentence on the step, and the Console the rest.
const needsNSIS = "Needs NSIS. There is no installer, and the .exe runs on its own: hand that over, or install NSIS (Windows: winget install NSIS.NSIS, macOS: brew install makensis, Linux: apt install nsis) and package again."

// needsNSISBecause is needsNSIS for a project whose installer only NSIS can make.
func needsNSISBecause(reason string) string {
	return strings.Replace(needsNSIS, "Needs NSIS. ", "Needs NSIS. The Go installer makes the stock installer, and "+reason+". ", 1)
}

// needsLinux is why a native project has no AppImage on another system.
const needsLinux = "Needs Linux. An AppImage brings GTK with it, which has to come from the Linux it is built on: package there, or set packages.appimage.runtime_root."

// packageNeedsWebView2 is packageUsesWebView for an installer: views are drawn by
// the toolkit, so a native one has no web runtime to bootstrap.
func packageNeedsWebView2(spec pipeline.PackageSpec) bool {
	return !spec.Project.Native && spec.Config.WebView2 != "skip" && packageUsesWebView(spec)
}

// packagePath is a file a package takes in: one of the project's, or one the user's
// own defaults name, which may be anywhere.
func (h *manifestHandler) packagePath(s pipeline.PackageSpec, value string) (string, error) {
	if slices.Contains(s.Config.GlobalPaths, value) {
		return filepath.EvalSymlinks(value)
	}
	return existingPathInsideProject(h.root, value)
}

func (h *manifestHandler) prepareNSISWorkspace(s pipeline.PackageSpec) (dir, packageRoot string, err error) {
	packageRoot = h.packageWorkspace(s)
	dir = filepath.Join(packageRoot, "assets", "windows", "nsis")
	err = prepareGeneratedWorkspace(packageRoot, ".nsis-stage-*", func(staged string) error {
		stagedDir := filepath.Join(staged, "assets", "windows", "nsis")
		// Stock and replacement NSIS scripts reference sibling Windows assets
		// such as ../icon.ico, so preserve that directory layout in staging.
		if err := copyManifestPath(filepath.Join(h.root, s.Assets, "windows"), filepath.Join(staged, "assets", "windows")); err != nil {
			return err
		}
		if s.Config.Template != "" {
			if err := h.copyPackageReplacement(s, filepath.Join(stagedDir, "project.nsi")); err != nil {
				return err
			}
		}
		if err := os.MkdirAll(filepath.Join(staged, "bin"), 0o755); err != nil {
			return err
		}
		if packageNeedsWebView2(s) {
			return GenerateWebView2Bootstrapper(&GenerateWebView2Options{Directory: stagedDir})
		}
		return nil
	})
	return dir, packageRoot, err
}

func (h *manifestHandler) packageMSIX(ctx context.Context, s pipeline.PackageSpec) (pipeline.RunResult, error) {
	workspace := h.packageWorkspace(s)
	info, err := buildmeta.Parse(s.Project.Version)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	numeric, err := info.Windows()
	if err != nil {
		return pipeline.RunResult{}, err
	}
	options := MSIXOptions{Publisher: firstNonempty(s.Config.Publisher, h.config.Signing.Windows.Identity, "CN="+s.Project.CompanyName), ProcessorArchitecture: map[string]string{"amd64": "x64", "arm64": "arm64", "386": "x86"}[s.TargetArch], ExecutableName: s.Project.BinaryName + ".exe", ExecutablePath: filepath.Join(h.root, s.Binary), IconPath: filepath.Join(h.root, s.Assets, "appicon.png")}
	options.Info.ProductName, options.Info.ProductIdentifier, options.Info.CompanyName, options.Info.Description = s.Project.ProductName, s.Project.Identifier, s.Project.CompanyName, s.Project.Description
	options.Info.Version = fmt.Sprintf("%d.%d.%d.%d", numeric[0], numeric[1], numeric[2], numeric[3])
	for _, association := range s.Associations {
		for _, extension := range association.Extensions {
			options.FileAssociations = append(options.FileAssociations, FileAssociation{Ext: extension, Name: association.Name, Description: association.Description, IconName: association.Icon, Role: association.Role, MimeType: association.MIMEType})
		}
	}
	for _, protocol := range s.Protocols {
		options.Protocols = append(options.Protocols, ProtocolConfig{Scheme: protocol.Scheme, Description: protocol.Description})
	}
	if s.Config.Manifest != "" {
		options.AppxManifest, err = existingPathInsideProject(h.root, s.Config.Manifest)
		if err != nil {
			return pipeline.RunResult{}, fmt.Errorf("package msix manifest: %w", err)
		}
	}
	if err := prepareGeneratedWorkspace(workspace, ".msix-stage-*", func(staged string) error {
		if err := createMSIXPackageStructure(&options, staged); err != nil {
			return err
		}
		for _, binary := range s.Companions {
			if err := copyManifestPath(filepath.Join(h.root, binary.Path), filepath.Join(staged, binary.Name)); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return pipeline.RunResult{}, err
	}
	return pipeline.RunResult{}, windowspackage.Create(ctx, windowspackage.Options{Directory: workspace, Output: filepath.Join(h.root, s.Output)})
}

func (h *manifestHandler) packageAndroid(ctx context.Context, s pipeline.PackageSpec) (pipeline.RunResult, error) {
	workspace := h.packageWorkspace(s)
	if err := os.MkdirAll(filepath.Dir(workspace), 0o755); err != nil {
		return pipeline.RunResult{}, err
	}
	staged, err := os.MkdirTemp(filepath.Dir(workspace), ".android-package-stage-*")
	if err != nil {
		return pipeline.RunResult{}, err
	}
	defer os.RemoveAll(staged)
	source := filepath.Join(h.root, s.Assets, "android")
	if err := copyManifestPath(source, staged); err != nil {
		return pipeline.RunResult{}, err
	}
	if s.Development {
		if err := prepareAndroidDevNetwork(staged); err != nil {
			return pipeline.RunResult{}, err
		}
	}
	binaries := s.Binaries
	if len(binaries) == 0 {
		binaries = []pipeline.ComponentBinary{{Arch: s.TargetArch, Path: s.Binary}}
	}
	for _, binary := range binaries {
		abi, err := androidABI(binary.Arch)
		if err != nil {
			return pipeline.RunResult{}, err
		}
		jni := filepath.Join(staged, "app", "src", "main", "jniLibs", abi, "libwails.so")
		if err := copyManifestPath(filepath.Join(h.root, binary.Path), jni); err != nil {
			return pipeline.RunResult{}, err
		}
	}
	gradlew := filepath.Join(staged, "gradlew")
	if err := os.Chmod(gradlew, 0o755); err != nil {
		return pipeline.RunResult{}, err
	}
	task := "assembleDebug"
	producedRelative := filepath.Join("app", "build", "outputs", "apk", "debug", "app-debug.apk")
	if s.Format == "aab" {
		task = "bundleRelease"
		producedRelative = filepath.Join("app", "build", "outputs", "bundle", "release", "app-release.aab")
	}
	output, err := runManifestCommand(ctx, staged, nil, gradlew, task)
	if err != nil {
		return pipeline.RunResult{Detail: output}, err
	}
	if err := replacePathTransactional(staged, workspace); err != nil {
		return pipeline.RunResult{}, err
	}
	if err := copyPathTransactional(filepath.Join(workspace, producedRelative), filepath.Join(h.root, s.Output), ".android-output-*"); err != nil {
		return pipeline.RunResult{}, err
	}
	return pipeline.RunResult{Detail: output}, nil
}

func androidABI(arch string) (string, error) {
	switch arch {
	case "arm64":
		return "arm64-v8a", nil
	case "amd64":
		return "x86_64", nil
	default:
		return "", fmt.Errorf("unsupported Android architecture %s", arch)
	}
}

func (h *manifestHandler) packageIOS(ctx context.Context, s pipeline.PackageSpec, ipa bool) (pipeline.RunResult, error) {
	if manifestHostOS != "darwin" {
		return pipeline.RunResult{}, fmt.Errorf("iOS packaging requires macOS and Xcode")
	}
	destination := s.Destination
	if destination == "" {
		destination = "simulator"
	}
	if ipa && destination != "device" {
		return pipeline.RunResult{}, fmt.Errorf("IPA packaging requires profile destination = \"device\"")
	}
	if ipa {
		return h.packageIPA(ctx, s)
	}
	sdk := "iphonesimulator"
	suffix := "-simulator"
	if destination == "device" {
		sdk = "iphoneos"
		suffix = ""
	}
	minimum := s.MinimumVersion
	if minimum == "" {
		minimum = "15.0"
	}
	target := s.TargetArch + "-apple-ios" + minimum + suffix
	sdkPath, err := commandOutput(ctx, h.root, "xcrun", "--sdk", sdk, "--show-sdk-path")
	if err != nil {
		return pipeline.RunResult{}, err
	}
	workspace := h.packageWorkspace(s)
	if err := os.MkdirAll(filepath.Dir(workspace), 0o755); err != nil {
		return pipeline.RunResult{}, err
	}
	stagedWorkspace, err := os.MkdirTemp(filepath.Dir(workspace), ".ios-package-stage-*")
	if err != nil {
		return pipeline.RunResult{}, err
	}
	defer os.RemoveAll(stagedWorkspace)
	executable := filepath.Join(stagedWorkspace, s.Project.BinaryName)
	mainM := filepath.Join(h.root, s.Assets, "ios", "xcode", "main", "main.m")
	// A c-archive carries no link flags, so this is every framework the archive's cgo
	// asks for: the application's, and Metal and QuartzCore for a GPU window.
	frameworks := []string{"Foundation", "UIKit", "WebKit", "Security", "CoreFoundation", "UniformTypeIdentifiers", "LocalAuthentication", "UserNotifications", "AVFoundation", "CoreHaptics", "CoreLocation", "CoreMotion", "SystemConfiguration", "Network", "QuartzCore", "CoreGraphics", "Metal"}
	args := []string{"-sdk", sdk, "clang", "-target", target, "-isysroot", sdkPath}
	for _, framework := range frameworks {
		args = append(args, "-framework", framework)
	}
	args = append(args, "-lresolv", "-o", executable, mainM, "-Wl,-force_load,"+filepath.Join(h.root, s.Binary))
	linkOutput, err := runManifestCommand(ctx, h.root, nil, "xcrun", args...)
	if err != nil {
		return pipeline.RunResult{Detail: linkOutput}, err
	}
	appOutput := filepath.Join(h.root, s.Output)
	if err := os.MkdirAll(filepath.Dir(appOutput), 0o755); err != nil {
		return pipeline.RunResult{}, err
	}
	stagedApp, err := os.MkdirTemp(filepath.Dir(appOutput), ".ios-app-stage-*")
	if err != nil {
		return pipeline.RunResult{}, err
	}
	defer os.RemoveAll(stagedApp)
	if err := copyManifestPath(executable, filepath.Join(stagedApp, s.Project.BinaryName)); err != nil {
		return pipeline.RunResult{}, err
	}
	info := filepath.Join(h.root, s.Assets, "ios", "xcode", "main", "Info.plist")
	if err := copyManifestPath(info, filepath.Join(stagedApp, "Info.plist")); err != nil {
		return pipeline.RunResult{}, err
	}
	if s.Development {
		if err := prepareIOSDevNetwork(filepath.Join(stagedApp, "Info.plist")); err != nil {
			return pipeline.RunResult{}, err
		}
	}
	assetInput := filepath.Join(h.root, s.Assets, "ios", "xcode", "main", "Assets.xcassets")
	assetTemp := filepath.Join(stagedWorkspace, "compiled-assets")
	precompiledAssets := filepath.Join(h.root, s.Assets, "ios", "xcode", "main", "Assets.car")
	if _, err := os.Stat(precompiledAssets); err == nil {
		if err := copyManifestPath(precompiledAssets, filepath.Join(stagedApp, "Assets.car")); err != nil {
			return pipeline.RunResult{}, err
		}
	} else if _, err := os.Stat(assetInput); err == nil {
		if err := os.MkdirAll(assetTemp, 0o755); err != nil {
			return pipeline.RunResult{}, err
		}
		actool := []string{"actool", "--compile", assetTemp, "--app-icon", "AppIcon", "--platform", sdk, "--minimum-deployment-target", minimum, "--product-type", "com.apple.product-type.application", "--target-device", "iphone", "--target-device", "ipad", "--output-partial-info-plist", filepath.Join(stagedWorkspace, "assetcatalog_generated_info.plist"), assetInput}
		if output, err := runManifestCommand(ctx, h.root, nil, "xcrun", actool...); err != nil {
			return pipeline.RunResult{Detail: output}, err
		}
		if err := copyManifestPath(assetTemp, stagedApp); err != nil {
			return pipeline.RunResult{}, err
		}
		if err := mergeIOSAssetInfo(filepath.Join(stagedApp, "Info.plist"), filepath.Join(stagedWorkspace, "assetcatalog_generated_info.plist")); err != nil {
			return pipeline.RunResult{}, err
		}
	}
	launchScreen := filepath.Join(h.root, s.Assets, "ios", "xcode", "main", "LaunchScreen.storyboard")
	if _, err := os.Stat(launchScreen); err == nil {
		args := []string{"--sdk", sdk, "ibtool", "--compile", filepath.Join(stagedApp, "LaunchScreen.storyboardc"), "--minimum-deployment-target", minimum, "--target-device", "iphone", "--target-device", "ipad", launchScreen}
		if output, err := runManifestCommand(ctx, h.root, nil, "xcrun", args...); err != nil {
			return pipeline.RunResult{Detail: output}, err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return pipeline.RunResult{}, err
	}
	associationIcons, err := filepath.Glob(filepath.Join(h.root, s.Assets, "ios", "xcode", "main", "association-*"))
	if err != nil {
		return pipeline.RunResult{}, err
	}
	for _, source := range associationIcons {
		if err := copyManifestPath(source, filepath.Join(stagedApp, filepath.Base(source))); err != nil {
			return pipeline.RunResult{}, err
		}
	}
	identity := "-"
	signing := h.config.Signing.IOS
	if destination == "device" && signing.ProvisioningProfile != "" {
		profile, err := existingArtifactPathInsideProject(h.root, filepath.ToSlash(filepath.Join(s.Assets, "signing", "provisioning-profile"+filepath.Ext(signing.ProvisioningProfile))))
		if err != nil {
			return pipeline.RunResult{}, fmt.Errorf("signing.ios.provisioning_profile: %w", err)
		}
		if err := copyManifestPath(profile, filepath.Join(stagedApp, "embedded.mobileprovision")); err != nil {
			return pipeline.RunResult{}, err
		}
	}
	if signing.Enabled && signing.Identity != "" {
		identity = signing.Identity
	}
	signArgs := []string{"--force", "--sign", identity}
	if destination == "device" && signing.Entitlements != "" {
		entitlements, err := existingArtifactPathInsideProject(h.root, filepath.ToSlash(filepath.Join(s.Assets, "signing", "entitlements"+filepath.Ext(signing.Entitlements))))
		if err != nil {
			return pipeline.RunResult{}, fmt.Errorf("signing.ios.entitlements: %w", err)
		}
		signArgs = append(signArgs, "--entitlements", entitlements)
	}
	signArgs = append(signArgs, stagedApp)
	if output, err := runManifestCommand(ctx, h.root, nil, "codesign", signArgs...); err != nil {
		return pipeline.RunResult{Detail: output}, err
	}
	if err := replacePathTransactional(stagedWorkspace, workspace); err != nil {
		return pipeline.RunResult{}, err
	}
	if err := replacePathTransactional(stagedApp, appOutput); err != nil {
		return pipeline.RunResult{}, err
	}
	return pipeline.RunResult{Detail: linkOutput}, nil
}

func (h *manifestHandler) packageIPA(ctx context.Context, s pipeline.PackageSpec) (pipeline.RunResult, error) {
	appInput, err := existingArtifactPathInsideProject(h.root, s.Binary)
	if err != nil {
		return pipeline.RunResult{}, fmt.Errorf("IPA app bundle: %w", err)
	}
	info, err := os.Stat(appInput)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	if !info.IsDir() || !strings.HasSuffix(strings.ToLower(appInput), ".app") {
		return pipeline.RunResult{}, fmt.Errorf("IPA input must be an assembled .app bundle")
	}
	workspace := h.packageWorkspace(s)
	if err := os.MkdirAll(filepath.Dir(workspace), 0o755); err != nil {
		return pipeline.RunResult{}, err
	}
	staged, err := os.MkdirTemp(filepath.Dir(workspace), ".ipa-package-stage-*")
	if err != nil {
		return pipeline.RunResult{}, err
	}
	defer os.RemoveAll(staged)
	payload := filepath.Join(staged, "Payload")
	if err := os.MkdirAll(payload, 0o755); err != nil {
		return pipeline.RunResult{}, err
	}
	if err := copyManifestPath(appInput, filepath.Join(payload, filepath.Base(appInput))); err != nil {
		return pipeline.RunResult{}, err
	}
	generatedOutput := filepath.Join(staged, "artifact.ipa")
	if err := bundlearchive.Create(ctx, generatedOutput, payload); err != nil {
		return pipeline.RunResult{}, err
	}
	if err := replacePathTransactional(staged, workspace); err != nil {
		return pipeline.RunResult{}, err
	}
	if err := copyPathTransactional(filepath.Join(workspace, "artifact.ipa"), filepath.Join(h.root, s.Output), ".ipa-output-*"); err != nil {
		return pipeline.RunResult{}, err
	}
	return pipeline.RunResult{}, nil
}

func (h *manifestHandler) sign(ctx context.Context, s pipeline.SignSpec) (pipeline.RunResult, error) {
	if !s.Config.Enabled {
		return pipeline.RunResult{}, fmt.Errorf("signing is not enabled for %s", s.TargetOS)
	}
	if s.Output != "" {
		return h.sealApplication(ctx, s)
	}
	if s.TargetOS == "windows" {
		return h.signWindowsPackage(ctx, s)
	}
	if s.TargetOS == "linux" && s.Format == "archlinux" {
		return h.signArch(ctx, s)
	}
	if s.TargetOS == "linux" && (s.Format == "deb" || s.Format == "rpm") {
		if _, isFile := packagesign.KeyFile(h.root, s.Config.Certificate); isFile {
			key, err := signingconfig.ResolvePath(h.root, s.Config, "certificate", s.Config.Certificate)
			if err != nil {
				return pipeline.RunResult{}, err
			}
			return h.signLinuxPackage(ctx, s, key)
		}
	}
	if s.TargetOS == "darwin" && (s.Config.Certificate != "" || s.Config.Identity == "-") {
		return h.signApplePackage(ctx, s)
	}
	input := filepath.Join(h.root, s.Input)
	output := filepath.Join(h.root, s.Input+".signed")
	if s.TargetOS == "ios" {
		if s.Config.Identity == "" {
			return pipeline.RunResult{}, fmt.Errorf("iOS signing requires signing.ios.identity")
		}
		// iOS bundles must be signed while being assembled. packageIOS used the
		// configured identity; retain the normal signed-artifact output contract.
		return pipeline.RunResult{}, copyPathTransactional(input, output, ".ios-sign-output-*")
	}
	if s.TargetOS == "android" {
		keyAlias := chooseString(s.Config.KeyAlias != "", s.Config.KeyAlias, s.Config.Identity)
		if s.Config.Certificate == "" || keyAlias == "" || s.Config.Credential == "" {
			return pipeline.RunResult{}, fmt.Errorf("android signing requires certificate (keystore), identity (key alias), and credential (password environment variable name)")
		}
		if os.Getenv(s.Config.Credential) == "" {
			return pipeline.RunResult{}, fmt.Errorf("android signing password environment variable %s is empty", s.Config.Credential)
		}
		keystore, err := existingPathInsideProject(h.root, s.Config.Certificate)
		if err != nil {
			return pipeline.RunResult{}, fmt.Errorf("signing.android.certificate: %w", err)
		}
		var detail string
		err = produceNamedPathTransactional(output, ".android-sign-output-*", filepath.Base(input), func(staged string) error {
			var signErr error
			if s.Format == "apk" {
				detail, signErr = runManifestCommand(ctx, h.root, nil, "apksigner", "sign", "--ks", keystore, "--ks-key-alias", keyAlias, "--ks-pass", "env:"+s.Config.Credential, "--out", staged, input)
			} else {
				detail, signErr = runManifestCommand(ctx, h.root, nil, "jarsigner", "-keystore", keystore, "-storepass:env", s.Config.Credential, "-signedjar", staged, input, keyAlias)
			}
			return signErr
		})
		return pipeline.RunResult{Detail: detail}, err
	}
	certificate := s.Config.Certificate
	if s.TargetOS != "linux" {
		var err error
		certificate, err = signingconfig.ResolvePath(h.root, s.Config, "certificate", s.Config.Certificate)
		if err != nil {
			return pipeline.RunResult{}, fmt.Errorf("signing.%s.certificate: %w", s.TargetOS, err)
		}
	}
	entitlements, err := existingOptionalArtifactPathInsideProject(h.root, s.Config.Entitlements)
	if err != nil {
		return pipeline.RunResult{}, fmt.Errorf("signing.%s.entitlements: %w", s.TargetOS, err)
	}
	notaryKey, err := signingconfig.ResolvePath(h.root, s.Config, "notarization_key", s.Config.NotarizationKey)
	if err != nil {
		return pipeline.RunResult{}, fmt.Errorf("darwin.notarization.api_key: %w", err)
	}
	err = produceNamedPathTransactional(output, ".sign-output-*", filepath.Base(input), func(staged string) error {
		if err := copyManifestPath(input, staged); err != nil {
			return err
		}
		if s.TargetOS == "darwin" && s.Format == "dmg" && !s.BundleSigned {
			if err := manifestPrepareDMGForSigning(ctx, staged, s.Config.Identity, entitlements, s.Config.Notarize); err != nil {
				return err
			}
		}
		options := &flags.Sign{Input: staged, Certificate: certificate, Thumbprint: s.Config.Thumbprint, Timestamp: s.Config.TimestampServer, Identity: s.Config.Identity, Entitlements: entitlements, Notarize: s.Config.Notarize, KeychainProfile: s.Config.NotarizationCredential, PGPKey: chooseString(s.TargetOS == "linux", certificate, ""), Role: chooseString(s.TargetOS == "linux", s.Config.Identity, "")}
		if s.Config.Notarize && notaryKey != "" {
			options.Notarize, options.HardenedRuntime = false, true
			if err := manifestSign(options); err != nil {
				return err
			}
			options.NotaryKey, options.NotaryKeyID, options.NotaryIssuerID = notaryKey, s.Config.NotarizationKeyID, s.Config.NotarizationIssuerID
			return notarizeMacOSWithAPI(ctx, options)
		}
		return manifestSign(options)
	})
	return pipeline.RunResult{}, err
}

// sealApplication signs a copy of an app under the folder its name must stay in.
func (h *manifestHandler) sealApplication(ctx context.Context, s pipeline.SignSpec) (pipeline.RunResult, error) {
	input, err := existingArtifactPathInsideProject(h.root, s.Input)
	if err != nil {
		return pipeline.RunResult{}, err
	}
	output := filepath.Join(h.root, filepath.FromSlash(s.Output))
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return pipeline.RunResult{}, err
	}
	return pipeline.RunResult{}, signPortableApple(ctx, &flags.Sign{Input: input, Output: output, Identity: s.Config.Identity})
}

func runManifestCommand(ctx context.Context, dir string, extraEnv []string, name string, args ...string) (string, error) {
	return runManifestCommandWithEnvironment(ctx, dir, mergeEnvironment(os.Environ(), extraEnv), name, args...)
}

func runManifestCommandWithEnvironment(ctx context.Context, dir string, environment []string, name string, args ...string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = environment
	cmd.WaitDelay = 5 * time.Second
	var output bytes.Buffer
	var sink io.Writer = &output
	if line := events.OutputFrom(ctx); line != nil {
		// A hook hears each line as it is printed, tagged with its step.
		lines := events.NewLineWriter(line)
		defer lines.Close()
		sink = io.MultiWriter(&output, lines)
	}
	cmd.Stdout = sink
	cmd.Stderr = sink
	cleanup, err := startManifestOwnedProcess(cmd)
	if err != nil {
		return "", err
	}
	cleanup = sync.OnceFunc(cleanup)
	defer cleanup()
	stop := context.AfterFunc(ctx, cleanup)
	defer stop()
	err = cmd.Wait()
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return strings.TrimSpace(output.String()), err
}

func mergeEnvironment(inherited, overrides []string) []string {
	type entry struct {
		key, value string
	}
	values := make(map[string]entry, len(inherited)+len(overrides))
	add := func(raw string) {
		key, _, ok := strings.Cut(raw, "=")
		if !ok || key == "" {
			return
		}
		identity := key
		if runtime.GOOS == "windows" {
			identity = strings.ToUpper(key)
		}
		values[identity] = entry{key: key, value: raw}
	}
	for _, raw := range inherited {
		add(raw)
	}
	for _, raw := range overrides {
		add(raw)
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]string, 0, len(keys))
	for _, key := range keys {
		result = append(result, values[key].value)
	}
	return result
}

func declaredEnvironment(overrides []string, declared map[string]string) []string {
	result := append([]string(nil), overrides...)
	keys := make([]string, 0, len(declared))
	for key := range declared {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		result = append(result, key+"="+declared[key])
	}
	return result
}

func runPackageManager(ctx context.Context, dir string, extraEnv []string, manager string, args ...string) (string, error) {
	if manager != "npm" {
		return runManifestCommand(ctx, dir, extraEnv, manager, args...)
	}
	npmPath, err := exec.LookPath("npm")
	if err != nil {
		return "", err
	}
	script, err := filepath.EvalSymlinks(npmPath)
	if err != nil {
		script = npmPath
	}
	nodePath, err := exec.LookPath("node")
	if err != nil {
		return "", err
	}
	return runManifestCommand(ctx, dir, extraEnv, nodePath, append([]string{script}, args...)...)
}
func toolIdentity(paths ...string) (string, error) {
	parts := make([]string, 0, len(paths))
	for _, path := range paths {
		resolved, err := filepath.EvalSymlinks(path)
		if err == nil {
			path = resolved
		}
		info, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("%s:%d:%d:%o", path, info.Size(), info.ModTime().UnixNano(), info.Mode()))
	}
	sort.Strings(parts)
	return strings.Join(parts, "|"), nil
}
func appendUniqueStrings(values []string, extra ...string) []string {
	seen := map[string]bool{}
	for _, v := range values {
		seen[v] = true
	}
	for _, v := range extra {
		if !seen[v] {
			values = append(values, v)
			seen[v] = true
		}
	}
	return values
}
func chooseString(condition bool, value, fallback string) string {
	if condition {
		return value
	}
	return fallback
}
func existingOptionalPathInsideProject(root, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	return existingPathInsideProject(root, value)
}

func existingOptionalArtifactPathInsideProject(root, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	return existingArtifactPathInsideProject(root, value)
}
func pathInsideProject(root, value string) (string, error) {
	return manifest.ResolveProjectPath(root, "path", value, false)
}

func existingPathInsideProject(root, value string) (string, error) {
	return manifest.ResolveProjectPath(root, "path", value, true)
}

func writeGeneratedConfig(dir string, project manifest.Project, associations []manifest.Association, protocols []manifest.Protocol, backgroundModes []string) (string, error) {
	type info struct {
		CompanyName       string `yaml:"companyName"`
		ProductName       string `yaml:"productName"`
		ProductIdentifier string `yaml:"productIdentifier"`
		Description       string `yaml:"description"`
		Copyright         string `yaml:"copyright"`
		Comments          string `yaml:"comments"`
		Version           string `yaml:"version"`
	}
	var files []FileAssociation
	for _, a := range associations {
		for _, ext := range a.Extensions {
			files = append(files, FileAssociation{Ext: ext, Name: a.Name, Description: a.Description, IconName: a.Icon, Role: a.Role, MimeType: a.MIMEType})
		}
	}
	var schemes []ProtocolConfig
	for _, p := range protocols {
		schemes = append(schemes, ProtocolConfig{Scheme: p.Scheme, Description: p.Description})
	}
	data, err := yaml.Marshal(struct {
		IOS              map[string]any    `yaml:"ios,omitempty"`
		Info             info              `yaml:"info"`
		FileAssociations []FileAssociation `yaml:"fileAssociations,omitempty"`
		Protocols        []ProtocolConfig  `yaml:"protocols,omitempty"`
	}{IOS: map[string]any{"backgroundModes": backgroundModes}, Info: info{project.CompanyName, project.ProductName, project.Identifier, project.Description, project.Copyright, project.Comments, project.Version}, FileAssociations: files, Protocols: schemes})
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "config.yml")
	return path, os.WriteFile(path, data, 0o644)
}

func removeGenerated(path string) error {
	clean := filepath.Clean(path)
	if !strings.Contains(filepath.ToSlash(clean), "/.wails/") && !strings.HasSuffix(filepath.ToSlash(clean), ".app") {
		if _, err := os.Stat(clean); errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("refusing to replace non-generated path %s", path)
	}
	return os.RemoveAll(clean)
}
func copyManifestPath(source, destination string) error {
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(source)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			return err
		}
		if err := os.Remove(destination); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return os.Symlink(target, destination)
	}
	if info.IsDir() {
		if err := os.MkdirAll(destination, info.Mode().Perm()); err != nil {
			return err
		}
		entries, err := os.ReadDir(source)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := copyManifestPath(filepath.Join(source, entry.Name()), filepath.Join(destination, entry.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
func findAndMovePackage(dir, name, format, expected string) error {
	extension := "." + format
	if format == "archlinux" {
		extension = ".pkg.tar.zst"
	}
	matches, err := filepath.Glob(filepath.Join(dir, name+"*"+extension))
	if err != nil {
		return err
	}
	if len(matches) != 1 {
		return fmt.Errorf("packager produced %d %s candidates", len(matches), format)
	}
	return copyPathTransactional(matches[0], expected, ".linux-package-output-*")
}

var _ = runtime.GOOS

// writtenComments is a project's comments, unless they are the words wails3 init used to
// put there for want of any, which would then be shown in Finder.
func writtenComments(native bool, comments string) string {
	if native && comments == "This is a comment" {
		return ""
	}
	return comments
}
