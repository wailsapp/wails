package fluiduidemo

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/skinkit"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// ApplicationTheme uses the same palette as every FluidUI application.
func ApplicationTheme(dark bool) fluidui.Theme {
	if dark {
		return borealis.Dark()
	}
	return borealis.Light()
}

type studioProject struct {
	id, name, description, category, updated string
	progress                                 float64
	accent                                   int
	archived, summary                        bool
	card                                     *fluidui.Widget
}
type studioTask struct {
	title, project, due string
	done                bool
	checks              []*fluidui.Widget
}
type studioApp struct {
	demo                       *Demo
	projects                   []*studioProject
	tasks                      []*studioTask
	query, filter              string
	selected, inspectorProject *studioProject
	drafts                     map[string]studioProjectDraft

	count, empty, detail, detailProgress             *fluidui.Widget
	archive, nameInput, descriptionInput, validation *fluidui.Widget

	inspectorName, inspectorDescription, inspectorCategory *fluidui.Widget
	inspectorProgress, inspectorPercent, inspectorSummary  *fluidui.Widget
}

// NewApplication is a small, coherent application built from FluidUI widgets.
// The larger component inventory stays available through New and --gallery.
func NewApplication(dark bool) (*Demo, error) {
	d := &Demo{UI: fluidui.NewUI(), Dark: dark}
	d.UI.SetSkin(borealis.Skin())
	d.message = fluidui.Text("Session workspace · changes are kept until this window closes").ID("studio-status").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).Widget
	s := &studioApp{demo: d, filter: "all", drafts: map[string]studioProjectDraft{}}
	d.application = s
	s.projects = []*studioProject{
		{id: "website", name: "Website refresh", description: "A thoughtful new home for our product.", category: "Design", updated: "Updated 2 hours ago", progress: .72, accent: 0},
		{id: "desktop", name: "Desktop application", description: "A faster, more focused native workspace.", category: "Engineering", updated: "Updated 4 hours ago", progress: .48, accent: 1},
		{id: "system", name: "Design system", description: "The building blocks for everything we make.", category: "Design", updated: "Updated yesterday", progress: .86, accent: 2},
		{id: "mobile", name: "Mobile companion", description: "The essentials, wherever work happens.", category: "Product", updated: "Updated yesterday", progress: .32, accent: 3},
		{id: "onboarding", name: "Better onboarding", description: "Make the first five minutes feel effortless.", category: "Experience", updated: "Updated 2 days ago", progress: .60, accent: 4},
		{id: "brand", name: "Brand guidelines", description: "A shared language for the whole team.", category: "Brand", updated: "Completed last week", progress: 1, accent: 0, archived: true},
	}
	s.tasks = []*studioTask{
		{title: "Review the new navigation", project: "Desktop application", due: "Today"},
		{title: "Finish the component inventory", project: "Design system", due: "Today"},
		{title: "Share homepage explorations", project: "Website refresh", due: "Tomorrow"},
		{title: "Map the first-run experience", project: "Better onboarding", due: "Oct 23"},
		{title: "Publish the brand guidelines", project: "Brand guidelines", due: "Oct 18", done: true},
	}
	s.selected = s.projects[1]
	pages := []fluidui.TabItem{
		{Value: "projects", Text: "Projects", Children: []fluidui.Element{s.page("projects", "Projects", "Your team’s work, in one place.", s.projectsView())}},
		{Value: "tasks", Text: "My tasks", Children: []fluidui.Element{s.page("tasks", "My tasks", "A clear view of what needs your attention.", s.taskView("all-tasks", len(s.tasks)))}},
		{Value: "files", Text: "Files", Children: []fluidui.Element{s.page("files", "Files", "The latest work, all in one place.", s.filesView())}},
		{Value: "dynamic", Text: "Dynamic controls", Children: []fluidui.Element{s.page("dynamic", "Dynamic controls", "Form follows state, selection and relationships.", dynamicControls(d))}},
		{Value: "settings", Text: "Settings", Children: []fluidui.Element{s.page("settings", "Settings", "Make this workspace feel like yours.", s.settingsView())}},
	}
	tabs := fluidui.NewTabs(fluidui.TabsProps{Items: pages, Value: "projects", Orientation: fluidui.TabsVertical}).ID("studio-navigation")
	tabs.Widget.Flex = &fluidui.FlexStyle{Direction: fluidui.Row, Grow: 1, MinHeight: fluidui.Px(0), Gap: 0}
	sidebar := &tabs.Children[0]
	sidebar.Widget.Flex = &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(184), NoShrink: true, Padding: fluidui.Edges{Top: 10, Left: 8, Right: 8, Bottom: 8}, Gap: 3, AlignSelf: fluidui.AlignStretch}
	sidebar.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 0, r.Theme.Sidebar)
		r.Fill(fluidui.Rect{X: b.X + b.W - 1, Y: b.Y, W: 1, H: b.H}, 0, r.Theme.Border)
	}
	icons := []lucide.Icon{lucide.Folder, lucide.Check, lucide.Layers, lucide.Layers2, lucide.SquareMousePointer}
	for i, child := range sidebar.Children {
		icon := fluidui.NewIcon(icons[i], fluidui.IconOptions{}).ID("studio-nav-icon").Widget.Paint
		child.Widget.Flex = &fluidui.FlexStyle{Height: fluidui.TextPx(32), NoShrink: true}
		child.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, cs fluidui.ControlState) bool {
			b, t := w.Bounds, r.Theme
			if cs.Checked {
				r.Fill(b, 6, t.Accent)
			} else if cs.Hovered {
				r.Fill(b, 6, t.Secondary)
			}
			if cs.Focused {
				r.Border(b.Inset(1), 6, 1, t.Ring)
			}
			icon(r, fluidui.Rect{X: b.X + 12, Y: b.Y + 8, W: 16, H: 16})
			ink := t.MutedForeground
			if cs.Checked {
				ink = t.Foreground
			}
			r.Text(fluidui.Rect{X: b.X + 38, Y: b.Y, W: b.W - 48, H: b.H}, w.Text, 13, 500, ink, false)
			return true
		}
	}
	brand := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.TextPx(44), NoShrink: true, Gap: 10, Padding: fluidui.Edges{Left: 10}, AlignItems: fluidui.AlignCenter},
		fluidui.NewIcon(lucide.Layers2, fluidui.IconOptions{}).ID("studio-brand-icon"),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 1}, studioText("studio-name", "FluidUI", 14, 600, false), studioText("studio-workspace", "Studio workspace", 11, 400, true)).ID("studio-brand-type")).ID("studio-brand")
	label := studioText("studio-nav-label", "Workspace", 11, 500, true).WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(26), NoShrink: true, Margin: fluidui.Edges{Top: 16, Left: 12}})
	sidebar.Children = append([]fluidui.Element{brand, label}, sidebar.Children...)
	sidebar.Children = append(sidebar.Children,
		fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID("studio-sidebar-spacer"),
		studioText("studio-sidebar-note", "Local workspace", 11, 400, true).WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(28), NoShrink: true, Margin: fluidui.Edges{Left: 12}}),
		dividerLine("studio-account-divider"),
		fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.TextPx(44), NoShrink: true, Gap: 10, Padding: fluidui.Edges{Left: 10}, AlignItems: fluidui.AlignCenter},
			fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "JL"}).ID("studio-avatar").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(30), Height: fluidui.Px(30), NoShrink: true}),
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 2}, studioText("studio-account-name", "Jamie Lee", 12, 500, false), studioText("studio-account-plan", "Personal account", 11, 400, true)).ID("studio-account-type")).ID("studio-account"))
	for i := 1; i < len(tabs.Children); i++ {
		tabs.Children[i].Widget.Flex = &fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0), Gap: 0}
	}
	footer := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.TextPx(28), NoShrink: true, Padding: fluidui.Edges{Left: 12, Right: 12}, Gap: 8, AlignItems: fluidui.AlignCenter},
		fluidui.NewIcon(lucide.Check, fluidui.IconOptions{}).ID("studio-footer-icon").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(12), Height: fluidui.Px(12)}),
		fluidui.Element{Widget: d.message}, fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID("studio-footer-spacer"), studioText("studio-footer-mode", "FluidUI", 11, 500, true)).ID("studio-footer")
	footer.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 0, r.Theme.Sidebar)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: 1}, 0, r.Theme.Border)
	}
	main := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}, tabs).ID("studio-main")
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column}, main, footer).ID("studio-app")
	root.Widget.Paint = paintRoot
	if err := d.UI.AddTree(root, s.newProjectDialog(), s.projectDialog(), s.fileDialog()); err != nil {
		return nil, err
	}
	s.selectProject(s.selected)
	return d, nil
}

