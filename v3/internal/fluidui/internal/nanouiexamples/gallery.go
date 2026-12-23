package nanouiexamples

import (
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/nanoui"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const galleryListID = "example-gallery-list"

// Gallery returns a FluidUI-native counterpart of examples/gallery. It keeps
// the upstream tour's controls, task list, typography, large list and glass
// material in one navigable scroll page.
func Gallery() App {
	clicks := 0
	clickCount := nanoui.NewText("gallery-click-count", "0 clicks", nanoui.TextProps{Tone: nanoui.TextToneMuted})
	button := nanoui.NewButton("gallery-primary", "Primary", nanoui.ButtonProps{
		Variant: nanoui.ButtonPrimary,
		OnClick: func() { clicks++; clickCount.Widget.Text = fmt.Sprintf("%d clicks", clicks) },
	})
	notifications := nanoui.NewToggle("gallery-notifications", "Notifications", nanoui.ToggleProps{Checked: true})
	sync := nanoui.NewToggle("gallery-sync", "Sync over cellular", nanoui.ToggleProps{Checked: true})
	remember := nanoui.NewCheckbox("gallery-remember", nanoui.CheckboxProps{Label: "Remember me"})
	volumeValue := nanoui.NewText("gallery-volume-value", "60%", nanoui.TextProps{Size: 12})
	volumeProgress := nanoui.NewProgress("gallery-volume-progress", nanoui.ProgressProps{Value: .6, Label: "Volume"})
	volumeSlider := nanoui.NewSlider("gallery-volume", nanoui.SliderProps{
		Value: 60, Min: 0, Max: 100, Label: "Volume",
		OnChange: func(value float64) {
			volumeValue.Widget.Text = fmt.Sprintf("%.0f%%", value)
			volumeProgress.Widget.Value = value / 100
		},
	})
	speedValue := nanoui.NewText("gallery-speed-value", "3.0×", nanoui.TextProps{Size: 12})
	speedSlider := nanoui.NewSlider("gallery-speed", nanoui.SliderProps{
		Value: 3, Min: 1, Max: 10, Step: .5, Label: "Speed",
		OnChange: func(value float64) { speedValue.Widget.Text = fmt.Sprintf("%.1f×", value) },
	})

	controls := nanoui.NewCard("gallery-controls-card", nanoui.CardProps{Label: "Controls"},
		nanoui.NewHeading("gallery-controls-title", "Controls", nanoui.HeadingProps{Level: nanoui.HeadingLevel3}),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter, Wrap: fluidui.Wrap},
			button,
			nanoui.NewButton("gallery-secondary", "Secondary", nanoui.ButtonProps{}),
			nanoui.NewButton("gallery-ghost", "Ghost", nanoui.ButtonProps{Variant: nanoui.ButtonGhost}),
			nanoui.NewButton("gallery-danger", "Delete", nanoui.ButtonProps{Variant: nanoui.ButtonDanger}),
			nanoui.NewButton("gallery-disabled", "Disabled", nanoui.ButtonProps{Disabled: true}),
			clickCount,
		).ID("gallery-buttons"),
		notifications, sync, remember,
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 10, AlignItems: fluidui.AlignCenter}, nanoui.NewLabel("gallery-volume-label", "Volume"), volumeSlider, volumeValue).ID("gallery-volume-row"),
		volumeProgress,
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 10, AlignItems: fluidui.AlignCenter}, nanoui.NewLabel("gallery-speed-label", "Speed"), speedSlider, speedValue).ID("gallery-speed-row"),
		nanoui.NewTextField("gallery-name", nanoui.TextFieldProps{Placeholder: "Your name", Label: "Your name"}),
	).WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Gap: 12})

	tasks := taskGalleryCard()
	typography := nanoui.NewCard("gallery-typography-card", nanoui.CardProps{Label: "Typography"},
		nanoui.NewHeading("gallery-typography-title", "Typography", nanoui.HeadingProps{Level: nanoui.HeadingLevel3}),
		nanoui.NewText("gallery-large-title", "Large Title", nanoui.TextProps{Variant: nanoui.TextLargeTitle}),
		nanoui.NewText("gallery-title", "Title, semibold", nanoui.TextProps{Variant: nanoui.TextTitle}),
		nanoui.NewText("gallery-body", "Body text in the system font, at 14 points.", nanoui.TextProps{}),
		nanoui.NewText("gallery-code", `const mono = "monospaced, for code";`, nanoui.TextProps{Variant: nanoui.TextFootnote}).WithFontFamily(fluidui.MonospaceFont),
		nanoui.NewText("gallery-unicode", "Unicode: naïve café — 日本語 — Ελληνικά — ✓ ★ →", nanoui.TextProps{}),
		nanoui.NewDivider("gallery-typography-divider"),
		nanoui.NewText("gallery-wrap", "Text wraps as the window changes size. FluidUI measures the system font and draws text through the native GPU renderer.", nanoui.TextProps{Tone: nanoui.TextToneMuted}),
	).WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Gap: 10})
	listCard := nanoui.NewCard("gallery-list-card", nanoui.CardProps{Label: "Large virtual list"},
		nanoui.NewHeading("gallery-list-title", "List", nanoui.HeadingProps{Level: nanoui.HeadingLevel3}),
		nanoui.NewText("gallery-list-description", "Ten thousand rows. Only visible rows are painted.", nanoui.TextProps{Tone: nanoui.TextToneMuted}),
		fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(300), MinWidth: fluidui.Px(0)}).ID(galleryListID+"-host"),
	).WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Gap: 10})
	glass := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Px(150), Padding: fluidui.AllEdges(18), Gap: 10}).ID("gallery-glass-demo")
	glass.Widget.Glass = &fluidui.GlassOptions{Radius: 18, Thickness: 10}
	glass = glass.WithChildren(
		nanoui.NewHeading("gallery-glass-title", "Liquid Glass", nanoui.HeadingProps{Level: nanoui.HeadingLevel3}),
		nanoui.NewText("gallery-glass-copy", "A native backdrop material with a quiet rim and a tinted action.", nanoui.TextProps{}),
		nanoui.NewButton("gallery-glass-action", "Tap", nanoui.ButtonProps{Variant: nanoui.ButtonPrimary}),
	)
	glassCard := nanoui.NewCard("gallery-glass-card", nanoui.CardProps{Label: "Glass material"}, glass).WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100)})

	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Padding: fluidui.AllEdges(28), Gap: 18},
		nanoui.NewHeading("gallery-title-heading", "Gallery", nanoui.HeadingProps{Level: nanoui.HeadingLevel1}),
		nanoui.NewText("gallery-subtitle", "A tour of native controls, tasks, typography, virtualisation and material.", nanoui.TextProps{Tone: nanoui.TextToneMuted}),
		controls, tasks, typography, listCard, glassCard,
	).ID("gallery-page-content")
	page := nanoui.NewScrollView("gallery-page", nanoui.ScrollViewProps{Label: "Gallery", Description: "Scrollable tour of NanoUI example components"}, content).WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)})
	return App{
		Title: "Gallery", Width: 1000, Height: 900, View: func() fluidui.Element { return page },
		Mount: func(view *fluidui.UI) error {
			items := make([]nanoui.ListItem, 10_000)
			titles := []string{"Design review", "Release checklist", "Platform notes", "Roadmap", "API proposal", "Customer feedback", "Weekly digest", "Security audit"}
			icons := []lucide.Icon{lucide.Star, lucide.FileText, lucide.Folder, lucide.Search, lucide.Bell, lucide.Settings, lucide.Cloud, lucide.Image}
			for i := range items {
				items[i] = nanoui.ListItem{ID: fmt.Sprintf("gallery-row-%d", i), Title: fmt.Sprintf("%s · %02d", titles[i%len(titles)], i+1), Icon: icons[i%len(icons)], Trailing: fmt.Sprintf("#%04d", i)}
			}
			_, err := nanoui.AddVirtualList(view, galleryListID, nanoui.VirtualListProps{Parent: galleryListID + "-host", Items: items, Label: "Large virtualised list", Description: "Ten thousand rows"})
			return err
		},
		AfterLayout: func(view *fluidui.UI) { _ = view.ScrollTo(galleryListID, 0, 0) },
	}
}

