// Package deploytargets lists what can be set for each thing a project can be deployed
// to: where each setting lives in wails.yaml and in the user's defaults, what happens
// when neither says, and what each target needs on this computer. Constructor shows
// this list and internal/targetconfig applies it, so a setting cannot be offered
// without taking effect. It imports no build system: Constructor links it.
package deploytargets

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/defaults"
)

// Kind is how a value is written and edited.
type Kind int

const (
	Text Kind = iota
	Path      // a file, inside the project or, from the defaults, anywhere
	Number
	Switch
	Choice
	List  // written as a YAML list and edited with commas between
	Pairs // written as a YAML mapping and edited as NAME=value, one to a line
)

// Option is one of a Choice's values.
type Option struct{ Value, Label string }

// Place is where wails.yaml keeps a value: the blocks it sits in, and its key.
type Place struct {
	Block []string
	Key   string
}

// Origin is the name Wake's plan has for the value.
func (p Place) Origin() string {
	if len(p.Block) == 2 && p.Block[0] == "packages" {
		return `packages["` + p.Block[1] + `"].` + p.Key
	}
	return strings.Join(append(append([]string{}, p.Block...), p.Key), ".")
}

// Field is one setting.
type Field struct {
	// ID is unique and stable: widgets are named after it.
	ID, Label, Tip string
	Kind           Kind
	Options        []Option
	// Places is where the project keeps it. More than one is a value several packages
	// each name, set and read as one.
	Places []Place
	// Global is where the defaults file keeps it. Without one it belongs to the project.
	Global []string
	// BuiltIn is what happens with neither, in the words a person would use. Blank
	// means the setting simply does not apply until it is given a value.
	BuiltIn string
	// Min and Max bound a Number.
	Min, Max int
	// Signing is read only when signing is asked for, by internal/signingconfig.
	Signing bool
	// Web is true of what only a project with a web view has.
	Web bool
	// Stock is true of what only Wails's own script can act on, so that a project with
	// a template of its own decides it there.
	Stock bool
	// Task is true of what reaches a project built by a Taskfile.
	Task bool
	// Needs names tools from Tools that it cannot be used without.
	Needs []string
}

// Section is a group of fields, usually a format.
type Section struct {
	ID, Title string
	// Format is the Wake format the section configures. Blank is the target as a whole.
	Format string
	// Note is what a person needs to know to expect the right thing of the section.
	Note   string
	Fields []Field
	// Steps are commands the section's fields depend on, for a person to run.
	Steps []Step
}

// Target is a platform something can be made for.
type Target struct {
	ID, Label string
	Sections  []Section
	// Mobile targets are shown when a project has them.
	Mobile bool
}

// signingNote says when signing happens: Package does it only when asked.
const signingNote = "Used when Sign is on in Deploy, which is a profile with sign: true, and by wails3 sign. Otherwise Package does not sign"

// What a phone's pages say that no field can: where a file goes next, and what signing
// takes. Apple's team is in the identity and the profile, so Wake has no setting for it.
const (
	iosAppNote      = "An .ipa is for a device or the App Store, so it is built for a device and needs Signing below. Send it to the App Store with Apple's Transporter app"
	iosSigningNote  = "Your Apple team is part of the identity and the profile, so it has no field of its own. The .ipa is signed as it is built. Both come from an Apple Developer account"
	androidAppNote  = "An .aab is what Google Play takes, for arm64 phones, and you upload it in Play Console. Wake makes an .apk only for wails3 dev and wails3 run"
	androidSignNote = "Package makes an unsigned .aab, which Play Console refuses. Keep the keystore out of Git. Its password stays in the environment Constructor starts in"
	phoneTryNote    = "Run, Test and Show app work on this computer. To try the app on a phone, run this in the project's folder"
)

func pkg(format, key string) []Place { return []Place{{[]string{"packages", format}, key}} }
func platform(name, key string) []Place {
	return []Place{{[]string{name}, key}}
}
func signing(name, key string) []Place {
	return []Place{{[]string{name, "signing"}, key}}
}
func notary(key string) []Place {
	return []Place{{[]string{"darwin", "notarization"}, key}}
}

func targets(section, key string) []string { return []string{"targets", section, key} }