func studioText(id, text string, size float64, weight int, muted bool) fluidui.Element {
	e := fluidui.NewText(text, fluidui.TextProps{Size: size, Weight: weight}).ID(id).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(size + 7), NoShrink: true})
	e.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		ink := r.Theme.Foreground
		if muted {
			ink = r.Theme.MutedForeground
		}
		r.WithOpacity(state.DisabledOpacity(.45), func() {
			r.Text(w.Bounds, skinkit.FitText(r, w.Text, w.Bounds.W, size, weight), size, weight, ink, false)
		})
		return true
	}
	return e
}
func studioSurface(r *fluidui.Renderer, b fluidui.Rect) {
	r.Fill(b, r.Theme.Radius, r.Theme.Card)
	r.Border(b, r.Theme.Radius, 1, r.Theme.Border)
}

func (s *studioApp) page(id, title, description string, body fluidui.Element) fluidui.Element {
	header := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.TextPx(44), NoShrink: true, Padding: fluidui.Edges{Left: 20, Right: 16}, Gap: 10, AlignItems: fluidui.AlignCenter},
		studioText(id+"-crumb-workspace", "Workspace", 12, 400, true), fluidui.NewIcon(lucide.ChevronRight, fluidui.IconOptions{}).ID(id+"-crumb-chevron").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(12), Height: fluidui.Px(12)}), studioText(id+"-crumb-title", title, 13, 600, false), fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID(id+"-top-spacer"),
		studioText(id+"-local", "Studio workspace", 11, 400, true)).ID(id + "-topbar")
	header.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 0, r.Theme.Card)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, r.Theme.Border)
	}
	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(20), Gap: 20, Width: fluidui.Percent(100)}, body).ID(id + "-content")
	if id == "projects" {
		content.Widget.Flex.Padding = fluidui.Edges{}
	}
	if id != "projects" {
		content.Children = append([]fluidui.Element{studioText(id+"-description", description, 13, 400, true)}, content.Children...)
	}
	scroll := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, content).ID(id + "-scroll").WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}, header, scroll).ID(id + "-page")
}

