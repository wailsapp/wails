package setupui

import (
	"image/color"
	"strconv"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/internal/setupwizard"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// startBuildingURL is where Start Building takes a new user.
const startBuildingURL = "https://v3alpha.wails.io/quick-start/first-app/"

// projectsPage is ProjectsPage: the author, company and bundle identifier new
// projects start with, each a row that becomes a field when clicked.
func (a *App) projectsPage() fluidui.Element {
	group := fluidui.FlexColumn(
		a.settingsRow("author", "Author", "Your Name", false,
			func(d setupwizard.GlobalDefaults) string { return d.Author.Name },
			func(d *setupwizard.GlobalDefaults, v string) { d.Author.Name = v }),
		a.settingsRow("company", "Company", "Acme Corp", false,
			func(d setupwizard.GlobalDefaults) string { return d.Author.Company },
			func(d *setupwizard.GlobalDefaults, v string) { d.Author.Company = v }),
		a.settingsRow("bundle", "Bundle identifier", "com.example", true,
			func(d setupwizard.GlobalDefaults) string { return d.Project.ProductIdentifierPrefix },
			func(d *setupwizard.GlobalDefaults, v string) { d.Project.ProductIdentifierPrefix = v }),
	).ID("project-settings").Fluid()
	frame := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		// .settings-group: black/4 with a black/8 edge, and white/10 with a glass edge in dark.
		r.Shadow(b, 12, pick2(r, 12, 30), pick(r, alpha(black, 0.08), alpha(black, 0.35)))
		r.Fill(b, 12, pick(r, alpha(black, 0.04), alpha(white, 0.10)))
		r.Border(b, 12, 1, pick(r, alpha(black, 0.08), alpha(white, 0.08)))
	}).ID("project-settings-fill").Absolute(fluidui.Px(0), fluidui.Px(0), fluidui.Px(0), fluidui.Px(0))
	body := fluidui.FlexColumn(
		fluidui.FlexColumn(frame, group).ID("project-settings-frame").Radius(12).ClipContent().Fluid(),
		gap("projects-note-gap", 12),
		smallCentred("projects-note", "These defaults are used when creating new projects").Fluid(),
	).ID("projects-content").Width(fluidui.Px(576)).MaxWidth(fluidui.Percent(100)).AlignSelf(fluidui.AlignCenter)
	next := a.do(func() { a.navigate(stepSigning) })
	return a.pageTemplate("projects", "Project Defaults",
		subtitle("projects-sub", "Set defaults for new Wails projects"),
		body,
		actions("projects-actions", []fluidui.Element{
			a.backButton("projects-back"),
			button("projects-continue", "Continue", stylePrimary).
				BindText(fluidui.Computed(a.savingDefaults, func(s bool) string {
					if s {
						return "Saving..."
					}
					return "Continue"
				})).BindEnabled(fluidui.Computed(a.savingDefaults, func(s bool) bool { return !s })).Do(next),
		}, button("projects-skip", "Skip", styleLink).Do(next), 6),
	)
}

