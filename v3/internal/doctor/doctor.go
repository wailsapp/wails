package doctor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/term"

	"github.com/wailsapp/wails/v3/internal/buildinfo"

	"github.com/pterm/pterm"
	"github.com/wailsapp/wails/v3/internal/git"
	"github.com/wailsapp/wails/v3/internal/hostinfo"
	"github.com/wailsapp/wails/v3/internal/lo"
	"github.com/wailsapp/wails/v3/internal/operatingsystem"
	"github.com/wailsapp/wails/v3/internal/version"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

type DoctorReport struct {
	System       SystemReport       `json:"system"`
	Build        BuildReport        `json:"build"`
	Dependencies map[string]string  `json:"dependencies"`
	Signing      SigningStatus      `json:"signing"`
	Diagnostics  []DiagnosticResult `json:"diagnostics"`
	Ready        bool               `json:"ready"`
}

type SystemReport struct {
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	ID           string            `json:"id"`
	Branding     string            `json:"branding,omitempty"`
	Platform     string            `json:"platform"`
	Architecture string            `json:"architecture"`
	CPU          string            `json:"cpu,omitempty"`
	GPU          string            `json:"gpu,omitempty"`
	Memory       string            `json:"memory,omitempty"`
	Extras       map[string]string `json:"extras,omitempty"`
}

type BuildReport struct {
	WailsVersion string            `json:"wailsVersion"`
	GoVersion    string            `json:"goVersion"`
	Settings     map[string]string `json:"settings,omitempty"`
}

func Run(jsonOutput bool) (err error) {
	report, err := collectReport(jsonOutput)
	if err != nil {
		return err
	}

	if jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(report)
	}

	return renderReport(report)
}

func collectReport(quiet bool) (*DoctorReport, error) {
	report := &DoctorReport{
		Dependencies: make(map[string]string),
		Ready:        true,
	}

	_, err := buildinfo.Get()
	if err != nil {
		return nil, err
	}

	var spinner *pterm.SpinnerPrinter
	if !quiet {
		term.Header("Wails Doctor")
		if !term.Plain() {
			spinner, _ = pterm.DefaultSpinner.WithRemoveWhenDone().Start("Scanning system - Please wait (this may take a long time)...")
		}
	}

	BuildInfo, ok := debug.ReadBuildInfo()
	if !ok {
		if spinner != nil {
			spinner.Fail()
		}
		return nil, fmt.Errorf("could not read build info from binary")
	}
	BuildSettings := lo.Associate(BuildInfo.Settings, func(setting debug.BuildSetting) (string, string) {
		return setting.Key, setting.Value
	})

	system, platformOK, err := collectSystemInfo()
	if err != nil {
		if spinner != nil {
			spinner.Fail()
		}
		return nil, err
	}

	wailsPackage, _ := lo.Find(BuildInfo.Deps, func(dep *debug.Module) bool {
		return dep.Path == "github.com/wailsapp/wails/v3"
	})

	wailsVersion := strings.TrimSpace(version.String())
	if wailsPackage != nil && wailsPackage.Replace != nil {
		wailsVersion = "(local) => " + filepath.ToSlash(wailsPackage.Replace.Path)
		// Get the latest commit hash
		if hash, err := git.HeadHash(filepath.Join(wailsPackage.Replace.Path, "..")); err == nil {
			wailsVersion += " (" + hash + ")"
		}
	}

	if !platformOK {
		report.Ready = false
	}

	checkPlatformDependencies(report.Dependencies, &report.Ready, nativeProjectHere())

	report.System = system
	report.Build = BuildReport{
		WailsVersion: wailsVersion,
		GoVersion:    runtime.Version(),
		Settings:     BuildSettings,
	}

	report.Signing = CheckSigning()
	report.Diagnostics = RunDiagnostics()

	if len(report.Diagnostics) > 0 {
		report.Ready = false
	}

	if spinner != nil {
		spinner.Success()
	}

	return report, nil
}

// CollectSystemInfo exposes the same system details used by doctor to other
// local tools, including the setup wizard. Missing optional hardware data is
// represented by empty fields.
func CollectSystemInfo() (SystemReport, error) {
	system, _, err := collectSystemInfo()
	return system, err
}

