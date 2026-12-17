// Package setupbuild makes a Windows installer with Go alone, on any system: the
// installer in internal/winsetup, built for the target, with the application's files
// and what it needs to know put into the program's resources. It stands in for NSIS's
// compiler where the stock installer script would be compiled; a project that changed
// that script, or asks for what only NSIS does, keeps NSIS (see NeedsNSIS).
package setupbuild

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
	"github.com/wailsapp/wails/v3/internal/winsetup"
)

// ErrNoGoInstaller is a toolkit older than the Go installer, which has no source for
// it: such a project's installer is NSIS's, as it was.
var ErrNoGoInstaller = errors.New("the project's toolkit has no Go installer")

// Module is the toolkit's module, which carries the installer's source.
const Module = "github.com/wailsapp/wails/v3"

const program = "./internal/winsetup/cmd/setup"

// File is one file to install: its name in the install folder and where it is now.
type File struct {
	Name, Path string
}

// Options say what to install, and how.
type Options struct {
	// Output is the installer to write.
	Output string
	// Config is what the installer is told: names, scope, folders, shortcuts and
	// associations. Its License is set here from License.
	Config winsetup.Config
	// Primary is the application; Files are installed beside it.
	Primary File
	Files   []File
	// License is a .txt or .rtf file to accept before installing, if any.
	License string
	// WebView2Bootstrapper is run when the WebView2 runtime is missing, if given.
	WebView2Bootstrapper string
	// Icon is the .ico the installer and uninstaller show.
	Icon string
	// Version is the numeric file version, and Copyright the legal line.
	Version   [4]uint16
	Copyright string
	// Toolkit is the toolkit module's folder. Empty asks Go, in Project, where the
	// project's toolkit is.
	Toolkit, Project string
	// Environment is the Go environment to build in, such as the project's.
	Environment []string
	// Prepare, if set, is given the finished installer before it is published: to
	// sign it, say.
	Prepare func(context.Context, string) error
}

// Create builds the installer. The output appears only once it is complete.
func Create(ctx context.Context, o Options) error {
	config := o.Config
	config.Uninstaller = false
	if o.License != "" {
		extension := strings.ToLower(filepath.Ext(o.License))
		if extension != ".txt" && extension != ".rtf" {
			return fmt.Errorf("an installer's licence must be a .txt or .rtf file, got %q", o.License)
		}
		config.License = ".license" + extension
	}
	config.WebView2 = o.WebView2Bootstrapper != ""
	if err := config.Validate(); err != nil {
		return err
	}
	if o.Primary.Name != config.Executable {
		return fmt.Errorf("the application is %q but the installer was told %q", o.Primary.Name, config.Executable)
	}
	for _, f := range append([]File{o.Primary}, o.Files...) {
		if _, ok := winsetup.PayloadTarget(`C:\x`, f.Name); !ok || strings.EqualFold(f.Name, winsetup.UninstallerName) {
			return fmt.Errorf("invalid installer file name %q", f.Name)
		}
	}
	output, err := filepath.Abs(o.Output)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(output), ".wake-setup-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)

	stub := filepath.Join(stage, "setup.exe")
	if err := buildProgram(ctx, o, config.Arch, stub); err != nil {
		return err
	}
	program, err := os.ReadFile(stub)
	if err != nil {
		return err
	}
	base, err := resources(o, config)
	if err != nil {
		return err
	}

	uninstallerConfig := config
	uninstallerConfig.Uninstaller = true
	uninstaller, err := patch(program, base(uninstallerConfig.ProductName+" Uninstaller", "uninstall.exe"), uninstallerConfig, nil)
	if err != nil {
		return fmt.Errorf("make the uninstaller: %w", err)
	}
	payload, err := pack(o, config, uninstaller)
	if err != nil {
		return err
	}
	installer, err := patch(program, base(config.ProductName+" Installer", filepath.Base(output)), config, payload)
	if err != nil {
		return fmt.Errorf("make the installer: %w", err)
	}
	staged := filepath.Join(stage, "installer.exe")
	if err := os.WriteFile(staged, installer, 0o755); err != nil {
		return err
	}
	if o.Prepare != nil {
		if err := o.Prepare(ctx, staged); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(staged, output)
}

// buildProgram builds the installer program for the target from the toolkit's source,
// in the toolkit's own module, so nothing in the project changes.
func buildProgram(ctx context.Context, o Options, arch, output string) error {
	toolkit := o.Toolkit
	if toolkit == "" {
		var err error
		if toolkit, err = ToolkitDirectory(ctx, o.Project, o.Environment); err != nil {
			return err
		}
	}
	command := exec.CommandContext(ctx, "go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w -H=windowsgui", "-o", output, program)
	command.Dir = toolkit
	command.Env = buildEnvironment(o.Environment, arch)
	if detail, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("build the installer program: %s: %w", strings.TrimSpace(string(detail)), err)
	}
	return nil
}

