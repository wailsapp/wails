package constructor

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/deploytargets"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// A phone is a target like any other, with three differences that a person meets here.
// A project asks for one, because it makes wails.yaml say more. Nothing Package makes for
// a phone opens on this computer. And what Apple and Google want signed needs an account
// that no tool can set up, so these pages say what it takes rather than failing later.

// phonesOffered is whether Deploy offers iOS and Android at all. Constructor's projects
// are FluidUI, which has no phone backend yet: pkg/fluidui/window refuses to open a window on
// either, so a phone build would package and then exit with ErrUnsupportedPlatform. The
// phone pages below stay for when it has one, and this turns them back on.
const phonesOffered = false

// phoneFormat is what Package makes for a phone.
func phoneFormat(target string) string {
	if target == "ios" {
		return "ipa"
	}
	return "aab"
}

// addPhone makes a phone one of the project's targets, and opens its page.
func (e *Editor) addPhone(target deploytargets.Target, configPath string) {
	if err := e.recordConfig("Add "+target.Label, configPath, func() error { return addPhoneTarget(configPath, target.ID) }); err != nil {
		e.report(err)
		return
	}
	e.Status = "Added " + target.Label + " to " + configName(configPath)
	e.deployDirty, e.targets.dirty = true, true
	e.ShowTargets(target.ID)
}

// addPhoneWidgets is a phone's page until the project has it. Tools are not asked for
// here: a project can target a phone from a computer that cannot build for it yet.
func (e *Editor) addPhoneWidgets(target deploytargets.Target, facts targetFacts) []*fluidui.Widget {
	const about = "Your views and Go code stay as they are, and no files are added: Wake generates the %s project under .wails each time it builds. Adding it writes only %s to %s."
	id := "target:add:" + target.ID
	box := deployBox(id+":box", targetsForm, fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Percent(100)})
	defs := append([]*fluidui.Widget{box}, sectionHead(id, box.ID, target.Label+" is not a target of this project yet")...)
	generated, writes := "Gradle", "an android block"
	if target.ID == "ios" {
		generated, writes = "Xcode", "an ios block, and a profile that builds for a device,"
	}
	defs = append(defs, deployNote(id+":about", box.ID, fmt.Sprintf(about, generated, writes, configName(facts.configPath)), deployMuted))
	row := deployBox(id+":row", box.ID, fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 10, Width: fluidui.Percent(100), Height: fluidui.Px(30), NoShrink: true})
	defs = append(defs, row, &fluidui.Widget{ID: id, Parent: row.ID, Kind: fluidui.ButtonKind, Text: "Add " + target.Label, Icons: fluidui.IconSlots{Leading: lucide.Plus}, Flex: &fluidui.FlexStyle{Height: fluidui.Px(30), NoShrink: true}, OnEvent: clicked(func() { e.addPhone(target, facts.configPath) })})
	if missing := deploytargets.Needs(e.targets.report, e.toolSystem(), phoneFormat(target.ID), facts.project); len(missing) > 0 {
		needs := e.targets.needsButton(id+":needs", missing[0])
		needs.Parent = row.ID
		defs = append(defs, needs)
	}
	return defs
}

// phoneLead is what comes first on a phone's page, and whether it is all there is.
// Whatever state the project is in, a phone this computer can never build for says so
// first.
func (e *Editor) phoneLead(target deploytargets.Target, facts targetFacts) ([]*fluidui.Widget, bool) {
	var lead []*fluidui.Widget
	if note := e.phoneHostNote(target); note != "" {
		lead = append(lead, deployNote("target:phone-host", targetsForm, note, deployWarning))
	}
	switch {
	case facts.configPath == "":
		return lead, true
	case !facts.wake:
		return append(lead, deployNote("target:phone-note", targetsForm, target.Label+" builds with Wake, and this project builds with a Taskfile. wails3 migrate moves it to Wake.", deployMuted)), true
	case !projectHasTarget(facts.configPath, target.ID):
		return append(lead, e.addPhoneWidgets(target, facts)...), true
	}
	return append(lead, e.phoneActions(target, facts)...), false
}

// phoneHostGap is what keeps this computer from ever building for a phone, whatever is
// installed on it: Apple's tools for iOS run only on a Mac. It does not wait for the
// tools to be looked for, because nothing installed changes it.
func (e *Editor) phoneHostGap(target deploytargets.Target) (deploytargets.Missing, bool) {
	if target.ID != "ios" || e.toolSystem() == "darwin" {
		return deploytargets.Missing{}, false
	}
	name := "A Mac"
	if tool, ok := deploytargets.FindTool("mac"); ok && tool.Name != "" {
		name = tool.Name
		if tool.Short != "" {
			name = tool.Short
		}
	}
	return deploytargets.Missing{Tool: "mac", Reason: "Needs " + name}, true
}

// phoneHostNote says in a sentence what phoneHostGap is.
func (e *Editor) phoneHostNote(target deploytargets.Target) string {
	if _, ok := e.phoneHostGap(target); !ok {
		return ""
	}
	return target.Label + " apps are built on a Mac with Xcode, so this computer cannot build one. You can still add " + target.Label + " here and set it up, then build it on a Mac."
}

