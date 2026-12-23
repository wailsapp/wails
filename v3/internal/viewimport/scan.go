package viewimport

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Mapping says what stands in for a shadcn component in a view.
type Mapping struct {
	// Target is the component type to use. Empty means there is no equivalent.
	Target string `json:"target,omitempty"`
	// Note says how the source's structure or props translate.
	Note string `json:"note,omitempty"`
}

// components maps what the files in components/ui export. Parts of a compound
// component share their parent's target, because a view states them as props.
var components = map[string]Mapping{
	"Accordion":      {"accordion", "Each AccordionItem becomes one accordion; its trigger text becomes the title prop"},
	"Alert":          {"alert", "AlertTitle becomes the title prop and AlertDescription the message prop"},
	"AlertDialog":    {"dialog", "Trigger and actions become buttons bound to Go state"},
	"Avatar":         {"avatar", "AvatarImage and AvatarFallback become props; see wails3 edit list"},
	"Badge":          {"badge", "variant carries over"},
	"Breadcrumb":     {"breadcrumb", "BreadcrumbLink entries become the items prop"},
	"Button":         {"button", "variant and size carry over; asChild links become link"},
	"Card":           {"card", "CardTitle becomes the title prop; other parts become children"},
	"Checkbox":       {"checkbox", "checked and onCheckedChange become a twoWay checked binding"},
	"Dialog":         {"dialog", "DialogTitle and DialogDescription become props; see wails3 edit list"},
	"Drawer":         {"sheet", "Use side bottom"},
	"DropdownMenu":   {"dropdown", "DropdownMenuItem entries become the items prop"},
	"Input":          {"input", "value and onChange become a twoWay value binding"},
	"Label":          {"label", "Prefer the label prop on the control it names"},
	"Pagination":     {"pagination", ""},
	"Progress":       {"progress", "value becomes a oneWay value binding"},
	"RadioGroup":     {"radio-group", "RadioGroupItem entries become the options prop"},
	"ScrollArea":     {"scroll", ""},
	"Select":         {"select", "SelectItem entries become the options prop; value becomes a twoWay binding"},
	"Separator":      {"divider", ""},
	"Sheet":          {"sheet", "SheetTitle and SheetDescription become the title and description props"},
	"Sidebar":        {"sidebar", "SidebarMenu parts become children"},
	"Skeleton":       {"skeleton", ""},
	"Slider":         {"slider", "value becomes a twoWay number binding"},
	"Switch":         {"switch", "checked and onCheckedChange become a twoWay checked binding"},
	"Table":          {"table", "Headers become the columns prop and rows the rows prop"},
	"Tabs":           {"tabs", "Each TabsContent becomes a tab child; TabsTrigger text becomes its label prop"},
	"Textarea":       {"textarea", "value and onChange become a twoWay value binding"},
	"ToggleGroup":    {"toggle-group", "ToggleGroupItem entries become the options prop"},
	"Tooltip":        {"", "Use the tooltip field on the node it wraps"},
	"AspectRatio":    {"aspect-ratio", "ratio={16 / 9} becomes the ratio prop, 16/9"},
	"Calendar":       {"calendar", "selected and onSelect become a twoWay value binding of YYYY-MM-DD; mode carries over and multiple or range values are comma-separated"},
	"Carousel":       {"carousel", "Each CarouselItem becomes a child; basis-1/3 becomes the perView prop"},
	"Chart":          {"chart", "Rows become Label: value items, or bind items; several dataKeys are comma-separated values, named by the series prop"},
	"Collapsible":    {"collapsible", "CollapsibleTrigger text becomes the title prop; CollapsibleContent becomes children; open becomes a twoWay binding"},
	"Combobox":       {"combobox", "Items become the options prop; value becomes a twoWay binding"},
	"Command":        {"command", "CommandItem entries become the items prop, flattened: groups and shortcuts are not kept. onSelect becomes a change event or twoWay value binding"},
	"ContextMenu":    {"context-menu", "ContextMenuTrigger's content becomes children; ContextMenuItem entries become the items prop and onSelect the change event"},
	"HoverCard":      {"hover-card", "HoverCardTrigger's text becomes the label prop; HoverCardContent becomes title, description and children"},
	"InputOTP":       {"input-otp", "maxLength becomes the length prop and InputOTPGroup the groups prop; value becomes a twoWay binding"},
	"Menubar":        {"menubar", "Each MenubarMenu becomes an items line, File: New, Open; change reports File/New through a value binding"},
	"NavigationMenu": {"navigation-menu", "Each NavigationMenuItem becomes an items line, Products: Docs, Blog; custom panel content becomes links"},
	"Popover":        {"popover", "PopoverTrigger's text becomes the label prop; PopoverContent becomes children; open becomes a twoWay binding"},
	"Resizable":      {"resizable", "Each ResizablePanel becomes a child, defaultSize its entry in sizes; ResizableHandle becomes the handle prop"},
	"Sonner":         {"toaster", "Place one toaster in the view; toast() calls become View.Toast in Go"},
	"Toast":          {"toaster", "Place one toaster in the view; toast() calls become View.Toast in Go"},
	"Toggle":         {"toggle", "pressed and onPressedChange become a twoWay checked binding"},
}