func (s *studioApp) projectsView() fluidui.Element {
	filters := fluidui.NewTabs(fluidui.TabsProps{Value: "all", Items: []fluidui.TabItem{{Value: "all", Text: "All projects"}, {Value: "active", Text: "Active"}, {Value: "archived", Text: "Archived"}}, OnChange: func(v string) { s.filter = v; s.refreshProjects() }}).ID("studio-project-filter")
	filters.Widget.Flex = &fluidui.FlexStyle{Width: fluidui.Px(270), Height: fluidui.Px(32), Gap: 0, NoShrink: true}
	search := fluidui.Input().ID("studio-project-search").Placeholder("Filter projects…").OnChange(func(q string) { s.query = q; s.refreshProjects() }).WithFlex(fluidui.FlexStyle{Basis: fluidui.Px(160), Grow: 1, MinWidth: fluidui.Px(140), Height: fluidui.Px(32)})
	searchLabel := "Filter projects"
	search.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &searchLabel}
	controls := fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, NoShrink: true, Padding: fluidui.Edges{Top: 12, Left: 20, Right: 20, Bottom: 12}}, filters,
		fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID("studio-toolbar-space"),
		fluidui.Button("Properties").ID("studio-show-properties").Variant(fluidui.Outline).OnClick(func() { _ = s.demo.UI.Focus("studio-inspector-name") }).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(88), Height: fluidui.TextPx(32), NoShrink: true}),
		fluidui.Button("New project").ID("studio-new-project").Trigger("studio-create").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(108), Height: fluidui.TextPx(32), NoShrink: true})).ID("studio-project-toolbar")
	rows := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Gap: 0}).ID("studio-project-cards")
	for _, p := range s.projects {
		rows = rows.WithChildren(s.projectCard(p))
	}
	header := studioText("studio-project-columns", "", 11, 500, true).WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(32), NoShrink: true})
	header.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, _ fluidui.ControlState) bool {
		b := w.Bounds
		r.Fill(b, 0, r.Theme.Muted)
		r.Text(fluidui.Rect{X: b.X + 14, Y: b.Y, W: b.W - 140, H: b.H}, "Project", 11, 500, r.Theme.MutedForeground, false)
		r.Text(fluidui.Rect{X: b.X + b.W - 112, Y: b.Y, W: 98, H: b.H}, "Progress", 11, 500, r.Theme.MutedForeground, false)
		return true
	}
	count := studioText("studio-project-count", "6 projects", 11, 400, true)
	s.count = count.Widget
	empty := fluidui.NewEmpty("No matching projects", fluidui.EmptyProps{Description: "Try another filter."}).ID("studio-project-empty").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(142), Width: fluidui.Percent(100)})
	empty.Widget.Hidden = true
	s.empty = empty.Widget
	list := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 0}, header, rows, empty).ID("studio-project-table")
	list.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 0, r.Theme.Card)
		r.Border(b, 0, 1, r.Theme.Border)
	}
	projects := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Px(420), Grow: 1, MinWidth: fluidui.Px(300), Gap: 12, Padding: fluidui.Edges{Left: 20, Right: 20, Bottom: 20}},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter}, fluidui.NewIcon(lucide.Search, fluidui.IconOptions{}).ID("studio-search-icon").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(16), Height: fluidui.Px(16), NoShrink: true}), search).ID("studio-search-wrap"), list, count,
		fluidui.NewFlex(fluidui.FlexStyle{Margin: fluidui.Edges{Top: 10}, AlignItems: fluidui.AlignCenter, NoShrink: true}, studioText("studio-up-next", "Next actions", 13, 600, false), fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID("studio-up-next-spacer"), fluidui.Button("All tasks").ID("studio-view-tasks").Variant(fluidui.Ghost).OnClick(func() { _ = s.demo.UI.SetTabsValue("studio-navigation", "tasks") })).ID("studio-up-next-title"), s.taskView("up-next", 3)).ID("studio-project-list-pane")
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 0}, controls,
		fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 0, AlignItems: fluidui.AlignStretch}, projects, s.projectInspector()).ID("studio-project-workspace")).ID("studio-projects-body")
}

