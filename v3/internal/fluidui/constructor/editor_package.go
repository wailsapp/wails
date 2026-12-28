package constructor

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/deploytargets"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"golang.org/x/image/draw"
)

const (
	packageSection  = "package"
	packageKey      = "formats"
	iconPreview     = 92.
	iconChooseTall  = 26.
	backdropPreview = 71. // 540 × 380, the window a disk image opens in
	backdropHigh    = 50.
	formatRowTall   = 38.
	formatRowInset  = 12.
	formatIconWide  = 16.
	formatIconGap   = 10.
	openRowWide     = 20.
	idealIcon       = 512 // smaller than this looks soft on a Retina Dock
	backdropWidth   = 540
	backdropHeight  = 380
)

// packageFormat is something Package can make besides the app itself. key is its name
// in wails.yaml, and in build/config.yml, which wails3 tool package-formats reads for
// the Taskfile. tip is what is worth knowing about it before handing it to someone.
type packageFormat struct {
	key, label, suffix string
	icon               lucide.Icon
	tip                string
}

// allPackageFormats keeps the order the config file has them in.
var allPackageFormats = []string{"dmg", "nsis", "deb", "rpm", "archlinux", "appimage"}

// packageFormatsFor is what a computer can make. The others are left as they are in the
// file, for when the project is packaged on one that can.
func packageFormatsFor(system string) []packageFormat {
	switch system {
	case "darwin":
		return []packageFormat{{key: "dmg", label: "Disk image", suffix: ".dmg", icon: lucide.HardDrive}}
	case "windows":
		return []packageFormat{{key: "nsis", label: "Installer", suffix: ".exe", icon: lucide.Package}, {key: "msix", label: "MSIX", suffix: ".msix", icon: lucide.Package}}
	}
	const asks = "Asks the system for GTK, and for WebKitGTK if the app has a web view"
	return []packageFormat{
		{"deb", "Debian and Ubuntu", ".deb", lucide.Package, asks},
		{"rpm", "Fedora", ".rpm", lucide.Package, asks},
		{"archlinux", "Arch", ".pkg.tar.zst", lucide.Package, asks},
		{"void", "Void", ".xbps", lucide.Package, asks},
		{"appimage", "AppImage", "", lucide.Package, "Brings GTK with it, and WebKitGTK if the app has a web view"},
	}
}

// alwaysMade is what the formats are made from, so it cannot be left out.
func alwaysMade(system string) packageFormat {
	switch system {
	case "darwin":
		return packageFormat{label: "App", suffix: ".app", icon: lucide.AppWindow}
	case "windows":
		return packageFormat{label: "Program", suffix: ".exe", icon: lucide.AppWindow}
	}
	return packageFormat{label: "Program", icon: lucide.AppWindow}
}

// sharingNote is what happens to what Package makes on someone else's computer, in a
// few words and in full: with Sign off, on, and on with notarising. Unsigned, nothing
// needs saying on Linux beyond what the formats say.
func sharingNote(system string, wake, signed, notarized bool) (short, full string) {
	switch system {
	case "darwin":
		switch {
		case signed && notarized:
			return "Signed and notarised", "Signed with your identity and notarised by Apple, so it opens on someone else's Mac."
		case signed:
			return "Signed, not notarised", "Signed with your identity. Someone who downloads it is still warned until it is notarised: set a keychain profile or an API key in the macOS settings, under Notarising."
		}
		next := "run wails3 setup, then wails3 task darwin:sign:notarize."
		if wake {
			next = "run wails3 setup, then turn on Sign."
		}
		return "Signed for this Mac only", "Someone you send it to sees \"Not Opened\", with only Move to Trash and Done. To share it you need a Developer ID certificate and notarisation: " + next
	case "windows":
		if signed {
			return "Signed", "Signed with your certificate. SmartScreen can still warn about a certificate it has not seen much of."
		}
		return "Not signed", "An unsigned program gets a SmartScreen warning on someone else's computer."
	}
	if signed {
		return "Packages signed", "The packages are signed with your PGP key."
	}
	return "", ""
}