func dependencies(format string) Field {
	return Field{ID: format + ".dependencies", Label: "Dependencies", Tip: "Packages this one asks the system for, with commas between", Kind: List,
		Places: pkg(format, "dependencies"), Global: targets(format, "dependencies"), BuiltIn: "GTK, and WebKitGTK if used"}
}

var maintainerPlaces = []Place{
	{[]string{"packages", "deb"}, "maintainer"}, {[]string{"packages", "rpm"}, "maintainer"},
	{[]string{"packages", "archlinux"}, "maintainer"}, {[]string{"packages", "void"}, "maintainer"},
}

// Languages are the installer languages NSIS ships.
var Languages = []string{"Afrikaans", "Albanian", "Arabic", "Armenian", "Asturian", "Basque", "Belarusian", "Bosnian", "Breton", "Bulgarian", "Catalan", "Corsican", "Croatian", "Czech", "Danish", "Dutch", "English", "Esperanto", "Estonian", "Farsi", "Finnish", "French", "Galician", "Georgian", "German", "Greek", "Hebrew", "Hindi", "Hungarian", "Icelandic", "Indonesian", "Irish", "Italian", "Japanese", "Korean", "Kurdish", "Latvian", "Lithuanian", "Luxembourgish", "Macedonian", "Malay", "Mongolian", "Norwegian", "NorwegianNynorsk", "Pashto", "Polish", "Portuguese", "PortugueseBR", "Romanian", "Russian", "ScotsGaelic", "Serbian", "SerbianLatin", "SimpChinese", "Slovak", "Slovenian", "Spanish", "SpanishInternational", "Swedish", "Tatar", "Thai", "TradChinese", "Turkish", "Ukrainian", "Uzbek", "Vietnamese", "Welsh"}

func languageOptions() []Option {
	options := make([]Option, len(Languages))
	for i, name := range Languages {
		options[i] = Option{name, name}
	}
	return options
}

// Identity is what is the same for every target.
var Identity = []Field{
	{ID: "project.company", Label: "Company", Kind: Text, Places: []Place{{[]string{"project"}, "company"}}, Global: []string{"author", "company"}},
}