func (s *studioApp) projectCard(p *studioProject) fluidui.Element {
	e := fluidui.Button(p.name).ID("studio-project-" + p.id).OnClick(func() {
		if s.selected != p {
			s.selectProject(p)
		}
	}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(54), NoShrink: true})
	p.card = e.Widget
	glyph := fluidui.NewIcon(lucide.Folder, fluidui.IconOptions{}).ID("project-glyph").Widget.Paint
	e.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, cs fluidui.ControlState) bool {
		b, t := w.Bounds, r.Theme
		if s.selected == p {
			r.Fill(b, 0, t.Accent)
		} else if cs.Hovered {
			r.Fill(b, 0, t.Secondary)
		}
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, t.Border)
		if cs.Focused {
			r.Border(b.Inset(1), 3, 1, t.Ring)
		}
		glyph(r, fluidui.Rect{X: b.X + 14, Y: b.Y + 18, W: 18, H: 18})
		nameWidth := max(0, b.W-180)
		r.Text(fluidui.Rect{X: b.X + 44, Y: b.Y + 7, W: nameWidth, H: 21}, skinkit.FitText(r, p.name, nameWidth, 13, 500), 13, 500, t.Foreground, false)
		state := p.category
		if p.archived {
			state += " · Archived"
		}
		r.Text(fluidui.Rect{X: b.X + 44, Y: b.Y + 29, W: nameWidth, H: 17}, skinkit.FitText(r, state, nameWidth, 11, 400), 11, 400, t.MutedForeground, false)
		track := fluidui.Rect{X: b.X + b.W - 112, Y: b.Y + 24, W: 62, H: 3}
		r.Fill(track, 1.5, t.Secondary)
		track.W *= p.progress
		r.Fill(track, 1.5, t.Primary)
		r.Text(fluidui.Rect{X: b.X + b.W - 42, Y: b.Y + 17, W: 34, H: 20}, fmt.Sprintf("%.0f%%", p.progress*100), 11, 500, t.MutedForeground, false)
		return true
	}
	return e
}