// settingsRow is one row of the settings group: the setting and its value with a
// ▸, which becomes a field while it is edited. Enter or leaving the field keeps
// the text and Escape drops it, as the web's row does.
func (a *App) settingsRow(id, label, placeholder string, mono bool, get func(setupwizard.GlobalDefaults) string, set func(*setupwizard.GlobalDefaults, string)) fluidui.Element {
	editing := fluidui.Computed(a.editing, func(e string) bool { return e == id })
	notEditing := fluidui.Computed(editing, func(e bool) bool { return !e })
	value := fluidui.Computed(a.defaults, func(d setupwizard.GlobalDefaults) string {
		if v := get(d); v != "" {
			return v
		}
		if mono {
			return "com.example"
		}
		return "Not set"
	})
	valueText := fluidui.Text("").ID("value-" + id).BindText(value).FontSize(14).Muted()
	if mono {
		valueText = valueText.WithFontFamily(fluidui.MonospaceFont)
	}
	shown := fluidui.FlexRow(
		fluidui.Text(label).ID("label-"+id).FontSize(14).Weight(500),
		spacer("space-"+id),
		valueText,
		custom("chevron-"+id, 8, 8, func(r *fluidui.Renderer, b fluidui.Rect) {
			drawBitmap(r, b, a.assets.glyph("M7 4l13 8-13 8z", box24, pick(r, gray400, alpha(white, 0.4))))
		}),
	).ID("shown-"+id).Gap(8).Align(fluidui.AlignCenter).Padding(0, 20).Height(fluidui.Px(52)).Fluid()
	// The row's accessible name follows its value, so a screen reader hears the current one.
	hit := fluidui.Button("").ID("row-"+id).BindText(fluidui.Computed(value, func(v string) string { return label + ": " + v + ". Click to edit." })).
		Absolute(fluidui.Px(0), fluidui.Px(0), fluidui.Px(0), fluidui.Px(0)).OnClick(func() {
		a.draft.Set(get(a.defaults.Get()))
		a.editing.Set(id)
		a.focusPending.Store(id)
	})
	hit.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		if s.Hovered {
			r.Fill(w.Bounds, 0, pick(r, alpha(black, 0.04), alpha(white, 0.06)))
		}
		if s.Focused {
			r.Border(w.Bounds.Inset(1), 0, 2, red500)
		}
		return true
	}
	row := fluidui.FlexColumn(shown, hit).ID("display-" + id).Fluid().BindVisible(notEditing)
	commit := func() {
		if a.editing.Get() != id {
			return
		}
		d := a.defaults.Get()
		set(&d, a.draft.Get())
		a.defaults.Set(d)
		a.editing.Set("")
	}
	input := fluidui.NewInput(fluidui.InputProps{Placeholder: placeholder, OnCommit: func(string) { commit() }}).ID("input-" + id).
		BindValue(a.draft).Fluid()
	if mono {
		input = input.WithFontFamily(fluidui.MonospaceFont)
	}
	// The field takes the focus as it appears, as the web's autoFocus does.
	input = input.WithBeforeLayout(func(u *fluidui.UI, w *fluidui.Widget) {
		if a.focusPending.Load() == id && a.editing.Get() == id && u.Focused() != w.ID {
			if u.FocusWidget(w.ID) {
				a.focusPending.Store("")
			}
		}
	})
	input.Widget.OnKey = func(key fluidui.Key, _ fluidui.Modifiers) bool {
		if key == fluidui.KeyEscape {
			a.editing.Set("")
			return true
		}
		return false
	}
	field := fluidui.FlexRow(input).ID("field-"+id).Height(fluidui.Px(52)).Padding(0, 20).Align(fluidui.AlignCenter).BindVisible(editing)
	divider := fluidui.FlexColumn().ID("divider-" + id).Height(fluidui.Px(1)).Fluid().Background(fluidui.Solid(fluidui.ColorBorder))
	if id == "author" {
		divider = fluidui.FlexColumn().ID("divider-" + id)
	}
	return fluidui.FlexColumn(divider, row, field).ID("setting-" + id).Fluid()
}

// languagePage is LanguageSelectPage: JavaScript or TypeScript.
func (a *App) languagePage() fluidui.Element {
	card := func(id, name, note, logo string, ts bool, ring color.NRGBA) fluidui.Element {
		b := fluidui.Button(name).ID(id).Size(160, 192).OnClick(func() { a.preferTS.Set(ts) })
		b.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
			selected := a.preferTS.Get() == ts
			bounds := w.Bounds
			if selected {
				r.Shadow(bounds, 12, 15, alpha(ring, 0.2))
				r.Fill(bounds, 12, pick(r, white, rgb(0x0b0f17)))
				r.Fill(bounds, 12, alpha(ring, 0.1))
				r.Border(bounds, 12, 2, ring)
			} else {
				fill := pick(r, gray100, alpha(white, 0.05))
				if s.Hovered {
					fill = pick(r, gray200, alpha(white, 0.1))
				}
				r.Fill(bounds, 12, fill)
				r.Border(bounds, 12, 2, pick(r, gray200, alpha(white, 0.1)))
			}
			// p-5, gap-3: a 64px box holding a 56px logo, the name and the note.
			top := bounds.Y + (bounds.H-(64+12+28+12+16))/2
			drawBitmap(r, fluidui.Rect{X: bounds.X + (bounds.W-56)/2, Y: top + 4, W: 56, H: 56}, a.assets.logos[logo])
			nw, nh := r.Measure(name, 18, 600)
			r.Text(fluidui.Rect{X: bounds.X + (bounds.W-nw)/2, Y: top + 76 + (28-nh)/2, W: nw + 1, H: nh}, name, 18, 600, pick(r, gray900, white), false)
			tw, th := r.Measure(note, 12, 400)
			r.Text(fluidui.Rect{X: bounds.X + (bounds.W-tw)/2, Y: top + 116 + (16-th)/2, W: tw + 1, H: th}, note, 12, 400, pick(r, gray500, alpha(white, 0.5)), false)
			return true
		}
		return b
	}
	return centred("language",
		title("language-title", "Language Preference"),
		gap("language-title-gap", 8),
		subtitle("language-body", "Choose your preferred language for new projects").MaxWidth(fluidui.Px(448)),
		gap("language-body-gap", 32),
		fluidui.FlexRow(
			card("language-js", "JavaScript", "Dynamic typing", "javascript", false, yellow400),
			card("language-ts", "TypeScript", "Type safety", "typescript", true, blue400),
		).ID("language-choices").Gap(16),
		gap("language-choices-gap", 32),
		actions("language-actions", []fluidui.Element{
			a.backButton("language-back"),
			sized("language-continue", "Continue", stylePrimary, 24, 40).Do(a.do(func() {
				if a.preferTS.Get() {
					a.navigate(stepBindingStyle)
				} else {
					a.navigate(stepTemplateSelect)
				}
			})),
		}, none, 0),
	)
}

