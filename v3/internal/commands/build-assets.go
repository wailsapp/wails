package commands

import (
	"embed"

	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/buildmeta"
	"github.com/wailsapp/wails/v3/internal/gosod"
	"gopkg.in/yaml.v3"
	"howett.net/plist"
)

//go:embed build_assets
var buildAssets embed.FS

//go:embed updatable_build_assets
var updatableBuildAssets embed.FS

// webBuildAssets holds the files of build_assets as a web project has always had them,
// where a native project's differ and cannot be written as a template: the mobile
// projects' sources and the platform Taskfiles. They are laid over a web project's.
//
//go:embed all:_build_assets_web
var webBuildAssets embed.FS

// nativeOnlyBuildAssets are files of build_assets that only a native project has.
var nativeOnlyBuildAssets = []string{"android/app/src/main/java/com/wails/app/WailsGPUView.java"}

// useWebBuildAssets puts back what a web project's build assets have always been.
func useWebBuildAssets(dir string) error {
	for _, name := range nativeOnlyBuildAssets {
		if err := os.Remove(filepath.Join(dir, filepath.FromSlash(name))); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return fs.WalkDir(webBuildAssets, "_build_assets_web", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := webBuildAssets.ReadFile(path)
		if err != nil {
			return err
		}
		target := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(path, "_build_assets_web/")))
		return os.WriteFile(target, data, 0o644)
	})
}

// defaultProductName is the placeholder that the product name flags default to.
const defaultProductName = "My Product"

