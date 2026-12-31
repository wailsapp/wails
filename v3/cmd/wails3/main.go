package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/wailsapp/wails/v3/internal/browser"
	"github.com/wailsapp/wails/v3/internal/features"

	"github.com/pterm/pterm"
	"github.com/wailsapp/wails/v3/internal/lo"

	"github.com/leaanthony/clir"
	"github.com/wailsapp/wails/v3/internal/commands"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/report"
	"github.com/wailsapp/wails/v3/internal/term"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

func init() {
	buildInfo, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}
	commands.BuildSettings = lo.Associate(buildInfo.Settings, func(setting debug.BuildSetting) (string, string) {
		return setting.Key, setting.Value
	})
	// Iterate over the Deps and add them to the build settings using a prefix of "mod."
	for _, dep := range buildInfo.Deps {
		commands.BuildSettings["mod."+dep.Path] = dep.Version
	}
}

// nestedEnv tells a wails3 that another wails3 started it.
const nestedEnv = "WAILS3_NESTED"

// enableWakeFor opts a FluidUI project in, to FluidUI and to Wake, whose wails.yaml is
// all the asking it does: native: true. It comes before anything else, because the
// commands themselves depend on it. A web project is opted in by the environment, as
// before.
func enableWakeFor(directory string) {
	if manifest.NativeProject(directory) && !features.FluidUIDisabled() {
		features.EnableFluidUI()
		features.EnableWake()
		nativeHere = true
	}
}

// enableFluidUIFor opts in the commands that are FluidUI's own. Constructor is
// experimental, not opt-in: asking for it is all the asking it needs. The MCP server
// is how an agent makes and looks at a FluidUI application, so it offers those tools
// unless WAILS_EXP_FLUIDUI=0 turns FluidUI off. The environment carries the choice to
// the wails3 init and builds they start.
func enableFluidUIFor(command string) {
	switch {
	case command == "constructor":
		features.EnableFluidUI()
	case command == "mcp" && !features.FluidUIDisabled():
		features.EnableFluidUI()
	}
}

// nativeHere is a FluidUI project, whose packages are made by wails3 package and
// signed by wails3 sign: for it they are not the deprecated aliases they are for
// a web project under Wake.
var nativeHere bool

