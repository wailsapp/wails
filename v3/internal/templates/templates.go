package templates

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/pterm/pterm"
	"github.com/wailsapp/wails/v3/internal/buildinfo"
	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/git"
	"github.com/wailsapp/wails/v3/internal/gosod"
	"github.com/wailsapp/wails/v3/internal/lo"
	"github.com/wailsapp/wails/v3/internal/modulename"
	"github.com/wailsapp/wails/v3/internal/s"
	"github.com/wailsapp/wails/v3/internal/term"
	"github.com/wailsapp/wails/v3/internal/version"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"gopkg.in/yaml.v3"
)

//go:embed *
var templates embed.FS

type TemplateData struct {
	Name        string
	Description string
	FS          fs.FS
	// Title and Preview are for the Start screen: a person's name for the
	// template, and the view that stands for it, relative to the template.
	Title   string
	Preview string
	Native  bool
	// Example says the template is something to learn from, which the Start screen
	// keeps apart from the templates a project starts from.
	Example bool
	// Layout says the template is a common shape of application, laid out to fill in,
	// which the Start screen lists under its own heading.
	Layout bool
	// Tutorial says the template is a tutorial's practice project, which only the
	// tutorial makes.
	Tutorial bool
}

var defaultTemplates = []TemplateData{}

// Looks are the built-in looks a native project can start from. They name the
// skins in internal/fluidui/skins, which the CLI does not link.
var Looks = []string{"borealis", "australis"}

// Stages of creating a native project, printed in order so that a tool can show
// how far it has got.
const (
	StagePrepare = "Checking the toolkit"
	StageCopy    = "Copying the template"
	StageModules = "Resolving Go modules"
	StageGit     = "Starting a Git repository"
)

func init() {
	dirs, err := templates.ReadDir(".")
	if err != nil {
		return
	}
	for _, dir := range dirs {
		if strings.HasPrefix(dir.Name(), "_") {
			continue
		}
		if dir.IsDir() {
			template, err := parseTemplate(templates, dir.Name())
			if err != nil {
				continue
			}
			defaultTemplates = append(defaultTemplates,
				TemplateData{
					Name:        dir.Name(),
					Description: template.Description,
					FS:          templates,
					Title:       template.Title,
					Preview:     template.Preview,
					Native:      template.Native,
					Example:     template.Example,
					Layout:      template.Layout,
					Tutorial:    template.Tutorial,
				})
		}
	}
}

// templateAliases maps the names templates used to have to their current names,
// so that scripts and docs written against an old name keep working.
var templateAliases = map[string]string{}

// CanonicalName returns the current name of a built-in template, resolving a
// retired name. Any other name is returned unchanged.
func CanonicalName(name string) string {
	if current, ok := templateAliases[name]; ok {
		return current
	}
	return name
}

func ValidTemplateName(name string) bool {
	name = CanonicalName(name)
	return lo.ContainsBy(defaultTemplates, func(template TemplateData) bool {
		return template.Name == name
	})
}

func GetDefaultTemplates() []TemplateData {
	if features.FluidUIEnabled() {
		return defaultTemplates
	}
	visible := make([]TemplateData, 0, len(defaultTemplates))
	for _, template := range defaultTemplates {
		if !template.Native {
			visible = append(visible, template)
		}
	}
	return visible
}

// IsNative reports whether the named template is Go-only and supplies its own
// scaffold instead of the shared web project files.
func IsNative(name string) bool {
	name = CanonicalName(name)
	template, err := getInternalTemplate(name)
	return err == nil && template != nil && template.Native
}

// IsTypescript reports whether the named template produces a TypeScript project.
//
// Built-in templates declare this explicitly via `typescript:` in their
// template.yaml (TypeScript now owns the bare framework name, e.g. `react`,
// while JavaScript variants carry a `-js` suffix, e.g. `react-js`). For local
// and remote templates that predate the flag we fall back to the historical
// `-ts` suffix convention so community templates keep working.
func IsTypescript(name string) bool {
	name = CanonicalName(name)
	if strings.HasSuffix(name, "-ts") {
		return true
	}
	if strings.HasSuffix(name, "-js") {
		return false
	}
	if ValidTemplateName(name) {
		if tmpl, err := getInternalTemplate(name); err == nil {
			return tmpl.Typescript
		}
	}
	return false
}

