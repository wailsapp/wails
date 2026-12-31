package templates

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"text/template"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/hangguard"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// The data-app templates are views projects on wails' data model: data objects in
// views/data, data-source nodes in the views, and nothing in Go that the data files
// can say. Each test here runs over every native template with a views/data folder.

// minDataTemplates is how many there are: contacts and expenses.
const minDataTemplates = 2

// dataTemplate is a native template with data objects.
type dataTemplate struct {
	TemplateData
	objects []*dataobject.Object
}

func dataTemplates(t *testing.T) []dataTemplate {
	t.Helper()
	var found []dataTemplate
	for _, native := range nativeTemplates(t) {
		files, err := fs.Glob(templates, native.Name+"/views/data/*.data.json")
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 0 {
			continue
		}
		template := dataTemplate{TemplateData: native}
		for _, file := range files {
			content, err := fs.ReadFile(templates, file)
			if err != nil {
				t.Fatal(err)
			}
			object, err := dataobject.Parse(strings.TrimSuffix(path.Base(file), ".data.json"), content)
			if err != nil {
				t.Fatalf("%s: %v", file, err)
			}
			template.objects = append(template.objects, object)
		}
		found = append(found, template)
	}
	if len(found) < minDataTemplates {
		t.Fatalf("%d data templates, want %d", len(found), minDataTemplates)
	}
	return found
}