// elements maps plain HTML elements to their usual stand-ins.
var elements = map[string]Mapping{
	"div": {"column", "Use row when the classes say flex without flex-col"}, "section": {"column", ""}, "main": {"column", ""},
	"aside": {"column", ""}, "article": {"column", ""}, "nav": {"row", ""}, "header": {"row", ""}, "footer": {"row", ""},
	"form": {"form", ""}, "ul": {"list", ""}, "ol": {"list", ""}, "li": {"list", "Becomes an item of the list"},
	"h1": {"heading", "level 1"}, "h2": {"heading", "level 2"}, "h3": {"heading", "level 3"}, "h4": {"heading", "level 4"},
	"p": {"text", ""}, "span": {"text", ""}, "strong": {"text", "weight"}, "a": {"link", ""}, "img": {"image", ""},
	"code": {"code", ""}, "pre": {"code", ""}, "button": {"button", ""}, "input": {"input", ""}, "textarea": {"textarea", ""},
	"label": {"label", ""}, "hr": {"divider", ""},
}

// Usage counts one source name across a project.
type Usage struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
	Mapping
	// Props are the attributes the source passes, which need translating.
	Props []string `json:"props,omitempty"`
	Files []string `json:"files"`
}

// ClassUsage counts a Tailwind class and says how to express it.
type ClassUsage struct {
	Class string `json:"class"`
	Count int    `json:"count"`
	Use   string `json:"use,omitempty"`
}

// Report is the work list for converting a frontend.
type Report struct {
	Root string `json:"root"`
	// Stylesheet is the file holding the theme variables, for import theme.
	Stylesheet string   `json:"stylesheet,omitempty"`
	Files      []string `json:"files"`
	Components []Usage  `json:"components"`
	// Missing are shadcn components with no equivalent yet.
	Missing []Usage `json:"missing"`
	// Elements are plain HTML elements in use.
	Elements []Usage `json:"elements"`
	// Local are the project's own components: candidates for component files.
	Local []Usage `json:"local"`
	// Icons come from lucide-react; the icon component takes the same names.
	Icons []Usage `json:"icons"`
	// Classes are Tailwind classes, most used first. An empty Use needs judgement.
	Classes []ClassUsage `json:"classes"`
	// Logic lists hooks, handlers and browser APIs that must become Go.
	Logic []Usage `json:"logic"`
}

