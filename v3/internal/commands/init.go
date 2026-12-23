package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pterm/pterm"
	"github.com/wailsapp/wails/v3/internal/defaults"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/git"
	"github.com/wailsapp/wails/v3/internal/modulename"
	"github.com/wailsapp/wails/v3/internal/setupwizard"
	"github.com/wailsapp/wails/v3/internal/templates"
	"github.com/wailsapp/wails/v3/internal/term"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

var DisableFooter bool

// FooterNotice is a warning for main to print as the last line of output, after the
// footer, so that it is the thing a person reads last.
var FooterNotice string

// See https://github.com/git/git/blob/master/Documentation/urls.adoc
var (
	gitProtocolFormat = regexp.MustCompile(`^(?:ssh|git|https?|ftps?|file)://`)
	gitScpLikeGuard   = regexp.MustCompile(`^[^/:]+:`)
	gitScpLikeFormat  = regexp.MustCompile(`^(?:([^@/:]+)@)?([^@/:]+):([^\\].*)$`)
)

// gitURLToModulePath converts a git URL to a Go module name by removing common prefixes
// and suffixes. It handles HTTPS, SSH, Git protocol, and filesystem URLs.
func gitURLToModulePath(gitURL string) string {
	var path string

	if gitProtocolFormat.MatchString(gitURL) {
		// Standard URL
		parsed, err := url.Parse(gitURL)
		if err != nil {
			term.Warningf("invalid Git repository URL: %s; module path will default to 'changeme'", err)
			return "changeme"
		}

		path = parsed.Host + parsed.Path
	} else if gitScpLikeGuard.MatchString(gitURL) {
		// SCP-like URL
		match := gitScpLikeFormat.FindStringSubmatch(gitURL)
		if match != nil {
			sep := ""
			if !strings.HasPrefix(match[3], "/") {
				// Add slash between host and path if missing
				sep = "/"
			}

			path = match[2] + sep + match[3]
		}
	}

	if path == "" {
		// Filesystem path
		path = gitURL
	}

	path = strings.TrimSuffix(path, ".git")

	// Remove leading forward slash for file system paths
	return strings.TrimPrefix(path, "/")
}

func initGitRepository(projectDir string, gitURL string) error {
	if err := git.Init(projectDir); err != nil {
		return fmt.Errorf("failed to initialize git repository: %w", err)
	}
	if err := git.RemoteAdd(projectDir, "origin", gitURL); err != nil {
		return fmt.Errorf("failed to create git remote: %w", err)
	}
	if err := git.AddAll(projectDir); err != nil {
		return fmt.Errorf("failed to stage files: %w", err)
	}
	return nil
}

func applyGlobalDefaults(options *flags.Init, globalDefaults defaults.GlobalDefaults) {
	templateName := globalDefaults.GetTemplateName()
	if options.TemplateName == "vanilla" && templateName != "" && templateName != "vanilla" {
		options.TemplateName = templateName
		options.TemplateFromDefaults = true
	}

	if options.ProductCompany == "My Company" && globalDefaults.Author.Company != "" {
		options.ProductCompany = globalDefaults.Author.Company
	}

	if options.ProductCopyright == "\u00a9 now, My Company" {
		options.ProductCopyright = globalDefaults.GenerateCopyright()
	}

	if options.ProductIdentifier == "" && globalDefaults.Project.ProductIdentifierPrefix != "" {
		options.ProductIdentifier = globalDefaults.GenerateProductIdentifier(options.ProjectName)
	}

	if options.ProductDescription == "My Product Description" && globalDefaults.Project.DescriptionTemplate != "" {
		options.ProductDescription = globalDefaults.GenerateDescription(options.ProjectName)
	}

	if options.ProductVersion == "0.1.0" && globalDefaults.Project.DefaultVersion != "" {
		options.ProductVersion = globalDefaults.GetDefaultVersion()
	}

	// Apply UseInterfaces from global defaults only when the user hasn't explicitly
	// disabled it via --useinterfaces=false. The CLI default is true, so if it's
	// still true here the user didn't override it and we can apply the configured default.
	if options.UseInterfaces {
		options.UseInterfaces = globalDefaults.Project.UseInterfaces
	}
	options.UseInterfacesFromDefaults = true
}

