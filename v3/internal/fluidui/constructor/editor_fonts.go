package constructor

import (
	"encoding/binary"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The fonts Constructor can draw in. The interface needs a variable font, whose weight
// axis gives it its medium and bold; code needs a fixed-pitch one, with a bold of its own
// beside it if there is one. Bundled faces come first, then what the computer has.

// fontChoice is a font that can be chosen: Value is what Settings keeps.
type fontChoice struct {
	Value, Label string
	path, bold   string // files on this computer; empty for a bundled face
}

const (
	fontInter    = "inter"    // the interface's own
	fontManrope  = "manrope"  // bundled
	fontIoskeley = "ioskeley" // code's own
)

var (
	fontsOnce                 sync.Once
	interfaceFonts, codeFonts []fontChoice
)

// installedFonts are the choices, looked for once.
func installedFonts() (ui, code []fontChoice) {
	fontsOnce.Do(func() {
		interfaceFonts = []fontChoice{{Value: fontInter, Label: "Inter"}, {Value: fontManrope, Label: "Manrope"}}
		codeFonts = []fontChoice{{Value: fontIoskeley, Label: "Ioskeley Mono"}}
		found := scanFonts(fontFolders())
		interfaceFonts = append(interfaceFonts, found.ui...)
		codeFonts = append(codeFonts, found.code...)
	})
	return interfaceFonts, codeFonts
}

func fontFolders() []string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return []string{"/System/Library/Fonts", "/Library/Fonts", filepath.Join(home, "Library", "Fonts")}
	case "windows":
		return []string{filepath.Join(os.Getenv("WINDIR"), "Fonts"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "Fonts")}
	}
	return []string{"/usr/share/fonts", "/usr/local/share/fonts", filepath.Join(home, ".local", "share", "fonts"), filepath.Join(home, ".fonts")}
}

type scannedFonts struct{ ui, code []fontChoice }

// scanFonts finds the regular face of each family in folders, and a bold beside it.
func scanFonts(folders []string) scannedFonts {
	var found scannedFonts
	seen := map[string]bool{}
	for _, folder := range folders {
		_ = filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext != ".ttf" && ext != ".otf" {
				return nil
			}
			info, err := d.Info()
			if err != nil || info.Size() > 4<<20 { // the large ones are CJK, emoji and symbols
				return nil
			}
			name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
			family, style := splitFontName(name)
			if family == "" || seen[family] || !worthOffering(family) {
				return nil
			}
			tables := fontTables(path)
			if !tables.glyf {
				return nil
			}
			coding := tables.fixedPitch || strings.Contains(family, "Mono") || strings.Contains(family, "Code")
			switch {
			case coding && (style == "regular" || style == ""):
				seen[family] = true
				found.code = append(found.code, fontChoice{Value: path, Label: spacedName(family), path: path, bold: boldBeside(path, name)})
			case !coding && tables.variable && (style == "regular" || style == "" || style == "vf"):
				seen[family] = true
				found.ui = append(found.ui, fontChoice{Value: path, Label: spacedName(family), path: path})
			}
			return nil
		})
	}
	byLabel := func(a, b fontChoice) int { return strings.Compare(a.Label, b.Label) }
	slices.SortFunc(found.ui, byLabel)
	slices.SortFunc(found.code, byLabel)
	return found
}

// worthOffering leaves out symbol and emoji faces, and the Noto faces for one script
// each, which an interface in another would not want.
func worthOffering(family string) bool {
	lower := strings.ToLower(family)
	if strings.Contains(lower, "symbol") || strings.Contains(lower, "emoji") {
		return false
	}
	if strings.HasPrefix(family, "Noto") {
		return slices.Contains([]string{"NotoSans", "NotoSerif", "NotoSansMono"}, family)
	}
	return true
}

// splitFontName parts "FiraCode-Regular" into its family and its style, lower case.
func splitFontName(name string) (family, style string) {
	name = strings.TrimSuffix(name, "[wght]")
	if i := strings.IndexAny(name, "-_"); i > 0 {
		return name[:i], strings.ToLower(name[i+1:])
	}
	return name, ""
}

// spacedName is "FiraCode" as "Fira Code".
func spacedName(family string) string {
	var b strings.Builder
	runes := []rune(family)
	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) && (unicode.IsLower(runes[i-1]) || i+1 < len(runes) && unicode.IsLower(runes[i+1])) && runes[i-1] != ' ' {
			b.WriteRune(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// boldBeside is the family's bold in the regular's folder, or "".
func boldBeside(path, name string) string {
	family, _ := splitFontName(name)
	ext := filepath.Ext(path)
	for _, style := range []string{"SemiBold", "Semibold", "Bold"} {
		candidate := filepath.Join(filepath.Dir(path), family+"-"+style+ext)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return ""
}

// glyf says the outlines are TrueType's, which the text engine draws whole: OpenType's
// CFF outlines lose glyphs in it, so fonts made of them are not offered.
type fontTableFacts struct{ variable, fixedPitch, glyf bool }

// fontTables reads what a font file says about itself: whether it has variations, and
// whether its post table calls it fixed pitch.
func fontTables(path string) fontTableFacts {
	var facts fontTableFacts
	f, err := os.Open(path)
	if err != nil {
		return facts
	}
	defer f.Close()
	header := make([]byte, 12)
	if _, err := io.ReadFull(f, header); err != nil {
		return facts
	}
	count := int(binary.BigEndian.Uint16(header[4:6]))
	if count == 0 || count > 200 {
		return facts
	}
	records := make([]byte, 16*count)
	if _, err := io.ReadFull(f, records); err != nil {
		return facts
	}
	for i := range count {
		record := records[16*i:]
		switch string(record[:4]) {
		case "fvar":
			facts.variable = true
		case "glyf":
			facts.glyf = true
		case "post":
			offset := int64(binary.BigEndian.Uint32(record[8:12]))
			pitch := make([]byte, 4)
			if _, err := f.ReadAt(pitch, offset+12); err == nil {
				facts.fixedPitch = binary.BigEndian.Uint32(pitch) != 0
			}
		}
	}
	return facts
}

// FontData is the faces the settings choose, for the window to draw with when it opens:
// nil for any that is Constructor's own. A font that cannot be read is its own as well.
func (e *Editor) FontData() (interfaceFont, code, codeBold []byte) {
	return e.settings.fontData()
}

func (s Settings) fontData() (interfaceFont, code, codeBold []byte) {
	switch s.InterfaceFont {
	case fontInter:
	case fontManrope:
		interfaceFont = assets.Manrope
	default:
		interfaceFont, _ = os.ReadFile(s.InterfaceFont)
	}
	if s.CodeFont != fontIoskeley {
		if data, err := os.ReadFile(s.CodeFont); err == nil {
			code = data
			_, codes := installedFonts()
			for _, choice := range codes {
				if choice.Value == s.CodeFont && choice.bold != "" {
					codeBold, _ = os.ReadFile(choice.bold)
				}
			}
		}
	}
	return interfaceFont, code, codeBold
}

// fontOptions are a list of choices as a select's, keeping a chosen file that is no
// longer found so that the select still says what is set.
func fontOptions(choices []fontChoice, chosen string) []fluidui.SelectOption {
	options := make([]fluidui.SelectOption, 0, len(choices)+1)
	known := false
	for _, choice := range choices {
		options = append(options, fluidui.SelectOption{Value: choice.Value, Label: choice.Label})
		known = known || choice.Value == chosen
	}
	if !known && chosen != "" && filepath.IsAbs(chosen) {
		options = append(options, fluidui.SelectOption{Value: chosen, Label: filepath.Base(chosen)})
	}
	return options
}