func main() {
	if directory, err := os.Getwd(); err == nil {
		enableWakeFor(directory)
	}
	if len(os.Args) > 1 {
		enableFluidUIFor(os.Args[1])
	}
	var applicationArgs []string
	os.Args, applicationArgs = detachApplicationArguments(os.Args)
	if os.Getenv("WAILS_MCP_CHILD") == "1" {
		commands.DisableFooter = true
	}
	// With FluidUI on, a task runs wails3 again for each step: only the command someone
	// typed signs off.
	if features.FluidUIEnabled() {
		if os.Getenv(nestedEnv) != "" {
			commands.DisableFooter = true
		}
		_ = os.Setenv(nestedEnv, "1")
	}
	app := clir.NewCli("wails", "The Wails3 CLI", "v3")
	app.NewSubCommand("docs", "Open the docs").Action(openDocs)
	app.NewSubCommandFunction("init", "Initialise a new project", commands.Init)
	constructor := app.NewSubCommand("constructor", "Create, open and edit FluidUI projects (experimental): wails3 constructor [path] [--start]. With --start, the path is where New Project begins. Arguments after -- go to Constructor itself: wails3 constructor -- -help lists them")
	var constructorOptions commands.ConstructorOptions
	constructor.AddFlags(&constructorOptions)
	constructor.Action(func() error {
		return commands.Constructor(&constructorOptions, constructor.OtherArgs(), applicationArgs)
	})
	if features.FluidUIEnabled() {
		edit := app.NewSubCommand("edit", "Edit the project's FluidUI views in Constructor")
		var editOptions commands.EditOptions
		edit.AddFlags(&editOptions)
		edit.Action(func() error { return commands.Edit(&editOptions) })
		edit.NewSubCommandFunction("sync", "Regenerate views_gen.go and the manifest from Go source", commands.EditSync)
		edit.NewSubCommandFunction("toolkit", "Point go.mod's replace line at the toolkit this wails3 came from, after moving a project", commands.EditToolkit)
		edit.NewSubCommandFunction("check", "Validate the views, components and themes", commands.EditCheck)
		edit.NewSubCommandFunction("fix", "Apply a fix that wails3 edit check --json offers for a problem", commands.EditFix)
		edit.NewSubCommandFunction("list", "List every component, property and theme token as JSON", commands.EditList)
		edit.NewSubCommandFunction("shot", "Draw a view to a PNG file", commands.EditShot)
		edit.NewSubCommandFunction("eject", "Write a view as Go Element code, one way, for leaving JSON", commands.EditEject)
		app.NewSubCommandFunction("shot", "Draw the application's first window to a PNG file, with no window on screen and no GPU", commands.Shot)
		convert := edit.NewSubCommand("import", "Bring a Constructor project, or a shadcn/ui frontend's theme and work list, into the project")
		importTheme := convert.NewSubCommand("theme", "Convert a stylesheet: wails3 edit import theme <file.css> <name>")
		importTheme.Action(func() error {
			args := importTheme.OtherArgs()
			if len(args) != 2 {
				return fmt.Errorf("usage: wails3 edit import theme <file.css> <name>")
			}
			return commands.EditImportTheme(args[0], args[1])
		})
		importShadcn := convert.NewSubCommand("shadcn", "List what converting a frontend involves, as JSON: wails3 edit import shadcn <directory>")
		importShadcn.Action(func() error {
			args := importShadcn.OtherArgs()
			if len(args) != 1 {
				return fmt.Errorf("usage: wails3 edit import shadcn <directory>")
			}
			return commands.EditImportShadcn(args[0])
		})
		importConstructor := convert.NewSubCommand("constructor", "Convert a Constructor project (constructor.json) into view files: wails3 edit import constructor [--json] <directory>")
		var importConstructorOptions commands.EditImportConstructorOptions
		importConstructor.AddFlags(&importConstructorOptions)
		importConstructor.Action(func() error {
			args := importConstructor.OtherArgs()
			if len(args) != 1 {
				return fmt.Errorf("usage: wails3 edit import constructor [--json] <directory>")
			}
			return commands.EditImportConstructor(args[0], &importConstructorOptions)
		})
		addEditCodeCommands(edit)
		addEditDataCommands(edit)
		add := edit.NewSubCommand("new", "Add a view, component or theme file to the project")
		for kind, create := range map[string]func(string) error{
			"view":      commands.EditNewView,
			"component": commands.EditNewComponent,
			"theme":     commands.EditNewTheme,
		} {
			command := add.NewSubCommand(kind, "Add a "+kind+": wails3 edit new "+kind+" <name>")
			command.Action(func() error {
				args := command.OtherArgs()
				if len(args) != 1 {
					return fmt.Errorf("usage: wails3 edit new %s <name>", kind)
				}
				return create(args[0])
			})
		}
	}

	run := app.NewSubCommand("run", "Build and run the application; use go run . when no wails.yaml exists")
	var runOptions commands.RunOptions
	run.AddFlags(&runOptions)
	run.Action(func() error {
		args := run.OtherArgs()
		if len(args) == 0 {
			args = nil // flag.Args returns a non-nil empty slice; preserve manifest defaults.
		}
		if applicationArgs != nil {
			args = applicationArgs
		}
		return commands.RunApplication(&runOptions, args)
	})

	build := app.NewSubCommand("build", "Build the project")
	var buildFlags flags.Build
	addBuildFlags(build, &buildFlags)
	build.Action(func() error {
		return commands.Build(&buildFlags, build.OtherArgs())
	})

	dev := app.NewSubCommand("dev", "Run in Dev mode")
	var devOptions commands.DevOptions
	addDevFlags(dev, &devOptions)
	dev.Action(func() error {
		args := dev.OtherArgs()
		if len(args) == 0 {
			args = nil
		}
		if applicationArgs != nil {
			args = applicationArgs
		}
		return commands.Dev(&devOptions, args...)
	})
	app.NewSubCommandFunction("mcp", "Run the Wails project MCP server", commands.MCP)
	if features.WakeEnabled() {
		migrate := app.NewSubCommand("migrate", "Create or activate a reviewed wails.yaml migration draft")
		var migrateOptions commands.MigrateOptions
		migrate.AddFlags(&migrateOptions)
		migrate.Action(func() error { return commands.Migrate(&migrateOptions) })
	}
	if features.WakeEnabled() {
		config := app.NewSubCommand("config", "Validate Wails configuration")
		configCheck := config.NewSubCommand("check", "Validate wails.yaml and its profiles without building")
		var configCheckOptions commands.ConfigCheckOptions
		configCheck.AddFlags(&configCheckOptions)
		configCheck.Action(func() error { return commands.ConfigCheck(&configCheckOptions, configCheck.OtherArgs()) })

		eject := app.NewSubCommand("eject", "Write the complete resolved reference manifest to wails.ejected.yaml")
		var ejectOptions commands.EjectOptions
		eject.AddFlags(&ejectOptions)
		eject.Action(func() error { return commands.Eject(&ejectOptions, eject.OtherArgs()) })

		clean := app.NewSubCommand("clean", "Remove disposable Wails-generated build state")
		clean.Action(func() error { return commands.Clean(clean.OtherArgs()) })
	}

	packageDescription := "Package the project"
	if features.WakeEnabled() && !nativeHere {
		packageDescription = "Deprecated: use build with a profile or --formats"
	}
	pkg := app.NewSubCommand("package", packageDescription)
	var pkgFlags flags.Package
	if features.WakeEnabled() {
		pkg.AddFlags(&pkgFlags)
	} else {
		pkg.AddFlags(&pkgFlags.Common)
		if features.FluidUIEnabled() {
			pkg.StringFlag("tags", "Additional build tags to pass to the Go compiler (comma-separated)", &pkgFlags.Tags)
		}
	}
	pkg.Action(func() error {
		return commands.Package(&pkgFlags, pkg.OtherArgs())
	})
	doctorCmd := app.NewSubCommand("doctor", "System status report")
	var doctorFlags flags.Doctor
	doctorCmd.AddFlags(&doctorFlags)
	doctorCmd.Action(func() error {
		return commands.Doctor(&doctorFlags)
	})
	app.NewSubCommandFunction("doctor-ng", "System status report (new TUI)", commands.DoctorNg)
	app.NewSubCommandFunction("releasenotes", "Show release notes", commands.ReleaseNotes)

	task := app.NewSubCommand("task", "Run and list tasks")
	var taskFlags commands.RunTaskOptions
	task.AddFlags(&taskFlags)
	task.Action(func() error {
		return commands.RunTask(&taskFlags, task.OtherArgs())
	})
	task.LongDescription("\nUsage: wails3 task [taskname] [flags]\n\nTasks are defined in the `Taskfile.yaml` file. See https://taskfile.dev for more information.")

	generate := app.NewSubCommand("generate", "Generation tools")
	generate.NewSubCommandFunction("build-assets", "Generate build assets", commands.GenerateBuildAssets)
	generate.NewSubCommandFunction("icons", "Generate icons", commands.GenerateIcons)
	generate.NewSubCommandFunction("syso", "Generate Windows .syso file", commands.GenerateSyso)
	generate.NewSubCommandFunction("runtime", "Generate the pre-built version of the runtime", commands.GenerateRuntime)
	generate.NewSubCommandFunction("webview2bootstrapper", "Generate WebView2 bootstrapper", commands.GenerateWebView2Bootstrapper)
	generate.NewSubCommandFunction("template", "Generate a new template", commands.GenerateTemplate)

	update := app.NewSubCommand("update", "Update this CLI in place, retaining its stable/nightly channel")
	var updateFlags commands.UpdateOptions
	update.AddFlags(&updateFlags)
	update.Action(func() error {
		if len(update.OtherArgs()) != 0 {
			return fmt.Errorf("unknown update command: %s", update.OtherArgs()[0])
		}
		return commands.Update(&updateFlags)
	})
	update.NewSubCommandFunction("build-assets", "Updates the build assets using the given config file", commands.UpdateBuildAssets)
	update.NewSubCommandFunction("cli", "Updates the Wails CLI", commands.UpdateCLI)

	bindgen := generate.NewSubCommand("bindings", "Generate bindings + models")
	var bindgenFlags flags.GenerateBindingsOptions
	bindgen.AddFlags(&bindgenFlags)
	bindgen.Action(func() error {
		return commands.GenerateBindings(&bindgenFlags, bindgen.OtherArgs())
	})
	bindgen.LongDescription("\nUsage: wails3 generate bindings [flags] [patterns...]\n\nPatterns match packages to scan for bound types.\nPattern format is analogous to that of the Go build tool,\ne.g. './...' matches packages in the current directory and all descendants.\nIf no pattern is given, the tool will fall back to the current directory.")
	generate.NewSubCommandFunction("constants", "Generate JS constants from Go", commands.GenerateConstants)
	generate.NewSubCommandFunction(".desktop", "Generate .desktop file", commands.GenerateDotDesktop)
	generate.NewSubCommandFunction("appimage", "Generate Linux AppImage", commands.GenerateAppImage)

	plugin := app.NewSubCommand("service", "Service tools")
	plugin.NewSubCommandFunction("init", "Initialise a new service", commands.ServiceInit)

	tool := app.NewSubCommand("tool", "Various tools")
	tool.NewSubCommandFunction("msix", "Create a Windows MSIX package", commands.ToolMSIX)
	tool.NewSubCommand("msix-install-tools", "Install Windows MSIX packaging tools").Action(commands.InstallMSIXTools)
	tool.NewSubCommandFunction("checkport", "Checks if a port is open. Useful for testing if vite is running.", commands.ToolCheckPort)
	tool.NewSubCommandFunction("watcher", "Watches files and runs a command when they change", commands.Watcher)
	tool.NewSubCommandFunction("cp", "Copy files", commands.Cp)
	tool.NewSubCommandFunction("buildinfo", "Show Build Info", commands.BuildInfo)
	tool.NewSubCommandFunction("package", "Generate Linux packages (deb, rpm, archlinux)", commands.ToolPackage)
	tool.NewSubCommandFunction("version", "Bump semantic version", commands.ToolVersion)
	tool.NewSubCommandFunction("lipo", "Create macOS universal binary from multiple architectures", commands.ToolLipo)
	tool.NewSubCommandFunction("capabilities", "Check system build capabilities (GTK4/GTK3 availability)", commands.ToolCapabilities)
	tool.NewSubCommandFunction("docker-mounts", "Generate Docker volume mount flags for cross-compilation", commands.ToolDockerMounts)
	tool.NewSubCommandFunction("prepare-macos-output", "Keep macOS app bundles signable in file-provider-backed projects", commands.ToolPrepareMacOSOutput)
	tool.NewSubCommandFunction("package-formats", "Print the package formats build/config.yml asks for", commands.ToolPackageFormats)
	tool.NewSubCommandFunction("has", "Check if a tool is available in PATH (e.g. wails3 tool has git, wails3 tool has gcc|clang)", commands.ToolHas)
	tool.NewSubCommandFunction("has-cc", "Deprecated: use 'wails3 tool has gcc|clang' instead", commands.ToolHasCC)

	// Low-level sign tool (used by Taskfiles)
	toolSign := tool.NewSubCommand("sign", "Sign a binary or package directly")
	var toolSignFlags flags.Sign
	toolSign.AddFlags(&toolSignFlags)
	toolSign.Action(func() error {
		return commands.Sign(&toolSignFlags)
	})

	// Setup commands
	setup := app.NewSubCommandFunction("setup", "Project setup wizards", commands.Setup)
	setupSigning := setup.NewSubCommand("signing", "Configure code signing")
	var setupSigningFlags flags.SigningSetup
	setupSigning.AddFlags(&setupSigningFlags)
	setupSigning.Action(func() error {
		return commands.SigningSetup(&setupSigningFlags)
	})

	setupEntitlements := setup.NewSubCommand("entitlements", "Configure macOS entitlements")
	var setupEntitlementsFlags flags.EntitlementsSetup
	setupEntitlements.AddFlags(&setupEntitlementsFlags)
	setupEntitlements.Action(func() error {
		return commands.EntitlementsSetup(&setupEntitlementsFlags)
	})

	// Sign command (wrapper that calls platform-specific tasks)
	signDescription := "Sign the project"
	if features.WakeEnabled() && !nativeHere {
		signDescription = "Deprecated: select signing in a profile and use build"
	}
	sign := app.NewSubCommand("sign", signDescription)
	var signWrapperFlags flags.SignWrapper
	if features.WakeEnabled() {
		sign.AddFlags(&signWrapperFlags)
	} else {
		sign.AddFlags(&signWrapperFlags.Common)
	}
	sign.Action(func() error {
		return commands.SignWrapper(&signWrapperFlags, sign.OtherArgs())
	})

	// Updater publishing tools (the Wails Update Manifest protocol)
	updaterCmd := app.NewSubCommand("updater", "Self-update publishing tools (keys, signing, manifests)")
	updaterCmd.NewSubCommandFunction("genkey", "Generate an Ed25519 signing keypair for updates", commands.UpdaterGenKey)
	updaterSign := updaterCmd.NewSubCommand("sign", "Compute digests and signatures for artifact files")
	var updaterSignFlags commands.UpdaterSignOptions
	updaterSign.AddFlags(&updaterSignFlags)
	updaterSign.Action(func() error {
		return commands.UpdaterSign(&updaterSignFlags, updaterSign.OtherArgs())
	})
	updaterSign.LongDescription("\nUsage: wails3 updater sign -key <private key> <files...>")
	updaterManifest := updaterCmd.NewSubCommand("manifest", "Generate an update manifest for artifact files")
	var updaterManifestFlags commands.UpdaterManifestOptions
	updaterManifest.AddFlags(&updaterManifestFlags)
	updaterManifest.Action(func() error {
		return commands.UpdaterManifest(&updaterManifestFlags, updaterManifest.OtherArgs())
	})
	updaterManifest.LongDescription("\nUsage: wails3 updater manifest -version <version> [flags] <files or directories...>\n\nDigests every artifact, signs it when -key is given, infers platform/arch\nfrom the filenames and writes a Wails Update Manifest ready to upload\nalongside the artifacts.")
	updaterCmd.NewSubCommandFunction("verify", "Verify a manifest against the artifact files and public key", commands.UpdaterVerify)

	// iOS tools
	ios := app.NewSubCommand("ios", "iOS tooling")
	ios.NewSubCommandFunction("overlay:gen", "Generate Go overlay for iOS bridge shim", commands.IOSOverlayGen)
	ios.NewSubCommandFunction("xcode:gen", "Generate Xcode project in output directory", commands.IOSXcodeGen)

	// Android tools
	android := app.NewSubCommand("android", "Android tooling")
	android.NewSubCommandFunction("overlay:gen", "Generate Go overlay that registers the Android main", commands.AndroidOverlayGen)
	if features.WakeEnabled() {
		android.NewSubCommandFunction("devices", "List connected Android devices and emulators", commands.AndroidDevices)
		androidRun := android.NewSubCommand("run", "Build, install and launch a development APK")
		var androidRunOptions commands.AndroidRunOptions
		androidRun.AddFlags(&androidRunOptions)
		androidRun.Action(func() error { return commands.AndroidRun(&androidRunOptions, androidRun.OtherArgs()) })
	}

	app.NewSubCommandFunction("version", "Print the version", commands.Version)
	app.NewSubCommand("sponsor", "Sponsor the project").Action(openSponsor)

	defer printFooter()

	err := app.Run()
	if err != nil {
		if code, ok := commands.ApplicationExitCode(err); ok {
			os.Exit(code)
		}
		// A wake build failure is already rendered as a clean panel by the build
		// reporter; printing the raw error again would duplicate it.
		if !report.IsReported(err) {
			if diagnostic, ok := manifest.FormatValidationDiagnostics(err); ok {
				pterm.Error.Println("Invalid wails.yaml\n" + diagnostic)
			} else {
				pterm.Error.Println(err)
			}
		}
		os.Exit(1)
	}
}