var (
	importLine = regexp.MustCompile(`(?s)import\s+(?:type\s+)?(?:([A-Za-z_$][\w$]*)\s*,?\s*)?(?:\{([^}]*)\}\s*)?(?:\*\s+as\s+\w+\s+)?from\s+["']([^"']+)["']`)
	jsxOpen    = regexp.MustCompile(`<([A-Za-z][\w.]*)((?:\s+[^<>]*?(?:=>[^<>]*?)*)?)/?>`)
	attribute  = regexp.MustCompile(`(?:^|\s)([a-zA-Z][\w-]*)(?:=|\s|$)`)
	classValue = regexp.MustCompile(`className=(?:"([^"]*)"|'([^']*)'|\{\s*` + "`" + `([^` + "`" + `]*)` + "`" + `|\{\s*cn\(([^)]*)\))`)
	quoted     = regexp.MustCompile(`["']([^"']+)["']`)
	hookCall   = regexp.MustCompile(`\b(use[A-Z]\w*)\s*[<(]`)
	repeated   = regexp.MustCompile(`\.map\(`)
	valueText  = regexp.MustCompile(`"[^"]*"|'[^']*'|\{[^{}]*\}`)
	handler    = regexp.MustCompile(`\b(on[A-Z]\w*)=`)
	browserAPI = regexp.MustCompile(`\b(fetch|localStorage|sessionStorage|WebSocket|navigator\.\w+|window\.\w+|document\.\w+)\b`)
)

type tally struct {
	count int
	props map[string]bool
	files map[string]bool
}

type tallies map[string]*tally

func (t tallies) add(name, file string, props ...string) {
	entry, ok := t[name]
	if !ok {
		entry = &tally{props: map[string]bool{}, files: map[string]bool{}}
		t[name] = entry
	}
	entry.count++
	entry.files[file] = true
	for _, prop := range props {
		entry.props[prop] = true
	}
}

func (t tallies) usages(mapping func(string) Mapping) []Usage {
	usages := make([]Usage, 0, len(t))
	for name, entry := range t {
		usage := Usage{Name: name, Count: entry.count, Props: sortedSet(entry.props), Files: sortedSet(entry.files)}
		if mapping != nil {
			usage.Mapping = mapping(name)
		}
		usages = append(usages, usage)
	}
	sort.Slice(usages, func(i, j int) bool {
		if usages[i].Count != usages[j].Count {
			return usages[i].Count > usages[j].Count
		}
		return usages[i].Name < usages[j].Name
	})
	return usages
}

