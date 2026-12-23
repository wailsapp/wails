package pipeline

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/deploytargets"
	"github.com/wailsapp/wails/v3/internal/wake/buildinfo"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

// Constructor disables a format by deploytargets.Needs, and the planner refuses one by
// its own rules. This holds them together, so that nothing is switched off that would
// work and nothing is left on that cannot.
func TestDeployTargetsNeedWhatThePlannerRefuses(t *testing.T) {
	bare := []string{"go", "npm", "cc", "clang", "gcc"}
	everything := append(bare, "docker", "makensis", "xcrun", "codesign", "java")
	hostReport := func(host string, tools []string, facts HostFacts) deploytargets.Report {
		has := func(name string) bool {
			for _, tool := range tools {
				if tool == name {
					return true
				}
			}
			return false
		}
		return deploytargets.Report{
			"go":          {ID: "go", Found: true},
			"nsis":        {ID: "nsis", Found: has("makensis")},
			"xcode":       {ID: "xcode", Found: has("xcrun")},
			"docker":      {ID: "docker", Found: has("docker")},
			"cross-image": {ID: "cross-image", Found: len(facts.DockerImages) > 0},
			"java":        {ID: "java", Found: has("java")},
			"android-sdk": {ID: "android-sdk", Found: facts.AndroidSDK},
			"android-ndk": {ID: "android-ndk", Found: facts.AndroidNDK},
			"mac":         {ID: "mac", Found: host == "darwin"},
			"linux":       {ID: "linux", Found: host == "linux"},
		}
	}
	configs := []struct {
		tools []string
		facts HostFacts
	}{
		{bare, HostFacts{}},
		{append(bare, "docker"), HostFacts{}},
		{everything, HostFacts{AndroidSDK: true, AndroidNDK: true, DockerImages: []string{"wails-cross"}, AppleSDKs: []string{"macosx", "iphoneos", "iphonesimulator"}}},
	}
	targets := map[string]string{"darwin": "arm64", "windows": "amd64", "linux": "amd64", "ios": "arm64", "android": "arm64"}
	for _, format := range buildinfo.FormatCapabilities() {
		if !format.Production {
			continue
		}
		for _, runtimeRoot := range []bool{false, true} {
			if runtimeRoot && format.Name != "appimage" {
				continue
			}
			for _, host := range []string{"darwin", "windows", "linux"} {
				for _, config := range configs {
					for _, native := range []bool{false, true} {
						for _, goOnly := range []bool{false, true} {
							// For a native project the planner lets an installer or an AppImage it cannot
							// make stand down when it comes to run, and Constructor still says what is
							// missing: the two differ there on purpose.
							if native && (format.Name == "nsis" || format.Name == "appimage") {
								continue
							}
							project := testConfig(t)
							project.Project.Native = native
							if goOnly {
								project.Targets.Darwin.ARM64.Environment = map[string]string{"CGO_ENABLED": "0"}
								project.Targets.Linux.AMD64.Environment = map[string]string{"CGO_ENABLED": "0"}
							}
							if runtimeRoot {
								project.Package.Linux.AppImage.RuntimeRoot = "target-linux-root"
							}
							selected := manifest.ProfileTarget{Target: format.Platform + "/" + targets[format.Platform], Formats: []string{format.Name}}
							if format.Platform == "ios" {
								selected.Destination = "device"
							}
							project.Selected = manifest.Profile{Name: "needs", Targets: []manifest.ProfileTarget{selected}}
							capabilities := NewHostCapabilitiesWithFacts(host, "amd64", config.tools, nil, config.facts)
							_, err := PlanBuildForHost(project, Request{Verb: "build"}, capabilities)
							needs := deploytargets.Needs(hostReport(host, config.tools, config.facts), host, format.Name, deploytargets.Project{RuntimeRoot: runtimeRoot, Native: native, GoOnly: map[string]bool{"darwin": goOnly, "linux": goOnly}})
							if (err == nil) != (len(needs) == 0) {
								t.Errorf("%s on %s with %v, native %v, Go only %v: the planner says %v, Constructor says %+v", format.Name, host, config.tools, native, goOnly, err, needs)
							}
						}
					}
				}
			}
		}
	}
}