// Targets lists every target, in the order they are shown.
func Targets() []Target {
	return []Target{
		{ID: "darwin", Label: "macOS", Sections: []Section{
			{ID: "app", Title: "App", Fields: []Field{
				{ID: "darwin.minimum_version", Label: "Minimum macOS", Tip: "The oldest macOS the app says it runs on", Kind: Text, Places: platform("darwin", "minimum_version"), Global: targets("darwin", "minimum_version"), BuiltIn: "What Go supports"},
			}},
			{ID: "dmg", Title: "Disk image", Format: "dmg", Fields: []Field{
				{ID: "dmg.background", Label: "Background file", Tip: "What the disk image's window shows", Kind: Path, Places: pkg("dmg", "background"), Global: targets("dmg", "background")},
				{ID: "dmg.window_width", Label: "Window width", Kind: Number, Places: pkg("dmg", "window_width"), Global: targets("dmg", "window_width"), BuiltIn: "540", Min: 200, Max: 4000},
				{ID: "dmg.window_height", Label: "Window height", Kind: Number, Places: pkg("dmg", "window_height"), Global: targets("dmg", "window_height"), BuiltIn: "380", Min: 200, Max: 4000},
				{ID: "dmg.volume_icon", Label: "Volume icon", Tip: "An .icns file for the mounted disk", Kind: Path, Places: pkg("dmg", "volume_icon"), Global: targets("dmg", "volume_icon")},
				{ID: "dmg.file_icon", Label: "File icon", Tip: "An .icns file for the .dmg itself", Kind: Path, Places: pkg("dmg", "file_icon"), Global: targets("dmg", "file_icon")},
			}},
			{ID: "signing", Title: "Signing", Note: signingNote, Fields: []Field{
				{ID: "darwin.identity", Label: "Signing identity", Tip: "The certificate's name in your keychain", Kind: Text, Places: signing("darwin", "identity"), Global: []string{"signing", "darwin", "identity"}, BuiltIn: "Ad hoc, for this Mac", Signing: true, Task: true, Needs: []string{"xcode-tools"}},
				{ID: "darwin.certificate", Label: "Certificate file", Tip: "A .p12 file, for signing without the keychain. Its password stays in your keychain or environment", Kind: Path, Places: signing("darwin", "certificate"), Global: []string{"signing", "darwin", "p12Path"}, Signing: true, Task: true},
				{ID: "darwin.entitlements", Label: "Entitlements", Tip: "A .plist of entitlements", Kind: Path, Places: signing("darwin", "entitlements"), Global: []string{"signing", "darwin", "entitlements"}, Signing: true, Task: true},
			}},
			{ID: "notarization", Title: "Notarising", Note: "With Sign on, Package notarises once a keychain profile or an API key is set here", Fields: []Field{
				{ID: "darwin.keychain_profile", Label: "Keychain profile", Tip: "The name given to xcrun notarytool store-credentials", Kind: Text, Places: notary("credential"), Global: []string{"signing", "darwin", "keychainProfile"}, Signing: true, Task: true, Needs: []string{"xcode-tools"}},
				{ID: "darwin.api_key", Label: "API key file", Tip: "An App Store Connect .p8 key, instead of a keychain profile", Kind: Path, Places: notary("api_key"), Global: []string{"signing", "darwin", "apiKeyPath"}, Signing: true, Task: true},
				{ID: "darwin.key_id", Label: "API key ID", Kind: Text, Places: notary("key_id"), Global: []string{"signing", "darwin", "apiKeyID"}, Signing: true, Task: true},
				{ID: "darwin.issuer_id", Label: "API issuer ID", Kind: Text, Places: notary("issuer_id"), Global: []string{"signing", "darwin", "apiIssuerID"}, Signing: true, Task: true},
			}},
		}},
		{ID: "windows", Label: "Windows", Sections: []Section{
			{ID: "nsis", Title: "Installer", Format: "nsis", Fields: []Field{
				{ID: "nsis.install_scope", Label: "Install for", Kind: Choice, Options: []Option{{"machine", "Everyone on the computer"}, {"user", "Just the person installing"}}, Places: pkg("nsis", "install_scope"), Global: targets("nsis", "install_scope"), BuiltIn: "Everyone on the computer"},
				{ID: "nsis.language", Label: "Language", Tip: "The Go installer is in English; another language is made with NSIS", Kind: Choice, Options: languageOptions(), Places: pkg("nsis", "language"), Global: targets("nsis", "language"), BuiltIn: "English", Stock: true, Needs: []string{"nsis"}},
				{ID: "nsis.shortcuts", Label: "Shortcuts", Kind: Choice, Options: []Option{{"both", "Start menu and desktop"}, {"start_menu", "Start menu"}, {"desktop", "Desktop"}, {"none", "None"}}, Places: pkg("nsis", "shortcuts"), Global: targets("nsis", "shortcuts"), BuiltIn: "Start menu and desktop", Stock: true},
				{ID: "nsis.compression", Label: "Compression", Tip: "For an installer NSIS makes. The Go installer, which makes the stock one, always uses DEFLATE", Kind: Choice, Options: []Option{{"zlib", "zlib"}, {"bzip2", "bzip2"}, {"lzma", "LZMA"}}, Places: pkg("nsis", "compression"), Global: targets("nsis", "compression"), BuiltIn: "zlib", Needs: []string{"nsis"}},
				{ID: "nsis.install_directory", Label: "Install folder", Tip: "A folder under Program Files, or under the person's Programs folder", Kind: Text, Places: pkg("nsis", "install_directory"), Global: targets("nsis", "install_directory"), BuiltIn: "Company\\Product", Stock: true},
				{ID: "nsis.license", Label: "License file", Tip: "A .txt or .rtf file that has to be accepted before installing", Kind: Path, Places: pkg("nsis", "license"), Global: targets("nsis", "license"), Stock: true},
				{ID: "nsis.webview2", Label: "WebView2", Tip: "An app with a web view needs this runtime, which Windows 11 has", Kind: Choice, Options: []Option{{"install", "Install if missing"}, {"skip", "Leave it out"}}, Places: pkg("nsis", "webview2"), Global: targets("nsis", "webview2"), BuiltIn: "Install if missing", Web: true},
				{ID: "nsis.defines", Label: "Defines", Tip: "NAME=value, one to a line, for a script of your own. Any of them makes the installer with NSIS", Kind: Pairs, Places: pkg("nsis", "defines"), Global: targets("nsis", "defines"), Needs: []string{"nsis"}},
				{ID: "nsis.template", Label: "Installer script", Tip: "A project.nsi of your own, instead of the stock installer, which Wails makes in Go. NSIS compiles it", Kind: Path, Places: pkg("nsis", "template"), Needs: []string{"nsis"}},
			}},
			{ID: "msix", Title: "MSIX", Format: "msix", Fields: []Field{
				{ID: "msix.publisher", Label: "Publisher", Tip: "Has to match the signing certificate's subject", Kind: Text, Places: pkg("msix", "publisher"), Global: targets("msix", "publisher"), BuiltIn: "CN=Company"},
				{ID: "msix.manifest", Label: "Manifest", Tip: "An AppxManifest.xml of your own", Kind: Path, Places: pkg("msix", "manifest")},
			}},
			{ID: "signing", Title: "Signing", Note: signingNote, Fields: []Field{
				{ID: "windows.certificate", Label: "Certificate file", Tip: "A .pfx file. Its password stays in your keychain or environment", Kind: Path, Places: signing("windows", "certificate"), Global: []string{"signing", "windows", "certificatePath"}, Signing: true, Task: true},
				{ID: "windows.thumbprint", Label: "Certificate thumbprint", Tip: "A certificate in the Windows store", Kind: Text, Places: signing("windows", "thumbprint"), Global: []string{"signing", "windows", "thumbprint"}, Signing: true, Task: true, Needs: []string{"signtool"}},
				{ID: "windows.timestamp_server", Label: "Timestamp server", Kind: Text, Places: signing("windows", "timestamp_server"), Global: []string{"signing", "windows", "timestampServer"}, BuiltIn: "http://timestamp.digicert.com", Signing: true, Task: true},
			}},
		}},
		{ID: "linux", Label: "Linux", Sections: []Section{
			{ID: "packages", Title: "All packages", Fields: []Field{
				{ID: "linux.maintainer", Label: "Maintainer", Tip: "Name <email>, in each package this makes", Kind: Text, Places: maintainerPlaces, Global: targets("linux", "maintainer"), Task: true},
			}},
			{ID: "deb", Title: "Debian and Ubuntu", Format: "deb", Fields: []Field{
				{ID: "deb.section", Label: "Section", Tip: "Where the package sits in the archive, such as utils", Kind: Text, Places: pkg("deb", "section"), Global: targets("deb", "section")},
				dependencies("deb"),
			}},
			{ID: "rpm", Title: "Fedora", Format: "rpm", Fields: []Field{dependencies("rpm")}},
			{ID: "archlinux", Title: "Arch", Format: "archlinux", Fields: []Field{dependencies("archlinux")}},
			{ID: "void", Title: "Void", Format: "void", Fields: []Field{dependencies("void")}},
			{ID: "appimage", Title: "AppImage", Format: "appimage", Fields: []Field{
				{ID: "appimage.categories", Label: "Categories", Tip: "Desktop menu categories, with commas between", Kind: List, Places: pkg("appimage", "categories"), Global: targets("appimage", "categories"), BuiltIn: "Utility"},
				{ID: "appimage.gtk_version", Label: "GTK", Kind: Choice, Options: []Option{{"3", "GTK 3"}, {"4", "GTK 4"}}, Places: pkg("appimage", "gtk_version"), Global: targets("appimage", "gtk_version"), BuiltIn: "From the build tags"},
				{ID: "appimage.update_info", Label: "Update information", Tip: "Makes a matching zsync file beside the AppImage", Kind: Text, Places: pkg("appimage", "update_info"), Global: targets("appimage", "update_info")},
				{ID: "appimage.checksum", Label: "Checksum file", Tip: "Writes a SHA-256 file beside the AppImage", Kind: Switch, Places: pkg("appimage", "checksum"), Global: targets("appimage", "checksum"), BuiltIn: "Off"},
				{ID: "appimage.runtime_root", Label: "Runtime root", Tip: "A Linux root filesystem to take GTK from when packaging elsewhere", Kind: Path, Places: pkg("appimage", "runtime_root")},
			}},
			{ID: "signing", Title: "Signing", Note: signingNote, Fields: []Field{
				{ID: "linux.certificate", Label: "PGP key file", Tip: "An exported key. Its password stays in your keychain or environment", Kind: Path, Places: signing("linux", "certificate"), Global: []string{"signing", "linux", "gpgKeyPath"}, Signing: true, Task: true},
				{ID: "linux.identity", Label: "Signature role", Kind: Text, Places: signing("linux", "identity"), Global: []string{"signing", "linux", "signRole"}, BuiltIn: "builder", Signing: true, Task: true},
			}},
		}},
		{ID: "ios", Label: "iOS", Mobile: true, Sections: []Section{
			{ID: "app", Title: "App", Format: "ipa", Note: iosAppNote, Fields: []Field{
				{ID: "ios.bundle_id", Label: "Bundle ID", Tip: "Must match the App ID your provisioning profile is for", Kind: Text, Places: platform("ios", "bundle_id"), BuiltIn: "The application ID"},
				{ID: "ios.display_name", Label: "Display name", Tip: "The name under the icon", Kind: Text, Places: platform("ios", "display_name"), BuiltIn: "The product name"},
				{ID: "ios.minimum_version", Label: "Minimum iOS", Kind: Text, Places: platform("ios", "minimum_version"), Global: targets("ios", "minimum_version"), BuiltIn: "15.0"},
				{ID: "ios.build_number", Label: "Build number", Tip: "App Store Connect takes each number once for a version", Kind: Number, Places: platform("ios", "build_number"), BuiltIn: "1", Min: 1, Max: 2147483647},
				{ID: "ios.background_modes", Label: "Background modes", Tip: "With commas between: audio, location, voip, fetch, remote-notification, newsstand-content, external-accessory, bluetooth-central, bluetooth-peripheral, network-authentication, processing", Kind: List, Places: platform("ios", "background_modes")},
				{ID: "ios.info_plist", Label: "Info.plist", Tip: "A file of your own, used instead of the one Wails generates", Kind: Path, Places: platform("ios", "info_plist")},
			}},
			{ID: "signing", Title: "Signing", Note: iosSigningNote, Fields: []Field{
				{ID: "ios.identity", Label: "Signing identity", Tip: "As security find-identity lists it, such as Apple Distribution: Your Name (TEAMID)", Kind: Text, Places: signing("ios", "identity"), Needs: []string{"xcode"}},
				{ID: "ios.provisioning_profile", Label: "Provisioning profile", Tip: "A .mobileprovision file in the project", Kind: Path, Places: signing("ios", "provisioning_profile"), Needs: []string{"xcode"}},
				{ID: "ios.entitlements", Label: "Entitlements", Tip: "A .plist file in the project, for what the app asks of the system", Kind: Path, Places: signing("ios", "entitlements"), Needs: []string{"xcode"}},
			}},
			{ID: "phone", Title: "On a phone", Note: phoneTryNote, Steps: []Step{
				{Label: "Simulator", Command: "wails3 dev --target ios/arm64"},
				{Label: "A connected device, once Signing is set. xcrun devicectl list devices gives its ID", Command: "wails3 dev --target ios/arm64 --destination device --device DEVICE-ID --host THIS-MAC-IP"},
			}},
		}},
		{ID: "android", Label: "Android", Mobile: true, Sections: []Section{
			{ID: "app", Title: "App", Format: "aab", Note: androidAppNote, Fields: []Field{
				{ID: "android.application_id", Label: "Application ID", Tip: "Google Play fixes this at your first upload", Kind: Text, Places: platform("android", "application_id"), BuiltIn: "The application ID"},
				{ID: "android.version_name", Label: "Version name", Kind: Text, Places: platform("android", "version_name"), BuiltIn: "The version"},
				{ID: "android.version_code", Label: "Version code", Tip: "Goes up with every upload to Google Play", Kind: Number, Places: platform("android", "version_code"), BuiltIn: "1", Min: 1, Max: 2100000000},
				{ID: "android.minimum_sdk", Label: "Minimum SDK", Kind: Number, Places: platform("android", "minimum_sdk"), Global: targets("android", "minimum_sdk"), BuiltIn: "21", Min: 1, Max: 100},
				{ID: "android.target_sdk", Label: "Target SDK", Kind: Number, Places: platform("android", "target_sdk"), Global: targets("android", "target_sdk"), BuiltIn: "36", Min: 1, Max: 100},
			}},
			{ID: "signing", Title: "Signing", Note: androidSignNote, Fields: []Field{
				{ID: "android.certificate", Label: "Keystore", Tip: "A file in the project", Kind: Path, Places: signing("android", "certificate")},
				{ID: "android.key_alias", Label: "Key alias", Kind: Text, Places: signing("android", "key_alias")},
				{ID: "android.credential", Label: "Password variable", Tip: "The name of the environment variable that holds the password", Kind: Text, Places: signing("android", "credential")},
			}, Steps: []Step{
				{Label: "Make an upload key once, and keep it safe: Google Play knows your app by it", Command: "keytool -genkeypair -keystore upload.jks -alias upload -keyalg RSA -keysize 2048 -validity 10000"},
			}},
			{ID: "phone", Title: "On a phone", Note: phoneTryNote, Steps: []Step{
				{Label: "Emulator, or a connected device", Command: "wails3 dev --target android/arm64"},
			}},
		}},
	}
}

