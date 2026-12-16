package commands

import (
	_ "embed"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/term"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/pterm/pterm"
	"github.com/wailsapp/wails/v3/internal/appimage"
	"github.com/wailsapp/wails/v3/internal/s"
)

//go:embed linuxdeploy-plugin-gtk.sh
var gtkPlugin []byte

func log(p *pterm.ProgressbarPrinter, message string) {
	p.UpdateTitle(message)
	term.Infof(message)
	p.Increment()
}

type GenerateAppImageOptions struct {
	Binary      string `description:"The binary to package including path"`
	Icon        string `description:"Path to the icon"`
	DesktopFile string `description:"Path to the desktop file"`
	OutputDir   string `description:"Path to the output directory" default:"."`
	BuildDir    string `description:"Path to the build directory"`
}

func GenerateAppImage(options *GenerateAppImageOptions) error {
	DisableFooter = true

	defer func() {
		_ = pterm.DefaultSpinner.Stop()
	}()

	if options.Binary == "" {
		return fmt.Errorf("binary not provided")
	}
	if options.Icon == "" {
		return fmt.Errorf("icon path not provided")
	}
	if options.DesktopFile == "" {
		return fmt.Errorf("desktop file path not provided")
	}
	if options.BuildDir == "" {
		// Create temp directory
		var err error
		options.BuildDir, err = os.MkdirTemp("", "wails-appimage-*")
		if err != nil {
			return err
		}
	}
	// Resolve every input path to absolute form up-front. The bundler does
	// `s.CD` into the build directory partway through, so anything left as
	// a relative path would be interpreted relative to the wrong CWD by
	// downstream goroutines and shell-outs (e.g. `ldd <binary>`).
	for _, p := range []*string{&options.OutputDir, &options.BuildDir, &options.Binary, &options.Icon, &options.DesktopFile} {
		abs, err := filepath.Abs(*p)
		if err != nil {
			return err
		}
		*p = abs
	}

	term.Header("AppImage Generator")

	return generateAppImage(options)
}