// NormalizeBinaryName converts a project name into a valid binary/package name:
// lowercased, with spaces replaced by dashes, and any remaining characters not
// in [a-z0-9-] replaced by dashes, collapsing runs and trimming edges.
func NormalizeBinaryName(name string) string { return modulename.Normalize(name) }

type TemplateOptions struct {
	Cls string `description:"A helper for using close template tags safely }}" default:"}}"`
	Opn string `description:"A helper for using open template tags safely {{" default:"{{"`
	*flags.Init
	BinaryName      string
	LocalModulePath string
	UseTypescript   bool
	UseInterfaces   bool
	WailsVersion    string
	// RuntimeVersion is the @wailsio/runtime version pinned in generated
	// package.json files (lockstep with the CLI; "latest" for dev builds).
	RuntimeVersion string
}

// RuntimeVersionFor returns the npm version of @wailsio/runtime matching the
// given Wails CLI version (identical, without the leading "v").
func RuntimeVersionFor(wailsVersion string) string {
	v := strings.TrimPrefix(strings.TrimSpace(wailsVersion), "v")
	if v == "" || v == strings.TrimPrefix(version.DevVersion, "v") {
		return "latest"
	}
	return v
}

type FileAssociation struct {
	Ext         string `yaml:"ext"`
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	IconName    string `yaml:"iconName"`
	Role        string `yaml:"role"`
	MimeType    string `yaml:"mimeType"`
}