// renderProject writes a template out as a project whose module is hello, with its
// .tmpl files rendered, and returns the project's folder.
func renderProject(t *testing.T, name string) string {
	t.Helper()
	root := t.TempDir()
	values := map[string]string{"BinaryName": "hello", "ModulePath": "hello", "ProjectName": "Hello"}
	err := fs.WalkDir(templates, name, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative := strings.TrimPrefix(strings.TrimPrefix(file, name), "/")
		if entry.IsDir() {
			return os.MkdirAll(filepath.Join(root, filepath.FromSlash(relative)), 0o755)
		}
		if relative == "template.yaml" || strings.HasPrefix(relative, "docs/") || repositoryTest(relative) {
			return nil
		}
		content, err := fs.ReadFile(templates, file)
		if err != nil {
			return err
		}
		target := strings.TrimSuffix(relative, ".tmpl")
		if strings.HasSuffix(relative, ".tmpl") {
			parsed, err := template.New(path.Base(target)).Parse(string(content))
			if err != nil {
				return err
			}
			var rendered bytes.Buffer
			if err := parsed.Execute(&rendered, values); err != nil {
				return err
			}
			content = rendered.Bytes()
		}
		return os.WriteFile(filepath.Join(root, filepath.FromSlash(target)), content, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module hello\n\ngo 1.26.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := viewgen.EnsureFolders(filepath.Join(root, "views")); err != nil {
		t.Fatal(err)
	}
	return root
}

// previewProject reads the view the Start screen shows for a template.
func previewProject(t *testing.T, native TemplateData) (*viewdoc.Project, string) {
	t.Helper()
	file := path.Clean(path.Join(native.Name, native.Preview))
	content, err := fs.ReadFile(templates, file)
	if err != nil {
		t.Fatal(err)
	}
	var project viewdoc.Project
	if err := json.Unmarshal(content, &project); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	return &project, path.Base(file)
}

// TestDataTemplatesCheckClean: what wails3 edit check and the editor's Problems panel
// look at. The views are valid with no design, accessibility or render problems, the
// data files' computed values and rules compile, and the rules name only objects and
// fields there are.
func TestDataTemplatesCheckClean(t *testing.T) {
	for _, template := range dataTemplates(t) {
		t.Run(template.Name, func(t *testing.T) {
			views, err := fs.Glob(templates, template.Name+"/views/*.view.json")
			if err != nil || len(views) == 0 {
				t.Fatalf("no views: %v", err)
			}
			for _, file := range views {
				content, err := fs.ReadFile(templates, file)
				if err != nil {
					t.Fatal(err)
				}
				var project viewdoc.Project
				if err := json.Unmarshal(content, &project); err != nil {
					t.Fatalf("%s: %v", file, err)
				}
				for _, issue := range viewdoc.ValidateProject(&project) {
					t.Errorf("%s: %s %s: %s", file, issue.NodeID, issue.Property, issue.Message)
				}
				for _, problem := range viewdoc.CheckDesign(&project, viewdoc.DesignOptions{Views: true}) {
					t.Errorf("%s: %s problem at %s: %s", file, problem.Severity, problem.Node, problem.Message)
				}
			}
			if err := dataobject.Check(template.objects); err != nil {
				t.Fatal(err)
			}
			for _, object := range template.objects {
				if _, err := datalogic.Compile(object); err != nil {
					t.Errorf("%s: %v", object.Name, err)
				}
			}
			if err := datalogic.CheckRules(template.objects); err != nil {
				t.Error(err)
			}
		})
	}
}

// TestDataTemplatesSamplesPassTheirOwnChecks: a sample a save would refuse would be a
// first run that starts with a record the person cannot save again. Every object has
// samples and seeds them, each passes its object's checks and works out each computed
// value, and no two share a value a unique field holds.
func TestDataTemplatesSamplesPassTheirOwnChecks(t *testing.T) {
	for _, template := range dataTemplates(t) {
		t.Run(template.Name, func(t *testing.T) {
			for _, object := range template.objects {
				logic, err := datalogic.Compile(object)
				if err != nil {
					t.Fatal(err)
				}
				if len(object.Samples) < 3 || !object.Seed {
					t.Errorf("%s has %d samples, seeded %v: a first run should start with some", object.Name, len(object.Samples), object.Seed)
				}
				seen := map[string]map[string]bool{}
				for i, sample := range object.Samples {
					record := logic.Sample(sample)
					for id, value := range logic.Fill(record, time.Now()) {
						record[id] = value
					}
					if refusal := logic.Check(record); refusal != nil {
						t.Errorf("%s sample %d: %s %s", object.Name, i+1, refusal.Field.Name, refusal.Problem)
					}
					for _, field := range logic.Unique() {
						text := strings.ToLower(datalogic.Text(record[field.ID]))
						if text == "" {
							continue
						}
						if seen[field.ID] == nil {
							seen[field.ID] = map[string]bool{}
						}
						if seen[field.ID][text] {
							t.Errorf("%s sample %d repeats %s %q", object.Name, i+1, field.Name, text)
						}
						seen[field.ID][text] = true
					}
				}
				// A computed value that cannot be worked out shows as an empty cell, on the
				// canvas and in the table, so each sample's must show something.
				rows := logic.Samples()
				for _, value := range logic.Names() {
					for i, row := range rows {
						if row[value] == "" {
							t.Errorf("%s sample %d: %s works out as nothing, as one that cannot be worked out does", object.Name, i+1, value)
						}
					}
				}
			}
		})
	}
}

// boundTables are the tables of a window that show a data-source's rows.
func boundTables(root *viewdoc.Node) []*viewdoc.Node {
	var tables []*viewdoc.Node
	var walk func(*viewdoc.Node)
	walk = func(n *viewdoc.Node) {
		if n == nil {
			return
		}
		if bindings, _ := n.Bindings(); n.Type == "table" && strings.HasSuffix(bindings["rows"].Source, ".rows") {
			tables = append(tables, n)
		}
		for _, child := range n.Children {
			walk(child)
		}
	}
	walk(root)
	return tables
}

// TestDataTemplatesShowTheirSamplesOnTheCanvas: the Start screen's picture and the
// editor's canvas show a template's tables with its sample rows, not placeholders.
func TestDataTemplatesShowTheirSamplesOnTheCanvas(t *testing.T) {
	for _, template := range dataTemplates(t) {
		t.Run(template.Name, func(t *testing.T) {
			project, _ := previewProject(t, template.TemplateData)
			files := os.DirFS(filepath.Join(renderProject(t, template.Name), "views"))
			window := project.Windows[0]
			tables := boundTables(window.Root)
			if len(tables) == 0 {
				t.Fatal("the first window has no table on a data-source")
			}
			rows := datalogic.PreviewRows(files, ".", window.Root)
			for _, table := range tables {
				bindings, _ := table.Bindings()
				source := bindings["rows"].Source
				if len(rows[source]) == 0 {
					t.Errorf("table %s shows no sample rows on the canvas (sources %v)", table.ID, slices.Sorted(mapKeysOf(rows)))
				}
			}
		})
	}
}

func mapKeysOf[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for key := range m {
			if !yield(key) {
				return
			}
		}
	}
}

// TestDataTemplatesFirstWindowShowsData: the template's first window, run as a
// development build runs it, over a database made on first run, shows the samples
// in its tables.
func TestDataTemplatesFirstWindowShowsData(t *testing.T) {
	for _, template := range dataTemplates(t) {
		t.Run(template.Name, func(t *testing.T) {
			project, name := previewProject(t, template.TemplateData)
			files := os.DirFS(filepath.Join(renderProject(t, template.Name), "views"))
			b := view.NewBindings()
			db, err := data.OpenFile(filepath.Join(t.TempDir(), "data.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { db.Close() })
			datasource.Open(b, "hello", db)
			v, err := view.LoadView(files, name, b)
			if err != nil {
				t.Fatal(err)
			}
			window := project.Windows[0]
			width, height := max(window.Width, 800), max(window.Height, 600)
			host := fluidui.NewUI()
			renderer, err := testrender.New(width, height, 1, fluidui.NeutralLight())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { renderer.Close() })
			t.Cleanup(host.Close)
			host.MeasureWidget = renderer.MeasureWidget
			host.Viewport = fluidui.Rect{W: float64(width), H: float64(height)}
			if err := host.AddTree(fluidui.FlexColumn(v.Element("shown")).ID("page").Size(float64(width), float64(height))); err != nil {
				t.Fatal(err)
			}
			shown := func(table string) int {
				count := 0
				for n := 0; ; n++ {
					row, found := host.Lookup(fmt.Sprintf("%s::rows:row:%d:row", viewdoc.WidgetID(table), n))
					if !found {
						return count
					}
					if host.Visible(row.ID) {
						count++
					}
				}
			}
			for _, table := range boundTables(window.Root) {
				deadline := time.Now().Add(10 * time.Second)
				for shown(table.ID) == 0 {
					if time.Now().After(deadline) {
						t.Fatalf("table %s shows no rows", table.ID)
					}
					host.Flush()
					if err := host.Layout(host.Viewport); err != nil {
						t.Fatal(err)
					}
					host.Update(0)
					time.Sleep(time.Millisecond)
				}
			}
		})
	}
}

// TestDataTemplatesBuildAndRun builds each data template as its own module against
// this checkout, runs it as wails3 shot does inside a headless compositor, and checks
// its first window drew and its database holds the samples.
func TestDataTemplatesBuildAndRun(t *testing.T) {
	if os.Getenv("FLUIDUI_BUILD_APPS") != "1" {
		t.Skip("set FLUIDUI_BUILD_APPS=1 to build and run the data templates")
	}
	if runtime.GOOS == "linux" {
		if _, err := exec.LookPath("cage"); err != nil {
			t.Skip("cage runs the applications headless on Linux")
		}
	}
	checkout, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	sum, err := os.ReadFile(filepath.Join(checkout, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	for _, template := range dataTemplates(t) {
		t.Run(template.Name, func(t *testing.T) {
			project := renderProject(t, template.Name)
			module := "module hello\n\ngo 1.26.0\n\nrequire github.com/wailsapp/wails/v3 v3.0.0\n\nreplace github.com/wailsapp/wails/v3 => " + strconv.Quote(checkout) + "\n"
			if err := os.WriteFile(filepath.Join(project, "go.mod"), []byte(module), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(project, "go.sum"), sum, 0o644); err != nil {
				t.Fatal(err)
			}
			program := filepath.Join(project, "hello")
			if runtime.GOOS == "windows" {
				program += ".exe"
			}
			build := exec.Command("go", "build", "-mod=mod", "-o", program, ".")
			build.Dir = project
			if output, err := build.CombinedOutput(); err != nil {
				t.Fatalf("%s does not build: %v\n%s", template.Name, err, output)
			}
			home := filepath.Join(project, "home")
			shot := filepath.Join(project, "shot.png")
			run := exec.Command(program)
			if runtime.GOOS == "linux" {
				runtimeDir := filepath.Join(project, "run")
				if err := os.MkdirAll(runtimeDir, 0o700); err != nil {
					t.Fatal(err)
				}
				run = exec.Command("cage", "--", program)
				run.Env = append(withoutDisplay(os.Environ()), "WLR_BACKENDS=headless", "WLR_LIBINPUT_NO_DEVICES=1", "WLR_RENDERER=pixman", "XDG_RUNTIME_DIR="+runtimeDir)
			} else {
				run.Env = os.Environ()
			}
			run.Dir = project
			run.Env = append(run.Env, "XDG_CONFIG_HOME="+filepath.Join(home, ".config"), "HOME="+home, "AppData="+filepath.Join(home, "AppData"))
			run.Env = append(run.Env, uihost.Shot{Path: shot, Width: 1280, Height: 800}.Environment()...)
			if output, err := hangguard.CombinedOutput(run, hangguard.Limit); err != nil {
				t.Fatalf("%s did not run: %v\n%s", template.Name, err, output)
			}
			file, err := os.Open(shot)
			if err != nil {
				t.Fatalf("%s drew nothing: %v", template.Name, err)
			}
			defer file.Close()
			if picture, err := png.Decode(file); err != nil || picture.Bounds().Dx() == 0 {
				t.Fatalf("%s's picture: %v", template.Name, err)
			}
			config := map[string]string{"darwin": filepath.Join(home, "Library", "Application Support"), "windows": filepath.Join(home, "AppData")}[runtime.GOOS]
			if config == "" {
				config = filepath.Join(home, ".config")
			}
			db, err := data.OpenFile(filepath.Join(config, "hello", "data.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			for _, object := range template.objects {
				shape, err := object.StructType()
				if err != nil {
					t.Fatal(err)
				}
				store, err := data.OpenType(db, object.Table, shape)
				if err != nil {
					t.Fatal(err)
				}
				count, err := store.Count()
				if err != nil {
					t.Fatal(err)
				}
				if count != len(object.Samples) {
					t.Errorf("%s holds %d records, want its %d samples", object.Table, count, len(object.Samples))
				}
			}
		})
	}
}

func withoutDisplay(environment []string) []string {
	return slices.DeleteFunc(slices.Clone(environment), func(entry string) bool {
		return strings.HasPrefix(entry, "DISPLAY=") || strings.HasPrefix(entry, "WAYLAND_DISPLAY=")
	})
}