// runInitWizard launches the browser-based project wizard, seeds it with the
// global defaults + the available templates, and writes the user's choices back
// into options. options.ProjectName is left empty if the user closes the wizard
// without creating.
func runInitWizard(options *flags.Init) (*setupwizard.WakeSetupConfig, error) {
	globalDefaults, err := defaults.Load()
	if err != nil {
		// Don't apply on a load failure — that could reset fields (e.g. flip
		// UseInterfaces) from a half-loaded config.
		term.Warningf("Could not load global defaults: %v\n", err)
	} else {
		applyGlobalDefaults(options, globalDefaults)
	}

	// With no -n provided, the name-derived seeds are bogus (e.g. "A  application").
	// Clear them so the wizard derives sensible values from the entered name.
	if options.ProjectName == "" {
		options.ProductDescription = ""
		options.ProductIdentifier = ""
	}

	var initTemplates []setupwizard.InitTemplate
	for _, t := range templates.GetDefaultTemplates() {
		initTemplates = append(initTemplates, setupwizard.InitTemplate{Name: t.Name, Description: t.Description, TypeScript: templates.IsTypescript(t.Name)})
	}

	defaultTemplate := globalDefaults.GetTemplateName()
	if defaultTemplate == "" {
		defaultTemplate = options.TemplateName
	}

	baseDir, err := filepath.Abs(options.ProjectDir)
	if err != nil {
		baseDir = options.ProjectDir
	}

	productName := options.ProductName
	if productName == "" || productName == "My Product" {
		productName = options.ProjectName
	}

	data := setupwizard.InitData{
		ProjectName:        options.ProjectName,
		TemplateName:       defaultTemplate,
		ProductName:        productName,
		ProductCompany:     options.ProductCompany,
		ProductIdentifier:  options.ProductIdentifier,
		ProductDescription: options.ProductDescription,
		ProductVersion:     options.ProductVersion,
		ProductCopyright:   options.ProductCopyright,
		ProductComments:    options.ProductComments,
		UseInterfaces:      options.UseInterfaces,
		BaseDir:            baseDir,
		Templates:          initTemplates,
		DefaultTemplate:    defaultTemplate,
	}

	result, err := setupwizard.NewInitWizard(data).RunInit()
	if err != nil {
		return nil, err
	}
	if result == nil {
		// User closed the wizard without creating; signal via empty name.
		options.ProjectName = ""
		return nil, nil
	}

	options.ProjectName = result.ProjectName
	options.TemplateName = result.TemplateName
	options.ProductName = result.ProductName
	options.ProductCompany = result.ProductCompany
	options.ProductIdentifier = result.ProductIdentifier
	options.ProductDescription = result.ProductDescription
	options.ProductVersion = result.ProductVersion
	options.ProductCopyright = result.ProductCopyright
	options.ProductComments = result.ProductComments
	options.UseInterfaces = result.UseInterfaces
	return result.Wake, nil
}

func Init(options *flags.Init) error {
	return initWithWizard(options, runInitWizard)
}