func taskGalleryCard() fluidui.Element {
	type row struct {
		id                  int
		root, check, remove fluidui.Element
	}
	var rows [8]row
	todos := []Todo{{ID: 1, Title: "Write a UI toolkit in Go"}, {ID: 2, Title: "Draw it with FluidUI", Done: true}, {ID: 3, Title: "Ship it"}}
	state := &HelloState{Todos: todos, nextID: 3}
	status := nanoui.NewText("gallery-task-count", "2 of 3 left", nanoui.TextProps{Tone: nanoui.TextToneMuted})
	refresh := func() {
		left := 0
		for _, todo := range state.Todos {
			if !todo.Done {
				left++
			}
		}
		status.Widget.Text = fmt.Sprintf("%d of %d left", left, len(state.Todos))
	}
	for i := range rows {
		index := i
		check := nanoui.NewCheckbox(fmt.Sprintf("gallery-task-check-%d", i), nanoui.CheckboxProps{OnChange: func(done bool) {
			id := rows[index].id
			for j := range state.Todos {
				if state.Todos[j].ID == id {
					state.Todos[j].Done = done
					break
				}
			}
			refresh()
		}})
		check = check.WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.Px(nanoui.CheckboxSize)})
		remove := nanoui.NewButton(fmt.Sprintf("gallery-task-remove-%d", i), "Remove", nanoui.ButtonProps{Variant: nanoui.ButtonGhost, Size: 12, OnClick: func() {
			id := rows[index].id
			if id == 0 {
				return
			}
			state.Remove(id)
			rows[index].id = 0
			rows[index].root.Widget.Hidden = true
			refresh()
		}})
		root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Width: fluidui.Percent(100), Gap: 10, AlignItems: fluidui.AlignCenter}, check, remove).ID(fmt.Sprintf("gallery-task-row-%d", i))
		root.Widget.Hidden, remove.Widget.Hidden = true, true
		rows[i] = row{root: root, check: check, remove: remove}
	}
	for i, todo := range state.Todos {
		rows[i].id = todo.ID
		rows[i].check.Widget.Text = todo.Title
		rows[i].check.Widget.Checked = todo.Done
		rows[i].root.Widget.Hidden, rows[i].remove.Widget.Hidden = false, false
	}
	input := nanoui.NewTextField("gallery-task-input", nanoui.TextFieldProps{Placeholder: "Something to do", Label: "New task"})
	add := func() {
		todo, ok := state.Add(input.Widget.Text)
		if !ok {
			return
		}
		for i := range rows {
			if rows[i].id == 0 {
				rows[i].id = todo.ID
				rows[i].check.Widget.Text = todo.Title
				rows[i].check.Widget.Checked = false
				rows[i].root.Widget.Hidden, rows[i].remove.Widget.Hidden = false, false
				input.Widget.Text = ""
				refresh()
				return
			}
		}
	}
	entry := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Width: fluidui.Percent(100), Gap: 8, AlignItems: fluidui.AlignCenter}, input,
		nanoui.NewButton("gallery-task-add", "Add", nanoui.ButtonProps{Variant: nanoui.ButtonPrimary, OnClick: add}),
	).ID("gallery-task-entry")
	children := []fluidui.Element{
		nanoui.NewHeading("gallery-tasks-title", "Tasks", nanoui.HeadingProps{Level: nanoui.HeadingLevel3}),
		entry, status,
	}
	for _, todo := range rows {
		children = append(children, todo.root)
	}
	return nanoui.NewCard("gallery-tasks-card", nanoui.CardProps{Label: "Tasks"}, children...).WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Gap: 10})
}