// chosenFormats is what build/config.yml asks for. A project without a package section
// gets everything, as wails3 tool package-formats says.
func chosenFormats(configPath string) ([]string, error) {
	if wakeConfig(configPath) {
		return chosenWakeFormats(configPath)
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}
	entries, _, _, found := configSection(strings.Split(string(data), "\n"), packageSection)
	if found {
		for _, entry := range entries {
			if entry.key == packageKey {
				return strings.Fields(entry.value), nil
			}
		}
	}
	return allPackageFormats, nil
}

func setFormat(configPath, format string, on bool) error {
	if wakeConfig(configPath) {
		return setWakeFormat(configPath, format, on)
	}
	chosen, err := chosenFormats(configPath)
	if err != nil {
		return err
	}
	var kept []string
	for _, known := range allPackageFormats {
		if known == format && on || known != format && slices.Contains(chosen, known) {
			kept = append(kept, known)
		}
	}
	return writeConfigValue(configPath, packageSection, packageKey, strings.Join(kept, " "))
}

// taskfileChoosesFormats is false in a project made before the choice existed, whose
// Taskfile makes everything whatever the config says.
func taskfileChoosesFormats(directory string) bool {
	data, err := os.ReadFile(filepath.Join(directory, "Taskfile.yml"))
	return err == nil && bytes.Contains(data, []byte("package-formats"))
}

// readPicture takes a picture to a file in the project, returning it as a PNG.
func readPicture(source string) ([]byte, image.Config, error) {
	data, err := os.ReadFile(source)
	if err != nil {
		return nil, image.Config{}, err
	}
	config, kind, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, config, fmt.Errorf("%s is not a PNG, JPEG or GIF", filepath.Base(source))
	}
	if kind == "png" {
		return data, config, nil
	}
	picture, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, config, fmt.Errorf("could not read %s: %w", filepath.Base(source), err)
	}
	var out bytes.Buffer
	if err := png.Encode(&out, picture); err != nil {
		return nil, config, err
	}
	return out.Bytes(), config, nil
}

// iconFile is where a project's icon is kept, as a path and as the project names it.
func iconFile(directory string) (string, string) {
	if WakeProject(directory) {
		return wakePicture(directory, wakeIconField, wakeIcon)
	}
	return filepath.Join(directory, "build", "appicon.png"), wakeIcon
}

// backdropFile is iconFile for what a disk image's window shows.
func backdropFile(directory string) (string, string) {
	if WakeProject(directory) {
		return wakePicture(directory, wakeBackgroundField, wakeBackground)
	}
	return filepath.Join(directory, "build", "darwin", "dmg-background.png"), wakeBackground
}

// setProjectIcon makes a picture the icon on every platform: Windows' and macOS's icons
// are generated from it when the project is next built. What it says is worth telling
// the person who chose the picture.
func setProjectIcon(directory, source string) (string, error) {
	data, config, err := readPicture(source)
	if err != nil {
		return "", err
	}
	if config.Width != config.Height {
		return "", fmt.Errorf("An app icon has to be square, and %s is %d × %d", filepath.Base(source), config.Width, config.Height)
	}
	path, name := iconFile(directory)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := replaceFile(path, data); err != nil {
		return "", err
	}
	if WakeProject(directory) {
		if err := nameWakePicture(directory, wakeIconField, name); err != nil {
			return "", err
		}
	} else if err := dropStockMacIcon(directory); err != nil {
		return "", err
	}
	if config.Width < idealIcon {
		return fmt.Sprintf("Saved %s. At %d px it will look soft: 1024 is best", name, config.Width), nil
	}
	return "Saved " + name, nil
}

// ownMacIcon reports a Mac icon from Icon Composer, which macOS uses instead of the
// picture. The Wails logo a project may have been made with does not count, and Wake
// goes by the picture alone.
func ownMacIcon(directory string) bool {
	if WakeProject(directory) {
		return false
	}
	entries, err := os.ReadDir(filepath.Join(directory, "build", "appicon.icon", "Assets"))
	if err != nil {
		return false
	}
	return len(entries) != 1 || entries[0].Name() != "wails_icon_vector.svg"
}