// bindingPage is BindingStylePage: interfaces or classes for Go structs.
func (a *App) bindingPage() fluidui.Element {
	card := func(id, name string, interfaces bool, code []string, features []string, ring color.NRGBA) fluidui.Element {
		selected := fluidui.Computed(a.useInterfaces, func(v bool) bool { return v == interfaces })
		frame := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			if selected.Get() {
				r.Shadow(b, 12, 15, alpha(ring, 0.2))
				r.Fill(b, 12, pick(r, white, rgb(0x0b0f17)))
				r.Fill(b, 12, alpha(ring, 0.1))
				r.Border(b, 12, 2, ring)
				return
			}
			r.Fill(b, 12, alpha(white, 0.05))
			r.Border(b, 12, 2, alpha(white, 0.1))
		}).ID(id+"-frame").Absolute(fluidui.Px(0), fluidui.Px(0), fluidui.Px(0), fluidui.Px(0))
		lines := []fluidui.Element{}
		for i, f := range features {
			lines = append(lines, fluidui.Text(f).ID(id+"-feature-"+strconv.Itoa(i)).FontSize(10).Muted())
		}
		content := fluidui.FlexColumn(
			fluidui.Text(name).ID(id+"-name").FontSize(16).Weight(600),
			fluidui.Text(strings.Join(code, "\n")).ID(id+"-code").FontSize(10).WithFontFamily(fluidui.MonospaceFont).
				Padding(8).Radius(8).Background(fluidui.Solid(fluidui.ColorMuted)).Fluid(),
			fluidui.FlexColumn(lines...).ID(id+"-features").Gap(2),
		).ID(id + "-content").Gap(8).Padding(16).Fluid()
		hit := fluidui.Button(name).ID(id).Absolute(fluidui.Px(0), fluidui.Px(0), fluidui.Px(0), fluidui.Px(0)).OnClick(func() { a.useInterfaces.Set(interfaces) })
		hit.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
			if s.Hovered && !selected.Get() {
				r.Fill(w.Bounds, 12, alpha(white, 0.05))
			}
			if s.Focused {
				r.Border(w.Bounds.Inset(-4), 14, 2, ring)
			}
			return true
		}
		return fluidui.FlexColumn(frame, content, hit).ID(id + "-card").Width(fluidui.Px(224)).NoShrink()
	}
	return centred("binding",
		title("binding-title", "TypeScript Binding Style"),
		gap("binding-title-gap", 8),
		subtitle("binding-body", "Choose how Go structs are represented in TypeScript").MaxWidth(fluidui.Px(512)),
		gap("binding-body-gap", 24),
		fluidui.FlexRow(
			card("binding-interfaces", "Interfaces", true,
				[]string{"interface Person {", "  name: string;", "  age: number;", "}"},
				[]string{"Lightweight types", "No runtime code", "Simpler output"}, blue400),
			card("binding-classes", "Classes", false,
				[]string{"class Person {", "  name: string;", "  age: number;", "  constructor(src) {", "    Object.assign(this, src);", "  }", "  static createFrom(src) {", "    return new Person(src);", "  }", "}"},
				[]string{"Factory methods", "Default initialisation", "More verbose"}, purple400),
		).ID("binding-choices").Gap(16).Align(fluidui.AlignStretch),
		gap("binding-choices-gap", 32),
		actions("binding-actions", []fluidui.Element{
			a.backButton("binding-back"),
			sized("binding-continue", "Continue", stylePrimary, 24, 40).Do(a.do(func() { a.navigate(stepTemplateSelect) })),
		}, none, 0),
	)
}

