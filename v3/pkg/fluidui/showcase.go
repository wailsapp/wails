package fluidui

import (
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

// ShowcaseProps describes one documented component demo.
type ShowcaseProps struct {
	Title, Description string
	// Demo is the live, interactive preview.
	Demo Element
	// Source is the Go code that builds Demo, shown with highlighting.
	Source string
}

// Showcase is the docs-style interactive demo: a title, a description and two
// tabs. Preview shows the live Demo; Code shows its Go source with syntax
// highlighting and a Copy button. app supplies the clipboard, read when Copy
// is pressed.
func Showcase(app *UI, id string, p ShowcaseProps) Element {
	status := idNewText(id+"::copied", "", TextProps{Size: 12})
	copyButton := idNewButton(id+"::copy", "Copy", ButtonProps{Variant: Outline, OnClick: func() {
		switch {
		case app == nil || app.Clipboard == nil:
			status.Widget.Text = "Clipboard unavailable"
		case app.Clipboard.WriteText(p.Source) != nil:
			status.Widget.Text = "Could not copy"
		default:
			status.Widget.Text = "Copied to clipboard"
		}
	}}).WithFlex(FlexStyle{Width: Px(76), Height: Px(30), NoShrink: true})

	code := idNewTypography(id+"::code", strings.ReplaceAll(strings.TrimSpace(p.Source), "\t", "    "), TypographyProps{Style: CodeBlock}).
		WithSyntax(syntax.Go).WithFlex(FlexStyle{Width: Percent(100)})
	codePanel := idNewFlex(id+"::code-panel", FlexStyle{Direction: Column, Gap: 10, Width: Percent(100), Padding: Edges{Top: 4}},
		idNewFlex(id+"::code-bar", FlexStyle{Direction: Row, Gap: 10, AlignItems: AlignCenter, Width: Percent(100)},
			idNewBadge(id+"::lang", "Go", Secondary), copyButton, status),
		code)

	preview := idNewCard(id+"::preview", CardProps{Layout: &FlexStyle{
		Direction: Column, Gap: 16, Padding: AllEdges(28), Width: Percent(100), MinHeight: Px(180), AlignItems: AlignStart,
	}}, p.Demo)

	tabs := idNewTabs(id+"::tabs", TabsProps{Items: []TabItem{
		{Value: "preview", Text: "Preview", Children: []Element{preview}},
		{Value: "code", Text: "Code", Children: []Element{codePanel}},
	}, Value: "preview"}).WithWidth(Percent(100))
	// Compact Preview/Code switcher, as in the Australis docs, not full width.
	tabs.Children[0].Widget.Flex.Width = Px(220)
	tabs.Children[0].Widget.Flex.AlignSelf = AlignStart

	return idNewFlex(id, FlexStyle{Direction: Column, Gap: 6, Width: Percent(100)},
		idNewTypography(id+"::title", p.Title, TypographyProps{Style: Heading2}),
		idNewTypography(id+"::description", p.Description, TypographyProps{Style: MutedText}),
		idNewFlex(id+"::gap", FlexStyle{Height: Px(10)}),
		tabs)
}