// dropStockMacIcon removes the Wails logo a project may have been made with, which would
// otherwise stay the Mac icon. Someone's own Icon Composer file is theirs, and stays.
func dropStockMacIcon(directory string) error {
	folder := filepath.Join(directory, "build", "appicon.icon")
	if _, err := os.Stat(folder); err != nil || ownMacIcon(directory) {
		return nil
	}
	if err := os.RemoveAll(folder); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(directory, "build", "darwin", "Assets.car")); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// setBackdrop makes a picture what a disk image's window shows. The window does not
// fit itself to the picture, so one of another size is cut off or leaves a gap.
func setBackdrop(directory, source string) (string, error) {
	data, config, err := readPicture(source)
	if err != nil {
		return "", err
	}
	path, name := backdropFile(directory)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := replaceFile(path, data); err != nil {
		return "", err
	}
	if WakeProject(directory) {
		if err := nameWakePicture(directory, wakeBackgroundField, name); err != nil {
			return "", err
		}
	}
	if config.Width != backdropWidth || config.Height != backdropHeight {
		return fmt.Sprintf("Saved %s. It is %d × %d, and the window is %d × %d", name, config.Width, config.Height, backdropWidth, backdropHeight), nil
	}
	return "Saved " + name, nil
}

// deployPicture keeps a preview for as long as its file does not change, because the
// form is rebuilt each time its width does.
type deployPicture struct {
	changed time.Time
	size    int64
	bitmap  *fluidui.Bitmap
}

// preview scales a picture to what the panel shows, at twice that for a Retina screen.
func (e *Editor) preview(path string, width, height float64) *fluidui.Bitmap {
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	if kept, ok := e.deployPictures[path]; ok && kept.changed.Equal(info.ModTime()) && kept.size == info.Size() {
		return kept.bitmap
	}
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	picture, _, err := image.Decode(file)
	if err != nil {
		return nil
	}
	scaled := image.NewRGBA(image.Rect(0, 0, int(width*2), int(height*2)))
	draw.CatmullRom.Scale(scaled, scaled.Bounds(), picture, picture.Bounds(), draw.Over, nil)
	bitmap, err := fluidui.NewBitmap(scaled)
	if err != nil {
		return nil
	}
	if e.deployPictures == nil {
		e.deployPictures = map[string]deployPicture{}
	}
	e.deployPictures[path] = deployPicture{info.ModTime(), info.Size(), bitmap}
	return bitmap
}

// choosePicture asks for a picture, and puts it in the project with save.
func (e *Editor) choosePicture(directory string, save func(directory, source string) (string, error)) {
	if e.OnChooseImage == nil {
		return
	}
	e.OnChooseImage(func(path string) {
		note, err := save(directory, path)
		if err != nil {
			e.Status = "Could not use that picture: " + err.Error()
			e.packageProblem = err.Error()
		} else {
			e.Status = note
			e.packageProblem = ""
		}
		e.deployDirty = true
	})
}

// pictureSlot shows a picture the person chose, or holds its place until they have,
// so that the form looks the same with one as without. It is an outlined box either way.
func (e *Editor) pictureSlot(id, parent, path string, width, height, radius float64) []*fluidui.Widget {
	slot := deployBox(id+":slot", parent, fluidui.FlexStyle{Width: fluidui.Px(width), Height: fluidui.Px(height), NoShrink: true, AlignItems: fluidui.AlignCenter, Justify: fluidui.JustifyCenter})
	slot.Variant = fluidui.Outline
	slot.ClipContent = true
	if bitmap := e.preview(path, width, height); bitmap != nil {
		return []*fluidui.Widget{slot, {ID: id + ":preview", Parent: slot.ID, Kind: fluidui.ImageKind, Image: bitmap, ImageFit: fluidui.ImageContain, ImageRadius: radius, Flex: &fluidui.FlexStyle{Width: fluidui.Px(width), Height: fluidui.Px(height), NoShrink: true}}}
	}
	return []*fluidui.Widget{slot, {ID: id + ":empty", Parent: slot.ID, Kind: fluidui.IconKind, Glyph: lucide.Image, Flex: &fluidui.FlexStyle{Width: fluidui.Px(20), Height: fluidui.Px(20), NoShrink: true}}}
}

