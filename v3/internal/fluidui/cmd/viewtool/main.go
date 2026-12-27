// Command viewtool answers questions about a project's views without the
// project's own code: what is available, what is wrong, and what a view looks
// like. wails3 edit runs it in the project, so it uses the project's toolkit.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

func main() {
	check := flag.Bool("check", false, "report problems in the views, components and themes")
	list := flag.Bool("list", false, "print every component, property and theme token as JSON")
	shot := flag.String("shot", "", "draw this view file to the -out file")
	eject := flag.String("eject", "", "write this view file as Go, on standard output")
	out := flag.String("out", "view.png", "where -shot saves its picture")
	dark := flag.Bool("dark", false, "draw -shot in dark mode; otherwise a view that follows the system draws light")
	asJSON := flag.Bool("json", false, "print -check as JSON")
	folder := flag.String("dir", "views", "the views folder")
	width := flag.Int("width", 0, "window width for -shot; defaults to the view's")
	height := flag.Int("height", 0, "window height for -shot; defaults to the view's")
	held := flag.String("held", "", "print how many records of the -db file hold a value in this table.field")
	database := flag.String("db", "", "the database file -held, -export-csv and -import-csv read")
	importFrom := flag.String("import-constructor", "", "convert the Constructor project in this folder into files of the -dir folder")
	fix := flag.String("fix", "", "apply this fix, from -check -json, to the -view file")
	fixView := flag.String("view", "", "the view file -fix changes")
	fixProblem := flag.String("problem", "", "the problem -fix fixes, by its ID")
	fixNode := flag.String("node", "", "the node -fix is about, when one problem there offers the fix")
	fixWindow := flag.String("window", "", "the window -fix is about, when one problem there offers the fix")
	fixValue := flag.String("value", "", "the words a -fix needs, such as an image's alternative text")
	fixAll := flag.Bool("all", false, "apply -fix to every problem of its kind that offers it")
	dataLogic := flag.String("data-logic", "", "check this data object's computed values and rules, and print its samples with them worked out, as JSON")
	dataSamples := flag.String("data-samples", "", "make -count sample records for this data object, through its logic, and print them as JSON")
	sampleCount := flag.Int("count", 5, "how many records -data-samples makes")
	sampleDomain := flag.String("domain", "", "what the application is about, such as its name, for -data-samples")
	dataInput := flag.Bool("stdin", false, "read -data-logic's data file from standard input, to try a change before it is written")
	simulate := flag.String("simulate", "", "run one -write of this data object's records on the samples, through its checks and rules, and print what it did as JSON; nothing is written")
	simulateWrite := flag.String("write", "save", "the write -simulate runs: create, update, save or delete")
	simulateValues := flag.String("values", "{}", "the record's fields -simulate writes, as a JSON object; an update names the key and what changes")
	simulateNow := flag.String("now", "", "the time -simulate runs at, as 2027-01-15 or 2027-01-15 09:30: what its defaults, stamps, rules and computed values read as now; the time of day when left out")
	exportCSV := flag.String("export-csv", "", "print a CSV file of this data object's records, those of the -db file or else its samples, as JSON")
	importCSV := flag.String("import-csv", "", "import the -csv file's rows into this data object's records, those of the -db file or else its samples, and print what it did as JSON")
	csvFile := flag.String("csv", "-", "the CSV file -import-csv reads, or - for standard input")
	flag.Parse()
	files := os.DirFS(*folder)
	var err error
	switch {
	case *importFrom != "":
		err = runImport(*importFrom, *folder, *asJSON, os.Stdout)
	case *fix != "":
		err = runFix(*folder, *fixView, viewdoc.FixRequest{Problem: *fixProblem, Node: *fixNode, Window: *fixWindow, Fix: *fix, Value: *fixValue, All: *fixAll})
	case *exportCSV != "":
		err = runExportCSV(*folder, *exportCSV, *database, os.Stdout)
	case *importCSV != "":
		err = runImportCSV(*folder, *importCSV, *csvFile, *database, os.Stdin, os.Stdout)
	case *held != "":
		err = runHeld(*database, *held)
	case *simulate != "":
		err = runSimulate(*folder, *simulate, *simulateWrite, *simulateValues, *simulateNow, os.Stdout)
	case *dataSamples != "":
		err = runDataSamples(*folder, *dataSamples, *sampleCount, *sampleDomain, os.Stdout)
	case *dataLogic != "":
		err = runDataLogic(*folder, *dataLogic, *dataInput, os.Stdin, os.Stdout)
	case *check:
		err = runCheck(files, *asJSON)
	case *list:
		err = runList(files)
	case *shot != "":
		err = runShot(files, *shot, *out, *dark, *width, *height)
	case *eject != "":
		err = runEject(files, *eject)
	default:
		err = errors.New("choose -check, -fix, -list, -shot, -eject, -held, -data-logic, -data-samples, -simulate, -export-csv, -import-csv or -import-constructor")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// runHeld says how many records have a value in a field, which is what stands between
// a person and removing it. The CLI asks here, because it does not link SQLite.
func runHeld(path, target string) error {
	table, field, found := strings.Cut(target, ".")
	if !found {
		return fmt.Errorf("-held takes table.field, not %q", target)
	}
	db, err := data.OpenFile(path)
	if err != nil {
		return err
	}
	defer db.Close()
	count, err := db.Held(table, field)
	if err != nil {
		return err
	}
	fmt.Println(count)
	return nil
}

// The severities of a finding. Only an error makes check fail, and a note is worth
// knowing but changes nothing.
const (
	severityError   = viewdoc.SeverityError
	severityWarning = viewdoc.SeverityWarning
	severityInfo    = viewdoc.SeverityInfo
)

// problem is one finding, in the file that needs changing. The design checks' findings
// have an ID, a code and the fixes -fix can apply.
type problem struct {
	ID       string        `json:"id,omitempty"`
	Code     string        `json:"code,omitempty"`
	File     string        `json:"file"`
	Window   string        `json:"window,omitempty"`
	Node     string        `json:"node,omitempty"`
	Property string        `json:"property,omitempty"`
	Message  string        `json:"message"`
	Severity string        `json:"severity"`
	Fixes    []viewdoc.Fix `json:"fixes,omitempty"`
}

// designProblems are what the design checks find in a view file, such as a control a
// screen reader cannot name. What compiling it says, the view's own load reports.
func designProblems(files fs.FS, file string) []problem {
	project, err := readView(files, file)
	if err != nil {
		return nil
	}
	var found []problem
	for _, p := range viewdoc.CheckDesign(project, viewdoc.DesignOptions{Views: true, Data: files}) {
		found = append(found, problem{ID: p.ID, Code: p.Code, File: file, Window: p.Window, Node: p.Node, Property: p.Property, Message: p.Message, Severity: p.Severity, Fixes: p.Fixes})
	}
	return found
}

func readView(files fs.FS, file string) (*viewdoc.Project, error) {
	data, err := fs.ReadFile(files, file)
	if err != nil {
		return nil, err
	}
	var project viewdoc.Project
	if err := json.Unmarshal(data, &project); err != nil {
		return nil, err
	}
	return &project, nil
}

// fixResult is what -fix prints: what it did, and what is left in the view.
type fixResult struct {
	viewdoc.FixResult
	File     string    `json:"file"`
	Problems []problem `json:"problems"`
}

// runFix applies one fix to a view file and writes it back, formatted as Constructor
// writes it.
func runFix(folder, file string, request viewdoc.FixRequest) error {
	if file == "" {
		return errors.New("-fix needs the -view file it changes")
	}
	files := os.DirFS(folder)
	project, err := readView(files, file)
	if err != nil {
		return err
	}
	next, result, err := viewdoc.ApplyFix(project, viewdoc.DesignOptions{Views: true, Data: files}, request)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	target := path.Join(folder, file)
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	if err := replaceFile(target, append(data, '\n'), info.Mode().Perm()); err != nil {
		return err
	}
	encoded, err := json.MarshalIndent(fixResult{FixResult: result, File: file, Problems: designProblems(files, file)}, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(encoded))
	return nil
}

// replaceFile writes data beside path and renames it over path, so a write that fails
// leaves the view as it was, and a watcher never reads half a file.
func replaceFile(path string, data []byte, mode os.FileMode) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), ".fix-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := os.Chmod(temporary.Name(), mode); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), path)
}

