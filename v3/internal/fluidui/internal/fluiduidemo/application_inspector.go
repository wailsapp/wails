package fluiduidemo

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

type studioProjectDraft struct {
	name, description, category string
	progress                    float64
	summary                     bool
}

func (s *studioApp) projectInspector() fluidui.Element {
	name := fluidui.Input().ID("studio-inspector-name")
	description := fluidui.Textarea().ID("studio-inspector-description").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(78), NoShrink: true})
	category := fluidui.Select().ID("studio-inspector-category").Options([]fluidui.SelectOption{
		{Value: "Design", Label: "Design"}, {Value: "Engineering", Label: "Engineering"},
		{Value: "Product", Label: "Product"}, {Value: "Experience", Label: "Experience"},
		{Value: "Brand", Label: "Brand"}, {Value: "Project", Label: "Project"},
	})
	progress := fluidui.Slider().ID("studio-inspector-progress").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(22), NoShrink: true}).Range(0, 100).Step(1).OnChange(func(value float64) {
		s.inspectorPercent.Text = fmt.Sprintf("%.0f%%", value)
	})
	percent := studioText("studio-inspector-percent", "", 12, 500, true)
	summary := fluidui.Checkbox().ID("studio-inspector-summary")
	s.inspectorName, s.inspectorDescription, s.inspectorCategory = name.Widget, description.Widget, category.Widget
	s.inspectorProgress, s.inspectorPercent, s.inspectorSummary = progress.Widget, percent.Widget, summary.Widget
	for _, field := range []struct {
		widget *fluidui.Widget
		label  string
	}{{name.Widget, "Project name"}, {description.Widget, "Project description"}, {category.Widget, "Discipline"}, {progress.Widget, "Completion percentage"}, {summary.Widget, "Include in weekly summary"}} {
		label := field.label
		field.widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
	}
	inspector := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(276), NoShrink: true, Padding: fluidui.AllEdges(16), Gap: 14},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewIcon(lucide.SquareMousePointer, fluidui.IconOptions{}).ID("studio-inspector-icon").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(16), Height: fluidui.Px(16)}), studioText("studio-inspector-title", "Project properties", 13, 600, false)).ID("studio-inspector-heading"),
		dividerLine("studio-inspector-divider"),
		inspectorField("studio-inspector-name-field", "Name", name),
		inspectorField("studio-inspector-category-field", "Discipline", category),
		inspectorField("studio-inspector-description-field", "Description", description),
		fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter}, studioText("studio-inspector-progress-label", "Completion", 12, 400, true), fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID("studio-progress-space"), percent).ID("studio-inspector-progress-title"),
		progress,
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter}, summary, studioText("studio-inspector-summary-label", "Include in weekly summary", 12, 400, false)).ID("studio-inspector-summary-row"),
		dividerLine("studio-inspector-actions-divider"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
			fluidui.Button("Apply changes").ID("studio-inspector-apply").OnClick(s.applyProjectChanges).WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(32)}),
			fluidui.Button("Reset").ID("studio-inspector-reset").Variant(fluidui.Outline).OnClick(func() { delete(s.drafts, s.selected.id); s.selectProject(s.selected) }).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(62), Height: fluidui.Px(32)})).ID("studio-inspector-save-row"),
		fluidui.Button("More details…").ID("studio-project-details").Variant(fluidui.Outline).OnClick(func() { _ = s.demo.UI.OpenOverlay("studio-project-detail") }),
		studioText("studio-inspector-note", "Changes stay in this session.", 11, 400, true)).ID("studio-project-inspector")
	inspector.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 0, r.Theme.Card)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: 1, H: b.H}, 0, r.Theme.Border)
	}
	return inspector
}

func inspectorField(id, label string, control fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6}, studioText(id+"-label", label, 12, 400, true), control).ID(id)
}

func (s *studioApp) selectProject(p *studioProject) {
	if s.inspectorProject != nil && s.inspectorProject != p {
		s.drafts[s.inspectorProject.id] = studioProjectDraft{s.inspectorName.Text, s.inspectorDescription.Text, s.inspectorCategory.Choice, s.inspectorProgress.Value, s.inspectorSummary.Checked}
	}
	s.selected, s.inspectorProject = p, p
	draft, ok := s.drafts[p.id]
	if !ok {
		draft = studioProjectDraft{p.name, p.description, p.category, p.progress * 100, p.summary}
	}
	s.inspectorName.Text, s.inspectorName.Invalid = draft.name, false
	s.inspectorDescription.Text = draft.description
	s.inspectorCategory.Choice = draft.category
	s.inspectorProgress.Value = draft.progress
	s.inspectorPercent.Text = fmt.Sprintf("%.0f%%", draft.progress)
	s.inspectorSummary.Checked = draft.summary
	s.refreshProjectDetails()
}

func (s *studioApp) refreshProjectDetails() {
	p := s.selected
	s.detail.Text, s.detail.Content = p.name, p.description
	s.detailProgress.Text = fmt.Sprintf("%s · %.0f%% complete", p.category, p.progress*100)
	s.archive.Text = "Archive project"
	if p.archived {
		s.archive.Text = "Restore project"
	}
}

func (s *studioApp) applyProjectChanges() {
	name := strings.TrimSpace(s.inspectorName.Text)
	if name == "" {
		s.inspectorName.Invalid = true
		s.demo.status("Enter a project name before applying changes")
		return
	}
	p := s.selected
	previousName := p.name
	p.name, p.description, p.category = name, strings.TrimSpace(s.inspectorDescription.Text), s.inspectorCategory.Choice
	p.progress, p.summary = s.inspectorProgress.Value/100, s.inspectorSummary.Checked
	p.updated, p.card.Text = "Updated just now", name
	for i, task := range s.tasks {
		if task.project != previousName {
			continue
		}
		task.project = name
		for _, prefix := range []string{"all-tasks", "up-next"} {
			if caption, ok := s.demo.UI.Lookup(fmt.Sprintf("%s-project-%d", prefix, i)); ok {
				caption.Text = name
			}
		}
	}
	delete(s.drafts, p.id)
	s.selectProject(p)
	s.refreshProjects()
	s.demo.status("Updated " + p.name)
}