func collectSystemInfo() (SystemReport, bool, error) {
	info, err := operatingsystem.Info()
	if err != nil {
		return SystemReport{}, false, err
	}
	platformExtras, platformOK := getInfo()
	system := SystemReport{
		Name:         info.Name,
		Version:      info.Version,
		ID:           info.ID,
		Branding:     info.Branding,
		Platform:     runtime.GOOS,
		Architecture: runtime.GOARCH,
		Extras:       platformExtras,
	}

	cpus, _ := hostinfo.Processors()
	if len(cpus) > 0 {
		system.CPU = cpus[0].Model
	}

	cards, _ := hostinfo.Graphics()
	if len(cards) > 0 {
		card := cards[0]
		system.GPU = fmt.Sprintf("%s (%s)", card.Name, card.Vendor)
	} else if runtime.GOOS == "darwin" {
		cmd := exec.Command("sh", "-c", "ioreg -l | grep gpu-core-count")
		output, err := cmd.Output()
		if err == nil {
			re := regexp.MustCompile(`= *(\d+)`)
			matches := re.FindAllStringSubmatch(string(output), -1)
			if len(matches) > 0 {
				system.GPU = matches[0][1] + " cores"
			}
		}
	}

	memory, memoryErr := hostinfo.Memory()
	if memoryErr == nil {
		system.Memory = strconv.Itoa(int(memory/1024/1024/1024)) + "GB"
	} else if runtime.GOOS == "darwin" {
		cmd := exec.Command("sh", "-c", "system_profiler SPHardwareDataType | grep 'Memory'")
		output, err := cmd.Output()
		if err == nil {
			output = bytes.Replace(output, []byte("Memory: "), []byte(""), 1)
			system.Memory = strings.TrimSpace(string(output))
		}
	}
	return system, platformOK, nil
}

func renderReport(report *DoctorReport) error {
	term.Section("System")

	systemTabledata := pterm.TableData{
		{"Name", report.System.Name},
		{"Version", report.System.Version},
		{"ID", report.System.ID},
		{"Branding", report.System.Branding},
		{"Platform", report.System.Platform},
		{"Architecture", report.System.Architecture},
	}

	mapKeys := lo.Keys(report.System.Extras)
	slices.Sort(mapKeys)
	for _, key := range mapKeys {
		systemTabledata = append(systemTabledata, []string{key, report.System.Extras[key]})
	}

	if report.System.CPU != "" {
		systemTabledata = append(systemTabledata, []string{"CPU", report.System.CPU})
	}
	if report.System.GPU != "" {
		systemTabledata = append(systemTabledata, []string{"GPU", report.System.GPU})
	}
	if report.System.Memory != "" {
		systemTabledata = append(systemTabledata, []string{"Memory", report.System.Memory})
	}

	if err := pterm.DefaultTable.WithBoxed().WithData(systemTabledata).Render(); err != nil {
		return err
	}

	term.Section("Build Environment")

	tableData := pterm.TableData{
		{"Wails CLI", report.Build.WailsVersion},
		{"Go Version", report.Build.GoVersion},
	}

	mapKeys = lo.Keys(report.Build.Settings)
	slices.Sort(mapKeys)
	for _, key := range mapKeys {
		tableData = append(tableData, []string{key, report.Build.Settings[key]})
	}

	if err := pterm.DefaultTable.WithBoxed(true).WithData(tableData).Render(); err != nil {
		return err
	}

	term.Section("Dependencies")
	dependenciesBox := pterm.DefaultBox.WithTitleBottomCenter().WithTitle(pterm.Gray("*") + " - Optional Dependency")
	if len(report.Dependencies) == 0 {
		pterm.Info.Println("No dependencies found")
	} else {
		var dependencyTableData pterm.TableData
		var optionals pterm.TableData
		mapKeys = lo.Keys(report.Dependencies)
		slices.Sort(mapKeys)
		for _, key := range mapKeys {
			if strings.HasPrefix(report.Dependencies[key], "*") {
				optionals = append(optionals, []string{key, report.Dependencies[key]})
			} else {
				dependencyTableData = append(dependencyTableData, []string{key, report.Dependencies[key]})
			}
		}
		dependencyTableData = append(dependencyTableData, optionals...)
		dependenciesTableString, _ := pterm.DefaultTable.WithData(dependencyTableData).Srender()
		dependenciesBox.Println(dependenciesTableString)
	}

	term.Section("Signing")
	signingTableData := pterm.TableData{}
	signingMap := formatSigningStatus(report.Signing)
	for _, key := range []string{"macOS Signing", "Windows Signing", "Linux Signing"} {
		if value, ok := signingMap[key]; ok {
			signingTableData = append(signingTableData, []string{key, value})
		}
	}
	if err := pterm.DefaultTable.WithBoxed(true).WithData(signingTableData).Render(); err != nil {
		return err
	}

	term.Section("Checking for issues")
	if len(report.Diagnostics) == 0 {
		pterm.Success.Println("No issues found")
	} else {
		pterm.Warning.Println("Found potential issues:")
		for _, result := range report.Diagnostics {
			pterm.Printf("• %s: %s\n", result.TestName, result.ErrorMsg)
			url := result.HelpURL
			if strings.HasPrefix(url, "/") {
				url = "https://v3.wails.io" + url
			}
			pterm.Printf("  For more information: %s\n", term.Hyperlink(url, url))
		}
	}

	term.Section("Diagnosis")
	if !report.Ready {
		term.Warning("There are some items above that need addressing!")
	} else {
		term.Success("Your system is ready for Wails development!")
	}

	return nil
}

// nativeProjectHere reports whether the current folder is in a native project, which
// has no web frontend and, built with `wails3 build`, no need of npm or the GTK and
// WebKit development packages. It uses the same signal as the other commands.
func nativeProjectHere() bool {
	return manifest.NativeProject(".")
}