func fileProblem(file, message string) problem {
	return problem{File: file, Message: message, Severity: severityError}
}

func diagnosticProblem(file string, diagnostic view.Diagnostic) problem {
	found := problem{File: file, Node: diagnostic.Node, Property: diagnostic.Property, Message: diagnostic.Message, Severity: severityError}
	if diagnostic.Warning {
		found.Severity = severityWarning
	}
	return found
}

func (p problem) String() string {
	line := p.File
	switch p.Severity {
	case severityWarning:
		line = "warning: " + line
	case severityInfo:
		line = "note: " + line
	}
	if p.Node != "" {
		line += " node " + p.Node
	}
	if p.Property != "" {
		line += " property " + p.Property
	}
	return line + ": " + p.Message
}

func bindingsFor(files fs.FS) (*view.Bindings, error) {
	data, err := fs.ReadFile(files, view.ManifestFile)
	if errors.Is(err, fs.ErrNotExist) {
		return view.NewBindings(), nil
	}
	if err != nil {
		return nil, err
	}
	return view.ManifestBindings(data)
}

func runCheck(files fs.FS, asJSON bool) error {
	problems := []problem{}
	bindings, err := bindingsFor(files)
	if err != nil {
		problems = append(problems, fileProblem(view.ManifestFile, err.Error()))
		bindings = view.NewBindings()
	}
	components, err := fs.Glob(files, path.Join(viewdoc.ComponentsDir, "*"+viewdoc.ComponentExtension))
	if err != nil {
		return err
	}
	parsed := viewdoc.ProjectComponents{}
	for _, file := range components {
		name := strings.TrimSuffix(path.Base(file), viewdoc.ComponentExtension)
		data, err := fs.ReadFile(files, file)
		var component *viewdoc.ProjectComponent
		if err == nil {
			component, err = viewdoc.ParseProjectComponent(name, data)
		}
		if err != nil {
			problems = append(problems, fileProblem(file, err.Error()))
			continue
		}
		parsed[name] = component
	}
	for _, file := range components {
		component := parsed[strings.TrimSuffix(path.Base(file), viewdoc.ComponentExtension)]
		if component == nil {
			continue
		}
		for _, issue := range parsed.CheckComponent(component) {
			problems = append(problems, problem{File: file, Node: issue.NodeID, Property: issue.Property, Message: issue.Message, Severity: severityError})
		}
	}
	themes, err := fs.Glob(files, path.Join(skins.ThemesDir, "*"+skins.ThemeExtension))
	if err != nil {
		return err
	}
	for _, file := range themes {
		name := strings.TrimSuffix(path.Base(file), skins.ThemeExtension)
		data, err := fs.ReadFile(files, file)
		if err == nil {
			_, err = skins.ParseTheme(name, data)
		}
		if err != nil {
			problems = append(problems, fileProblem(file, err.Error()))
		}
	}
	problems = append(problems, checkData(files)...)
	views, err := fs.Glob(files, "*.view.json")
	if err != nil {
		return err
	}
	if len(views) == 0 {
		problems = append(problems, fileProblem(".", "no view files"))
	}
	for _, file := range views {
		page, err := view.LoadView(files, file, bindings)
		var failed *view.ViewError
		switch {
		case errors.As(err, &failed):
			for _, diagnostic := range failed.Diagnostics {
				problems = append(problems, diagnosticProblem(file, diagnostic))
			}
		case err != nil:
			problems = append(problems, fileProblem(file, err.Error()))
		default:
			for _, diagnostic := range page.Warnings() {
				problems = append(problems, diagnosticProblem(file, diagnostic))
			}
		}
		problems = append(problems, designProblems(files, file)...)
	}
	if asJSON {
		encoded, err := json.MarshalIndent(problems, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(encoded))
	} else if len(problems) == 0 {
		fmt.Println("No problems found.")
	}
	failed := slices.ContainsFunc(problems, func(found problem) bool { return found.Severity == severityError })
	if asJSON && failed {
		os.Exit(1)
	}
	if asJSON {
		return nil
	}
	lines := make([]string, len(problems))
	for i, found := range problems {
		lines[i] = found.String()
	}
	if !failed {
		if len(lines) > 0 {
			fmt.Println(strings.Join(lines, "\n"))
		}
		return nil
	}
	return errors.New(strings.Join(lines, "\n"))
}

