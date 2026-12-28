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
	"slices"
	"sort"
	"strings"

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
	database := flag.String("db", "", "the database file -held reads")
	flag.Parse()
	files := os.DirFS(*folder)
	var err error
	switch {
	case *held != "":
		err = runHeld(*database, *held)
	case *check:
		err = runCheck(files, *asJSON)
	case *list:
		err = runList(files)
	case *shot != "":
		err = runShot(files, *shot, *out, *dark, *width, *height)
	case *eject != "":
		err = runEject(files, *eject)
	default:
		err = errors.New("choose -check, -list, -shot, -eject or -held")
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

// The severities of a finding. Only an error makes check fail.
const (
	severityError   = "error"
	severityWarning = "warning"
)

// problem is one finding, in the file that needs changing.
type problem struct {
	File     string `json:"file"`
	Node     string `json:"node,omitempty"`
	Property string `json:"property,omitempty"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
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
	if p.Severity == severityWarning {
		line = "warning: " + line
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