func initWithWizard(options *flags.Init, runWizard func(*flags.Init) (*setupwizard.WakeSetupConfig, error)) error {
	options.TemplateName = templates.CanonicalName(options.TemplateName)
	if options.List {
		if options.JSON {
			// Tools read this, so nothing may surround it.
			DisableFooter = true
			return printTemplatesJSON(os.Stdout)
		}
		term.Header("Available templates")
		return printTemplates()
	}

	if options.Quiet {
		term.DisableOutput()
	}
	term.Header("Init project")

	// Interactive UI: collect the project name, template and config values in the
	// browser wizard, then fall through to the normal scaffolding below. Runs
	// before the project-name check because the wizard is where the name is set.
	var wakeConfig *setupwizard.WakeSetupConfig
	if options.UI {
		var err error
		wakeConfig, err = runWizard(options)
		if err != nil {
			return err
		}
		if options.ProjectName == "" {
			// User closed the wizard without creating.
			return nil
		}
	}

	if options.ProjectName == "" {
		return errors.New("please use the -n flag to specify a project name")
	}

	options.ProjectName = sanitizeFileName(options.ProjectName)

	// Load and apply global defaults. Skipped in UI mode: the wizard already
	// seeded from defaults and the returned values are the user's explicit
	// choices, which a second pass could clobber (e.g. vanilla -> default).
	if !options.UI {
		globalDefaults, err := defaults.Load()
		if err != nil {
			// Log warning but continue - global defaults are optional
			term.Warningf("Could not load global defaults: %v\n", err)
		} else {
			applyGlobalDefaults(options, globalDefaults)
		}
	}

	if options.ModulePath == "" {
		if options.Git == "" {
			options.ModulePath = "changeme"
			if templates.IsNative(options.TemplateName) {
				options.ModulePath = modulename.FromName(options.ProjectName)
			}
		} else {
			options.ModulePath = gitURLToModulePath(options.Git)
		}
	}

	// Native projects only: web projects keep the values they were given.
	nativeTemplate := templates.IsNative(options.TemplateName)
	var placeholdersLeft []string
	if nativeTemplate && !options.UI {
		placeholdersLeft = fillInitPlaceholders(options)
	}

	// Refused here, because go mod tidy would say so after the copy, leaving a
	// half-made project behind.
	if nativeTemplate {
		if err := modulename.Check(options.ModulePath); err != nil {
			return err
		}
	}

	// Install reads the project folder and panics if it cannot, so a native
	// project looks first and says what is wrong.
	if nativeTemplate {
		if err := checkProjectFolder(options); err != nil {
			return plainInstallError(err)
		}
	}

	template, err := templates.Install(options)
	if err != nil {
		if nativeTemplate {
			err = plainInstallError(err)
		}
		return err
	}

	if template == nil {
		return nil // Remote template confirmation was declined.
	}

	// Rename gitignore to .gitignore
	err = os.Rename(filepath.Join(options.ProjectDir, "gitignore"), filepath.Join(options.ProjectDir, ".gitignore"))
	if err != nil {
		return err
	}

	// Rename frontend/npmrc to frontend/.npmrc. Dotfiles can't be embedded, so
	// it ships without the leading dot. Optional, so failure is non-fatal.
	npmrcSrc := filepath.Join(options.ProjectDir, "frontend", "npmrc")
	if _, statErr := os.Stat(npmrcSrc); statErr == nil {
		_ = os.Rename(npmrcSrc, filepath.Join(options.ProjectDir, "frontend", ".npmrc"))
	}

	// With the experiment disabled, retain legacy Taskfiles and build assets.
	// Experimental built-in templates omit build configuration so the manifest
	// schema writer remains the single source of the generated YAML shape. An
	// older community template may still ship a customised Taskfile: analyse it
	// and retain legacy execution until migration is complete instead of
	// silently switching the project to the built-in pipeline. Templates with
	// neither file receive the new minimal manifest.
	if err := initialiseTemplateBuildManifest(options, template.Native); err != nil {
		return err
	}
	if wakeConfig != nil {
		if err := setupwizard.ApplyWakeInit(options.ProjectDir, *wakeConfig); err != nil {
			return err
		}
		fmt.Println("Build profile saved. Run: wails3 build setup")
	}

	// Initialize git repository if URL is provided
	if options.Git != "" {
		err = initGitRepository(options.ProjectDir, options.Git)
		if err != nil {
			return err
		}
		if !options.Quiet {
			term.Infof("Initialized git repository with remote: %s\n", options.Git)
		}
	}
	if template.Native && !options.NoGit {
		commitNewProject(options)
	}
	reportPlaceholders(options, placeholdersLeft)
	if line := gpuTemplateHint(options); line != "" {
		term.Info(line)
	}
	return nil
}

// gpuTemplateHint is the line a plain wails3 init ends with, as nothing else there says
// the GPU template exists. A template someone chose needs no such advice.
func gpuTemplateHint(options *flags.Init) string {
	if options.Quiet || options.UI || options.TemplateName != "vanilla" || !features.FluidUIEnabled() {
		return ""
	}
	return "For a FluidUI application with no web frontend, drawn by the GPU, use: wails3 init -n " + options.ProjectName + " -t fluid-starter"
}