// frameworks are the templates TemplateSelectPage offers.
var frameworks = []struct{ id, name, description, icon string }{
	{"vanilla", "Vanilla", "Plain JavaScript/TypeScript", "javascript"},
	{"react", "React", "React with Vite", "react"},
	{"vue", "Vue", "Vue 3 with Vite", "vue"},
	{"svelte", "Svelte", "Svelte with Vite", "svelte"},
}

// templatePage is TemplateSelectPage: the framework new projects use.
func (a *App) templatePage() fluidui.Element {
	rows := []fluidui.Element{}
	for _, f := range frameworks {
		f := f
		b := fluidui.Button(f.name).ID("framework-" + f.id).Fluid().Height(fluidui.Px(76)).OnClick(func() { a.framework.Set(f.id) })
		b.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
			selected := a.framework.Get() == f.id
			bounds := w.Bounds
			if selected {
				r.Shadow(bounds, 12, 15, alpha(red500, 0.1))
				r.Fill(bounds, 12, pick(r, white, rgb(0x0b0f17)))
				r.Fill(bounds, 12, alpha(red500, 0.1))
				r.Border(bounds, 12, 2, red500)
			} else {
				fill := pick(r, gray100, alpha(white, 0.05))
				if s.Hovered {
					fill = pick(r, gray200, alpha(white, 0.1))
				}
				r.Fill(bounds, 12, fill)
				r.Border(bounds, 12, 2, pick(r, gray200, alpha(white, 0.1)))
			}
			logo := f.icon
			if f.id == "vanilla" && a.preferTS.Get() {
				logo = "typescript"
			}
			drawBitmap(r, fluidui.Rect{X: bounds.X + 18, Y: bounds.Y + (bounds.H-40)/2, W: 40, H: 40}, a.assets.logos[logo])
			x := bounds.X + 18 + 40 + 16
			_, nh := r.Measure(f.name, 14, 600)
			_, dh := r.Measure(f.description, 12, 400)
			top := bounds.Y + (bounds.H-(20+16))/2
			r.Text(fluidui.Rect{X: x, Y: top + (20-nh)/2, W: bounds.W - x + bounds.X - 16, H: nh}, f.name, 14, 600, pick(r, gray900, white), false)
			r.Text(fluidui.Rect{X: x, Y: top + 20 + (16-dh)/2, W: bounds.W - x + bounds.X - 16, H: dh}, f.description, 12, 400, pick(r, gray500, gray400), false)
			return true
		}
		rows = append(rows, b)
	}
	return a.pageTemplate("template", "Default Template",
		subtitle("template-sub", "Choose a framework for new projects"),
		fluidui.FlexColumn(
			fluidui.FlexColumn(rows...).ID("frameworks").Gap(12).Width(fluidui.Px(448)).MaxWidth(fluidui.Percent(100)).AlignSelf(fluidui.AlignCenter).Padding(2),
			fluidui.Text("").ID("template-error").BindText(a.defaultsError).FontSize(14).Tone(fluidui.ToneDestructive).
				BindVisible(fluidui.Computed(a.defaultsError, func(e string) bool { return e != "" })).AlignSelf(fluidui.AlignCenter),
		).ID("template-choices").Gap(12).Fluid(),
		actions("template-actions", []fluidui.Element{
			a.backButton("template-back"),
			button("template-continue", "Continue", stylePrimary).Do(a.do(func() { a.saveTemplate(true) })),
		}, button("template-skip", "Skip", styleLink).Do(a.do(func() { a.saveTemplate(false) })), 6),
	)
}

