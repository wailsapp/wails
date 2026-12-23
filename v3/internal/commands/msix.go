package commands

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"text/template"

	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/windowspackage"
	"golang.org/x/image/draw"
	"gopkg.in/yaml.v3"
)

//go:embed build_assets/windows/msix/*
var msixAssets embed.FS

// MSIXOptions represents the configuration for MSIX packaging
type MSIXOptions struct {
	WailsConfig
	// MSIX specific options
	Publisher             string `json:"publisher"`
	CertificatePath       string `json:"certificatePath"`
	CertificatePassword   string `json:"certificatePassword,omitempty"`
	ProcessorArchitecture string `json:"processorArchitecture"`
	ExecutableName        string `json:"executableName"`
	ExecutablePath        string `json:"executablePath"`
	OutputPath            string `json:"outputPath"`
	AppxManifest          string `json:"appxManifest,omitempty"`
	IconPath              string `json:"iconPath,omitempty"`
	UseMsixPackagingTool  bool   `json:"useMsixPackagingTool"`
	UseMakeAppx           bool   `json:"useMakeAppx"`
}

// ToolMSIX creates an MSIX package for Windows applications
func ToolMSIX(options *flags.ToolMSIX) error {
	DisableFooter = true

	// A native project's package is written and signed in Go on any system. Other
	// projects are packaged as they always were, with MakeAppx on Windows.
	writeInGo := nativeProject(defaultProjectConfig) && !options.UseMsixPackagingTool

	if !writeInGo {
		if manifestHostOS != "windows" {
			return fmt.Errorf("MSIX packaging is only supported on Windows")
		}

		// Check if required tools are installed
		if err := checkMSIXTools(options); err != nil {
			return err
		}
	}

	// Load project configuration
	configPath := options.ConfigPath
	if configPath == "" {
		configPath = "build/config.yml"
	}

	// Read the config file
	configData, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("error reading config file: %w", err)
	}

	// Parse the config
	var config WailsConfig
	// YAML also accepts legacy JSON configuration files.
	if err := yaml.Unmarshal(configData, &config); err != nil {
		return fmt.Errorf("error parsing config file: %w", err)
	}

	// Create MSIX options
	msixOptions := MSIXOptions{
		WailsConfig:           config,
		Publisher:             options.Publisher,
		CertificatePath:       options.CertificatePath,
		CertificatePassword:   options.CertificatePassword,
		ProcessorArchitecture: options.Arch,
		ExecutableName:        options.ExecutableName,
		ExecutablePath:        options.ExecutablePath,
		OutputPath:            options.OutputPath,
		AppxManifest:          options.AppxManifest,
		IconPath:              options.IconPath,
		UseMsixPackagingTool:  options.UseMsixPackagingTool,
		UseMakeAppx:           options.UseMakeAppx,
	}

	// Validate options
	if err := validateMSIXOptions(&msixOptions); err != nil {
		return err
	}

	// Create MSIX package
	if writeInGo {
		return createMSIXWithGo(context.Background(), &msixOptions)
	}
	if msixOptions.UseMsixPackagingTool {
		return createMSIXWithPackagingTool(&msixOptions)
	} else if msixOptions.UseMakeAppx {
		return createMSIXWithMakeAppx(&msixOptions)
	}

	// Default to MakeAppx if neither is specified
	return createMSIXWithMakeAppx(&msixOptions)
}

// checkMSIXTools checks if the required tools for MSIX packaging are installed
func checkMSIXTools(options *flags.ToolMSIX) error {
	// The Packaging Tool is opt-in; MakeAppx is the default.
	if options.UseMsixPackagingTool {
		if _, err := exec.LookPath("MsixPackagingTool.exe"); err != nil {
			return fmt.Errorf("cannot find Microsoft MSIX Packaging Tool in PATH: %w", err)
		}
	} else if _, err := findWindowsSDKTool("MakeAppx.exe"); err != nil {
		return err
	}
	if options.CertificatePath != "" && !options.UseMsixPackagingTool {
		if _, err := findWindowsSDKTool("signtool.exe"); err != nil {
			return err
		}
	}

	return nil
}

