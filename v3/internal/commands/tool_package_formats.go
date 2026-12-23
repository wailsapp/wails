package commands

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// packageFormats is everything a native project's package task can leave out. The .app
// and the .exe are not in it, because every format here is made from them.
var packageFormats = []string{"dmg", "nsis", "deb", "rpm", "archlinux", "appimage"}

// PackageFormatsOptions are the options of wails3 tool package-formats.
type PackageFormatsOptions struct {
	Config string `name:"config" description:"The project configuration" default:"build/config.yml"`
}

// ToolPackageFormats prints what the package section of build/config.yml asks for, for a
// Taskfile to test. A project without the section gets everything.
func ToolPackageFormats(options *PackageFormatsOptions) error {
	DisableFooter = true
	formats, err := chosenPackageFormats(options.Config)
	if err != nil {
		return err
	}
	fmt.Print(strings.Join(formats, " "))
	return nil
}

func chosenPackageFormats(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return packageFormats, nil
	}
	if err != nil {
		return nil, err
	}
	var config struct {
		Package struct {
			Formats *string `yaml:"formats"`
		} `yaml:"package"`
	}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if config.Package.Formats == nil {
		return packageFormats, nil
	}
	chosen := strings.Fields(*config.Package.Formats)
	for _, format := range chosen {
		if !strings.Contains(" "+strings.Join(packageFormats, " ")+" ", " "+format+" ") {
			return nil, fmt.Errorf("%s: package.formats has %q, which is not one of %s", path, format, strings.Join(packageFormats, ", "))
		}
	}
	return chosen, nil
}
