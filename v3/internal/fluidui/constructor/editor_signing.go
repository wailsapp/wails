package constructor

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/deploytargets"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"gopkg.in/yaml.v3"
)

// Sign is a profile of wails.yaml, because that is what turns signing on for wails3:
// a target with sign: true, built with wails3 build signed. Package builds that profile
// while the switch is on, so the command line and Constructor do the same thing. A
// profile names everything it makes, so its target is written again whenever what it
// should make changes. A Taskfile has no such setting: there signing is wails3 sign,
// which makes only the app, so the switch is Wake's.

const signedProfile = "signed"

var signedTargets = wakeField{[]string{"profiles", signedProfile}, "targets"}

// signedTarget is the one target of the signed profile. taken is a profile of that name
// that is someone's own, with more to it than Sign writes, which Sign leaves alone.
func signedTarget(configPath string) (target map[string]any, taken bool) {
	document, err := readTargetValues(configPath)
	if err != nil {
		return nil, false
	}
	profiles, _ := document["profiles"].(map[string]any)
	profile, exists := profiles[signedProfile]
	if !exists {
		return nil, false
	}
	fields, _ := profile.(map[string]any)
	targets, _ := fields[signedTargets.key].(map[string]any)
	if len(fields) != 1 || len(targets) != 1 {
		return nil, true
	}
	for _, entry := range targets {
		target, _ = entry.(map[string]any)
	}
	return target, false
}

// signingOn reports a project whose signed profile signs.
func signingOn(configPath string) bool {
	if !wakeConfig(configPath) {
		return false
	}
	target, _ := signedTarget(configPath)
	return target["sign"] == true
}

// has reports a field with a value of the project's or the person's.
func (f targetFacts) has(id string) bool {
	field, _ := deploytargets.Find(id)
	layered := f.layered(field)
	return layered.Source != deploytargets.FromBuiltIn && layered.Value != ""
}

// signGap is why Package cannot sign on a system, in words that say where to go.
func signGap(system string, facts targetFacts) string {
	switch system {
	case "darwin":
		if !facts.has("darwin.identity") && !facts.has("darwin.certificate") {
			return "To sign, set a signing identity in the macOS settings, under Signing."
		}
	case "windows":
		if !facts.has("windows.certificate") && !facts.has("windows.thumbprint") {
			return "To sign, set a certificate in the Windows settings, under Signing."
		}
	default:
		if !facts.has("linux.certificate") {
			return "To sign, set a PGP key file in the Linux settings, under Signing."
		}
		// Wake has no signer for these, and refuses a signed build that makes one.
		for _, format := range []string{"appimage", "void"} {
			if slices.Contains(facts.chosen, format) {
				return "Nothing signs an AppImage or a Void package. Turn them off to sign the others."
			}
		}
	}
	return ""
}

// notarizes reports a Mac build that Apple can be asked to notarise: a keychain
// profile, or the three parts of an API key.
func notarizes(system string, facts targetFacts) bool {
	return system == "darwin" && (facts.has("darwin.keychain_profile") ||
		facts.has("darwin.api_key") && facts.has("darwin.key_id") && facts.has("darwin.issuer_id"))
}

// setSigning writes the signed profile for this computer, or takes it out. Notarizing
// is asked for only when there is something to do it with, as Wake refuses otherwise.
func (e *Editor) setSigning(configPath, system string, on bool) error {
	if _, taken := signedTarget(configPath); taken {
		return fmt.Errorf("%s has a profile called %s that Sign did not write, so it has to be renamed first", wakeConfigName, signedProfile)
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	if on {
		facts := e.readTargetFacts()
		target := "{formats: [" + strings.Join(wakeFormatsFor(system, facts.chosen), ", ") + "], sign: true"
		if notarizes(system, facts) {
			target += ", notarize: true"
		}
		lines, err = setYAMLFlow(lines, signedTargets, "{"+system+"/"+runtime.GOARCH+": "+target+"}}")
		if err != nil {
			return err
		}
	} else {
		lines = removeYAMLValue(lines, signedTargets.block[:1], signedProfile)
	}
	document := strings.Join(lines, "\n")
	if document == string(data) {
		return nil
	}
	var parsed map[string]any
	if err := yaml.Unmarshal([]byte(document), &parsed); err != nil {
		return firstLineError(err)
	}
	return replaceFile(configPath, []byte(document))
}

// syncSigning keeps the signed profile making what the project now makes.
func (e *Editor) syncSigning(configPath string) error {
	if !signingOn(configPath) {
		return nil
	}
	return e.setSigning(configPath, runtime.GOOS, true)
}

// packageProject is Package: the signed profile while Sign is on, and otherwise
// everything the project chose, unsigned.
func (e *Editor) packageProject() {
	configPath := buildConfigPath(e.Path)
	if e.OnPackage == nil {
		return
	}
	if e.OnPackageProfile == nil || !signingOn(configPath) {
		e.OnPackage()
		return
	}
	if err := e.syncSigning(configPath); err != nil {
		e.report(err)
		return
	}
	e.OnPackageProfile(signedProfile)
}

// signWidgets is the last row of what Package makes: whether it signs it. A gap is
// said under the list, and the row opens the settings that close it.
func (e *Editor) signWidgets(list, section, configPath, system string) []*fluidui.Widget {
	const id = "settings:sign"
	row := packageFormat{label: "Sign", icon: lucide.ShieldCheck, tip: "Sign what Package makes, so that it opens on someone else's computer"}
	defs := []*fluidui.Widget{formatDivider(id+":divider", list)}
	if !wakeConfig(configPath) {
		only := &fluidui.Widget{ID: id + ":wake", Kind: fluidui.TextKind, Text: "Wake only", Size: 11, Tone: fluidui.ToneMuted, Tooltip: "In this project wails3 sign signs the app. A new project from wails3 init builds with Wake", Flex: &fluidui.FlexStyle{NoShrink: true}}
		return append(defs, formatRow(id, list, row, "", only, e.openRow(id, system))...)
	}
	on, gap := signingOn(configPath), signGap(system, e.readTargetFacts())
	flag := &fluidui.Widget{ID: id, Kind: fluidui.SwitchKind, Checked: on, Disabled: gap != "" && !on, Flex: &fluidui.FlexStyle{Width: fluidui.Px(32), Height: fluidui.Px(18), NoShrink: true}}
	flag.OnEvent = func(ev fluidui.Event) {
		if ev.Type != fluidui.Change {
			return
		}
		on, _ := ev.Value.(bool)
		e.deployDirty, e.targets.dirty = true, true // the switch goes back if nothing was saved
		label := "Turn signing off"
		if on {
			label = "Turn signing on"
		}
		if err := e.recordConfig(label, configPath, func() error { return e.setSigning(configPath, system, on) }); err != nil {
			e.report(err)
			return
		}
		e.Status = "Saved " + configName(configPath)
	}
	defs = append(defs, formatRow(id, list, row, id, flag, e.openRow(id, system))...)
	if gap != "" {
		// Off, it is what to do first. On, it is why Package will fail.
		ink := deployMuted
		if on {
			ink = deployProblem
		}
		defs = append(defs, deployNote(id+":gap", section, gap, ink))
	}
	return defs
}