func sortedSet(set map[string]bool) []string {
	names := make([]string, 0, len(set))
	for name := range set {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// family finds the component a compound part belongs to: CardTitle is Card.
func family(name string) (string, bool) {
	if _, ok := components[name]; ok {
		return name, true
	}
	best := ""
	for candidate := range components {
		if strings.HasPrefix(name, candidate) && len(candidate) > len(best) {
			best = candidate
		}
	}
	return best, best != ""
}

func isUIImport(source string) bool {
	return strings.Contains(source, "components/ui/") || strings.HasPrefix(source, "./ui/") || strings.HasPrefix(source, "../ui/") || strings.HasPrefix(source, "@/ui/")
}

// ScanFrontend reads a React project and lists what converting it involves. It
// reads source as text, so it is a work list and not a guarantee: JSX built up in
// unusual ways can be missed.
func ScanFrontend(root string) (*Report, error) {
	report := &Report{Root: root, Files: []string{}}
	used, missing, html, local, icons, logic := tallies{}, tallies{}, tallies{}, tallies{}, tallies{}, tallies{}
	classes := map[string]int{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() {
			switch name {
			case "node_modules", "dist", "build", ".next", ".git", "out", "coverage":
				return filepath.SkipDir
			}
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if strings.HasSuffix(name, ".css") && report.Stylesheet == "" {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if bytes.Contains(data, []byte("--primary")) && bytes.Contains(data, []byte(":root")) {
				report.Stylesheet = relative
			}
			return nil
		}
		if !strings.HasSuffix(name, ".tsx") && !strings.HasSuffix(name, ".jsx") || strings.Contains(relative, "components/ui/") || strings.Contains(name, ".test.") || strings.Contains(name, ".stories.") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		report.Files = append(report.Files, relative)
		scanSource(string(data), relative, used, missing, html, local, icons, logic, classes)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(report.Files) == 0 {
		return nil, fmt.Errorf("no .tsx or .jsx files in %s", root)
	}
	report.Components = used.usages(func(name string) Mapping { return components[name] })
	report.Missing = missing.usages(func(name string) Mapping { return Mapping{} })
	report.Elements = html.usages(func(name string) Mapping { return elements[name] })
	report.Local = local.usages(nil)
	report.Icons = icons.usages(func(string) Mapping { return Mapping{Target: "icon"} })
	report.Logic = logic.usages(logicMapping)
	report.Classes = classUsages(classes)
	return report, nil
}

func logicMapping(name string) Mapping {
	switch {
	case name == "useState" || name == "useReducer":
		return Mapping{Note: "Becomes a fluidui.Property on the view's Go type"}
	case name == "useEffect":
		return Mapping{Note: "Becomes Go: load in an Open method, or Watch a property"}
	case name == ".map":
		return Mapping{Note: "A view has no loops: bind a list or select to a []string property, or give table rows"}
	case name == "useMemo" || name == "useCallback" || name == "useRef":
		return Mapping{Note: "Usually unnecessary in Go"}
	case strings.HasPrefix(name, "on"):
		return Mapping{Note: "Becomes an action: a func() error method on the view's Go type"}
	case name == "fetch" || name == "WebSocket":
		return Mapping{Note: "Becomes Go networking"}
	case name == "localStorage" || name == "sessionStorage":
		return Mapping{Note: "Becomes a file under os.UserConfigDir"}
	case strings.HasPrefix(name, "use"):
		return Mapping{Note: "Read the hook and move its state and effects to Go"}
	}
	return Mapping{Note: "Browser API with no view equivalent; use the Wails application API"}
}

func scanSource(source, file string, used, missing, html, local, icons, logic tallies, classes map[string]int) {
	ui, lucide := map[string]bool{}, map[string]bool{}
	for _, match := range importLine.FindAllStringSubmatch(source, -1) {
		names := importedNames(match[1], match[2])
		for _, name := range names {
			switch {
			case isUIImport(match[3]):
				ui[name] = true
			case match[3] == "lucide-react":
				lucide[name] = true
			}
		}
	}
	for _, match := range jsxOpen.FindAllStringSubmatch(source, -1) {
		name, props := match[1], attributes(match[2])
		first := name[0]
		switch {
		case lucide[name]:
			icons.add(name, file)
		case ui[name]:
			parent, known := family(name)
			if !known {
				missing.add(name, file, props...)
			} else if mapping := components[parent]; mapping == (Mapping{}) {
				missing.add(parent, file, props...)
			} else {
				used.add(parent, file, props...)
			}
		case first >= 'a' && first <= 'z':
			html.add(name, file, props...)
		default:
			local.add(name, file, props...)
		}
	}
	for _, match := range classValue.FindAllStringSubmatch(source, -1) {
		text := match[1] + " " + match[2] + " " + match[3]
		for _, literal := range quoted.FindAllStringSubmatch(match[4], -1) {
			text += " " + literal[1]
		}
		for _, class := range strings.Fields(text) {
			if !strings.ContainsAny(class, "${}") {
				classes[class]++
			}
		}
	}
	for _, match := range hookCall.FindAllStringSubmatch(source, -1) {
		logic.add(match[1], file)
	}
	for _, match := range handler.FindAllStringSubmatch(source, -1) {
		logic.add(match[1], file)
	}
	for _, match := range browserAPI.FindAllStringSubmatch(source, -1) {
		logic.add(match[1], file)
	}
	for range repeated.FindAllString(source, -1) {
		logic.add(".map", file)
	}
}

func importedNames(defaultName, named string) []string {
	var names []string
	if defaultName != "" {
		names = append(names, defaultName)
	}
	for _, part := range strings.Split(named, ",") {
		fields := strings.Fields(strings.TrimPrefix(strings.TrimSpace(part), "type "))
		if len(fields) > 0 {
			names = append(names, fields[len(fields)-1])
		}
	}
	return names
}

func attributes(text string) []string {
	var props []string
	// Values go first, or the words inside them read as attribute names.
	text = valueText.ReplaceAllString(text, " ")
	for _, match := range attribute.FindAllStringSubmatch(text, -1) {
		if match[1] != "className" && match[1] != "key" {
			props = append(props, match[1])
		}
	}
	return props
}

func classUsages(classes map[string]int) []ClassUsage {
	usages := make([]ClassUsage, 0, len(classes))
	for class, count := range classes {
		usages = append(usages, ClassUsage{Class: class, Count: count, Use: TailwindRule(class)})
	}
	sort.Slice(usages, func(i, j int) bool {
		if usages[i].Count != usages[j].Count {
			return usages[i].Count > usages[j].Count
		}
		return usages[i].Class < usages[j].Class
	})
	return usages
}

var (
	stackGap = regexp.MustCompile(`^space-[xy]-(\d+(?:\.\d+)?)$`)
	maxWidth = map[string]int{"sm": 384, "md": 448, "lg": 512, "xl": 576, "2xl": 672, "3xl": 768, "4xl": 896, "5xl": 1024, "6xl": 1152}
)

var spacing = regexp.MustCompile(`^(gap|p|px|py|pt|pb|pl|pr|m|mx|my|mt|mb|ml|mr|w|h|max-w|min-h)-(\d+(?:\.\d+)?)$`)

var spacingProps = map[string]string{
	"gap": "props.gap", "p": "props.padding", "px": "style padding-left and padding-right", "py": "style padding-top and padding-bottom",
	"pt": "style padding-top", "pb": "style padding-bottom", "pl": "style padding-left", "pr": "style padding-right",
	"m": "style margin", "mx": "style margin-left and margin-right", "my": "style margin-top and margin-bottom",
	"mt": "style margin-top", "mb": "style margin-bottom", "ml": "style margin-left", "mr": "style margin-right",
	"w": "style width", "h": "style height", "max-w": "style max-width", "min-h": "style min-height",
}

var classRules = map[string]string{
	"flex": "type row", "flex-row": "type row", "flex-col": "type column", "grid": "type grid", "hidden": "the node's hidden field",
	"flex-1": "style flex: 1", "grow": "style flex: 1", "shrink-0": "style flex-shrink: 0", "flex-wrap": "props.wrap true",
	"items-center": "props.align center", "items-start": "props.align start", "items-end": "props.align end", "items-stretch": "props.align stretch",
	"justify-center": "props.justify center", "justify-between": "props.justify between", "justify-end": "props.justify end", "justify-start": "props.justify start",
	"w-full": "style width: 100%", "h-full": "style height: 100%", "min-h-screen": "the window's root fills it already", "h-screen": "the window's root fills it already",
	"mx-auto": "props.center on the page", "text-muted-foreground": "props.muted true", "text-center": "props.align center",
	"font-bold": "props.weight bold", "font-semibold": "props.weight semibold", "font-medium": "props.weight medium", "uppercase": "write the text in capitals",
	"overflow-auto": "type scroll", "overflow-y-auto": "type scroll", "overflow-hidden": "style overflow: hidden",
	"text-2xl": "type heading, level 3", "text-3xl": "type heading, level 2", "text-4xl": "type heading, level 1",
	"underline": "type link", "font-mono": "type code", "tracking-tight": "leave it out; the skin sets letter spacing",
	"text-xs": "props.size xs", "text-sm": "props.size sm", "text-lg": "props.size lg", "text-xl": "props.size xl",
	"rounded": "style border-radius: 4px", "rounded-md": "style border-radius: 6px", "rounded-lg": "style border-radius: 8px",
	"rounded-full": "style border-radius: 999px", "border": "props.bordered on a card, or style border", "shadow": "props.elevated on a card", "shadow-sm": "props.elevated on a card",
}

var (
	gradientDirection = regexp.MustCompile(`^bg-(?:gradient|linear)-to-(t|tr|r|br|b|bl|l|tl)$`)
	gradientColor     = regexp.MustCompile(`^(?:from|via|to)-[a-z]+(?:-\d+)?(?:/\d+)?$`)
	gradientSides     = map[string]string{"t": "top", "tr": "top right", "r": "right", "br": "bottom right", "b": "bottom", "bl": "bottom left", "l": "left", "tl": "top left"}
)

var colorRole = regexp.MustCompile(`^(bg|text|border)-(background|foreground|card|card-foreground|popover|popover-foreground|primary|primary-foreground|secondary|secondary-foreground|muted|muted-foreground|accent|accent-foreground|destructive|border|input|ring)$`)

// TailwindRule says how to express a class in a view, or returns "" when it needs
// judgement. Variants such as hover: and md: are always judgement: state styling
// comes from the skin, and a window is not a responsive page.
func TailwindRule(class string) string {
	if strings.Contains(class, ":") {
		return ""
	}
	if rule, ok := classRules[class]; ok {
		return rule
	}
	if match := spacing.FindStringSubmatch(class); match != nil {
		value, err := strconv.ParseFloat(match[2], 64)
		if err == nil {
			return spacingProps[match[1]] + ": " + strconv.FormatFloat(value*4, 'f', -1, 64) + "px"
		}
	}
	if match := stackGap.FindStringSubmatch(class); match != nil {
		if value, err := strconv.ParseFloat(match[1], 64); err == nil {
			return "props.gap: " + strconv.FormatFloat(value*4, 'f', -1, 64) + "px"
		}
	}
	if width, ok := maxWidth[strings.TrimPrefix(class, "max-w-")]; ok && strings.HasPrefix(class, "max-w-") {
		return "style max-width: " + strconv.Itoa(width) + "px"
	}
	if match := gradientDirection.FindStringSubmatch(class); match != nil {
		return "style background: linear-gradient(to " + gradientSides[match[1]] + ", ...), with the from-, via- and to- colours as its stops"
	}
	if gradientColor.MatchString(class) {
		return "a stop of the style background: linear-gradient(...) that bg-gradient-to- starts"
	}
	if match := colorRole.FindStringSubmatch(class); match != nil {
		property := map[string]string{"bg": "background", "text": "color", "border": "border-color"}[match[1]]
		return "style " + property + ": the " + match[2] + " role"
	}
	return ""
}

// Targets lists every component type the mappings name, and RuleProps every prop
// the class rules name, so a test can hold them to the real catalogue.
func Targets() []string {
	set := map[string]bool{}
	for _, mapping := range components {
		if mapping.Target != "" {
			set[mapping.Target] = true
		}
	}
	for _, mapping := range elements {
		set[mapping.Target] = true
	}
	return sortedSet(set)
}

var ruleProp = regexp.MustCompile(`props\.([a-zA-Z]+)`)

// RuleProps lists the props the class rules tell a reader to set.
func RuleProps() []string {
	set := map[string]bool{}
	rules := make([]string, 0, len(classRules)+len(spacingProps))
	for _, rule := range classRules {
		rules = append(rules, rule)
	}
	for _, rule := range spacingProps {
		rules = append(rules, rule)
	}
	for _, rule := range rules {
		for _, match := range ruleProp.FindAllStringSubmatch(rule, -1) {
			set[match[1]] = true
		}
	}
	return sortedSet(set)
}

// JSON encodes the report for a tool or an LLM to read.
func (r *Report) JSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}
