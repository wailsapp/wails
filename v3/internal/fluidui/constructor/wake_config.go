package constructor

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// A Wake project keeps what Deploy edits in wails.yaml. As with build/config.yml the
// file is someone's, so it is read and changed a line at a time, and a value that is
// written some other way is left for them to change. It is only a little deeper: a
// value here is found by the blocks it sits in.

const (
	wakeConfigName = "wails.yaml"
	wakeIcon       = "build/appicon.png"
	wakeBackground = "build/darwin/dmg-background.png"
)

// wakeConfig reports a project configuration that is Wake's.
func wakeConfig(path string) bool { return filepath.Base(path) == wakeConfigName }

// WakeProject reports a project that builds with Wake rather than a Taskfile.
func WakeProject(directory string) bool {
	info, err := os.Stat(filepath.Join(directory, wakeConfigName))
	return err == nil && !info.IsDir()
}

// configName is the configuration as a person would name it.
func configName(path string) string {
	if wakeConfig(path) {
		return wakeConfigName
	}
	return "build/config.yml"
}

// configDirectory is the project a configuration belongs to.
func configDirectory(path string) string {
	if wakeConfig(path) {
		return filepath.Dir(path)
	}
	return filepath.Dir(filepath.Dir(path))
}

// wakeField is where Wake reads a value.
type wakeField struct {
	block []string
	key   string
}

var linuxPackages = []string{"deb", "rpm", "archlinux"}

// wakeFields maps the form's values to the file. A Linux package names its own
// maintainer, and the form has one for all of them.
func wakeFields(key string) []wakeField {
	project := []string{"project"}
	switch key {
	case "productName":
		return []wakeField{{project, "product_name"}}
	case "companyName":
		return []wakeField{{project, "company"}}
	case "productIdentifier":
		return []wakeField{{project, "identifier"}}
	case "version", "description", "copyright", "comments":
		return []wakeField{{project, key}}
	case "maintainer":
		fields := make([]wakeField, 0, len(linuxPackages))
		for _, format := range linuxPackages {
			fields = append(fields, wakeField{[]string{"packages", format}, "maintainer"})
		}
		return fields
	}
	return nil
}

// wakeFormatPlatform is the block that lists a format.
var wakeFormatPlatform = map[string]string{"dmg": "darwin", "nsis": "windows", "msix": "windows", "deb": "linux", "rpm": "linux", "archlinux": "linux", "void": "linux", "appimage": "linux", "ipa": "ios", "aab": "android"}

// wakePackageFormats is what wails.yaml can list, in the order the form keeps.
var wakePackageFormats = []string{"dmg", "nsis", "msix", "deb", "rpm", "archlinux", "void", "appimage", "ipa", "aab"}

// wakeDefaultFormats is what Wake makes for a platform that lists none.
var wakeDefaultFormats = map[string][]string{"darwin": {"dmg"}, "windows": {"nsis"}, "linux": {"appimage"}, "ios": {"ipa"}, "android": {"aab"}}

var yamlEntry = regexp.MustCompile(`^([ \t]*)([A-Za-z][A-Za-z0-9_-]*):([ \t]*)(.*)$`)

func indentOf(line string) int { return len(line) - len(strings.TrimLeft(line, " \t")) }

func skippedLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	return trimmed == "" || strings.HasPrefix(trimmed, "#")
}

// yamlScope is the lines of a block, without its header.
type yamlScope struct{ first, end, indent int }

// subBlock finds a block in a scope. header is its line, whose value may be flow text.
func subBlock(lines []string, scope yamlScope, name string) (inner yamlScope, header int, found bool) {
	for i := scope.first; i < scope.end; i++ {
		match := yamlEntry.FindStringSubmatch(strings.TrimRight(lines[i], "\r"))
		if match == nil || skippedLine(lines[i]) || len(match[1]) != scope.indent || match[2] != name {
			continue
		}
		end := i + 1
		child := -1
		for ; end < scope.end; end++ {
			if skippedLine(lines[end]) {
				continue
			}
			if indentOf(lines[end]) <= scope.indent {
				break
			}
			if child < 0 {
				child = indentOf(lines[end])
			}
		}
		if child < 0 {
			child = scope.indent + 2
		}
		return yamlScope{i + 1, end, child}, i, true
	}
	return yamlScope{}, 0, false
}

func findBlock(lines []string, path []string) (yamlScope, bool) {
	scope := yamlScope{0, len(lines), 0}
	for _, name := range path {
		inner, _, found := subBlock(lines, scope, name)
		if !found {
			return yamlScope{}, false
		}
		scope = inner
	}
	return scope, true
}

