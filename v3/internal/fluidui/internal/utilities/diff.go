package utilities

import (
	"context"
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/syntax"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// DiffTool compares editable text buffers. Computation runs in a bounded worker;
// editing a buffer cancels its previous comparison before it can be displayed.
type DiffTool struct {
	UI                    *fluidui.UI
	Diff                  *fluidui.DiffView
	before, after, status *fluidui.Widget
	task                  *latestTask[fluidui.TextDiff]
	change                int
}

func NewDiffTool() (*DiffTool, error) {
	d := &DiffTool{UI: fluidui.NewUI(), task: newLatestTask[fluidui.TextDiff](), change: -1}
	before := fluidui.NewTextarea(fluidui.TextareaProps{Placeholder: "Paste the original text", OnChange: func(string) { d.Compare() }}).ID("before").WithFontFamily(fluidui.MonospaceFont).WithFlex(fill())
	after := fluidui.NewTextarea(fluidui.TextareaProps{Placeholder: "Paste the changed text", OnChange: func(string) { d.Compare() }}).ID("after").WithFontFamily(fluidui.MonospaceFont).WithFlex(fill())
	d.before, d.after = before.Widget, after.Widget
	d.before.Syntax, d.after.Syntax = syntax.Go, syntax.Go
	inputs := fluidui.NewResizable(fluidui.ResizableProps{},
		fluidui.NewFlex(column(), fluidui.NewLabel("Original").ID("before-label"), before).ID("before-pane"),
		fluidui.NewFlex(column(), fluidui.NewLabel("Changed").ID("after-label"), after).ID("after-pane"),
	).ID("inputs")
	result := fluidui.NewFlex(column()).ID("result-pane")
	split := fluidui.NewResizable(fluidui.ResizableProps{Options: fluidui.ResizableOptions{Vertical: true, WithHandle: true, Panels: map[string]fluidui.ResizablePanelOptions{
		"inputs": {Size: 38, MinSize: 20}, "result-pane": {Size: 62, MinSize: 25},
	}}}, inputs, result).ID("split").WithFlex(fill())
	status := fluidui.NewText("Paste text into both buffers to compare.", fluidui.TextProps{Size: 12}).ID("status").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(24), NoShrink: true})
	d.status = status.Widget
	toolbar := fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Height: fluidui.Px(36), NoShrink: true},
		fluidui.NewSelect(fluidui.SelectProps{Value: string(syntax.Go), Options: []fluidui.SelectOption{
			{Value: "plain", Label: "Plain text"}, {Value: string(syntax.Go), Label: "Go"}, {Value: string(syntax.JSON), Label: "JSON"},
			{Value: string(syntax.JavaScript), Label: "JavaScript"}, {Value: string(syntax.TypeScript), Label: "TypeScript"},
			{Value: string(syntax.Python), Label: "Python"}, {Value: string(syntax.Shell), Label: "Shell"},
		}, OnChange: func(value string) {
			language := syntax.Language(value)
			if value == "plain" {
				language = syntax.Plain
			}
			d.before.Syntax, d.after.Syntax = language, language
			_ = d.Diff.SetLanguage(language)
		}}).ID("language").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(130), NoShrink: true}),
		fluidui.NewButton("Compare", fluidui.ButtonProps{OnClick: d.Compare}).ID("compare"),
		fluidui.NewButton("Previous change", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { d.navigate(-1) }}).ID("previous"),
		fluidui.NewButton("Next change", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { d.navigate(1) }}).ID("next"),
		fluidui.NewButton("Swap", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { d.before.Text, d.after.Text = d.after.Text, d.before.Text; d.Compare() }}).ID("swap"),
	).ID("toolbar")
	if err := d.UI.AddTree(utilityPage("Text Compare", toolbar, split, status)); err != nil {
		d.Close()
		return nil, err
	}
	var err error
	d.Diff, err = d.UI.AddDiffView(fluidui.DiffViewOptions{ID: "diff", Parent: "result-pane", Flex: ptr(fill()), Language: syntax.Go})
	if err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

func (d *DiffTool) Compare() {
	before, after := d.before.Text, d.after.Text
	d.status.Text = "Comparing…"
	d.task.submit(func(ctx context.Context) (fluidui.TextDiff, error) {
		if len(before) > previewLimit || len(after) > previewLimit {
			return fluidui.TextDiff{}, fmt.Errorf("each buffer must be at most 1 MiB")
		}
		return fluidui.CompareText(ctx, before, after)
	})
}

func (d *DiffTool) Poll() bool {
	result, err, ready := d.task.poll()
	if !ready {
		return false
	}
	if err == nil {
		err = d.Diff.SetDiff(result)
	}
	if err != nil {
		_ = d.Diff.SetDiff(fluidui.TextDiff{})
		d.status.Text = err.Error()
		return true
	}
	d.change = -1
	d.status.Text = fmt.Sprintf("+%d added · −%d removed · %d changed blocks", result.Insertions, result.Deletions, d.Diff.ChangeCount())
	if result.Coarse {
		d.status.Text += " · large unmatched block shown as replacement"
	}
	return true
}
func (d *DiffTool) navigate(step int) {
	count := d.Diff.ChangeCount()
	if count == 0 {
		return
	}
	if d.change < 0 && step < 0 {
		d.change = 0
	}
	d.change = (d.change + step + count) % count
	_ = d.Diff.ScrollToChange(d.change)
}
func (d *DiffTool) Close()            { d.task.cancel() }
func (d *DiffTool) View() *fluidui.UI { return d.UI }