// commitNewProject gives a native project a repository and a first commit. The
// project is complete without them, so a problem here is reported, never fatal.
func commitNewProject(options *flags.Init) {
	dir := options.ProjectDir
	term.Info(templates.StageGit)
	if options.Git == "" {
		if git.InsideWorkTree(dir) {
			term.Info("This folder is already in a Git repository, so the project joins it.")
			return
		}
		if err := git.Init(dir); err != nil {
			term.Warningf("The project has no Git repository: %v\n", err)
			return
		}
	}
	err := git.AddAll(dir)
	if err == nil {
		err = git.Commit(dir, "Create "+options.ProjectName+" from the "+options.TemplateName+" template")
	}
	if err != nil {
		term.Warningf("The project was created without a first commit: %v\n", err)
	}
}

// checkProjectFolder reports a project folder that cannot be listed, which
// templates.Install does not handle. A folder that does not exist yet is fine.
func checkProjectFolder(options *flags.Init) error {
	base := options.ProjectDir
	if base == "" || base == "." {
		wd, err := os.Getwd()
		if err != nil {
			return err
		}
		base = wd
	}
	dir, err := filepath.Abs(filepath.Join(base, options.ProjectName))
	if err != nil {
		return err
	}
	if _, err := os.Stat(dir); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	_, err = os.ReadDir(dir)
	return err
}

// plainInstallError says what a person can do about a folder they cannot use. A
// Constructor dialog shows this, so it should read as a sentence.
func plainInstallError(err error) error {
	if !errors.Is(err, fs.ErrPermission) {
		return err
	}
	var failed *fs.PathError
	if errors.As(err, &failed) {
		return fmt.Errorf("you do not have permission to use %s; choose another folder or change its permissions", filepath.Dir(failed.Path))
	}
	return errors.New("you do not have permission to use that folder; choose another folder or change its permissions")
}

func initialiseTemplateBuildManifest(options *flags.Init, native bool) error {
	if native {
		return initialiseNativeManifest(options)
	}
	if !features.WakeEnabled() {
		return GenerateBuildAssets(&BuildAssetsOptions{
			Name: options.ProjectName, Dir: filepath.Join(options.ProjectDir, "build"), Silent: true,
			ProductCompany: options.ProductCompany, ProductName: options.ProductName,
			ProductDescription: options.ProductDescription, ProductVersion: options.ProductVersion,
			ProductIdentifier: options.ProductIdentifier, ProductCopyright: options.ProductCopyright,
			ProductComments: options.ProductComments, Typescript: templates.IsTypescript(options.TemplateName),
			UseInterfaces: options.UseInterfaces,
		})
	}

	state, err := initManifestState(options, manifest.Project{})
	if err != nil {
		return err
	}
	if manifest.Exists(options.ProjectDir) {
		return manifest.UpdateInitialState(options.ProjectDir, state)
	}
	if _, taskfileErr := findTaskfile(options.ProjectDir); taskfileErr == nil {
		report, doc, err := analyseMigration(options.ProjectDir)
		if err != nil {
			return fmt.Errorf("analyse community template Taskfile: %w", err)
		}
		state, err := initManifestState(options, doc.Project)
		if err != nil {
			return err
		}
		doc.Project = state.Project
		if report.Complete {
			return manifest.WriteDocument(options.ProjectDir, doc)
		}
		if err := manifest.WriteMigrationDraftAt(options.ProjectDir, manifest.MigratedFilename, doc, migrationBlockerComments(report)); err != nil {
			return err
		}
		if !options.Quiet {
			term.Warningf("The template contains Taskfile customisations, so legacy builds remain active. Review %s and rerun `wails3 migrate` for current diagnostics.\n", manifest.MigratedFilename)
		}
		return nil
	}
	return manifest.WriteInitial(options.ProjectDir, state)
}