func generateAppImage(options *GenerateAppImageOptions) error {
	numberOfSteps := 5
	p, _ := pterm.DefaultProgressbar.WithTotal(numberOfSteps).WithTitle("Generating AppImage").Start()

	// Get the last path of the binary and normalise the name
	name := normaliseName(filepath.Base(options.Binary))

	// Architecture-specific variables using a map
	archDetails := map[string]string{
		"arm64":  "aarch64",
		"amd64":  "x86_64",
		"x86_64": "x86_64",
	}

	arch, exists := archDetails[runtime.GOARCH]
	if !exists {
		return fmt.Errorf("unsupported architecture: %s", runtime.GOARCH)
	}

	appDir := filepath.Join(options.BuildDir, fmt.Sprintf("%s-%s.AppDir", name, arch))
	s.RMDIR(appDir)

	log(p, "Preparing AppImage Directory: "+appDir)

	usrBin := filepath.Join(appDir, "usr", "bin")
	s.MKDIR(options.BuildDir)
	s.MKDIR(usrBin)
	s.COPY(options.Binary, usrBin)
	s.CHMOD(filepath.Join(usrBin, filepath.Base(options.Binary)), 0755)
	dotDirIcon := filepath.Join(appDir, ".DirIcon")
	s.COPY(options.Icon, dotDirIcon)
	iconLink := filepath.Join(appDir, filepath.Base(options.Icon))
	s.DELETE(iconLink)
	s.SYMLINK(".DirIcon", iconLink)
	s.COPY(options.DesktopFile, appDir)

	// Download linuxdeploy and make it executable
	s.CD(options.BuildDir)

	linuxdeployPath := filepath.Join(options.BuildDir, fmt.Sprintf("linuxdeploy-%s.AppImage", arch))
	log(p, "Downloading AppImage tooling")
	if !s.EXISTS(linuxdeployPath) {
		s.DOWNLOAD(fmt.Sprintf("https://github.com/linuxdeploy/linuxdeploy/releases/download/continuous/linuxdeploy-%s.AppImage", arch), linuxdeployPath)
	}
	s.CHMOD(linuxdeployPath, 0755)
	if err := os.WriteFile(filepath.Join(appDir, "AppRun"), appimage.Launcher(filepath.Base(options.Binary)), 0755); err != nil {
		return err
	}

	// Determine which GTK stack the binary links against by ldd'ing the
	// source binary. We need this before searching for runtime files,
	// because GTK3 (WebKit2GTK 4.x) and GTK4 (WebKitGTK 6.0) ship the
	// injected-bundle library under different names. The %q quoting keeps
	// `s.EXEC`'s shlex split intact when the binary path contains spaces.
	lddOutput, err := s.EXEC(fmt.Sprintf("ldd %q", options.Binary))
	if err != nil {
		println(string(lddOutput))
		return err
	}
	lddString := string(lddOutput)
	var DeployGtkVersion string
	switch {
	case s.CONTAINS(lddString, "libgtk-4.so"):
		DeployGtkVersion = "4"
	case s.CONTAINS(lddString, "libgtk-3.so"):
		DeployGtkVersion = "3"
	case s.CONTAINS(lddString, "libgtk-x11-2.0.so"):
		DeployGtkVersion = "2"
	default:
		snippet := lddString
		if len(snippet) > 200 {
			snippet = snippet[:200] + "..."
		}
		return fmt.Errorf("unable to determine GTK version (looked for libgtk-4.so, libgtk-3.so, libgtk-x11-2.0.so in ldd %q output): %s", options.Binary, snippet)
	}

	// Processing GTK files
	log(p, "Processing GTK files.")
	injectedBundle := "libwebkit2gtkinjectedbundle.so"
	if DeployGtkVersion == "4" {
		injectedBundle = "libwebkitgtkinjectedbundle.so"
	}
	filesNeeded := []string{"WebKitWebProcess", "WebKitNetworkProcess", injectedBundle}
	// Only the helpers of the WebKitGTK the binary links belong in the AppDir. A build machine often has several
	// installed (webkit2gtk-4.0, webkit2gtk-4.1 and webkitgtk-6.0), and bundling another one's helpers makes
	// linuxdeploy bundle that whole WebKit and its dependencies too.
	webKitDir := linkedWebKitDir(lddString)
	if webKitDir == "" {
		log(p, "Could not tell which WebKitGTK the binary links; bundling the helpers of every installed WebKitGTK.")
	}
	files, err := findGTKFiles(webKitDir, filesNeeded)
	if err != nil {
		return err
	}
	// WebKit builds with the GPU process compiled in can start it on demand,
	// and once relocated they look for it in the AppDir too.
	for _, file := range files {
		if filepath.Base(file) != "WebKitWebProcess" {
			continue
		}
		if gpu := filepath.Join(filepath.Dir(file), "WebKitGPUProcess"); s.EXISTS(gpu) {
			files = append(files, gpu)
		}
	}
	s.CD(appDir)
	var helperDirs []string
	for _, file := range files {
		if strings.HasPrefix(filepath.Base(file), "WebKit") && !slices.Contains(helperDirs, filepath.Dir(file)) {
			helperDirs = append(helperDirs, filepath.Dir(file))
		}
		targetDir := filepath.Dir(file)
		if targetDir[0] == '/' {
			targetDir = targetDir[1:]
		}
		targetDir, err = filepath.Abs(targetDir)
		if err != nil {
			return err
		}
		s.MKDIR(targetDir)
		s.COPY(file, targetDir)
	}

	// Copy GTK Plugin
	err = os.WriteFile(filepath.Join(options.BuildDir, "linuxdeploy-plugin-gtk.sh"), gtkPlugin, 0755)
	if err != nil {
		return err
	}

	// Run linuxdeploy to bundle the application
	s.CD(options.BuildDir)

	// Quote the executable and --appdir args so `s.EXEC`'s shlex split
	// keeps them as single tokens when the user-supplied paths contain
	// spaces. linuxdeploy runs twice: the bundled WebKit library has to be
	// patched after it is deployed and before the AppImage is packed.
	linuxdeploy := fmt.Sprintf("%q --appimage-extract-and-run --appdir %q", linuxdeployPath, appDir)
	s.SETENV("DEPLOY_GTK_VERSION", DeployGtkVersion)

	// Force linuxdeploy's appimage plugin to write the AppImage to a known
	// filename. Without this it derives the name from the desktop file's
	// `Name=` field, which often doesn't match the binary basename and
	// causes the subsequent move-to-output step to fail.
	appImageName := fmt.Sprintf("%s-%s.AppImage", name, arch)
	targetFile := filepath.Join(options.BuildDir, appImageName)
	s.SETENV("OUTPUT", appImageName)

	// Check if system libraries use .relr.dyn sections (modern toolchains)
	// If so, disable stripping as linuxdeploy's bundled strip can't handle them
	if hasRelrDynSections() {
		term.Infof("Detected modern toolchain (.relr.dyn sections), disabling stripping for compatibility. See: https://v3.wails.io/guides/build/linux#appimage-strip-compatibility")
		s.SETENV("NO_STRIP", "1")
	}

	output, err := s.EXEC(linuxdeploy + " --plugin gtk")
	if err != nil {
		fmt.Println(string(output))
		return err
	}
	if err := relocateWebKitHelpers(appDir, helperDirs); err != nil {
		return err
	}
	output, err = s.EXEC(linuxdeploy + " --output appimage")
	if err != nil {
		return fmt.Errorf("linuxdeploy failed: %w\n%s", err, commandOutputTail(string(output), 20))
	}

	// Move file to output directory
	s.MOVE(targetFile, options.OutputDir)

	log(p, "AppImage created: "+filepath.Join(options.OutputDir, appImageName))
	return nil
}