// saveTemplate saves the defaults and finishes, as handleTemplateSelectNext and
// handleTemplateSelectSkip do: only Continue changes the template, and
// JavaScript projects always use interfaces.
func (a *App) saveTemplate(chosen bool) {
	d := a.defaults.Get()
	if chosen {
		name := a.framework.Get()
		if !a.preferTS.Get() {
			name += "-js"
		}
		d.Project.DefaultTemplate = name
	}
	d.Project.UseInterfaces = !a.preferTS.Get() || a.useInterfaces.Get()
	a.savingDefaults.Set(true)
	a.defaultsError.Set("")
	_, err := a.backend.SaveDefaults(d)
	a.savingDefaults.Set(false)
	if err != nil {
		// Stay, so the choices are not lost and Continue can try again. (The web
		// wizard moves on here, and new projects then miss these defaults.)
		a.defaultsError.Set("Couldn't save your defaults: " + err.Error())
		return
	}
	a.defaults.Set(d)
	a.navigate(stepComplete)
}

// completionState is useSetupCompletion's state.
type completionState struct {
	mu             sync.Mutex
	finishing      *fluidui.Property[bool]
	finished       *fluidui.Property[bool]
	dockerBuilding *fluidui.Property[bool]
	err            *fluidui.Property[string]
}

func newCompletionState() *completionState {
	return &completionState{
		finishing: fluidui.NewProperty(false), finished: fluidui.NewProperty(false),
		dockerBuilding: fluidui.NewProperty(false), err: fluidui.NewProperty(""),
	}
}

// finish tells the backend setup is complete, once.
func (a *App) finish() {
	c := a.completion
	c.mu.Lock()
	if c.finishing.Get() || c.finished.Get() {
		c.mu.Unlock()
		return
	}
	c.finishing.Set(true)
	c.mu.Unlock()
	c.err.Set("")
	building, _ := a.backend.Complete()
	c.dockerBuilding.Set(building)
	c.finished.Set(true)
	a.dockerToast.Set(false)
	c.finishing.Set(false)
}

// Finished is whether the person finished setup, rather than closing the window.
func (a *App) Finished() bool { return a.completion.finished.Get() }

// Leave is the window closing. Leaving the last page finishes setup, as the web
// wizard's page does when its tab closes; it reports whether setup is finished.
func (a *App) Leave() bool {
	if a.Step() == stepComplete {
		a.finish()
	}
	return a.Finished()
}

// completePage is CompletePage.
func (a *App) completePage() fluidui.Element {
	c := a.completion
	finishLabel := fluidui.Computed2(c.finishing, c.finished, func(finishing, finished bool) string {
		switch {
		case finishing:
			return "Finishing..."
		case finished:
			return "Setup finished"
		}
		return "Finish setup"
	})
	notBusy := fluidui.Computed2(c.finishing, c.finished, func(finishing, finished bool) bool { return !finishing && !finished })
	message := fluidui.Computed(c.dockerBuilding, func(building bool) string {
		if building {
			return "Setup will close after the background Docker download finishes. You can close this window."
		}
		return "Setup is finished. You can close this window."
	})
	return centred("complete",
		greenCheck("complete-check", 64),
		gap("complete-check-gap", 16),
		heading("complete-title", "You're ready to build!", 20),
		gap("complete-title-gap", 24),
		fluidui.FlexRow(
			button("complete-finish", "Finish setup", styleFinish).BindText(finishLabel).BindEnabled(notBusy).Do(a.do(a.finish)),
			button("complete-start", "Start Building", stylePrimary).BindEnabled(fluidui.Computed(c.finishing, func(f bool) bool { return !f })).
				Do(a.do(func() {
					a.open(startBuildingURL)
					a.finish()
				})),
		).ID("complete-actions").Gap(12),
		fluidui.Text("").ID("complete-status").BindText(message).FontSize(14).Muted().Margin(16, 0, 0, 0).BindVisible(c.finished),
		fluidui.Text("").ID("complete-error").BindText(fluidui.Computed(c.err, func(e string) string {
			return e + ". Try Finish setup again, or press Ctrl+C in the terminal to stop the wizard."
		})).FontSize(14).Tone(fluidui.ToneDestructive).Margin(16, 0, 0, 0).BindVisible(fluidui.Computed(c.err, func(e string) bool { return e != "" })),
	)
}
