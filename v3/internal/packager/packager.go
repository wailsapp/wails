// Package packager provides a simplified interface for creating Linux packages using nfpm
package packager

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/goreleaser/nfpm/v2"
	_ "github.com/goreleaser/nfpm/v2/apk"  // Register APK packager
	_ "github.com/goreleaser/nfpm/v2/arch" // Register Arch Linux packager
	_ "github.com/goreleaser/nfpm/v2/deb"  // Register DEB packager
	"github.com/goreleaser/nfpm/v2/files"
	_ "github.com/goreleaser/nfpm/v2/ipk" // Register IPK packager
	_ "github.com/goreleaser/nfpm/v2/rpm" // Register RPM packager
)

// PackageType represents supported package formats
type PackageType string

const (
	// DEB is for Debian/Ubuntu packages
	DEB PackageType = "deb"
	// RPM is for RedHat/CentOS packages
	RPM PackageType = "rpm"
	// APK is for Alpine Linux packages
	APK PackageType = "apk"
	// IPK is for OpenWrt packages
	IPK PackageType = "ipk"
	// ARCH is for Arch Linux packages
	ARCH PackageType = "archlinux"
)

// CreatePackageFromConfig loads a configuration file and creates a package.
// The output path is replaced only after package creation and file close succeed.
func CreatePackageFromConfig(pkgType PackageType, configPath string, output string) error {
	// Parse nfpm config
	config, err := nfpm.ParseFile(configPath)
	if err != nil {
		return fmt.Errorf("error parsing config file: %w", err)
	}

	// Get info for the specified packager
	info, err := config.Get(string(pkgType))
	if err != nil {
		return fmt.Errorf("error getting packager info: %w", err)
	}

	// Get the packager
	packager, err := nfpm.Get(string(pkgType))
	if err != nil {
		return fmt.Errorf("error getting packager: %w", err)
	}

	// Stage on the output filesystem so failures preserve the previous package.
	stageDir, err := os.MkdirTemp(filepath.Dir(output), ".wails-package-*")
	if err != nil {
		return fmt.Errorf("error creating package staging directory: %w", err)
	}
	defer os.RemoveAll(stageDir)
	stagedOutput := filepath.Join(stageDir, filepath.Base(output))
	out, err := os.Create(stagedOutput)
	if err != nil {
		return fmt.Errorf("error creating output file: %w", err)
	}
	defer out.Close()

	// Create the package
	if pkgType == DEB {
		if err := addAppArmorProfile(info, stageDir); err != nil {
			return fmt.Errorf("error creating package: %w", err)
		}
	}
	if err := packager.Package(info, out); err != nil {
		return fmt.Errorf("error creating package: %w", err)
	}
	if info, err := os.Stat(output); err == nil {
		if err := out.Chmod(info.Mode().Perm()); err != nil {
			return fmt.Errorf("error preserving package permissions: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("error checking output package: %w", err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("error closing package file: %w", err)
	}
	if err := os.Rename(stagedOutput, output); err != nil {
		return fmt.Errorf("error replacing output package: %w", err)
	}

	return nil
}

// Dependencies is what the package that CreatePackageFromConfig makes from a configuration
// file asks a package manager to install with it.
func Dependencies(pkgType PackageType, configPath string) ([]string, error) {
	config, err := nfpm.ParseFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("error parsing config file: %w", err)
	}
	info, err := config.Get(string(pkgType))
	if err != nil {
		return nil, fmt.Errorf("error getting packager info: %w", err)
	}
	switch pkgType {
	case DEB:
		return slices.Concat(info.Deb.Predepends, info.Depends, info.Recommends), nil
	case RPM:
		return slices.Concat(info.Depends, info.Recommends), nil
	}
	return info.Depends, nil
}

// Contents is where the package that CreatePackageFromConfig makes from a configuration
// file installs its files, and the source of each.
func Contents(pkgType PackageType, configPath string) (map[string]string, error) {
	config, err := nfpm.ParseFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("error parsing config file: %w", err)
	}
	info, err := config.Get(string(pkgType))
	if err != nil {
		return nil, fmt.Errorf("error getting packager info: %w", err)
	}
	// This resolves globs, trees and destinations that are a directory.
	prepared, err := files.PrepareForPackager(info.Contents, info.Umask, string(pkgType), info.DisableGlobbing, info.MTime)
	if err != nil {
		return nil, fmt.Errorf("error preparing package contents: %w", err)
	}
	contents := make(map[string]string, len(prepared))
	for _, entry := range prepared {
		contents[entry.Destination] = entry.Source
	}
	return contents, nil
}

// CreatePackageFromConfigWriter loads a configuration file and writes the package to the provided writer
func CreatePackageFromConfigWriter(pkgType PackageType, configPath string, output io.Writer) error {
	// Parse nfpm config
	config, err := nfpm.ParseFile(configPath)
	if err != nil {
		return fmt.Errorf("error parsing config file: %w", err)
	}

	// Get info for the specified packager
	info, err := config.Get(string(pkgType))
	if err != nil {
		return fmt.Errorf("error getting packager info: %w", err)
	}

	// Get the packager
	packager, err := nfpm.Get(string(pkgType))
	if err != nil {
		return fmt.Errorf("error getting packager: %w", err)
	}

	// Create the package
	if pkgType == DEB {
		dir, err := os.MkdirTemp("", "wails-package-*")
		if err != nil {
			return fmt.Errorf("error creating package: %w", err)
		}
		defer os.RemoveAll(dir)
		if err := addAppArmorProfile(info, dir); err != nil {
			return fmt.Errorf("error creating package: %w", err)
		}
	}
	if err := packager.Package(info, output); err != nil {
		return fmt.Errorf("error creating package: %w", err)
	}

	return nil
}