type ProtocolConfig struct {
	Scheme      string `yaml:"scheme"                json:"scheme"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
}

func getInternalTemplate(templateName string) (*Template, error) {
	templateData, found := lo.Find(defaultTemplates, func(template TemplateData) bool {
		return template.Name == templateName
	})

	if !found {
		return nil, nil
	}

	template, err := parseTemplate(templateData.FS, templateData.Name)
	if err != nil {
		return nil, err
	}
	template.source = sourceInternal
	return &template, nil
}

func getLocalTemplate(templateName string) (*Template, error) {
	var template Template
	var err error
	_, err = os.Stat(templateName)
	if err != nil {
		return nil, nil
	}

	template, err = parseTemplate(os.DirFS(templateName), "")
	if err != nil {
		return nil, err
	}
	template.source = sourceLocal

	return &template, nil
}

type BaseTemplate struct {
	Name         string `json:"name"         yaml:"name"         description:"The name of the template"`
	ShortName    string `json:"shortname"    yaml:"shortname"    description:"The short name of the template"`
	Author       string `json:"author"       yaml:"author"       description:"The author of the template"`
	Description  string `json:"description"  yaml:"description"  description:"The template description"`
	HelpURL      string `json:"helpurl"      yaml:"helpurl"      description:"The help url for the template"`
	Version      string `json:"version"      yaml:"version"      description:"The version of the template" default:"v0.0.1"`
	WailsVersion uint8  `json:"wailsVersion" yaml:"wailsVersion" description:"The Wails major version this template targets"`
	Typescript   bool   `json:"typescript"   yaml:"typescript"   description:"Whether the template produces a TypeScript project"`
	Dir          string `json:"-"            yaml:"-"            description:"The directory to generate the template" default:"."`
	Frontend     string `json:"-"            yaml:"-"            description:"The frontend directory to migrate"`
}

type source int

const (
	sourceInternal source = 1
	sourceLocal    source = 2
	sourceRemote   source = 3
)

// Template holds data relating to a template including the metadata stored in template.yaml
type Template struct {
	BaseTemplate `yaml:",inline"`
	// Schema is kept for backwards-compatible reading of legacy template.json files.
	// New templates use template.yaml with WailsVersion instead.
	Schema uint8 `json:"schema" yaml:"-"`

	// Native templates supply their own Go-only scaffold instead of web assets.
	Native bool `json:"native,omitempty" yaml:"native,omitempty"`
	// Title is what a person calls the template.
	Title string `json:"title,omitempty" yaml:"title,omitempty"`
	// Preview is the view that stands for the template, relative to it.
	Preview string `json:"preview,omitempty" yaml:"preview,omitempty"`
	// Example marks a finished demonstration rather than a place to start.
	Example bool `json:"example,omitempty" yaml:"example,omitempty"`
	// Layout marks a common shape of application, laid out ready to fill in.
	Layout bool `json:"layout,omitempty" yaml:"layout,omitempty"`
	// Tutorial marks a tutorial's practice project, which only the tutorial makes.
	Tutorial bool `json:"tutorial,omitempty" yaml:"tutorial,omitempty"`

	// Other data
	FS      fs.FS `json:"-" yaml:"-"`
	source  source
	tempDir string
}

// parseTemplate loads and validates a template's metadata.
//
// It first looks for template.yaml (the v3 native format). If found, wailsVersion
// must be present and equal to 3. If only template.json exists (legacy format),
// schema must be 3 for a v3 template; schema 0 means the template is for Wails v2.
func parseTemplate(templateFS fs.FS, templateName string) (Template, error) {
	var result Template

	prefix := ""
	if templateName != "" {
		prefix = templateName + "/"
	}

	// --- YAML path: preferred v3 format ---
	yamlData, yamlErr := fs.ReadFile(templateFS, prefix+"template.yaml")
	if yamlErr == nil {
		if err := yaml.Unmarshal(yamlData, &result); err != nil {
			return result, fmt.Errorf("error parsing template.yaml: %w", err)
		}
		result.FS = templateFS
		if result.WailsVersion == 0 {
			return result, fmt.Errorf("template.yaml must specify 'wailsVersion' (e.g. wailsVersion: 3)")
		}
		if result.WailsVersion != 3 {
			return result, fmt.Errorf("template targets Wails v%d and is not compatible with this version of Wails", result.WailsVersion)
		}
		return result, nil
	}

	// --- JSON path: legacy / backwards-compat ---
	jsonData, jsonErr := fs.ReadFile(templateFS, prefix+"template.json")
	if jsonErr != nil {
		if errors.Is(yamlErr, fs.ErrNotExist) && errors.Is(jsonErr, fs.ErrNotExist) {
			return result, fmt.Errorf("no template.yaml or template.json found in template")
		}
		if !errors.Is(yamlErr, fs.ErrNotExist) {
			return result, fmt.Errorf("error reading template.yaml: %w", yamlErr)
		}
		return result, fmt.Errorf("error reading template.json: %w", jsonErr)
	}

	if err := json.Unmarshal(jsonData, &result); err != nil {
		return result, fmt.Errorf("error parsing template.json: %w", err)
	}
	result.FS = templateFS

	if result.Schema == 0 {
		return result, fmt.Errorf("template not supported by Wails v3: no schema or wailsVersion found. This template is probably for Wails v2")
	}
	if result.Schema != 3 {
		return result, fmt.Errorf("template schema %d is not supported by Wails v3. Ensure 'schema' is set to 3 in template.json", result.Schema)
	}

	return result, nil
}

// splitTemplateURI splits a remote template value of the form url[@tag].
// The tag follows the last '@' and is only recognised when the text before it
// already names a repository path (a '/' after the scheme for URLs, or a ':'
// for scp-like addresses), so userinfo in URLs such as git@github.com:user/repo
// or ssh://git@host/repo is kept as part of the URL, while tags such as
// release/1.0 may still contain '/'.
func splitTemplateURI(uri string) (url, tag string) {
	i := strings.LastIndex(uri, "@")
	if i < 0 || i == len(uri)-1 {
		return uri, ""
	}
	prefix := uri[:i]
	hasPath := strings.Contains(prefix, ":")
	if _, rest, ok := strings.Cut(prefix, "://"); ok {
		hasPath = strings.Contains(rest, "/")
	}
	if !hasPath {
		return uri, ""
	}
	return prefix, uri[i+1:]
}

// gitclone clones uri into a temporary directory and returns its path.
// The URL is validated before anything is created or cloned.
func gitclone(uri string) (string, error) {
	url, tag := splitTemplateURI(uri)

	if err := git.ValidateRemoteURL(url); err != nil {
		return "", err
	}

	dirname, err := os.MkdirTemp("", "wails-template-*")
	if err != nil {
		return "", err
	}

	if err := git.CloneRemote(url, dirname, tag); err != nil {
		os.RemoveAll(dirname)
		return "", err
	}
	return dirname, nil
}

func getRemoteTemplate(uri string) (*Template, error) {
	tempDir, err := gitclone(uri)
	if err != nil {
		return nil, err
	}

	// cleanup is called on any error path so the temp dir is never leaked.
	cleanup := func() { os.RemoveAll(tempDir) }

	if err = os.RemoveAll(filepath.Join(tempDir, ".git")); err != nil {
		cleanup()
		return nil, err
	}

	parsedTemplate, err := parseTemplate(os.DirFS(tempDir), "")
	if err != nil {
		cleanup()
		return nil, err
	}

	parsedTemplate.tempDir = tempDir
	parsedTemplate.source = sourceRemote
	return &parsedTemplate, nil
}

// Install creates a project and returns the metadata used for its scaffold.
// A declined remote-template confirmation returns a nil template without error.
func Install(options *flags.Init) (*Template, error) {
	options.TemplateName = CanonicalName(options.TemplateName)
	var wd = lo.Must(os.Getwd())
	var projectDir string
	if options.ProjectDir == "." || options.ProjectDir == "" {
		projectDir = wd
	} else {
		projectDir = options.ProjectDir
	}
	var err error
	projectDir, err = filepath.Abs(filepath.Join(projectDir, options.ProjectName))
	if err != nil {
		return nil, err
	}

	buildInfo, err := buildinfo.Get()
	if err != nil {
		return nil, err
	}

	// Calculate relative path from project directory to LocalModulePath
	var localModulePath string

	// Use module path if it is set. A checkout that has moved has none.
	if buildInfo.Development && debug.LocalModulePath != "" {
		var relativePath string
		// Check if the project directory and LocalModulePath are in the same drive
		if !strings.EqualFold(filepath.VolumeName(projectDir), filepath.VolumeName(debug.LocalModulePath)) {
			relativePath = debug.LocalModulePath
		} else {
			relativePath, err = filepath.Rel(resolvedProjectDir(projectDir), resolvedPath(debug.LocalModulePath))
		}
		if err != nil {
			return nil, err
		}
		localModulePath = filepath.ToSlash(relativePath + "/")
	}
	UseTypescript := IsTypescript(options.TemplateName)

	templateData := TemplateOptions{
		Init:            options,
		BinaryName:      NormalizeBinaryName(options.ProjectName),
		LocalModulePath: localModulePath,
		UseTypescript:   UseTypescript,
		UseInterfaces:   options.UseInterfaces,
		WailsVersion:    version.String(),
		RuntimeVersion:  RuntimeVersionFor(version.String()),
		Opn:             "{{",
		Cls:             "}}",
	}

	defer func() {
		// Remove template metadata files from the generated project — they are
		// for the template system only, not part of the user's project.
		_ = os.Remove(filepath.Join(templateData.ProjectDir, "template.yaml"))
		_ = os.Remove(filepath.Join(templateData.ProjectDir, "template.json"))
	}()

	var template *Template

	if ValidTemplateName(options.TemplateName) {
		template, err = getInternalTemplate(options.TemplateName)
		if err != nil {
			return nil, err
		}
	} else {
		template, err = getLocalTemplate(options.TemplateName)
		if err != nil {
			return nil, err
		}
		if template == nil {
			template, err = getRemoteTemplate(options.TemplateName)
			if err != nil {
				return nil, err
			}
		}
	}

	if template == nil {
		return nil, fmt.Errorf("invalid template name: %s. Use -l flag to view available templates or use a valid filepath / url to a template", options.TemplateName)
	}

	if err := checkNativeOptions(template, options, localModulePath); err != nil {
		return nil, err
	}
	templateData.ProjectDir = projectDir

	// If project directory already exists and is not empty, error
	if _, err := os.Stat(templateData.ProjectDir); !os.IsNotExist(err) {
		// Check if the directory is empty
		files := lo.Must(os.ReadDir(templateData.ProjectDir))
		if len(files) > 0 {
			return nil, fmt.Errorf("project directory '%s' already exists and is not empty", templateData.ProjectDir)
		}
	}

	if template.source == sourceRemote && !options.SkipWarning {
		var confirmed = confirmRemote(template)
		if !confirmed {
			return nil, nil
		}
	}

	if template.Native && debug.LocalModulePath != "" {
		term.Info(StagePrepare)
		if err := CheckNativeToolkit(debug.LocalModulePath); err != nil {
			return nil, err
		}
	}

	term.Section("Project")

	language := "JavaScript"
	if template.Native {
		language = "Go (FluidUI)"
	}
	if UseTypescript {
		language = "TypeScript"
	}

	framework := strings.TrimSuffix(strings.TrimSuffix(options.TemplateName, "-ts"), "-js")
	if len(framework) > 0 {
		framework = strings.ToUpper(framework[:1]) + framework[1:]
	}
	if template.Native && template.Title != "" {
		framework = template.Title
	}

	frameworkDisplay := framework
	languageDisplay := language
	if options.TemplateFromDefaults {
		frameworkDisplay += " (default)"
		languageDisplay += " (default)"
	}

	rows := [][]string{
		{"Name", options.ProjectName},
		{"Directory", filepath.FromSlash(options.ProjectDir)},
		{"Framework", frameworkDisplay},
		{"Language", languageDisplay},
	}

	if UseTypescript {
		bindingStyle := "Classes"
		if options.UseInterfaces {
			bindingStyle = "Interfaces"
		}
		if options.UseInterfacesFromDefaults {
			bindingStyle += " (default)"
		}
		rows = append(rows, []string{"Bindings", bindingStyle})
	}

	fmt.Print(term.RenderTable(rows))
	if template.Native {
		term.Info(StageCopy)
	}

	switch template.source {
	case sourceInternal:
		if err := extractInternalTemplate(template, options.TemplateName, templateData); err != nil {
			return nil, err
		}
	case sourceLocal, sourceRemote:
		publisher := fmt.Sprintf("CN=%s", options.ProductCompany)
		data := struct {
			TemplateOptions
			Dir                   string
			Name                  string
			BinaryName            string
			ProductName           string
			ProductDescription    string
			ProductVersion        string
			ProductCompany        string
			ProductCopyright      string
			ProductComments       string
			ProductIdentifier     string
			Publisher             string
			ProcessorArchitecture string
			ExecutableName        string
			ExecutablePath        string
			OutputPath            string
			CertificatePath       string
			FileAssociations      []FileAssociation
			Protocols             []ProtocolConfig
			Silent                bool
			Typescript            bool
		}{
			Name:                  options.ProjectName,
			BinaryName:            NormalizeBinaryName(options.ProjectName),
			Silent:                true,
			ProductCompany:        options.ProductCompany,
			ProductName:           options.ProductName,
			ProductDescription:    options.ProductDescription,
			ProductVersion:        options.ProductVersion,
			ProductIdentifier:     options.ProductIdentifier,
			ProductCopyright:      options.ProductCopyright,
			ProductComments:       options.ProductComments,
			Publisher:             publisher,
			ProcessorArchitecture: "x64",
			ExecutableName:        options.ProjectName,
			ExecutablePath:        options.ProjectName,
			OutputPath:            fmt.Sprintf("%s.msix", options.ProjectName),
			CertificatePath:       "",
			FileAssociations:      []FileAssociation{},
			Protocols:             []ProtocolConfig{},
			Typescript:            templateData.UseTypescript,
			TemplateOptions:       templateData,
		}
		// If options.ProjectDir does not exist, create it
		if _, err := os.Stat(options.ProjectDir); os.IsNotExist(err) {
			err = os.Mkdir(options.ProjectDir, 0755)
			if err != nil {
				return nil, err
			}
		}
		if template.Native {
			if err := extractSharedViews(options.ProjectDir, data); err != nil {
				return nil, err
			}
		}
		err = gosod.New(template.FS).Extract(options.ProjectDir, data)
		if err != nil {
			return nil, err
		}

		if template.tempDir != "" {
			s.RMDIR(template.tempDir)
		}
	}
	// A native project is a Wake project however wails3 was started.
	if !features.WakeEnabled() && !template.Native {
		// Local templates generated under the experiment also need a legacy
		// entry point. Never replace a template author's existing Taskfile.
		hasTaskfile := false
		for _, name := range []string{"Taskfile.yml", "Taskfile.yaml", "Taskfile.dist.yml", "Taskfile.dist.yaml"} {
			_, err := os.Stat(filepath.Join(options.ProjectDir, name))
			if err == nil {
				hasTaskfile = true
				break
			}
			if !os.IsNotExist(err) {
				return nil, err
			}
		}
		if !hasTaskfile {
			legacy, err := fs.Sub(templates, "_legacy")
			if err != nil {
				return nil, err
			}
			if err := gosod.New(legacy).Extract(options.ProjectDir, templateData); err != nil {
				return nil, err
			}
		}
	}
	// A template written in Go has no views, and gets no folders for them.
	if views := filepath.Join(templateData.ProjectDir, "views"); template.Native && isDirectory(views) {
		if err := viewgen.EnsureFolders(views); err != nil {
			return nil, err
		}
		// A template with data objects names its database after the project's module,
		// which is only known now, so its generated files are written again.
		if isDirectory(filepath.Join(views, "data")) {
			if _, err := viewgen.Sync(views); err != nil {
				return nil, fmt.Errorf("generate the data objects: %w", err)
			}
		}
	}
	if options.TemplateName == blankViewsTemplate {
		if err := titleBlankWindow(templateData.ProjectDir, options.ProjectName); err != nil {
			return nil, err
		}
	}
	if template.Native && options.Look != "" {
		if err := applyLook(templateData.ProjectDir, options.Look); err != nil {
			return nil, err
		}
	}
	if !options.SkipGoModTidy {
		if template.Native {
			term.Info(StageModules)
		}
		err = goModTidy(templateData.ProjectDir)
		if err != nil {
			return nil, err
		}
	}

	// Change to project directory
	err = os.Chdir(templateData.ProjectDir)
	if err != nil {
		return nil, err
	}

	fmt.Println()
	fmt.Println(term.OkStyle.Render("✓") + " Project '" + options.ProjectName + "' created successfully.")

	return template, nil

}

func GenerateTemplate(options *BaseTemplate) error {
	if options.Name == "" {
		return fmt.Errorf("please provide a template name using the -name flag")
	}

	baseOutputDir, err := filepath.Abs(options.Dir)
	if err != nil {
		return err
	}
	outDir := filepath.Join(baseOutputDir, options.Name)

	if _, err := os.Stat(outDir); err == nil {
		return fmt.Errorf("directory '%s' already exists", outDir)
	} else if !os.IsNotExist(err) {
		return err
	}

	// Copy the common files (Go backend, module metadata, etc.) verbatim.
	// These files contain template variables like {{.ProjectName}} that must be
	// preserved so they are expanded when users later run `wails init -t <template>`.
	commonFS, err := fs.Sub(templates, "_common")
	if err != nil {
		return err
	}
	if err = os.CopyFS(outDir, commonFS); err != nil {
		return err
	}

	if !features.WakeEnabled() {
		legacy, err := fs.Sub(templates, "_legacy")
		if err != nil {
			return err
		}
		if err := os.CopyFS(outDir, legacy); err != nil {
			return err
		}
	}

	// Replace the placeholder frontend directory with the real frontend content.
	frontendDir := filepath.Join(outDir, "frontend")
	if err = os.RemoveAll(frontendDir); err != nil {
		return err
	}
	if options.Frontend != "" {
		if err = os.CopyFS(frontendDir, os.DirFS(options.Frontend)); err != nil {
			return fmt.Errorf("failed to copy frontend from '%s': %w", options.Frontend, err)
		}
	} else {
		baseFrontendFS, err := fs.Sub(templates, "base/frontend")
		if err != nil {
			return err
		}
		if err = os.CopyFS(frontendDir, baseFrontendFS); err != nil {
			return err
		}
	}

	// Copy NEXTSTEPS.md from the embedded base directory.
	nextstepsData, err := templates.ReadFile("base/NEXTSTEPS.md")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(outDir, "NEXTSTEPS.md"), nextstepsData, 0644); err != nil {
		return err
	}

	// Write template.yaml with the provided metadata.
	// wailsVersion is mandatory in the YAML format and set to 3.
	options.WailsVersion = 3
	optionsYAML, err := yaml.Marshal(&options)
	if err != nil {
		return err
	}
	const modeline = "# yaml-language-server: $schema=https://v3.wails.io/schemas/template.v3.json\n"
	if err = os.WriteFile(filepath.Join(outDir, "template.yaml"), append([]byte(modeline), optionsYAML...), 0644); err != nil {
		return err
	}

	fmt.Printf("Template '%s' generated in %s\n", options.Name, outDir)
	fmt.Printf("See NEXTSTEPS.md for guidance on customising and publishing your template.\n")
	return nil
}

// stripUnsafe removes all control characters from untrusted strings before
// printing them to the terminal, preventing ANSI injection and multiline spoofing.
func stripUnsafe(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || (r >= 0x7f && r <= 0x9f) {
			return -1
		}
		return r
	}, s)
}

func confirmRemote(template *Template) bool {
	pterm.Println(pterm.LightRed("\n⚠  THIRD-PARTY TEMPLATE WARNING ⚠"))
	pterm.Println()
	pterm.Println(pterm.LightYellow("You are about to create a project from a remote template:"))
	pterm.Printf("  Name:   %s\n", stripUnsafe(template.Name))
	pterm.Printf("  Author: %s\n", stripUnsafe(template.Author))
	if template.HelpURL != "" {
		pterm.Printf("  URL:    %s\n", stripUnsafe(template.HelpURL))
	}
	pterm.Println()
	pterm.Println(pterm.LightYellow("Remote templates are third-party code. The Wails project does not review,"))
	pterm.Println(pterm.LightYellow("endorse, or accept any responsibility for their contents."))
	pterm.Println(pterm.LightYellow("Only proceed if you trust the source of this template."))
	pterm.Println()

	result, _ := pterm.DefaultInteractiveConfirm.
		WithDefaultText("Do you accept responsibility for using this third-party template?").
		WithConfirmText("y").
		WithRejectText("n").
		Show()

	return result
}

// goModTidy runs go mod tidy in the given project directory
// It returns an error if the command fails
func goModTidy(projectDir string) error {
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = projectDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to run go mod tidy: %w\n%s", err, string(output))
	}
	return nil
}

// checkNativeOptions refuses what a FluidUI project cannot be made from, before
// anything is written. A wails3 built from a checkout makes projects that build against
// that checkout, so it has to be there; one installed from a release makes projects
// that require the release.
func checkNativeOptions(template *Template, options *flags.Init, localModulePath string) error {
	if !template.Native {
		if options.Look != "" {
			return errors.New("--look is for FluidUI templates")
		}
		return nil
	}
	// Asking for a FluidUI template by name is opting in; only the list waits to be asked.
	if features.FluidUIDisabled() {
		return fmt.Errorf("the %s template is part of FluidUI, which %s=0 turns off", options.TemplateName, features.FluidUIEnv)
	}
	if debug.LocalModulePath != "" {
		if err := CheckToolkit(debug.LocalModulePath); err != nil {
			return err
		}
	}
	if options.Look != "" && !slices.Contains(Looks, options.Look) {
		return fmt.Errorf("unknown look %q: use one of %s", options.Look, strings.Join(Looks, ", "))
	}
	return nil
}

// extractSharedViews writes the files every native project has. A template is
// extracted over them, so it can replace any of them.
func extractSharedViews(directory string, data any) error {
	shared, err := fs.Sub(templates, "_views")
	if err != nil {
		return err
	}
	return gosod.New(shared).Extract(directory, data)
}

// blankViewsTemplate is the template whose window is the application, so that it
// takes the project's name. Its view stays a plain file, as the Start screen shows it.
const blankViewsTemplate = "views-blank"

// titleBlankWindow names a new project's window after the project.
func titleBlankWindow(projectDir, name string) error {
	path := filepath.Join(projectDir, "views", "home.view.json")
	source, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	title, err := json.Marshal(name)
	if err != nil {
		return err
	}
	return os.WriteFile(path, bytes.Replace(source, []byte(`"title": "Home"`), append([]byte(`"title": `), title...), 1), 0o644)
}

var themeFamily = regexp.MustCompile(`"family"\s*:\s*"[^"]*"`)