// buildEnvironment is the environment's, for Windows on arch, with Go alone and the
// toolkit's module on its own: no workspace or project module comes into it.
func buildEnvironment(environment []string, arch string) []string {
	if environment == nil {
		environment = os.Environ()
	}
	var kept []string
	for _, value := range environment {
		name, _, _ := strings.Cut(value, "=")
		switch strings.ToUpper(name) {
		case "GOOS", "GOARCH", "CGO_ENABLED", "GOWORK", "GOFLAGS", "CC", "CXX":
			continue
		}
		kept = append(kept, value)
	}
	return append(kept, "GOOS=windows", "GOARCH="+arch, "CGO_ENABLED=0", "GOWORK=off", "GOFLAGS=-mod=readonly")
}

// ToolkitDirectory is where the project's toolkit module is: its replacement on disk,
// or its copy in the module cache.
func ToolkitDirectory(ctx context.Context, project string, environment []string) (string, error) {
	command := exec.CommandContext(ctx, "go", "list", "-m", "-f", "{{.Dir}}", Module)
	command.Dir = project
	command.Env = environment
	out, err := command.Output()
	directory := strings.TrimSpace(string(out))
	if err != nil || directory == "" {
		return "", fmt.Errorf("find the project's %s: %w", Module, err)
	}
	if _, err := os.Stat(filepath.Join(directory, filepath.FromSlash(program), "main.go")); err != nil {
		return "", fmt.Errorf("%w: %s", ErrNoGoInstaller, directory)
	}
	return directory, nil
}

// resources are what the installer and uninstaller share: the icon, a manifest asking
// for the rights the scope needs, and version information.
func resources(o Options, config winsetup.Config) (func(description, filename string) *winres.ResourceSet, error) {
	var icon *winres.Icon
	if o.Icon != "" {
		file, err := os.Open(o.Icon)
		if err != nil {
			return nil, err
		}
		icon, err = winres.LoadICO(file)
		file.Close()
		if err != nil {
			return nil, fmt.Errorf("installer icon %s: %w", o.Icon, err)
		}
	}
	level := winres.AsInvoker
	if config.Machine() {
		level = winres.RequireAdministrator
	}
	numeric := fmt.Sprintf("%d.%d.%d.%d", o.Version[0], o.Version[1], o.Version[2], o.Version[3])
	return func(description, filename string) *winres.ResourceSet {
		rs := &winres.ResourceSet{}
		if icon != nil {
			_ = rs.SetIcon(winres.ID(1), icon) // the wizard's main icon is group 1
		}
		rs.SetManifest(winres.AppManifest{ExecutionLevel: level, DPIAwareness: winres.DPIPerMonitorV2, UseCommonControlsV6: true, Compatibility: winres.Win10AndAbove})
		var info version.Info
		info.SetFileVersion(numeric)
		info.SetProductVersion(config.Version)
		for key, value := range map[string]string{version.CompanyName: config.CompanyName, version.FileDescription: description, version.ProductName: config.ProductName, version.LegalCopyright: o.Copyright, version.OriginalFilename: filename, version.ProductVersion: config.Version, version.FileVersion: config.Version} {
			if value != "" {
				_ = info.Set(version.LangDefault, key, value)
			}
		}
		rs.SetVersionInfo(info)
		return rs
	}, nil
}

// patch writes the program with rs, the configuration and the payload as resources.
func patch(program []byte, rs *winres.ResourceSet, config winsetup.Config, payload []byte) ([]byte, error) {
	data, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	if err := rs.Set(winres.RT_RCDATA, winres.Name(winsetup.ResourceConfig), 0, data); err != nil {
		return nil, err
	}
	if payload != nil {
		if err := rs.Set(winres.RT_RCDATA, winres.Name(winsetup.ResourcePayload), 0, payload); err != nil {
			return nil, err
		}
	}
	var out bytes.Buffer
	if err := rs.WriteToEXE(&out, bytes.NewReader(program)); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// pack zips what is installed, with the uninstaller, the licence and the WebView2
// bootstrapper under the names winsetup looks for them by.
func pack(o Options, config winsetup.Config, uninstaller []byte) ([]byte, error) {
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	archive.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(w, flate.BestCompression)
	})
	seen := map[string]bool{}
	add := func(name string, open func() (io.ReadCloser, error)) error {
		if seen[strings.ToLower(name)] {
			return fmt.Errorf("two files would be %s", name)
		}
		seen[strings.ToLower(name)] = true
		reader, err := open()
		if err != nil {
			return err
		}
		defer reader.Close()
		writer, err := archive.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate})
		if err != nil {
			return err
		}
		_, err = io.Copy(writer, reader)
		return err
	}
	file := func(path string) func() (io.ReadCloser, error) {
		return func() (io.ReadCloser, error) { return os.Open(path) }
	}
	files := append([]File{o.Primary}, o.Files...)
	for _, f := range files {
		if err := add(f.Name, file(f.Path)); err != nil {
			return nil, err
		}
	}
	if err := add(winsetup.UninstallerName, func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(uninstaller)), nil }); err != nil {
		return nil, err
	}
	if o.License != "" {
		if err := add(config.License, file(o.License)); err != nil {
			return nil, err
		}
	}
	if o.WebView2Bootstrapper != "" {
		if err := add(winsetup.WebView2Entry, file(o.WebView2Bootstrapper)); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
