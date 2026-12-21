package gallery

import (
	"context"
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

const patchBefore = `# Release notes

Native diffs render in FluidUI.

- Import unified patches.
- Apply with exact context.
- Export a round-trippable patch.
`

const patchAfter = `# Release notes

Native diffs render in FluidUI.

- Import and parse unified patches.
- Apply with exact context.
- Export a round-trippable patch.
- Report structured conflicts.
`

func (d *Demo) unifiedPatch() fluidui.Element {
	return section("unified-patch", "Unified Patches", "Import, apply and serialise review diffs without external tools", 560, 400, d.patchCaption())
}

func (d *Demo) addUnifiedPatch() error {
	diff, err := fluidui.CompareText(context.Background(), patchBefore, patchAfter)
	if err != nil {
		return err
	}
	patchText, err := fluidui.FormatUnifiedPatch("docs/release-notes.md", diff)
	if err != nil {
		return err
	}
	patch, err := fluidui.ParseUnifiedPatch(patchText)
	if err != nil {
		return err
	}
	files, conflicts := patch.Apply(map[string]string{"docs/release-notes.md": patchBefore})
	if len(conflicts) > 0 {
		return fmt.Errorf("demo patch did not apply: %v", conflicts)
	}
	if files["docs/release-notes.md"] != patchAfter {
		return fmt.Errorf("demo patch produced unexpected content")
	}
	diffStyle := fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(150), NoShrink: true}
	if _, err = d.UI.AddDiffView(fluidui.DiffViewOptions{
		ID: "patch-diff", Parent: "unified-patch::body", Diff: diff, Flex: &diffStyle, Language: syntax.Plain,
	}); err != nil {
		return err
	}
	patchStyle := fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(130), NoShrink: true}
	d.patchSource, err = d.UI.AddTextView(fluidui.TextViewOptions{
		ID: "patch-source", Parent: "unified-patch::body", Text: patchText, Flex: &patchStyle, Language: syntax.Plain,
	})
	return err
}

func (d *Demo) patchCaption() fluidui.Element {
	return fluidui.Text("Round-trip: diff → unified patch → parse → apply, with no conflicts.").ID("patch-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
}