// entryIn finds a key directly in a scope.
func entryIn(lines []string, scope yamlScope, key string) (infoLine, bool) {
	for i := scope.first; i < scope.end; i++ {
		line := lines[i]
		if skippedLine(line) {
			continue
		}
		match := yamlEntry.FindStringSubmatchIndex(strings.TrimRight(line, "\r"))
		if match == nil || indentOf(line) != scope.indent || line[match[4]:match[5]] != key {
			continue
		}
		start := match[8]
		value, length, supported := splitInfoValue(line[start:])
		entry := infoLine{index: i, key: key, value: value, start: start, end: start + length}
		// A value with nothing on its line continues below it, as a list does.
		if !supported || value == "" && start+length >= len(strings.TrimRight(line, "\r")) && continuesBelow(lines, i, scope) {
			entry.start = -1
		}
		return entry, true
	}
	return infoLine{}, false
}

func continuesBelow(lines []string, at int, scope yamlScope) bool {
	for i := at + 1; i < scope.end; i++ {
		if skippedLine(lines[i]) {
			continue
		}
		trimmed := strings.TrimSpace(lines[i])
		return indentOf(lines[i]) > scope.indent || strings.HasPrefix(trimmed, "- ") && indentOf(lines[i]) == scope.indent
	}
	return false
}

func readWakeValue(data string, field wakeField) string {
	lines := strings.Split(data, "\n")
	scope, found := findBlock(lines, field.block)
	if !found {
		return ""
	}
	entry, found := entryIn(lines, scope, field.key)
	if !found || entry.start < 0 {
		return ""
	}
	return entry.value
}

// readWakeInfo is readBuildInfo for wails.yaml.
func readWakeInfo(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n")
	if _, found := findBlock(lines, []string{"project"}); !found {
		return nil, fmt.Errorf("%s has no project section", wakeConfigName)
	}
	values := map[string]string{}
	for _, key := range []string{"productName", "companyName", "productIdentifier", "version", "description", "copyright", "comments", "maintainer"} {
		values[key] = readWakeValue(string(data), wakeFields(key)[0])
	}
	return values, nil
}

// setYAMLValue changes one value in the lines, and leaves every other byte as it was.
// raw is written as it stands, and other text is quoted.
func setYAMLValue(lines []string, field wakeField, value string, raw bool) ([]string, error) {
	text := value
	if !raw {
		text = strconv.Quote(value)
	}
	scope := yamlScope{0, len(lines), 0}
	for depth, name := range field.block {
		inner, header, found := subBlock(lines, scope, name)
		if !found {
			return insertBlock(lines, scope, field.block[depth:], field.key, text), nil
		}
		// `deb: {}` is a block with nothing in it yet.
		content := strings.TrimRight(lines[header], "\r")
		match := yamlEntry.FindStringSubmatch(content)
		if rest, _, _ := splitInfoValue(match[4]); rest == "{}" {
			at := strings.LastIndex(content, "{}")
			ending := ""
			if strings.HasSuffix(lines[header], "\r") {
				ending = "\r"
			}
			lines[header] = strings.TrimRight(content[:at], " \t") + content[at+2:] + ending
		} else if rest != "" {
			return nil, fmt.Errorf("%s in %s is written on one line, so it has to be edited there", name, wakeConfigName)
		}
		scope = inner
	}
	entry, found := entryIn(lines, scope, field.key)
	if !found {
		return insertEntry(lines, scope, field.key, text), nil
	}
	if entry.start < 0 {
		return nil, fmt.Errorf("%s in %s runs over several lines, so it has to be edited there", field.key, wakeConfigName)
	}
	line, space := lines[entry.index], ""
	if line[entry.start-1] == ':' {
		space = " "
	}
	lines[entry.index] = line[:entry.start] + space + text + line[entry.end:]
	return lines, nil
}

// lastContent is the line a block's new entry follows, so that blank lines and
// comments that lead to whatever is next stay with it.
func lastContent(lines []string, scope yamlScope) int {
	at := scope.first - 1
	for i := scope.first; i < scope.end; i++ {
		if !skippedLine(lines[i]) {
			at = i
		}
	}
	return at
}

func lineEnding(lines []string) string {
	if len(lines) > 0 && strings.HasSuffix(lines[0], "\r") {
		return "\r"
	}
	return ""
}