type listedProperty struct {
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	Default any      `json:"default,omitempty"`
	Options []string `json:"options,omitempty"`
	Help    string   `json:"help,omitempty"`
}

type listedBinding struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	TwoWay bool   `json:"twoWay,omitempty"`
}

type listedComponent struct {
	Type        string           `json:"type"`
	Label       string           `json:"label"`
	Category    string           `json:"category"`
	Description string           `json:"description,omitempty"`
	Container   bool             `json:"container,omitempty"`
	Children    []string         `json:"allowedChildren,omitempty"`
	Project     bool             `json:"project"`
	Props       []listedProperty `json:"props"`
	Bindings    []listedBinding  `json:"bindings"`
	Events      []string         `json:"events"`
}

func runList(files fs.FS) error {
	listed, err := listing(files)
	if err != nil {
		return err
	}
	encoded, err := json.MarshalIndent(listed, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(encoded))
	return nil
}

// listing is everything a tool needs to write a view without guessing.
func listing(files fs.FS) (map[string]any, error) {
	components, err := viewdoc.LoadProjectComponents(files, ".")
	if err != nil {
		return nil, err
	}
	viewdoc.UseProjectComponents(components)
	listed := []listedComponent{}
	for _, spec := range viewdoc.Components() {
		if !viewdoc.RuntimeSupported(spec.Type) {
			continue
		}
		component := listedComponent{
			Type: spec.Type, Label: spec.Label, Category: spec.Category, Description: spec.Description, Container: spec.Container,
			Children: spec.AllowedChildren, Project: components[spec.Type] != nil,
			Props: []listedProperty{}, Bindings: []listedBinding{}, Events: []string{},
		}
		for _, property := range viewdoc.RuntimeProps(spec) {
			component.Props = append(component.Props, listedProperty{property.Key, property.Type, property.Default, property.Options, property.Help})
		}
		for _, target := range viewdoc.BindingTargetsFor(spec.Type) {
			component.Bindings = append(component.Bindings, listedBinding{target.Name, target.Kind, target.TwoWay})
		}
		for _, event := range viewdoc.EventTargetsFor(spec.Type) {
			component.Events = append(component.Events, event.Name)
		}
		listed = append(listed, component)
	}
	sort.Slice(listed, func(i, j int) bool { return listed[i].Type < listed[j].Type })
	return map[string]any{
		"components":  listed,
		"families":    skins.Families(files, "."),
		"icons":       viewdoc.IconNames(),
		"motion":      viewdoc.MotionCatalog(),
		"styles":      viewdoc.StyleProperties(),
		"styleValues": viewdoc.StyleValues(),
		"colorTokens": viewdoc.ColorTokens(),
		"tokens":      map[string][]string{"colors": skins.ColorTokens(), "metrics": skins.MetricTokens(), "motion": skins.MotionTokens()},
	}, nil
}