// applyLook points a new project's views at a built-in look. It edits the text,
// because a view keeps the order and layout its author gave it.
func applyLook(projectDir, look string) error {
	views, err := filepath.Glob(filepath.Join(projectDir, "views", "*.view.json"))
	if err != nil {
		return err
	}
	for _, view := range views {
		source, err := os.ReadFile(view)
		if err != nil {
			return err
		}
		updated := themeFamily.ReplaceAll(source, fmt.Appendf(nil, `"family": %q`, look))
		if err := os.WriteFile(view, updated, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// extractInternalTemplate overlays the shared files for its kind of template.
func extractInternalTemplate(template *Template, name string, data TemplateOptions) error {
	if template.Native {
		if err := extractSharedViews(data.ProjectDir, data); err != nil {
			return err
		}
	} else {
		common, err := fs.Sub(templates, "_common")
		if err != nil {
			return err
		}
		if err = gosod.New(common).Extract(data.ProjectDir, data); err != nil {
			return err
		}
	}
	files, err := fs.Sub(template.FS, name)
	if err != nil {
		return err
	}
	return gosod.New(projectFiles{files}).Extract(data.ProjectDir, data)
}

// projectFiles is a built-in template's files as a project gets them. A plain _test.go
// file is the repository's test of the template, which builds and tests the template's
// Go like any other package, so a project does not get it. A test the project should
// have is a _test.go.tmpl.
type projectFiles struct{ fs.FS }

func repositoryTest(name string) bool { return strings.HasSuffix(name, "_test.go") }

func (p projectFiles) Open(name string) (fs.File, error) {
	if repositoryTest(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return p.FS.Open(name)
}

func (p projectFiles) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(p.FS, name)
	return slices.DeleteFunc(entries, func(e fs.DirEntry) bool { return repositoryTest(e.Name()) }), err
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// resolvedPath follows symlinks where it can. go reads a relative replace from the
// real folder, so a path measured through a symlink (/tmp on macOS) would be wrong.
func resolvedPath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}

// resolvedProjectDir is resolvedPath for a folder that does not exist yet.
func resolvedProjectDir(path string) string {
	return filepath.Join(resolvedPath(filepath.Dir(path)), filepath.Base(path))
}