func insertEntry(lines []string, scope yamlScope, key, text string) []string {
	at := lastContent(lines, scope) + 1
	added := strings.Repeat(" ", scope.indent) + key + ": " + text + lineEnding(lines)
	return slices.Insert(lines, at, added)
}

// insertBlock adds blocks that are missing, with the entry inside them.
func insertBlock(lines []string, scope yamlScope, path []string, key, text string) []string {
	ending := lineEnding(lines)
	var added []string
	if scope.indent == 0 {
		// A section of its own, at the end of the file.
		for len(lines) > 0 && strings.TrimRight(lines[len(lines)-1], "\r") == "" {
			lines = lines[:len(lines)-1]
		}
		scope.end = len(lines)
	}
	indent := scope.indent
	for _, name := range path {
		added = append(added, strings.Repeat(" ", indent)+name+":"+ending)
		indent += 2
	}
	added = append(added, strings.Repeat(" ", indent)+key+": "+text+ending)
	at := lastContent(lines, scope) + 1
	if scope.indent == 0 {
		at = len(lines)
		lines = append(lines, added...)
		return append(lines, "")
	}
	return slices.Insert(lines, at, added...)
}

// writeWakeInfo is writeBuildInfo for wails.yaml.
func writeWakeInfo(path, key, value string) error {
	fields := wakeFields(key)
	if len(fields) == 0 {
		return fmt.Errorf("%s has no %s", wakeConfigName, key)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	for _, field := range fields {
		if lines, err = setYAMLValue(lines, field, value, false); err != nil {
			return err
		}
	}
	return replaceFile(path, []byte(strings.Join(lines, "\n")))
}

// listedFormats reads a platform's list, however it is written. ok is false when the
// platform has none.
func listedFormats(lines []string, platform string) (formats []string, ok bool) {
	scope, found := findBlock(lines, []string{platform})
	if !found {
		return nil, false
	}
	for i := scope.first; i < scope.end; i++ {
		match := yamlEntry.FindStringSubmatch(strings.TrimRight(lines[i], "\r"))
		if match == nil || skippedLine(lines[i]) || len(match[1]) != scope.indent || match[2] != "formats" {
			continue
		}
		value, _, _ := splitInfoValue(match[4])
		if strings.HasPrefix(value, "[") {
			for _, name := range strings.Split(strings.Trim(value, "[]"), ",") {
				if name = strings.Trim(strings.TrimSpace(name), `"'`); name != "" {
					formats = append(formats, name)
				}
			}
			return formats, true
		}
		for _, line := range lines[i+1 : scope.end] {
			if skippedLine(line) {
				continue
			}
			item, isItem := strings.CutPrefix(strings.TrimSpace(line), "- ")
			if !isItem {
				break
			}
			value, _, _ := splitInfoValue(item)
			formats = append(formats, value)
		}
		return formats, true
	}
	return nil, false
}

// chosenWakeFormats is what every platform makes, in the order the form keeps.
func chosenWakeFormats(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n")
	var chosen []string
	for _, platform := range []string{"darwin", "windows", "linux", "ios", "android"} {
		formats, ok := listedFormats(lines, platform)
		if !ok {
			// A phone is only a target for a project that says something about it.
			if _, has := findBlock(lines, []string{platform}); !has && (platform == "ios" || platform == "android") {
				continue
			}
			formats = wakeDefaultFormats[platform]
		}
		chosen = append(chosen, formats...)
	}
	return slices.DeleteFunc(slices.Clone(wakePackageFormats), func(known string) bool { return !slices.Contains(chosen, known) }), nil
}

// setWakeFormat changes one platform's list, which is the one Wake reads for it.
func setWakeFormat(path, format string, on bool) error {
	platform, known := wakeFormatPlatform[format]
	if !known {
		return fmt.Errorf("%s has no format %s", wakeConfigName, format)
	}
	chosen, err := chosenWakeFormats(path)
	if err != nil {
		return err
	}
	var kept []string
	for _, candidate := range wakePackageFormats {
		if wakeFormatPlatform[candidate] == platform && (candidate == format && on || candidate != format && slices.Contains(chosen, candidate)) {
			kept = append(kept, candidate)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines, err := setYAMLValue(strings.Split(string(data), "\n"), wakeField{[]string{platform}, "formats"}, "["+strings.Join(kept, ", ")+"]", true)
	if err != nil {
		return err
	}
	return replaceFile(path, []byte(strings.Join(lines, "\n")))
}

// iosDeviceProfile is the profile Package for iOS builds. Wake asks a profile where an
// iOS target is headed, and has no flag for it, and a device is what an .ipa is for.
const iosDeviceProfile = "ios-device"

// addPhoneTarget makes a phone one of a project's targets: what Package makes for it,
// and leave to build for it from a project that names its platforms. Nothing else is
// needed, because Wake generates a phone's project when it builds.
func addPhoneTarget(path, target string) error {
	if err := allowPlatform(path, target); err != nil {
		return err
	}
	if err := setWakeFormat(path, phoneFormat(target), true); err != nil {
		return err
	}
	if target == "ios" {
		if _, err := deviceProfile(path); err != nil {
			return err
		}
	}
	return nil
}

// allowPlatform adds a platform to a list of them. A project without one allows them all.
func allowPlatform(path, target string) error {
	document, err := readTargetValues(path)
	if err != nil {
		return err
	}
	project, _ := document["project"].(map[string]any)
	listed, _ := project["supported_platforms"].([]any)
	if len(listed) == 0 {
		return nil
	}
	names := make([]string, 0, len(listed)+1)
	for _, platform := range listed {
		if platform == target {
			return nil
		}
		names = append(names, strconv.Quote(fmt.Sprint(platform)))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	field := wakeField{[]string{"project"}, "supported_platforms"}
	lines, err := setYAMLFlow(strings.Split(string(data), "\n"), field, "["+strings.Join(append(names, strconv.Quote(target)), ", ")+"]")
	if err != nil {
		return err
	}
	return replaceFile(path, []byte(strings.Join(lines, "\n")))
}

// deviceProfile is the profile that builds an .ipa, adding one if the project has none.
func deviceProfile(path string) (string, error) {
	document, err := readTargetValues(path)
	if err != nil {
		return "", err
	}
	profiles, _ := document["profiles"].(map[string]any)
	names := slices.Sorted(maps.Keys(profiles))
	for _, name := range names {
		if buildsForDevice(profiles[name]) {
			return name, nil
		}
	}
	if _, taken := profiles[iosDeviceProfile]; taken {
		return "", fmt.Errorf("%s has a profile called %s that does not make an .ipa for a device", wakeConfigName, iosDeviceProfile)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	field := wakeField{[]string{"profiles", iosDeviceProfile, "targets"}, "ios/arm64"}
	lines, err := setYAMLValue(strings.Split(string(data), "\n"), field, "{destination: device, formats: [ipa]}", true)
	if err != nil {
		return "", err
	}
	return iosDeviceProfile, replaceFile(path, []byte(strings.Join(lines, "\n")))
}

// buildsForDevice reports a profile that makes an .ipa for a device.
func buildsForDevice(profile any) bool {
	fields, _ := profile.(map[string]any)
	targets, _ := fields["targets"].(map[string]any)
	target, _ := targets["ios/arm64"].(map[string]any)
	formats, _ := target["formats"].([]any)
	return target["destination"] == "device" && slices.Contains(formats, any("ipa"))
}

// projectHasTarget reports a phone a project builds for: one it says something about.
func projectHasTarget(path, target string) bool {
	if !wakeConfig(path) {
		return false
	}
	document, err := readTargetValues(path)
	if err != nil {
		return false
	}
	_, has := document[target]
	return has
}

// wakePicture is a picture the manifest names, or where one goes. A file of another
// kind, such as an .icns, is not what a chosen picture can replace.
func wakePicture(directory string, field wakeField, fallback string) (path, relative string) {
	data, err := os.ReadFile(filepath.Join(directory, wakeConfigName))
	if err == nil {
		named := readWakeValue(string(data), field)
		if named != "" && strings.EqualFold(filepath.Ext(named), ".png") {
			return filepath.Join(directory, filepath.FromSlash(named)), named
		}
	}
	return filepath.Join(directory, filepath.FromSlash(fallback)), fallback
}

// nameWakePicture makes the manifest name a picture that has just been saved.
func nameWakePicture(directory string, field wakeField, relative string) error {
	path := filepath.Join(directory, wakeConfigName)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if readWakeValue(string(data), field) == relative {
		return nil
	}
	lines, err := setYAMLValue(strings.Split(string(data), "\n"), field, relative, false)
	if err != nil {
		return err
	}
	return replaceFile(path, []byte(strings.Join(lines, "\n")))
}

var (
	wakeIconField       = wakeField{[]string{"project"}, "icon"}
	wakeBackgroundField = wakeField{[]string{"packages", "dmg"}, "background"}
)