// ProtocolConfig defines the structure for a custom protocol in wails.json/wails.yaml
type ProtocolConfig struct {
	Scheme      string `yaml:"scheme"                json:"scheme"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
	// Future platform-specific fields can be added here if needed by templates.
	// E.g., for macOS: CFBundleURLName string `yaml:"cfBundleURLName,omitempty" json:"cfBundleURLName,omitempty"`
}

// BuildAssetsOptions defines the options for generating build assets.
type BuildAssetsOptions struct {
	Native                bool   `description:"Generate Go-only development configuration for a native toolkit app"`
	Dir                   string `description:"The directory to generate the files into"            default:"."`
	Name                  string `description:"The name of the project"`
	BinaryName            string `description:"The name of the binary"`
	ProductName           string `description:"The name of the product" default:"My Product"`
	ProductDescription    string `description:"The description of the product" default:"My Product Description"`
	ProductVersion        string `description:"The version of the product" default:"0.1.0"`
	ProductCompany        string `description:"The company of the product" default:"My Company"`
	ProductCopyright      string `description:"The copyright notice" default:"\u00a9 now, My Company"`
	ProductComments       string `description:"Comments to add to the generated files" default:"This is a comment"`
	ProductIdentifier     string `description:"The product identifier, e.g com.mycompany.myproduct"`
	Maintainer            string `description:"Who a Linux package names as its maintainer, as Name <email>"`
	CFBundleIconName      string `description:"The macOS icon name (for Assets.car icon bundles)"`
	MinIOSVersion         string `description:"Minimum iOS version for the generated Info.plist" default:"15.0"`
	Publisher             string `description:"Publisher name for MSIX package (e.g., CN=CompanyName)"`
	ProcessorArchitecture string `description:"Processor architecture for MSIX package" default:"x64"`
	ExecutablePath        string `description:"Path to executable for MSIX package"`
	ExecutableName        string `description:"Name of executable for MSIX package"`
	OutputPath            string `description:"Output path for MSIX package"`
	CertificatePath       string `description:"Certificate path for MSIX package"`
	Silent                bool   `description:"Suppress output to console"`
	Typescript            bool   `description:"Use typescript" default:"false"`
	UseInterfaces         bool   `description:"Generate TypeScript interfaces instead of classes"`
}

type TemplateEnrichment struct {
	Cls string `description:"A helper for using close template tags safely }}" default:"}}"`
	Opn string `description:"A helper for using open template tags safely {{" default:"{{"`
	// LinuxHicolorIcons indicates that the project's preserved common Taskfile
	// generates the complete Linux hicolor icon set used by the nfpm template.
	LinuxHicolorIcons bool `yaml:"-"`
	// BackgroundModes feeds the iOS Info.plist template's UIBackgroundModes block.
	// It's populated by the iOS Xcode generator from ios.backgroundModes in
	// build/config.yml; the generic build-assets path leaves it empty (like
	// MinIOSVersion there, it doesn't read the ios: section), so no
	// UIBackgroundModes key is emitted unless configured.
	BackgroundModes []string `yaml:"-"`
}

// BuildConfig defines the configuration for generating build assets.
type BuildConfig struct {
	BuildAssetsOptions
	TemplateEnrichment
	FileAssociations []FileAssociation `yaml:"fileAssociations"`
	Protocols        []ProtocolConfig  `yaml:"protocols,omitempty"`
}

// UpdateBuildAssetsOptions defines the options for updating build assets.
type UpdateBuildAssetsOptions struct {
	Dir                string `description:"The directory to generate the files into"            default:"build"`
	Name               string `description:"The name of the project"`
	BinaryName         string `description:"The name of the binary"`
	ProductName        string `description:"The name of the product"                             default:"My Product"`
	ProductDescription string `description:"The description of the product"                      default:"My Product Description"`
	ProductVersion     string `description:"The version of the product"                          default:"0.1.0"`
	ProductCompany     string `description:"The company of the product"                          default:"My Company"`
	ProductCopyright   string `description:"The copyright notice"                                default:"© now, My Company"`
	ProductComments    string `description:"Comments to add to the generated files"              default:"This is a comment"`
	ProductIdentifier  string `description:"The product identifier, e.g com.mycompany.myproduct"`
	Maintainer         string `description:"Who a Linux package names as its maintainer, as Name <email>"`
	CFBundleIconName   string `description:"The macOS icon name (for Assets.car icon bundles)"`
	MinIOSVersion      string `description:"Minimum iOS version for the generated Info.plist"     default:"15.0"`
	Config             string `description:"The path to the config file"`
	Only               string `description:"Update one platform's assets and leave the others alone: darwin, ios, linux or windows"`
	Silent             bool   `description:"Suppress output to console"`
}

// GenerateBuildAssets generates the build assets for the project.
func GenerateBuildAssets(options *BuildAssetsOptions) error {
	DisableFooter = true

	var err error
	options.Dir, err = filepath.Abs(options.Dir)
	if err != nil {
		return err
	}

	// If directory doesn't exist, create it
	if _, err := os.Stat(options.Dir); os.IsNotExist(err) {
		err = os.MkdirAll(options.Dir, 0755)
		if err != nil {
			return err
		}
	}

	var config BuildConfig
	config.Cls = "}}"
	config.Opn = "{{"
	config.LinuxHicolorIcons = true

	if options.ProductComments == "" {
		options.ProductComments = fmt.Sprintf("(c) %d %s", time.Now().Year(), options.ProductCompany)
	}

	if options.ProductIdentifier == "" {
		options.ProductIdentifier = "com.wails." + normaliseName(options.Name)
	}

	if options.BinaryName == "" {
		options.BinaryName = normaliseName(options.Name)
		if runtime.GOOS == "windows" {
			options.BinaryName += ".exe"
		}
	}

	if options.Publisher == "" {
		options.Publisher = fmt.Sprintf("CN=%s", options.ProductCompany)
	}

	if options.ProcessorArchitecture == "" {
		options.ProcessorArchitecture = archToMSIX(runtime.GOARCH)
	}

	if options.ExecutableName == "" {
		options.ExecutableName = options.BinaryName
	}

	if options.ExecutablePath == "" {
		options.ExecutablePath = options.BinaryName
	}

	if options.OutputPath == "" {
		options.OutputPath = fmt.Sprintf("%s.msix", normaliseName(options.Name))
	}

	// CertificatePath is optional, no default needed

	config.BuildAssetsOptions = *options

	tfs, err := fs.Sub(buildAssets, "build_assets")
	if err != nil {
		return err
	}

	if !options.Silent {
		println("Generating build assets in " + options.Dir)
	}
	err = gosod.New(tfs).Extract(options.Dir, config)
	if err != nil {
		return err
	}
	if !options.Native {
		if err := useWebBuildAssets(options.Dir); err != nil {
			return err
		}
	}
	// A native project's icon is build/appicon.png on every platform. These two are the
	// Wails logo, and macOS would use them whatever that picture was. A project that wants
	// a Mac icon of its own from Icon Composer adds build/appicon.icon, which then wins.
	if options.Native {
		if err := os.RemoveAll(filepath.Join(config.Dir, "appicon.icon")); err != nil {
			return err
		}
		if err := os.Remove(filepath.Join(config.Dir, "darwin", "Assets.car")); err != nil && !os.IsNotExist(err) {
			return err
		}
	}

	// Check if Assets.car exists - if so, set CFBundleIconName if not already set
	// This must happen BEFORE the updatable_build_assets extraction so CFBundleIconName is available in Info.plist templates
	assetsCarPath := filepath.Join(config.Dir, "darwin", "Assets.car")
	if _, err := os.Stat(assetsCarPath); err == nil {
		if config.CFBundleIconName == "" {
			config.CFBundleIconName = "appicon"
			options.CFBundleIconName = "appicon"
		}
	}
	// Update config with the potentially modified options
	config.BuildAssetsOptions = *options

	tfs, err = fs.Sub(updatableBuildAssets, "updatable_build_assets")
	if err != nil {
		return err
	}

	err = gosod.New(tfs).Extract(options.Dir, config)
	if err != nil {
		return err
	}

	return nil
}

// FileAssociation defines the structure for a file association.
type FileAssociation struct {
	Ext         string `yaml:"ext"`
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	IconName    string `yaml:"iconName"`
	Role        string `yaml:"role"`
	MimeType    string `yaml:"mimeType"`
}

// UpdateConfig defines the configuration for updating build assets.
type UpdateConfig struct {
	TemplateEnrichment
	UpdateBuildAssetsOptions
	// Native is read from the project's config: a native project's assets differ.
	Native           bool
	FileAssociations []FileAssociation `yaml:"fileAssociations"`
	Protocols        []ProtocolConfig  `yaml:"protocols,omitempty"`
}

// WailsConfig defines the structure for a Wails configuration.
type WailsConfig struct {
	Native bool `yaml:"native,omitempty"`
	Info   struct {
		CompanyName       string `yaml:"companyName"`
		ProductName       string `yaml:"productName"`
		ProductIdentifier string `yaml:"productIdentifier"`
		Description       string `yaml:"description"`
		Copyright         string `yaml:"copyright"`
		Comments          string `yaml:"comments"`
		Version           string `yaml:"version"`
		Maintainer        string `yaml:"maintainer,omitempty"`
		CFBundleIconName  string `yaml:"cfBundleIconName,omitempty"`
	} `yaml:"info"`
	FileAssociations []FileAssociation `yaml:"fileAssociations,omitempty"`
	Protocols        []ProtocolConfig  `yaml:"protocols,omitempty"`
}

// UpdateBuildAssets updates the build assets for the project.
func UpdateBuildAssets(options *UpdateBuildAssetsOptions) error {
	DisableFooter = true

	var err error
	options.Dir, err = filepath.Abs(options.Dir)
	if err != nil {
		return err
	}

	var config UpdateConfig
	if options.Config != "" {
		var wailsConfig WailsConfig
		bytes, err := os.ReadFile(options.Config)
		if err != nil {
			return err
		}
		err = yaml.Unmarshal(bytes, &wailsConfig)
		if err != nil {
			return err
		}

		if options.ProductCompany == "My Company" && wailsConfig.Info.CompanyName != "" {
			options.ProductCompany = wailsConfig.Info.CompanyName
		}
		if options.ProductName == defaultProductName && wailsConfig.Info.ProductName != "" {
			options.ProductName = wailsConfig.Info.ProductName
		}
		if options.ProductIdentifier == "" {
			options.ProductIdentifier = wailsConfig.Info.ProductIdentifier
		}
		if options.ProductDescription == "My Product Description" && wailsConfig.Info.Description != "" {
			options.ProductDescription = wailsConfig.Info.Description
		}
		if options.ProductCopyright == "© now, My Company" && wailsConfig.Info.Copyright != "" {
			options.ProductCopyright = wailsConfig.Info.Copyright
		}
		if options.ProductComments == "This is a comment" && wailsConfig.Info.Comments != "" {
			options.ProductComments = wailsConfig.Info.Comments
		}
		if options.ProductVersion == "0.1.0" && wailsConfig.Info.Version != "" {
			options.ProductVersion = wailsConfig.Info.Version
		}
		if options.CFBundleIconName == "" && wailsConfig.Info.CFBundleIconName != "" {
			options.CFBundleIconName = wailsConfig.Info.CFBundleIconName
		}
		if options.Maintainer == "" {
			options.Maintainer = wailsConfig.Info.Maintainer
		}
		config.FileAssociations = wailsConfig.FileAssociations
		config.Protocols = wailsConfig.Protocols
		config.Native = wailsConfig.Native
	}

	config.UpdateBuildAssetsOptions = *options

	config.Cls = "}}"
	config.Opn = "{{"
	config.LinuxHicolorIcons = taskfileSupportsLinuxHicolorIcons(options.Dir)

	// If directory doesn't exist, create it
	if _, err := os.Stat(options.Dir); os.IsNotExist(err) {
		err = os.MkdirAll(options.Dir, 0755)
		if err != nil {
			return err
		}
	}

	// Check if Assets.car exists - if so, set CFBundleIconName if not already set
	assetsCarPath := filepath.Join(config.Dir, "darwin", "Assets.car")
	if _, err := os.Stat(assetsCarPath); err == nil {
		if config.CFBundleIconName == "" {
			config.CFBundleIconName = "appicon"
			options.CFBundleIconName = "appicon"
		}
	}

	// Update config with the potentially modified options
	config.UpdateBuildAssetsOptions = *options

	tfs, err := fs.Sub(updatableBuildAssets, "updatable_build_assets")
	if err != nil {
		return err
	}

	target := options.Dir
	if options.Only != "" {
		if _, err := fs.Stat(tfs, options.Only); err != nil {
			return fmt.Errorf("-only %q: use darwin, ios, linux or windows", options.Only)
		}
		if tfs, err = fs.Sub(tfs, options.Only); err != nil {
			return err
		}
		target = filepath.Join(options.Dir, options.Only)
		if err := os.MkdirAll(target, 0o755); err != nil {
			return err
		}
	}

	// Backup existing plist files before extraction
	backups, err := backupPlistFiles(target)
	if err != nil {
		return err
	}

	// Extract new assets (overwrites existing files)
	err = gosod.New(tfs).Extract(target, config)
	if err != nil {
		return err
	}

	// Merge backed-up content into newly extracted plists
	err = mergeBackupPlists(backups)
	if err != nil {
		return err
	}

	// Clean up backup files
	cleanupBackups(backups)

	if !options.Silent {
		println("Successfully updated build assets in " + options.Dir)
	}

	return nil
}

func taskfileSupportsLinuxHicolorIcons(buildDir string) bool {
	data, err := os.ReadFile(filepath.Join(buildDir, "Taskfile.yml"))
	if err != nil {
		return false
	}
	var taskfile struct {
		Tasks map[string]struct {
			Cmds      []string `yaml:"cmds"`
			Generates []string `yaml:"generates"`
		} `yaml:"tasks"`
	}
	if err := yaml.Unmarshal(data, &taskfile); err != nil {
		return false
	}
	task, ok := taskfile.Tasks["generate:icons"]
	if !ok {
		return false
	}
	content := strings.Join(task.Cmds, "\n")
	if !strings.Contains(content, "-linuxoutputdir linux/icons") {
		return false
	}
	if strings.Contains(content, "-linuxsizes") && !strings.Contains(content, "-linuxsizes "+defaultLinuxIconSizes) {
		return false
	}
	for _, size := range strings.Split(defaultLinuxIconSizes, ",") {
		expected := "linux/icons/" + size + "x" + size + ".png"
		found := false
		for _, generated := range task.Generates {
			if generated == expected {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func normaliseName(name string) string {
	return strings.ToLower(strings.ReplaceAll(name, " ", "-"))
}

func archToMSIX(goarch string) string {
	switch goarch {
	case "amd64":
		return "x64"
	case "386":
		return "x86"
	default:
		return goarch
	}
}

// mergeMaps recursively merges src into dst.
// For nested maps, it merges recursively. For other types, src overwrites dst.
func mergeMaps(dst, src map[string]any) {
	for key, srcValue := range src {
		if dstValue, exists := dst[key]; exists {
			// If both are maps, merge recursively
			srcMap, srcIsMap := srcValue.(map[string]any)
			dstMap, dstIsMap := dstValue.(map[string]any)
			if srcIsMap && dstIsMap {
				mergeMaps(dstMap, srcMap)
				continue
			}
		}
		// Otherwise, src overwrites dst
		dst[key] = srcValue
	}
}

// plistBackup holds the original path and backup path for a plist file
type plistBackup struct {
	originalPath string
	backupPath   string
}

// backupPlistFiles finds all .plist files in dir and renames them to .plist.bak
func backupPlistFiles(dir string) ([]plistBackup, error) {
	var backups []plistBackup

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".plist") {
			return nil
		}

		backupPath := path + ".bak"
		if err := os.Rename(path, backupPath); err != nil {
			return fmt.Errorf("failed to backup plist %s: %w", path, err)
		}
		backups = append(backups, plistBackup{originalPath: path, backupPath: backupPath})
		return nil
	})

	return backups, err
}

// mergeBackupPlists merges the backed-up plist content into the newly extracted plists
func mergeBackupPlists(backups []plistBackup) error {
	for _, backup := range backups {
		// Read the backup (original user content)
		backupContent, err := os.ReadFile(backup.backupPath)
		if err != nil {
			return fmt.Errorf("failed to read backup %s: %w", backup.backupPath, err)
		}

		var backupDict map[string]any
		if _, err := plist.Unmarshal(backupContent, &backupDict); err != nil {
			return fmt.Errorf("failed to parse backup plist %s: %w", backup.backupPath, err)
		}

		// Remove any string values that contain Go template syntax. Older
		// project templates stored template directives directly in the plist
		// file; the XML parser treats block-level directives as text nodes
		// (dropping them) but captures inner <string>{{.Ext}}</string> literals
		// as real values, which would otherwise appear as garbage in the output.
		backupDict = sanitizePlistDict(backupDict)

		// Read the newly extracted plist
		newContent, err := os.ReadFile(backup.originalPath)
		if err != nil {
			// New file might not exist if template didn't generate one for this path
			continue
		}

		var newDict map[string]any
		if _, err := plist.Unmarshal(newContent, &newDict); err != nil {
			return fmt.Errorf("failed to parse new plist %s: %w", backup.originalPath, err)
		}

		// Merge: start with backup (user's content), apply new values on top
		mergeMaps(backupDict, newDict)

		// In a native project, with nothing to change the file keeps its bytes, or running this rewrites
		// every plist in a project just by formatting them differently.
		var original map[string]any
		if _, err := plist.Unmarshal(backupContent, &original); err == nil && nativeProject(defaultProjectConfig) && reflect.DeepEqual(original, backupDict) {
			if err := os.WriteFile(backup.originalPath, backupContent, 0o644); err != nil {
				return fmt.Errorf("failed to restore plist %s: %w", backup.originalPath, err)
			}
			continue
		}

		// Write merged result
		file, err := os.Create(backup.originalPath)
		if err != nil {
			return fmt.Errorf("failed to create merged plist %s: %w", backup.originalPath, err)
		}

		encoder := plist.NewEncoder(file)
		encoder.Indent("\t")
		if err := encoder.Encode(backupDict); err != nil {
			file.Close()
			return fmt.Errorf("failed to encode merged plist %s: %w", backup.originalPath, err)
		}
		file.Close()
	}
	return nil
}

// cleanupBackups removes the backup files after successful merge
func cleanupBackups(backups []plistBackup) {
	for _, backup := range backups {
		os.Remove(backup.backupPath)
	}
}

// sanitizePlistDict recursively removes any plist entries whose string values
// contain Go template syntax (e.g. "{{.Ext}}"). Older wails projects stored
// the darwin Info.plist as a raw Go template; when that file is parsed as a
// plain plist the block-level directives ({{if}}, {{range}}, {{end}}) are
// silently dropped as XML text nodes, but inner field references inside
// <string> elements survive as literal garbage values. Sanitizing before the
// merge prevents those stubs from polluting the updated plist.
func sanitizePlistDict(d map[string]any) map[string]any {
	result := make(map[string]any, len(d))
	for k, v := range d {
		if sanitized, keep := sanitizePlistValue(v); keep {
			result[k] = sanitized
		}
	}
	return result
}

// sanitizePlistValue recursively sanitizes a single plist value.
// Returns the sanitized value and a boolean indicating whether the value
// should be kept (true) or dropped (false). Values containing Go template
// syntax are dropped; other types are passed through unchanged.
// Originally empty containers (empty maps and arrays) are preserved,
// while containers that become empty due to template removal are dropped.
func sanitizePlistValue(v any) (any, bool) {
	switch val := v.(type) {
	case string:
		if strings.Contains(val, "{{") {
			return nil, false
		}
		return val, true
	case map[string]any:
		if len(val) == 0 {
			return val, true
		}
		sanitized := sanitizePlistDict(val)
		return sanitized, len(sanitized) > 0
	case []any:
		if len(val) == 0 {
			return val, true
		}
		var result []any
		for _, item := range val {
			if sanitized, keep := sanitizePlistValue(item); keep {
				result = append(result, sanitized)
			}
		}
		return result, len(result) > 0
	default:
		return v, true
	}
}

// WindowsVersion is the numeric MSIX identity; display metadata retains semver.
func (config BuildConfig) WindowsVersion() string {
	return windowsIdentityVersion(config.ProductVersion)
}
func (config UpdateConfig) WindowsVersion() string {
	return windowsIdentityVersion(config.ProductVersion)
}
func windowsIdentityVersion(value string) string {
	if info, err := buildmeta.Parse(value); err == nil {
		return info.Core + ".0"
	}
	return value
}