// iosSigningGap is what an .ipa lacks to be any use. Wake would make one without, but
// with nothing to say whose it is no device would install it.
func iosSigningGap(facts targetFacts) string {
	for _, id := range []string{"ios.identity", "ios.provisioning_profile"} {
		if field, known := deploytargets.Find(id); known && facts.layered(field).Value == "" {
			return "An .ipa needs a Signing identity and a Provisioning profile, below, or no device will install it. Build for Simulator needs neither"
		}
	}
	return ""
}

// androidSigningGap is what stands in the way of signing an .aab here. The password is
// read from Constructor's own environment, because Wake runs from it.
func (e *Editor) androidSigningGap(facts targetFacts) string {
	var credential string
	for _, id := range []string{"android.certificate", "android.key_alias", "android.credential"} {
		field, known := deploytargets.Find(id)
		if !known {
			continue
		}
		credential = facts.layered(field).Value
		if credential == "" {
			return "Package and sign needs a Keystore, a Key alias and a Password variable, below"
		}
	}
	getenv := os.Getenv
	if e.ToolHost != nil {
		getenv = e.ToolHost.Getenv
	}
	if getenv(credential) == "" {
		return credential + " is not set in the environment Constructor started in, so nothing can unlock the keystore"
	}
	return ""
}

// phoneActions is what can be made for a phone from here, with the reason for anything
// that cannot yet. Each comes back to the Pipeline to show what happens.
func (e *Editor) phoneActions(target deploytargets.Target, facts targetFacts) []*fluidui.Widget {
	if !facts.wake {
		return nil
	}
	id := "target:package"
	format := phoneFormat(target.ID)
	row := deployBox(id+":row", targetsForm, fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 10, Width: fluidui.Percent(100), Wrap: fluidui.Wrap})
	defs := []*fluidui.Widget{row}
	missing := deploytargets.Needs(e.targets.report, e.toolSystem(), format, facts.project)
	on := slices.Contains(facts.chosen, format)
	button := func(suffix, text string, icon lucide.Icon, variant fluidui.Variant, disabled bool, tip string, action func()) {
		defs = append(defs, &fluidui.Widget{ID: id + suffix, Parent: row.ID, Kind: fluidui.ButtonKind, Text: text, Icons: fluidui.IconSlots{Leading: icon}, Variant: variant, Disabled: disabled, Tooltip: tip, Flex: &fluidui.FlexStyle{Height: fluidui.Px(30), NoShrink: true}, OnEvent: clicked(func() {
			e.ShowTargets("")
			e.console.stopFirst("package", action)
		})})
	}
	blocked := len(missing) > 0
	offTip := ""
	if !on {
		offTip = "Turn on the " + format + " below"
	}
	var reason string
	switch target.ID {
	case "ios":
		reason = iosSigningGap(facts)
		if e.OnPackageProfile != nil {
			button("", "Package for iOS", lucide.Package, fluidui.Outline, !on || blocked || reason != "", offTip, func() {
				profile, err := deviceProfile(facts.configPath)
				if err != nil {
					e.report(err)
					return
				}
				e.OnPackageProfile(profile)
			})
		}
		if e.OnBuildTarget != nil {
			button(":simulator", "Build for Simulator", lucide.Hammer, fluidui.Outline, blocked, "Makes a .app for the iOS Simulator, to check that it builds. It needs no Apple account", func() { e.OnBuildTarget(targetArchitecture(target.ID)) })
		}
	case "android":
		reason = e.androidSigningGap(facts)
		if e.OnPackageTarget != nil {
			button("", "Package for Android", lucide.Package, fluidui.Outline, !on || blocked, offTip, func() { e.OnPackageTarget(targetArchitecture(target.ID), []string{format}) })
		}
		if e.OnSignTarget != nil {
			button(":sign", "Package and sign", lucide.ShieldCheck, fluidui.Outline, !on || blocked || reason != "", offTip, func() { e.OnSignTarget(targetArchitecture(target.ID), []string{format}) })
		}
	}
	if blocked {
		needs := e.targets.needsButton(id+":needs", missing[0])
		needs.Parent = row.ID
		defs = append(defs, needs)
	} else if reason != "" {
		defs = append(defs, deployNote(id+":reason", targetsForm, reason, deployMuted))
	}
	return defs
}

// phoneResultNote says what something made for a phone is for, and whether it is one.
// Nothing on this computer opens one, so no Open is offered.
func phoneResultNote(path string) (string, bool) {
	switch {
	case strings.HasSuffix(path, ".ipa"):
		return "For a device or the App Store. Apple's Transporter app sends it", true
	case strings.HasSuffix(path, ".signed.aab"):
		return "Signed, and ready to upload to Play Console", true
	case strings.HasSuffix(path, ".aab"):
		return "Not signed, so Play Console will refuse it", true
	case iosApplication(path):
		return "For the iOS Simulator: wails3 dev --target ios/arm64 runs it there", true
	}
	return "", false
}

// iosApplication reports a .app built for iOS, which keeps its Info.plist at the top. A
// Mac's keeps everything under Contents.
func iosApplication(path string) bool {
	if !strings.HasSuffix(path, ".app") {
		return false
	}
	_, err := os.Stat(filepath.Join(path, "Info.plist"))
	return err == nil
}