// iconWidgets is the icon and what changes it, the anchor of the form.
func (e *Editor) iconWidgets(parent, directory string) []*fluidui.Widget {
	icon, _ := iconFile(directory)
	box := deployBox("deploy:icon", parent, fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Width: fluidui.Px(iconPreview), NoShrink: true})
	tip := "Square PNG or JPEG. 1024 × 1024 is best. The one picture for every platform"
	if ownMacIcon(directory) {
		tip = "For Windows and Linux. Square PNG or JPEG, 1024 × 1024 is best"
	}
	label := "Change…"
	if _, err := os.Stat(icon); err != nil {
		label = "Choose…"
	}
	defs := append([]*fluidui.Widget{box}, e.pictureSlot("settings:icon", box.ID, icon, iconPreview, iconPreview, 8)...)
	return append(defs, &fluidui.Widget{ID: "settings:icon", Parent: box.ID, Kind: fluidui.ButtonKind, Text: label, Variant: fluidui.Outline, Disabled: e.OnChooseImage == nil, Tooltip: tip,
		Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(iconChooseTall), NoShrink: true}, OnEvent: clicked(func() { e.choosePicture(directory, setProjectIcon) })})
}

// iconNotes is what changes what someone does about the icon: why a picture was refused,
// and that macOS is looking at another one.
func (e *Editor) iconNotes(parent, directory string) []*fluidui.Widget {
	var notes []*fluidui.Widget
	if ownMacIcon(directory) {
		notes = append(notes, deployNote("settings:icon:note", parent, "macOS uses build/appicon.icon, from Icon Composer.", deployMuted))
	}
	if e.packageProblem != "" {
		notes = append(notes, deployNote("settings:package-problem", parent, e.packageProblem, deployProblem))
	}
	return notes
}

// formatRow is one line of what Package makes: what it is, then trailing at the end of
// the line, where each row keeps its state.
func formatRow(id, parent string, format packageFormat, labelled string, trailing ...*fluidui.Widget) []*fluidui.Widget {
	row := deployBox(id+":row", parent, fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: formatIconGap, Width: fluidui.Percent(100), Height: fluidui.Px(formatRowTall), Padding: fluidui.Edges{Left: formatRowInset, Right: formatRowInset}, NoShrink: true})
	icon := &fluidui.Widget{ID: id + ":icon", Parent: row.ID, Kind: fluidui.IconKind, Glyph: format.icon, Flex: &fluidui.FlexStyle{Width: fluidui.Px(formatIconWide), Height: fluidui.Px(formatIconWide), NoShrink: true}}
	name := deployBox(id+":name", row.ID, fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 6, Grow: 1, MinWidth: fluidui.Px(0)})
	label := fluidui.Element{Widget: &fluidui.Widget{ID: id + ":label", Parent: name.ID, Kind: fluidui.TextKind, Text: format.label, Size: 13, Weight: 500, Tooltip: format.tip, Truncate: true, Flex: &fluidui.FlexStyle{NoShrink: true}}}
	if labelled != "" {
		label = label.For(labelled)
	}
	defs := []*fluidui.Widget{row, icon, name, label.Widget}
	if format.suffix != "" {
		defs = append(defs, &fluidui.Widget{ID: id + ":suffix", Parent: name.ID, Kind: fluidui.TextKind, Text: format.suffix, Size: 11, Tone: fluidui.ToneMuted, Truncate: true, Flex: &fluidui.FlexStyle{MinWidth: fluidui.Px(0), Shrink: 1}})
	}
	for _, w := range trailing {
		w.Parent = row.ID
		defs = append(defs, w)
	}
	return defs
}

func formatDivider(id, parent string) *fluidui.Widget {
	return &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.SeparatorKind, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(1), NoShrink: true}}
}