func relocateWebKitHelpers(appDir string, helperDirs []string) error {
	return appimage.RelocateWebKitHelpers(appDir, helperDirs)
}

// webKitAPIs maps each WebKitGTK library a binary can link to the directory its helper processes and injected
// bundle are installed under, on every distro (for example /usr/lib/x86_64-linux-gnu/webkitgtk-6.0 on Debian and
// Ubuntu, /usr/libexec/webkitgtk-6.0 and /usr/lib64/webkitgtk-6.0 on Fedora, /usr/lib/webkitgtk-6.0 on Arch).
var webKitAPIs = []struct{ library, dir string }{
	{"libwebkitgtk-6.0.so", "webkitgtk-6.0"},
	{"libwebkit2gtk-4.1.so", "webkit2gtk-4.1"},
	{"libwebkit2gtk-4.0.so", "webkit2gtk-4.0"},
}

// linkedWebKitDir is the install directory name of the WebKitGTK that ldd's output shows the binary links, or ""
// if it links none it knows.
func linkedWebKitDir(ldd string) string {
	for _, api := range webKitAPIs {
		if strings.Contains(ldd, api.library) {
			return api.dir
		}
	}
	return ""
}

func findGTKFiles(webKitDir string, files []string) ([]string, error) {
	return findGTKFilesInRoots([]string{"/usr/lib", "/usr/lib64", "/usr/libexec"}, webKitDir, files)
}

// findGTKFilesInRoots finds each of files under roots. If webKitDir is not "", only files inside a directory of
// that name are taken, so that the helpers of other installed WebKitGTK versions are left out.
func findGTKFilesInRoots(roots []string, webKitDir string, files []string) ([]string, error) {
	notFound := []string{}
	found := []string{}
	// Distros install WebKit's helpers and injected bundle under these. Walking all of /usr also reaches /usr/local and
	// /usr/src, where other projects' AppDirs and cross-built binaries would be bundled too.
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, info os.DirEntry, err error) error {
			if err != nil {
				if os.IsPermission(err) || (path == root && os.IsNotExist(err)) {
					return nil
				}
				return err
			}

			if info.IsDir() {
				return nil
			}

			if webKitDir != "" && !slices.Contains(strings.Split(filepath.ToSlash(filepath.Dir(path)), "/"), webKitDir) {
				return nil
			}
			for _, fileName := range files {
				if strings.HasSuffix(path, fileName) {
					found = append(found, path)
					break
				}
			}

			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	for _, fileName := range files {
		fileFound := false
		for _, foundPath := range found {
			if strings.HasSuffix(foundPath, fileName) {
				fileFound = true
				break
			}
		}
		if !fileFound {
			notFound = append(notFound, fileName)
		}
	}
	if len(notFound) > 0 {
		message := "Unable to locate all required files: " + strings.Join(notFound, ", ")
		if webKitDir != "" {
			message += " (looked in " + webKitDir + " directories)"
		}
		return nil, errors.New(message)
	}
	return found, nil
}

// hasRelrDynSections checks if system libraries use .relr.dyn sections
// which are incompatible with linuxdeploy's bundled strip binary.
// This is common on modern Linux distributions (Arch, Fedora 39+, Ubuntu 24.04+).
func hasRelrDynSections() bool {
	// Check common GTK libraries that will be bundled. We probe both the
	// GTK4 (default since v3.0.0-alpha.93) and GTK3 (legacy `-tags gtk3`)
	// libraries because either may be present depending on the build.
	testLibs := []string{
		// GTK4
		"/usr/lib/libgtk-4.so.1",
		"/usr/lib64/libgtk-4.so.1",
		"/usr/lib/x86_64-linux-gnu/libgtk-4.so.1",
		"/usr/lib/aarch64-linux-gnu/libgtk-4.so.1",
		// GTK3
		"/usr/lib/libgtk-3.so.0",
		"/usr/lib64/libgtk-3.so.0",
		"/usr/lib/x86_64-linux-gnu/libgtk-3.so.0",
		"/usr/lib/aarch64-linux-gnu/libgtk-3.so.0",
	}

	for _, lib := range testLibs {
		if _, err := os.Stat(lib); err == nil {
			output, err := s.EXEC(fmt.Sprintf("readelf -S %q", lib))
			if err == nil && strings.Contains(string(output), ".relr.dyn") {
				return true
			}
		}
	}
	return false
}

func commandOutputTail(output string, lines int) string {
	items := strings.Split(strings.TrimSpace(output), "\n")
	if len(items) > lines {
		items = items[len(items)-lines:]
	}
	return strings.Join(items, "\n")
}