// runShot draws a view in a real window that closes itself. Bound values come
// from the running application, so here text shows the name of its property.
// ejectManifest is what eject reads from the manifest.
type ejectManifest struct {
	Properties []struct {
		Name, Type string
		Fields     []struct{ Name, Go string }
	}
	ActionArgs map[string]string
	Snapshots  []string
}

// runEject writes a view as Go. The project's package holds it, so the package and
// the model come from the file's own name. What did not carry over goes to standard
// error, where a person will see it, and stands as a TODO in the code.
func runEject(files fs.FS, file string) error {
	data, err := fs.ReadFile(files, file)
	if err != nil {
		return err
	}
	var project viewdoc.Project
	if err := json.Unmarshal(data, &project); err != nil {
		return err
	}
	if len(project.Windows) == 0 {
		return errors.New(file + " has no window")
	}
	components, err := viewdoc.LoadProjectComponents(files, ".")
	if err != nil {
		return err
	}
	root, _, err := components.ExpandAll(project.Windows[0].Root)
	if err != nil {
		return err
	}
	window := *project.Windows[0]
	window.Root = root
	types := viewdoc.EjectTypes{Properties: map[string]string{}, Fields: map[string]map[string]string{}, ActionArgs: map[string]string{}, Snapshots: map[string]bool{}}
	if listed, err := fs.ReadFile(files, viewdoc.ViewManifestFile); err == nil {
		var manifest ejectManifest
		if err := json.Unmarshal(listed, &manifest); err != nil {
			return err
		}
		for _, property := range manifest.Properties {
			types.Properties[property.Name] = property.Type
			shape := strings.TrimPrefix(property.Type, "[]")
			for _, field := range property.Fields {
				if field.Go != "" {
					if types.Fields[shape] == nil {
						types.Fields[shape] = map[string]string{}
					}
					types.Fields[shape][field.Name] = field.Go
				}
			}
		}
		types.ActionArgs = manifest.ActionArgs
		for _, name := range manifest.Snapshots {
			types.Snapshots[name] = true
		}
	}
	base := strings.TrimSuffix(file, viewdoc.ViewFileSuffix)
	code, notes, err := viewdoc.Eject(&window, file, "views", strings.ToUpper(base[:1])+base[1:], types)
	if err != nil {
		return err
	}
	for _, note := range notes {
		fmt.Fprintf(os.Stderr, "%s: %s\n", note.NodeID, note.Message)
	}
	formatted, err := format.Source(code)
	if err != nil {
		return fmt.Errorf("the Go did not format: %w", err)
	}
	_, err = os.Stdout.Write(formatted)
	return err
}