// packageWidgets is what Package makes on this computer: the app, which it always makes,
// and a switch for each package. A row opens the settings it has, and those of the
// other platforms, the defaults and the tools come after it.
func (e *Editor) packageWidgets(parent, directory, configPath, system string) []*fluidui.Widget {
	section := deployBox("deploy:package", parent, fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Percent(100)})
	defs := []*fluidui.Widget{section, {ID: "settings:package", Parent: section.ID, Kind: fluidui.TextKind, Text: "Package makes", Size: 12, Weight: 600}}
	chosen, err := chosenFormats(configPath)
	if err != nil {
		return append(defs, deployNote("settings:format-error", section.ID, "Could not read "+configName(configPath)+": "+err.Error(), deployProblem))
	}
	list := deployBox("deploy:formats", section.ID, fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100)})
	list.Variant = fluidui.Outline
	defs = append(defs, list)
	always := &fluidui.Widget{ID: "settings:always", Kind: fluidui.TextKind, Text: "Always", Size: 11, Tone: fluidui.ToneMuted, Tooltip: "What the packages are made from, so it cannot be left out", Flex: &fluidui.FlexStyle{NoShrink: true}}
	defs = append(defs, formatRow("settings:format:app", list.ID, alwaysMade(system), "", always, e.openRow("settings:format:app", system))...)
	wake := wakeConfig(configPath)
	manages := wake || taskfileChoosesFormats(directory)
	project := e.readTargetProject(configPath)
	for _, format := range packageFormatsFor(system) {
		if !wake && !slices.Contains(allPackageFormats, format.key) {
			continue
		}
		id := "settings:format:" + format.key
		on := !manages || slices.Contains(chosen, format.key)
		missing := e.needsOf(format.key, project)
		flag := e.formatSwitch(id, format.key, on, !manages || len(missing) > 0 && !on, configPath)
		var trailing []*fluidui.Widget
		if len(missing) > 0 {
			trailing = append(trailing, e.targets.needsButton(id+":needs", missing[0]))
		}
		defs = append(defs, formatDivider(id+":divider", list.ID))
		defs = append(defs, formatRow(id, list.ID, format, id, append(trailing, flag, e.openRow(id, system))...)...)
	}
	defs = append(defs, e.signWidgets(list.ID, section.ID, configPath, system)...)
	if !manages {
		defs = append(defs, deployNote("settings:format-note", section.ID, "This project's Taskfile makes all of these. A new project lets you choose.", deployMuted))
	}
	signed := signingOn(configPath)
	if short, full := sharingNote(system, wake, signed, signed && notarizes(system, e.readTargetFacts())); short != "" {
		defs = append(defs, e.sharingWidgets(section.ID, short, full)...)
	}
	return append(defs, e.otherTargetWidgets(section.ID, configPath, chosen, project, system)...)
}

// readTargetProject is what about a project changes what its targets need.
func (e *Editor) readTargetProject(configPath string) deploytargets.Project {
	if wakeConfig(configPath) {
		if document, err := readTargetValues(configPath); err == nil {
			return manifestProject(document)
		}
	}
	return deploytargets.Project{}
}

// manifestProject reads from a project's manifest what changes what its targets need.
func manifestProject(document map[string]any) deploytargets.Project {
	var project deploytargets.Project
	about, _ := document["project"].(map[string]any)
	project.Native, _ = about["native"].(bool)
	_, project.RuntimeRoot = placeValue(document, deploytargets.Place{Block: []string{"packages", "appimage"}, Key: "runtime_root"})
	nsis := func(key string) any {
		value, _ := placeValue(document, deploytargets.Place{Block: []string{"packages", "nsis"}, Key: key})
		return value
	}
	language, _ := nsis("language").(string)
	defines, _ := nsis("defines").(map[string]any)
	template, _ := nsis("template").(string)
	project.NSIS = template != "" || len(defines) > 0 || language != "" && !strings.EqualFold(language, "English")
	project.GoOnly = goOnlySystems(document)
	return project
}

// goOnlySystems are the desktop systems a project builds without cgo. A target's own
// environment replaces the build's, as it does in Wake's planner; of a system's targets,
// the first that sets an environment speaks for it.
func goOnlySystems(document map[string]any) map[string]bool {
	off := func(environment any) (bool, bool) {
		values, ok := environment.(map[string]any)
		if !ok {
			return false, false
		}
		cgo, set := values["CGO_ENABLED"]
		return set && fmt.Sprint(cgo) == "0", true
	}
	build, _ := placeValue(document, deploytargets.Place{Block: []string{"build"}, Key: "environment"})
	buildOff, _ := off(build)
	targets, _ := document["targets"].(map[string]any)
	names := slices.Sorted(maps.Keys(targets))
	systems := map[string]bool{}
	for _, system := range []string{"darwin", "linux"} {
		systems[system] = buildOff
		for _, name := range names {
			if !strings.HasPrefix(name, system+"/") {
				continue
			}
			target, _ := targets[name].(map[string]any)
			if isOff, set := off(target["environment"]); set {
				systems[system] = isOff
				break
			}
		}
	}
	return systems
}