// findWindowsSDKTool prefers PATH, then the Windows SDK's host-architecture tools.
func findWindowsSDKTool(name string) (string, error) {
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}
	root := os.Getenv("ProgramFiles(x86)")
	if root == "" {
		root = `C:\Program Files (x86)`
	}
	bin := filepath.Join(root, "Windows Kits", "10", "bin")
	arch := archToMSIX(runtime.GOARCH)
	matches, _ := filepath.Glob(filepath.Join(bin, "10.*"))
	sort.Sort(sort.Reverse(sort.StringSlice(matches)))
	matches = append(matches, bin)
	for _, dir := range matches {
		path := filepath.Join(dir, arch, name)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
	}
	return "", fmt.Errorf("%s was not found in PATH or the Windows SDK; install the Windows SDK", name)
}

// validateMSIXOptions validates the MSIX options
func validateMSIXOptions(options *MSIXOptions) error {
	// Check required fields
	if options.Info.ProductName == "" {
		return fmt.Errorf("product name is required")
	}
	if options.Info.ProductIdentifier == "" {
		return fmt.Errorf("product identifier is required")
	}
	if options.Info.CompanyName == "" {
		return fmt.Errorf("company name is required")
	}
	if options.ExecutableName == "" {
		return fmt.Errorf("executable name is required")
	}
	if options.ExecutablePath == "" {
		return fmt.Errorf("executable path is required")
	}

	// Validate executable path
	if _, err := os.Stat(options.ExecutablePath); os.IsNotExist(err) {
		return fmt.Errorf("executable file not found: %s", options.ExecutablePath)
	}

	// Validate certificate path if provided
	if options.CertificatePath != "" {
		if _, err := os.Stat(options.CertificatePath); os.IsNotExist(err) {
			return fmt.Errorf("certificate file not found: %s", options.CertificatePath)
		}
	}

	// Set default processor architecture if not provided
	if options.ProcessorArchitecture == "" {
		options.ProcessorArchitecture = archToMSIX(runtime.GOARCH)
	}

	options.ProcessorArchitecture = archToMSIX(options.ProcessorArchitecture)
	// Validate against the MSIX Identity schema after translating Go names.
	switch options.ProcessorArchitecture {
	case "x64", "x86", "arm", "arm64", "x86a64", "neutral":
	default:
		return fmt.Errorf("unsupported MSIX processor architecture %q: expected x64, x86, arm, arm64, x86a64, or neutral", options.ProcessorArchitecture)
	}

	// Set default publisher if not provided
	if options.Publisher == "" {
		options.Publisher = fmt.Sprintf("CN=%s", options.Info.CompanyName)
	}

	// Set default output path if not provided
	if options.OutputPath == "" {
		options.OutputPath = filepath.Join(".", fmt.Sprintf("%s.msix", options.Info.ProductName))
	}

	return nil
}