// Find looks a field up by ID.
func Find(id string) (Field, bool) {
	for _, field := range AllFields() {
		if field.ID == id {
			return field, true
		}
	}
	return Field{}, false
}

// AllFields is every field of every target.
func AllFields() []Field {
	fields := slices.Clone(Identity)
	for _, target := range Targets() {
		for _, section := range target.Sections {
			fields = append(fields, section.Fields...)
		}
	}
	return fields
}

// Source is where a value in force comes from.
type Source int

const (
	FromBuiltIn Source = iota
	FromDefaults
	FromProject
)

// Layered is a field as it stands: its project value, what it would inherit, and which
// of them is in force.
type Layered struct {
	Field     Field
	Project   string
	ProjectOK bool
	Global    string
	Value     string
	Source    Source
}

// Resolve goes through the layers: the project, then the defaults, then built in.
func Resolve(field Field, project string, set bool, global defaults.GlobalDefaults) Layered {
	layered := Layered{Field: field, Project: project, ProjectOK: set}
	if len(field.Global) > 0 {
		layered.Global = TextOf(field.Kind, global.Value(field.Global...))
	}
	switch {
	case set:
		layered.Value, layered.Source = project, FromProject
	case layered.Global != "":
		layered.Value, layered.Source = layered.Global, FromDefaults
	default:
		layered.Value, layered.Source = field.BuiltIn, FromBuiltIn
	}
	return layered
}