// openRow is the end of a row, which opens a page of settings.
func (e *Editor) openRow(id, page string) *fluidui.Widget {
	return &fluidui.Widget{ID: id + ":open", Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.ChevronRight}, Tooltip: "Settings", Flex: &fluidui.FlexStyle{Width: fluidui.Px(openRowWide), Height: fluidui.Px(24), NoShrink: true}, OnEvent: clicked(func() { e.ShowTargets(page) })}
}

// otherTargetWidgets lists the platforms this computer is not, each with what stands in
// its way, then the defaults and the tools that everything shares.
func (e *Editor) otherTargetWidgets(parent, configPath string, chosen []string, project deploytargets.Project, system string) []*fluidui.Widget {
	list := deployBox("deploy:targets", parent, fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100)})
	list.Variant = fluidui.Outline
	defs := []*fluidui.Widget{
		{ID: "settings:targets", Parent: parent, Kind: fluidui.TextKind, Text: "Other targets", Size: 12, Weight: 600, Flex: &fluidui.FlexStyle{Margin: fluidui.Edges{Top: 8}}},
		list,
	}
	first := true
	var phones []string // added, and not made by Package
	row := func(id, page string, format packageFormat, trailing ...*fluidui.Widget) {
		if !first {
			defs = append(defs, formatDivider(id+":divider", list.ID))
		}
		first = false
		defs = append(defs, formatRow(id, list.ID, format, id+":open", append(trailing, e.openRow(id, page))...)...)
	}
	for _, target := range e.targetsShown(configPath) {
		if target.ID == system {
			continue
		}
		id := "settings:target:" + target.ID
		// A phone only a Mac builds for is shown greyed out here, saying why: it is
		// neither added nor opened.
		if missing, gap := e.phoneHostGap(target); gap {
			from := len(defs)
			row(id, target.ID, packageFormat{label: target.Label, icon: lucide.MonitorSmartphone, tip: target.Label + " apps are built on a Mac"},
				&fluidui.Widget{ID: id + ":needs", Kind: fluidui.TextKind, Text: missing.Reason, Size: 11, Tone: fluidui.ToneMuted, Flex: &fluidui.FlexStyle{NoShrink: true}})
			for _, w := range defs[from:] {
				if w.ID == id+":label" || w.ID == id+":icon" || w.ID == id+":open" {
					w.Disabled = true
				}
			}
			continue
		}
		if target.Mobile && !projectHasTarget(configPath, target.ID) {
			row(id, target.ID, packageFormat{label: target.Label, icon: lucide.MonitorSmartphone}, e.phoneOffer(id, target, configPath))
			continue
		}
		if target.Mobile {
			phones = append(phones, target.Label)
		}
		var trailing []*fluidui.Widget
		count := 0
		var missing []deploytargets.Missing
		for _, format := range chosen {
			if deploytargets.FormatFor[format] == target.ID {
				count++
				missing = append(missing, e.needsOf(format, project)...)
			}
		}
		if len(missing) > 0 {
			trailing = append(trailing, e.targets.needsButton(id+":needs", missing[0]))
		} else {
			text := chosenCount(count)
			if count > 0 && e.targets.checking > 0 {
				text = "Checking the tools for " + target.Label + "…" // what each tool lacks arrives one by one, and "on" would be a guess
			}
			trailing = append(trailing, &fluidui.Widget{ID: id + ":count", Kind: fluidui.TextKind, Text: text, Size: 11, Tone: fluidui.ToneMuted, Flex: &fluidui.FlexStyle{NoShrink: true}})
		}
		row(id, target.ID, packageFormat{label: target.Label, icon: lucide.MonitorSmartphone}, trailing...)
	}
	row("settings:target:defaults", pageDefaults, packageFormat{label: "Your defaults", icon: lucide.Settings2})
	row("settings:target:tools", pageTools, packageFormat{label: "Tools", icon: lucide.Wrench})
	if len(phones) > 0 {
		defs = append(defs, deployNote("settings:phones-note", parent, phonesNote(phones), deployMuted))
	}
	return defs
}