// initialiseNativeManifest makes a native project a Wake project: its wails.yaml, and
// the two pictures that file names, which are the person's to replace.
func initialiseNativeManifest(options *flags.Init) error {
	named := *options
	if named.ProductIdentifier == "" {
		named.ProductIdentifier = "com.wails." + normaliseName(named.ProjectName)
	}
	if named.ProductVersion == "" {
		named.ProductVersion = "0.1.0"
	}
	state, err := initManifestState(&named, manifest.Project{Native: true})
	if err != nil {
		return err
	}
	state.Project.Native = true
	// Packaging a native app shows this name, so never ship the flag's placeholder.
	if state.Project.ProductName == defaultProductName {
		state.Project.ProductName = options.ProjectName
	}
	state.Maintainer = defaultMaintainer(options.ProjectDir, options.ProductCompany)
	if err := manifest.WriteInitial(options.ProjectDir, state); err != nil {
		return err
	}
	if err := writeNativeEditorSettings(options.ProjectDir); err != nil {
		return err
	}
	for source, destination := range map[string]string{
		"build_assets/appicon.png":               manifest.NativeIcon,
		"build_assets/darwin/dmg-background.png": manifest.NativeBackground,
	} {
		data, err := buildAssets.ReadFile(source)
		if err != nil {
			return err
		}
		path := filepath.Join(options.ProjectDir, filepath.FromSlash(destination))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// defaultMaintainer is who a Linux package names. A package needs a name and an
// address, so it is the person making the project when Git knows them, and
// otherwise the company with a placeholder to change before publishing.
func defaultMaintainer(directory, company string) string {
	name, address := git.ConfigValue(directory, "user.name"), git.ConfigValue(directory, "user.email")
	if name != "" && address != "" {
		return name + " <" + address + ">"
	}
	return company + " <noreply@example.com>"
}

func initManifestState(options *flags.Init, project manifest.Project) (manifest.InitialState, error) {
	typescript := templates.IsTypescript(options.TemplateName)
	state := setupwizard.ProjectConfigState{
		Info: setupwizard.ProjectMetadataState{
			ProjectName:       options.ProjectName,
			CompanyName:       options.ProductCompany,
			ProductName:       options.ProductName,
			ProductIdentifier: options.ProductIdentifier,
			Description:       options.ProductDescription,
			Copyright:         options.ProductCopyright,
			Comments:          options.ProductComments,
			Version:           options.ProductVersion,
		},
		Bindings: &setupwizard.BindingState{TypeScript: typescript, Interfaces: options.UseInterfaces},
	}
	return state.ManifestState(project)
}

func printTemplates() error {
	defaultTemplates := templates.GetDefaultTemplates()

	pterm.Println()
	table := pterm.TableData{{"Name", "Description"}}
	for _, template := range defaultTemplates {
		table = append(table, []string{template.Name, template.Description})
	}
	err := pterm.DefaultTable.WithHasHeader(true).WithBoxed(true).WithData(table).Render()
	pterm.Println()
	return err
}

// templateListing is one line of wails3 init -l --json.
type templateListing struct {
	Name        string `json:"name"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description"`
	Preview     string `json:"preview,omitempty"`
	Native      bool   `json:"native,omitempty"`
	Example     bool   `json:"example,omitempty"`
	Layout      bool   `json:"layout,omitempty"`
	Tutorial    bool   `json:"tutorial,omitempty"`
}

func printTemplatesJSON(out io.Writer) error {
	available := templates.GetDefaultTemplates()
	listing := make([]templateListing, 0, len(available))
	for _, template := range available {
		listing = append(listing, templateListing{Name: template.Name, Title: template.Title, Description: template.Description, Preview: template.Preview, Native: template.Native, Example: template.Example, Layout: template.Layout, Tutorial: template.Tutorial})
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(listing)
}

func sanitizeFileName(fileName string) string {
	// Regular expression to match non-allowed characters in file names
	// You can adjust this based on the specific requirements of your file system
	reg := regexp.MustCompile(`[^a-zA-Z0-9_.-]`)

	// Replace matched characters with an underscore or any other safe character
	return reg.ReplaceAllString(fileName, "_")
}