// TextOf is a value from a YAML file as a form shows it.
func TextOf(kind Kind, value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = fmt.Sprint(item)
		}
		return strings.Join(parts, ", ")
	case []string:
		return strings.Join(v, ", ")
	case map[string]any:
		return pairsText(v)
	case map[string]string:
		copied := make(map[string]any, len(v))
		for name, item := range v {
			copied[name] = item
		}
		return pairsText(copied)
	}
	return fmt.Sprint(value)
}

func pairsText(values map[string]any) string {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	slices.Sort(names)
	lines := make([]string, len(names))
	for i, name := range names {
		lines[i] = name + "=" + fmt.Sprint(values[name])
	}
	return strings.Join(lines, "\n")
}

// ValueOf is what a form holds as the value that goes in a file.
func ValueOf(kind Kind, text string) (any, error) {
	text = strings.TrimSpace(text)
	switch kind {
	case Number:
		number, err := strconv.Atoi(text)
		if err != nil {
			return nil, fmt.Errorf("%q is not a whole number", text)
		}
		return number, nil
	case Switch:
		return text == "true", nil
	case List:
		return SplitList(text), nil
	case Pairs:
		return SplitPairs(text)
	}
	return text, nil
}

// SplitList is a comma-separated list, without the gaps.
func SplitList(text string) []string {
	items := []string{}
	for _, item := range strings.Split(text, ",") {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	return items
}

// SplitPairs is NAME=value lines as a map.
func SplitPairs(text string) (map[string]string, error) {
	values := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		name, value, found := strings.Cut(line, "=")
		if !found || strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("%q has to be NAME=value", line)
		}
		values[strings.TrimSpace(name)] = strings.TrimSpace(value)
	}
	return values, nil
}