// createMSIXWithPackagingTool creates an MSIX package using the Microsoft MSIX Packaging Tool
func createMSIXWithPackagingTool(options *MSIXOptions) error {
	// Create a temporary directory for the template
	tempDir, err := os.MkdirTemp("", "wails-msix-")
	if err != nil {
		return fmt.Errorf("error creating temporary directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// Generate the template file
	templatePath := filepath.Join(tempDir, "template.xml")
	if err := generateMSIXTemplate(options, templatePath); err != nil {
		return fmt.Errorf("error generating MSIX template: %w", err)
	}

	// Create the MSIX package
	fmt.Println("Creating MSIX package using Microsoft MSIX Packaging Tool...")
	args := []string{"create-package", "--template", templatePath}

	// Add certificate password if provided
	if options.CertificatePassword != "" {
		args = append(args, "--certPassword", options.CertificatePassword)
	}

	cmd := exec.Command("MsixPackagingTool.exe", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error creating MSIX package: %w", err)
	}

	fmt.Printf("MSIX package created successfully: %s\n", options.OutputPath)
	return nil
}

// createMSIXWithMakeAppx creates an MSIX package using MakeAppx.exe
func createMSIXWithMakeAppx(options *MSIXOptions) error {
	// Create a temporary directory for the package structure
	tempDir, err := os.MkdirTemp("", "wails-msix-")
	if err != nil {
		return fmt.Errorf("error creating temporary directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// Create the package structure
	if err := createMSIXPackageStructure(options, tempDir); err != nil {
		return fmt.Errorf("error creating MSIX package structure: %w", err)
	}

	// Create the MSIX package
	fmt.Println("Creating MSIX package using MakeAppx.exe...")
	makeAppx, err := findWindowsSDKTool("MakeAppx.exe")
	if err != nil {
		return err
	}
	cmd := exec.Command(makeAppx, "pack", "/o", "/d", tempDir, "/p", options.OutputPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error creating MSIX package: %w", err)
	}

	// Sign the package if certificate is provided
	if options.CertificatePath != "" {
		fmt.Println("Signing MSIX package...")
		signArgs := []string{"sign", "/fd", "SHA256", "/a", "/f", options.CertificatePath}

		// Add certificate password if provided
		if options.CertificatePassword != "" {
			signArgs = append(signArgs, "/p", options.CertificatePassword)
		}

		signArgs = append(signArgs, options.OutputPath)

		signTool, err := findWindowsSDKTool("signtool.exe")
		if err != nil {
			return err
		}
		cmd = exec.Command(signTool, signArgs...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("error signing MSIX package: %w", err)
		}
	}

	fmt.Printf("MSIX package created successfully: %s\n", options.OutputPath)
	return nil
}

// msixBuildConfig uses the same data contract as project build-asset generation.
func msixBuildConfig(options *MSIXOptions) BuildConfig {
	return BuildConfig{
		BuildAssetsOptions: BuildAssetsOptions{
			ProductName:           options.Info.ProductName,
			ProductIdentifier:     options.Info.ProductIdentifier,
			ProductVersion:        options.Info.Version,
			ProductCompany:        options.Info.CompanyName,
			ProductDescription:    options.Info.Description,
			Publisher:             options.Publisher,
			ProcessorArchitecture: options.ProcessorArchitecture,
			BinaryName:            filepath.Base(options.ExecutableName),
			ExecutableName:        filepath.Base(options.ExecutableName),
			ExecutablePath:        options.ExecutablePath,
			OutputPath:            options.OutputPath,
			CertificatePath:       options.CertificatePath,
		},
		FileAssociations: options.FileAssociations,
		Protocols:        options.Protocols,
	}
}

// generateMSIXTemplate generates the MSIX template file for the Microsoft MSIX Packaging Tool
func generateMSIXTemplate(options *MSIXOptions, outputPath string) error {
	// Read the template file
	templateData, err := msixAssets.ReadFile("build_assets/windows/msix/template.xml.tmpl")
	if err != nil {
		return fmt.Errorf("error reading template file: %w", err)
	}

	// Parse the template
	tmpl, err := template.New("msix-template").Parse(string(templateData))
	if err != nil {
		return fmt.Errorf("error parsing template: %w", err)
	}

	// Create the output file
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("error creating output file: %w", err)
	}
	defer file.Close()

	// Execute the template
	if err := tmpl.Execute(file, msixBuildConfig(options)); err != nil {
		return fmt.Errorf("error executing template: %w", err)
	}

	return nil
}

// createMSIXPackageStructure creates the MSIX package structure for MakeAppx.exe
func createMSIXPackageStructure(options *MSIXOptions, outputDir string) error {
	// Create the Assets directory
	assetsDir := filepath.Join(outputDir, "Assets")
	if err := os.MkdirAll(assetsDir, 0755); err != nil {
		return fmt.Errorf("error creating Assets directory: %w", err)
	}

	// Generate the AppxManifest.xml file
	manifestPath := filepath.Join(outputDir, "AppxManifest.xml")
	if options.AppxManifest != "" {
		if err := copyFile(options.AppxManifest, manifestPath, 0644); err != nil {
			return fmt.Errorf("error copying AppxManifest.xml: %w", err)
		}
	} else {
		if err := generateAppxManifest(options, manifestPath); err != nil {
			return fmt.Errorf("error generating AppxManifest.xml: %w", err)
		}
	}

	// Copy the executable
	executableName := options.ExecutableName
	if executableName == "" {
		executableName = filepath.Base(options.ExecutablePath)
	}
	executableDest := filepath.Join(outputDir, filepath.Base(executableName))
	if err := copyFile(options.ExecutablePath, executableDest, 0644); err != nil {
		return fmt.Errorf("error copying executable: %w", err)
	}

	// Copy any additional files needed for the application
	// This would include DLLs, resources, etc.
	// For now, we'll just copy the executable

	iconData, err := buildAssets.ReadFile("build_assets/appicon.png")
	if options.IconPath != "" {
		iconData, err = os.ReadFile(options.IconPath)
	}
	if err != nil {
		return fmt.Errorf("read MSIX icon: %w", err)
	}
	icon, _, err := image.Decode(bytes.NewReader(iconData))
	if err != nil {
		return fmt.Errorf("decode MSIX icon: %w", err)
	}

	// Generate correctly sized assets from the application's icon.
	assets := []string{
		"Square150x150Logo.png",
		"Square44x44Logo.png",
		"Wide310x150Logo.png",
		"SplashScreen.png",
		"StoreLogo.png",
	}

	// Add FileIcon.png if there are file associations
	if len(options.FileAssociations) > 0 {
		assets = append(assets, "FileIcon.png")
	}

	dimensions := map[string]image.Point{
		"Square150x150Logo.png": {150, 150}, "Square44x44Logo.png": {44, 44},
		"Wide310x150Logo.png": {310, 150}, "SplashScreen.png": {620, 300},
		"StoreLogo.png": {50, 50}, "FileIcon.png": {44, 44},
	}
	for _, asset := range assets {
		assetPath := filepath.Join(assetsDir, asset)
		size := dimensions[asset]
		canvas := image.NewRGBA(image.Rect(0, 0, size.X, size.Y))
		bounds := icon.Bounds()
		width, height := size.X, size.X*bounds.Dy()/bounds.Dx()
		if height > size.Y {
			height = size.Y
			width = size.Y * bounds.Dx() / bounds.Dy()
		}
		width, height = max(1, width), max(1, height)
		x, y := (size.X-width)/2, (size.Y-height)/2
		draw.CatmullRom.Scale(canvas, image.Rect(x, y, x+width, y+height), icon, bounds, draw.Over, nil)
		file, err := os.Create(assetPath)
		if err != nil {
			return err
		}
		encodeErr := png.Encode(file, canvas)
		closeErr := file.Close()
		if encodeErr != nil {
			return fmt.Errorf("encode MSIX icon %s: %w", asset, encodeErr)
		}
		if closeErr != nil {
			return closeErr
		}
	}

	return nil
}

// generateAppxManifest generates the AppxManifest.xml file
func generateAppxManifest(options *MSIXOptions, outputPath string) error {
	// Read the template file
	templateData, err := msixAssets.ReadFile("build_assets/windows/msix/app_manifest.xml.tmpl")
	if err != nil {
		return fmt.Errorf("error reading template file: %w", err)
	}

	// Parse the template
	tmpl, err := template.New("appx-manifest").Parse(string(templateData))
	if err != nil {
		return fmt.Errorf("error parsing template: %w", err)
	}

	// Create the output file
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("error creating output file: %w", err)
	}
	defer file.Close()

	// Execute the template
	if err := tmpl.Execute(file, msixBuildConfig(options)); err != nil {
		return fmt.Errorf("error executing template: %w", err)
	}

	return nil
}

// generatePlaceholderImage generates a placeholder image file
func generatePlaceholderImage(outputPath string) error {
	// MakeAppx validates the dimensions of each manifest asset.
	sizes := map[string]image.Point{
		"Square150x150Logo.png": {150, 150},
		"Square44x44Logo.png":   {44, 44},
		"Wide310x150Logo.png":   {310, 150},
		"SplashScreen.png":      {620, 300},
		"StoreLogo.png":         {50, 50},
		"FileIcon.png":          {44, 44},
	}
	size, ok := sizes[filepath.Base(outputPath)]
	if !ok {
		return fmt.Errorf("unknown MSIX asset: %s", outputPath)
	}
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewNRGBA(image.Rect(0, 0, size.X, size.Y))); err != nil {
		return err
	}
	return os.WriteFile(outputPath, data.Bytes(), 0644)
}

// copyFile streams src to dst, using mode when creating a destination.
func copyFile(src, dst string, mode os.FileMode) (err error) {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()
	sourceInfo, err := source.Stat()
	if err != nil {
		return err
	}
	if sourceInfo.IsDir() {
		return fmt.Errorf("cannot copy directory %q", src)
	}

	// A zero mode requests permissions from the same open file being copied.
	if mode == 0 {
		mode = sourceInfo.Mode().Perm()
	}

	// Check file identity before truncating, including symlink/hard-link aliases.
	target, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE, mode)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := target.Close(); err == nil {
			err = closeErr
		}
	}()
	targetInfo, err := target.Stat()
	if err != nil {
		return err
	}
	if os.SameFile(sourceInfo, targetInfo) {
		return nil
	}
	if targetInfo.Mode().IsRegular() {
		if err := target.Truncate(0); err != nil {
			return err
		}
	}
	_, err = io.Copy(target, source)
	return err
}