// phonesNote says that Package leaves the phones out, which it otherwise does silently.
func phonesNote(phones []string) string {
	names, each := strings.Join(phones, " and "), "Each has"
	if len(phones) == 1 {
		each = "It has"
	}
	return "Package leaves out " + names + ". " + each + " its own Package button on its page: open its row above."
}

// phoneOffer is the end of the row of a phone the project does not have: one click, or
// for a project a phone cannot be added to, why not.
func (e *Editor) phoneOffer(id string, target deploytargets.Target, configPath string) *fluidui.Widget {
	if !wakeConfig(configPath) {
		return &fluidui.Widget{ID: id + ":wake", Kind: fluidui.TextKind, Text: "Wake only", Size: 11, Tone: fluidui.ToneMuted, Flex: &fluidui.FlexStyle{NoShrink: true}}
	}
	return &fluidui.Widget{ID: id + ":add", Kind: fluidui.ButtonKind, Text: "Add", Size: 11, Variant: fluidui.Outline, Tooltip: "Make " + target.Label + " a target of this project", Flex: &fluidui.FlexStyle{Height: fluidui.Px(24), NoShrink: true}, OnEvent: clicked(func() { e.addPhone(target, configPath) })}
}

func chosenCount(count int) string {
	switch count {
	case 0:
		return "Off"
	case 1:
		return "1 on"
	}
	return fmt.Sprintf("%d on", count)
}

// backdropWidgets is what a disk image's window shows, in its settings.
func (e *Editor) backdropWidgets(parent, directory string) []*fluidui.Widget {
	row := deployBox("deploy:backdrop", parent, fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 12, Width: fluidui.Percent(100)})
	backdrop, _ := backdropFile(directory)
	defs := append([]*fluidui.Widget{row}, e.pictureSlot("settings:backdrop", row.ID, backdrop, backdropPreview, backdropHigh, 4)...)
	column := deployBox("deploy:backdrop:text", row.ID, fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Grow: 1, MinWidth: fluidui.Px(0)})
	label := "Change…"
	if _, err := os.Stat(backdrop); err != nil {
		label = "Choose…"
	}
	return append(defs, column,
		&fluidui.Widget{ID: "settings:backdrop:label", Parent: column.ID, Kind: fluidui.TextKind, Text: "Window background", Size: 11, Weight: 500, Flex: &fluidui.FlexStyle{Height: fluidui.Px(16), NoShrink: true}},
		&fluidui.Widget{ID: "settings:backdrop", Parent: column.ID, Kind: fluidui.ButtonKind, Text: label, Variant: fluidui.Outline, Disabled: e.OnChooseImage == nil, Tooltip: "What the disk image's window shows. 540 × 380 fits it",
			Flex: &fluidui.FlexStyle{Width: fluidui.Px(92), Height: fluidui.Px(iconChooseTall), NoShrink: true}, OnEvent: clicked(func() { e.choosePicture(directory, setBackdrop) })})
}

// sharingWidgets says in a line what the person would otherwise find out from someone
// they sent the app to. The line holds the rest as a tooltip.
func (e *Editor) sharingWidgets(parent, short, full string) []*fluidui.Widget {
	row := deployBox("deploy:sharing", parent, fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 6, Width: fluidui.Percent(100), Height: fluidui.Px(18), NoShrink: true})
	options := fluidui.TooltipOptions{MaxWidth: 300}
	return []*fluidui.Widget{row,
		{ID: "settings:sharing:icon", Parent: row.ID, Kind: fluidui.IconKind, Glyph: lucide.Info, Flex: &fluidui.FlexStyle{Width: fluidui.Px(13), Height: fluidui.Px(13), NoShrink: true}},
		{ID: "settings:sharing", Parent: row.ID, Kind: fluidui.TextKind, Text: short, Size: 11, Tone: fluidui.ToneMuted, Tooltip: full, TooltipOptions: &options},
	}
}