// shotAppearance is how a shot is drawn. A picture should not depend on the computer
// it was drawn on: a view that follows the system draws light, or dark when asked, so
// that a person or an agent on a dark Mac still sees both. A view that sets its own
// mode keeps it unless dark is asked for.
func shotAppearance(files fs.FS, file string, dark bool) (view.Appearance, error) {
	if dark {
		return view.AppearanceDark, nil
	}
	data, err := fs.ReadFile(files, file)
	if err != nil {
		return 0, err
	}
	var doc struct {
		Theme struct {
			Mode string `json:"mode"`
		} `json:"theme"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return 0, err
	}
	if doc.Theme.Mode == "dark" {
		return view.AppearanceDark, nil
	}
	return view.AppearanceLight, nil
}

func runShot(files fs.FS, file, out string, dark bool, width, height int) error {
	bindings, err := bindingsFor(files)
	if err != nil {
		return err
	}
	done, err := shotData(files, bindings)
	if err != nil {
		return err
	}
	defer done()
	page, err := view.LoadView(files, file, bindings)
	if err != nil {
		return err
	}
	if appearance, err := shotAppearance(files, file, dark); err != nil {
		return err
	} else {
		page.SetAppearance(appearance)
	}
	// A picture for a developer, as wails3 shot draws: it works with no GPU.
	uihost.AcceptSoftwareDevice()
	app := application.New(application.Options{
		Name: "View preview",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	const settleFrames = 30
	var failure error
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Width: width, Height: height, Content: view.Content(page,
		view.OnError(func(err error) { failure = err }), view.Capture(uihost.Key{}, settleFrames, out))})
	if err := app.Run(); err != nil {
		return err
	}
	if failure != nil {
		return failure
	}
	if _, err := os.Stat(out); err != nil {
		return fmt.Errorf("no picture was saved: %w", err)
	}
	return nil
}

// checkData reads the data files as an application does, computed values and rules
// included, so a mistake in one is found before the application runs into it.
func checkData(files fs.FS) []problem {
	paths, err := fs.Glob(files, path.Join(dataobject.Folder, "*"+dataobject.Extension))
	if err != nil {
		return []problem{fileProblem(dataobject.Folder, err.Error())}
	}
	var problems []problem
	report := func(file string, err error) {
		for _, line := range strings.Split(err.Error(), "\n") {
			problems = append(problems, fileProblem(file, line))
		}
	}
	var objects []*dataobject.Object
	byName := map[string]string{}
	for _, file := range paths {
		content, err := fs.ReadFile(files, file)
		var object *dataobject.Object
		if err == nil {
			object, err = dataobject.Parse(strings.TrimSuffix(path.Base(file), dataobject.Extension), content)
		}
		if err == nil {
			err = object.Validate()
		}
		if err != nil {
			report(file, err)
			continue
		}
		objects = append(objects, object)
		byName[object.File] = file
	}
	// A reference or a total reads other files, so what they say is checked together,
	// and each problem is put on the file that has it.
	if err := dataobject.Check(objects); err != nil {
		for _, line := range strings.Split(err.Error(), "\n") {
			at := dataobject.Folder
			if name, _, found := strings.Cut(line, dataobject.Extension+": "); found && byName[name] != "" {
				at = byName[name]
			}
			problems = append(problems, fileProblem(at, line))
		}
	}
	set, _ := datalogic.CompileSet(objects)
	for _, object := range objects {
		if err := set.Problem(object.File); err != nil {
			report(byName[object.File], err)
		}
	}
	if err := datalogic.CheckRules(objects); err != nil {
		for _, line := range strings.Split(err.Error(), "\n") {
			problems = append(problems, fileProblem(dataobject.Folder, line))
		}
	}
	// A rule that is written well but cannot do what it means is a warning: the file
	// reads, and every write the rule follows would be undone.
	for _, advice := range datalogic.AdviseRules(objects) {
		problems = append(problems, problem{File: path.Join(dataobject.Folder, advice.Object+dataobject.Extension), Code: CodeRuleCreateLeavesOut,
			Message: advice.Message, Severity: severityWarning})
	}
	return problems
}

// CodeRuleCreateLeavesOut is a rule creating a record without a field its object
// requires.
const CodeRuleCreateLeavesOut = "data.rule-create-leaves-out"