// InstallMSIXTools installs the required tools for MSIX packaging
func InstallMSIXTools() error {
	// Check if running on Windows
	if manifestHostOS != "windows" {
		return fmt.Errorf("MSIX packaging is only supported on Windows")
	}

	fmt.Println("Installing MSIX packaging tools...")

	// Install MSIX Packaging Tool from Microsoft Store
	fmt.Println("Installing Microsoft MSIX Packaging Tool from Microsoft Store...")
	cmd := exec.Command("powershell", "-Command", "Start-Process ms-windows-store://pdp/?ProductId=9N5R1TQPJVBP")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error launching Microsoft Store: %w", err)
	}

	// Check if Windows SDK is installed
	fmt.Println("Checking for Windows SDK...")
	sdkInstalled := false
	if _, err := findWindowsSDKTool("MakeAppx.exe"); err == nil {
		sdkInstalled = true
		fmt.Println("Windows SDK is already installed.")
	}

	// Install Windows SDK if not installed
	if !sdkInstalled {
		fmt.Println("Windows SDK is not installed. Please download and install from:")
		fmt.Println("https://developer.microsoft.com/en-us/windows/downloads/windows-sdk/")

		// Open the download page
		cmd = exec.Command("powershell", "-Command", "Start-Process https://developer.microsoft.com/en-us/windows/downloads/windows-sdk/")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("error opening Windows SDK download page: %w", err)
		}
	}

	fmt.Println("MSIX packaging tools installation initiated. Please complete the installation process in the opened windows.")
	return nil
}