func (s *studioApp) refreshProjects() {
	n := 0
	for _, p := range s.projects {
		match := strings.Contains(strings.ToLower(p.name+" "+p.description), strings.ToLower(strings.TrimSpace(s.query)))
		visible := match && (s.filter == "all" || s.filter == "archived" && p.archived || s.filter == "active" && !p.archived)
		p.card.Hidden = !visible
		if visible {
			n++
		}
	}
	s.count.Text = fmt.Sprintf("%d projects", n)
	s.empty.Hidden = n != 0
	if s.demo.UI.Viewport.W > 0 {
		_ = s.demo.UI.Layout(s.demo.UI.Viewport)
	}
}
func (s *studioApp) taskView(id string, limit int) fluidui.Element {
	list := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Padding: fluidui.Edges{Left: 16, Right: 16}}).ID(id + "-list")
	list.Widget.Paint = studioSurface
	for i, t := range s.tasks[:limit] {
		check := fluidui.Checkbox().ID(fmt.Sprintf("%s-check-%d", id, i)).Checked(t.done).OnChange(func(done bool) {
			t.done = done
			for _, w := range t.checks {
				w.Checked = done
			}
			s.demo.status("Task updated: " + t.title)
		})
		label := t.title
		check.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
		t.checks = append(t.checks, check.Widget)
		line := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(48), NoShrink: true, Gap: 12, AlignItems: fluidui.AlignCenter}, check,
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 2, Grow: 1, MinWidth: fluidui.Px(0)}, studioText(fmt.Sprintf("%s-title-%d", id, i), t.title, 12, 500, false), studioText(fmt.Sprintf("%s-project-%d", id, i), t.project, 10, 400, true)).ID(fmt.Sprintf("%s-task-%d", id, i)),
			studioText(fmt.Sprintf("%s-due-%d", id, i), t.due, 11, 400, true).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(65), Height: fluidui.Px(18), NoShrink: true})).ID(fmt.Sprintf("%s-row-%d", id, i))
		if i > 0 {
			line.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
				r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: 1}, 0, r.Theme.Border)
			}
		}
		list = list.WithChildren(line)
	}
	return list
}
func (s *studioApp) filesView() fluidui.Element {
	files := []struct{ name, kind, project string }{{"Homepage explorations", "Design file · 4.2 MB", "Website refresh"}, {"Navigation specification", "Document · 128 KB", "Desktop application"}, {"Component inventory", "Document · 86 KB", "Design system"}, {"Brand guidelines", "PDF · 2.8 MB", "Brand guidelines"}}
	list := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8}).ID("studio-files")
	for i, f := range files {
		file := f
		button := fluidui.Button(file.name).ID(fmt.Sprintf("studio-file-%d", i)).Variant(fluidui.Ghost).OnClick(func() {
			if w, ok := s.demo.UI.Lookup("studio-file-detail"); ok {
				w.Text = file.name
				w.Content = file.kind + " · " + file.project
			}
			_ = s.demo.UI.OpenOverlay("studio-file-detail")
		}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(64), NoShrink: true})
		button.Widget.Content = file.kind + "  ·  " + file.project
		glyph := fluidui.NewIcon(lucide.Layers, fluidui.IconOptions{}).ID("file-glyph").Widget.Paint
		button.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, cs fluidui.ControlState) bool {
			b, t := w.Bounds, r.Theme
			studioSurface(r, b)
			if cs.Hovered {
				r.Fill(b.Inset(1), max(0, t.Radius-1), t.Muted)
			}
			if cs.Focused {
				r.Border(b.Inset(1), max(0, t.Radius-1), 1, t.Ring)
			}
			glyph(r, fluidui.Rect{X: b.X + 18, Y: b.Y + 21, W: 20, H: 20})
			r.Text(fluidui.Rect{X: b.X + 54, Y: b.Y + 12, W: b.W - 72, H: 20}, file.name, 13, 500, t.Foreground, false)
			r.Text(fluidui.Rect{X: b.X + 54, Y: b.Y + 35, W: b.W - 72, H: 17}, file.kind+"  ·  "+file.project, 11, 400, t.MutedForeground, false)
			return true
		}
		list = list.WithChildren(button)
	}
	return list
}
func (s *studioApp) settingsView() fluidui.Element {
	theme := fluidui.Switch().ID("studio-dark-mode").Checked(s.demo.Dark).OnChange(s.demo.setDark)
	s.demo.profileTheme = theme.Widget
	notifications := fluidui.Switch().ID("studio-notifications").Checked()
	name := fluidui.Input().ID("studio-workspace-name").Value("Personal workspace").OnChange(func(v string) {
		if w, ok := s.demo.UI.Lookup("studio-workspace"); ok {
			w.Text = v
		}
		for _, id := range []string{"projects", "tasks", "files", "settings"} {
			if w, ok := s.demo.UI.Lookup(id + "-local"); ok {
				w.Text = v
			}
		}
	})
	panel := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(24), Gap: 20}, studioText("studio-preferences-title", "Workspace preferences", 15, 600, false), fluidui.Text("Workspace name").ID("studio-name-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), name,
		dividerLine("studio-settings-divider"), settingRow("studio-theme-setting", "Dark appearance", theme), settingRow("studio-notification-setting", "Desktop notifications", notifications),
		studioText("studio-preferences-note", "Demo preferences are kept for this session.", 11, 400, true)).ID("studio-preferences")
	panel.Widget.Paint = studioSurface
	return panel
}
func (s *studioApp) newProjectDialog() fluidui.Element {
	name := fluidui.Input().ID("studio-create-name").Placeholder("Project name")
	nameLabel := "Project name"
	name.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &nameLabel}
	s.nameInput = name.Widget
	description := fluidui.Input().ID("studio-create-description").Placeholder("A short description")
	descriptionLabel := "Project description"
	description.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &descriptionLabel}
	s.descriptionInput = description.Widget
	validation := studioText("studio-create-validation", "", 12, 400, true)
	s.validation = validation.Widget
	create := fluidui.Button("Create project").ID("studio-create-submit").OnClick(s.createProject)
	return fluidui.NewDialog(fluidui.DialogProps{Title: "New project", Description: "Give your next idea a place to grow."}, name, description, validation,
		row("studio-create-actions", fluidui.Button("Cancel").ID("studio-create-cancel").Variant(fluidui.Outline).OnClick(func() { _ = s.demo.UI.CloseOverlay("studio-create") }), create)).ID("studio-create")
}
func (s *studioApp) createProject() {
	name := strings.TrimSpace(s.nameInput.Text)
	if name == "" {
		s.validation.Text = "Enter a project name to continue."
		s.nameInput.Invalid = true
		return
	}
	p := &studioProject{id: fmt.Sprintf("new-%d", len(s.projects)), name: name, description: strings.TrimSpace(s.descriptionInput.Text), category: "Project", updated: "Created just now", accent: len(s.projects) % 5}
	card := s.projectCard(p)
	card.Widget.Parent = "studio-project-cards"
	if err := s.demo.UI.AddTree(card); err != nil {
		s.validation.Text = err.Error()
		return
	}
	s.projects = append(s.projects, p)
	s.selectProject(p)
	s.nameInput.Text = ""
	s.nameInput.Invalid = false
	s.descriptionInput.Text = ""
	s.validation.Text = ""
	s.query = ""
	if w, ok := s.demo.UI.Lookup("studio-project-search"); ok {
		w.Text = ""
	}
	s.filter = "all"
	_ = s.demo.UI.SetTabsValue("studio-project-filter", "all")
	s.refreshProjects()
	_ = s.demo.UI.CloseOverlay("studio-create")
	s.demo.status("Created " + name)
}
func (s *studioApp) projectDialog() fluidui.Element {
	progress := studioText("studio-detail-progress", "", 13, 400, true)
	s.detailProgress = progress.Widget
	archive := fluidui.Button("Archive project").ID("studio-detail-archive").Variant(fluidui.Outline).OnClick(func() {
		if s.selected != nil {
			s.selected.archived = !s.selected.archived
			s.refreshProjectDetails()
			s.refreshProjects()
		}
		_ = s.demo.UI.CloseOverlay("studio-project-detail")
	})
	s.archive = archive.Widget
	e := fluidui.NewDialog(fluidui.DialogProps{Title: "Project"}, progress,
		row("studio-detail-actions", archive, fluidui.Button("Done").ID("studio-detail-close").OnClick(func() { _ = s.demo.UI.CloseOverlay("studio-project-detail") }))).ID("studio-project-detail")
	s.detail = e.Widget
	return e
}
func (s *studioApp) fileDialog() fluidui.Element {
	return fluidui.NewDialog(fluidui.DialogProps{Title: "File details"}, fluidui.Text("Sample workspace asset. File contents are not included in this demo.").ID("studio-file-explanation").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Button("Done").ID("studio-file-close").OnClick(func() { _ = s.demo.UI.CloseOverlay("studio-file-detail") })).ID("studio-file-detail")
}

// ApplicationProject is presentation-neutral content for alternative native skins.
type ApplicationProject struct {
	Name, Description, Status, Updated string
	Progress                           float64
	Accent                             int
}

func (d *Demo) ApplicationProject(id string) (ApplicationProject, bool) {
	if d.application == nil {
		return ApplicationProject{}, false
	}
	for _, p := range d.application.projects {
		if p.card.ID == id {
			status := "In progress"
			if p.archived {
				status = "Archived"
			}
			return ApplicationProject{p.name, p.description, status, p.updated, p.progress, p.accent}, true
		}
	}
	return ApplicationProject{}, false
}
