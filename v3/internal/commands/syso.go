package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
)

type SysoOptions struct {
	Manifest string `description:"The manifest file"`
	Info     string `description:"The info.json file"`
	Icon     string `description:"The icon file"`
	Out      string `description:"The output filename for the syso file"`
	Arch     string `description:"The target architecture"`
}

func (i *SysoOptions) Default() *SysoOptions {
	return &SysoOptions{
		Arch: runtime.GOARCH,
	}
}

func GenerateSyso(options *SysoOptions) (err error) {

	DisableFooter = true

	if options.Manifest == "" {
		return fmt.Errorf("manifest is required")
	}
	if options.Icon == "" {
		return fmt.Errorf("icon is required")
	}

	architecture := map[string]winres.Arch{
		"amd64": winres.ArchAMD64,
		"arm64": winres.ArchARM64,
		"386":   winres.ArchI386,
	}
	targetArch, supported := architecture[options.Arch]
	if !supported {
		return fmt.Errorf("arch '%s' not supported", options.Arch)
	}

	rs := winres.ResourceSet{}

	// Process Icon
	iconFile, err := os.Open(options.Icon)
	if err != nil {
		return err
	}
	defer func() {
		err2 := iconFile.Close()
		if err == nil && err2 != nil {
			err = fmt.Errorf("error closing icon file: %w", err2)
		}
	}()
	ico, err := winres.LoadICO(iconFile)
	if err != nil {
		return fmt.Errorf("couldn't load icon '%s': %v", options.Icon, err)
	}
	err = rs.SetIcon(winres.RT_ICON, ico)
	if err != nil {
		return err
	}

	// Process Manifest
	manifestData, err := os.ReadFile(options.Manifest)
	if err != nil {
		return err
	}

	xmlData, err := winres.AppManifestFromXML(manifestData)
	if err != nil {
		return err
	}
	rs.SetManifest(xmlData)

	if options.Info != "" {
		var infoData []byte
		infoData, err = os.ReadFile(options.Info)
		if err != nil {
			return err
		}
		if len(infoData) != 0 {
			var v version.Info
			if err := v.UnmarshalJSON(infoData); err != nil {
				return err
			}
			if err := ensureFileVersionString(&v, infoData); err != nil {
				return err
			}
			rs.SetVersionInfo(v)
		}
	}

	targetFile := options.Out
	if targetFile == "" {
		targetFile = "rsrc_windows_" + options.Arch + ".syso"
	}
	var outputFile *os.File
	outputFile, err = os.Create(targetFile)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := outputFile.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("error closing output file: %w", closeErr)
		}
	}()

	err = rs.WriteObject(outputFile, targetArch)
	if err != nil {
		return err
	}
	return nil
}

// System.Diagnostics.FileVersionInfo returns empty string properties when a
// string table omits FileVersion or leaves it empty.
func ensureFileVersionString(v *version.Info, infoData []byte) error {
	// winres parses fixed.file_version into [4]uint16, losing the original
	// string formatting (e.g. "0.1.0" becomes "0.1.0.0").
	var raw struct {
		Fixed struct {
			FileVersion string `json:"file_version"`
		} `json:"fixed"`
	}
	if err := json.Unmarshal(infoData, &raw); err != nil {
		return err
	}
	for langID, table := range v.Table() {
		if table == nil || len(*table) == 0 || (*table)[version.FileVersion] != "" {
			continue
		}
		fileVersion := raw.Fixed.FileVersion
		if fileVersion == "" {
			fileVersion = (*table)[version.ProductVersion]
		}
		if fileVersion != "" {
			if err := v.Set(langID, version.FileVersion, fileVersion); err != nil {
				return err
			}
		}
	}
	return nil
}