// createMSIXWithGo writes the package with Go's ZIP, XML and SHA-256, as Wake's
// packaging does, and signs it with Go's Authenticode when given a certificate: no
// MakeAppx, signtool or Windows.
func createMSIXWithGo(ctx context.Context, options *MSIXOptions) error {
	stage, err := os.MkdirTemp("", "wails-msix-")
	if err != nil {
		return fmt.Errorf("error creating temporary directory: %w", err)
	}
	defer os.RemoveAll(stage)
	if err := createMSIXPackageStructure(options, stage); err != nil {
		return fmt.Errorf("error creating MSIX package structure: %w", err)
	}
	if err := windowspackage.Create(ctx, windowspackage.Options{Directory: stage, Output: options.OutputPath}); err != nil {
		return fmt.Errorf("error creating MSIX package: %w", err)
	}
	if options.CertificatePath != "" {
		if err := signWindowsBuiltin(ctx, &flags.Sign{Input: options.OutputPath, Certificate: options.CertificatePath}, options.CertificatePassword); err != nil {
			return fmt.Errorf("error signing MSIX package: %w", err)
		}
	} else {
		fmt.Println("The package is unsigned: Windows installs it only once it is signed with a certificate it trusts. Pass --cert to sign it.")
	}
	fmt.Printf("MSIX package created successfully: %s\n", options.OutputPath)
	return nil
}