func printFooter() {
	defer func() {
		if commands.FooterNotice != "" {
			term.Warning(commands.FooterNotice)
		}
	}()
	if !commands.DisableFooter {
		docsLink := term.Hyperlink("https://v3.wails.io/getting-started/your-first-app/", "wails3 docs")

		pterm.Println(pterm.LightGreen("\nNeed documentation? Run: ") + pterm.LightBlue(docsLink))
		// Check if we're in a teminal
		printer := pterm.PrefixPrinter{
			MessageStyle: pterm.NewStyle(pterm.FgLightGreen),
			Prefix: pterm.Prefix{
				Style: pterm.NewStyle(pterm.FgRed, pterm.BgLightWhite),
				Text:  "♥ ",
			},
		}

		linkText := term.Hyperlink("https://github.com/sponsors/leaanthony", "wails3 sponsor")
		printer.Println("If Wails is useful to you or your company, please consider sponsoring the project: " + pterm.LightBlue(linkText))
	}
}

func openDocs() error {
	commands.DisableFooter = true
	return browser.OpenURL("https://v3.wails.io/getting-started/your-first-app/")
}

func openSponsor() error {
	commands.DisableFooter = true
	return browser.OpenURL("https://github.com/sponsors/leaanthony")
}

// clir reparses arguments after --. Remove application arguments before giving
// it the command line so application flags can never be interpreted as CLI flags.
func detachApplicationArguments(args []string) ([]string, []string) {
	if len(args) < 2 || (args[1] != "run" && args[1] != "dev" && args[1] != "constructor") {
		return args, nil
	}
	for i := 2; i < len(args); i++ {
		if args[i] == "--" {
			return args[:i], append([]string{}, args[i+1:]...)
		}
	}
	return args, nil
}
