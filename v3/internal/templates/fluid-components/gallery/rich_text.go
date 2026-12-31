package gallery

import (
	"encoding/json"
	"fmt"
	"image/color"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// RichTextSample demonstrates editable document structure and inline styles.
func RichTextSample() fluidui.RichTextDocument {
	return fluidui.RichTextDocument{Blocks: []fluidui.RichTextBlock{
		{Kind: fluidui.RichTextHeading, Level: 1, Spans: []fluidui.RichTextSpan{{Text: "A better writing surface"}}},
		{Kind: fluidui.RichTextParagraph, Spans: []fluidui.RichTextSpan{
			{Text: "Release notes", Marks: fluidui.RichTextBold},
			{Text: " are edited entirely in Go. "},
			{Text: "Select text", Marks: fluidui.RichTextItalic},
			{Text: " and use the toolbar or shortcuts for marks.", Marks: fluidui.RichTextUnderline},
		}},
		{Kind: fluidui.RichTextParagraph, Spans: []fluidui.RichTextSpan{
			{Text: "Inline code stays monospaced: "},
			{Text: "gpu.Edit", Marks: fluidui.RichTextCode},
			{Text: "."},
		}},
		{Kind: fluidui.RichTextQuote, Spans: []fluidui.RichTextSpan{{Text: "Clarity comes from useful structure, considered typography and room to think.", Marks: fluidui.RichTextItalic}}},
		{Kind: fluidui.RichTextParagraph, Spans: []fluidui.RichTextSpan{
			{Text: "Text can carry "},
			{Text: "colour", Attributes: fluidui.RichTextAttributes{Color: color.NRGBA{R: 64, G: 148, B: 192, A: 255}, Size: 18}},
			{Text: ", "},
			{Text: "highlights", Attributes: fluidui.RichTextAttributes{Background: color.NRGBA{R: 148, G: 112, B: 240, A: 70}}},
			{Text: " and "},
			{Text: "clear references", Attributes: fluidui.RichTextAttributes{Link: "https://example.com/release-notes"}},
			{Text: ". Superseded text stays readable.", Marks: fluidui.RichTextStrike},
		}},
		{Kind: fluidui.RichTextTask, Checked: true, Spans: []fluidui.RichTextSpan{{Text: "Define the document structure"}}},
		{Kind: fluidui.RichTextTask, Spans: []fluidui.RichTextSpan{{Text: "Review typography and export"}}},
		{Kind: fluidui.RichTextList, Spans: []fluidui.RichTextSpan{{Text: "Bold, italic, underline, strike and inline code"}}},
		{Kind: fluidui.RichTextList, Spans: []fluidui.RichTextSpan{{Text: "Headings, quotes, code, lists and tasks"}}},
		{Kind: fluidui.RichTextList, Ordered: true, Spans: []fluidui.RichTextSpan{{Text: "Undo and redo keep both text and formatting"}}},
		{Kind: fluidui.RichTextCodeBlock, Spans: []fluidui.RichTextSpan{{Text: "document := editor.Document()"}}},
		{Kind: fluidui.RichTextParagraph, Spans: []fluidui.RichTextSpan{{Text: "\ufffc", Attributes: fluidui.RichTextAttributes{Attachment: fluidui.RichTextAttachment{Source: "release-brief.pdf", Name: "Release brief · PDF", Width: 200, Height: 40}}}}},
	}}
}

func (d *Demo) richTextSection() fluidui.Element {
	toolbar := fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, Wrap: fluidui.Wrap, NoShrink: true},
		richTextAction(d, "rich-text-bold", "Bold", func() { d.richText.ToggleBold() }),
		richTextAction(d, "rich-text-italic", "Italic", func() { d.richText.ToggleItalic() }),
		richTextAction(d, "rich-text-underline", "Underline", func() { d.richText.ToggleMark(fluidui.RichTextUnderline) }),
		richTextAction(d, "rich-text-strike", "Strike", func() { d.richText.ToggleMark(fluidui.RichTextStrike) }),
		richTextAction(d, "rich-text-code", "Code", func() { d.richText.ToggleInlineCode() }),
		richTextAction(d, "rich-text-bullets", "Bullets", func() { d.richText.SetList(false) }),
		richTextAction(d, "rich-text-numbered", "Numbered", func() { d.richText.SetList(true) }),
		richTextAction(d, "rich-text-paragraph", "Paragraph", func() { d.richText.SetParagraph() }),
		richTextAction(d, "rich-text-undo", "Undo", func() {
			if !d.richText.Undo() {
				d.status("Rich text: nothing to undo")
			}
		}),
		richTextAction(d, "rich-text-redo", "Redo", func() {
			if !d.richText.Redo() {
				d.status("Rich text: nothing to redo")
			}
		}),
		richTextAction(d, "rich-text-serialize", "Serialise", func() {
			if d.richText == nil {
				return
			}
			data, err := json.Marshal(d.richText.Document())
			if err != nil {
				d.status("Rich text serialisation: " + err.Error())
				return
			}
			d.status(fmt.Sprintf("Rich text serialised: %d bytes, %d blocks", len(data), len(d.richText.Document().Blocks)))
		})).ID("rich-text-toolbar")
	styles := fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, Wrap: fluidui.Wrap, NoShrink: true},
		fluidui.Select().ID("rich-text-block").WithWidth(fluidui.TextPx(128)).Value("paragraph").Options([]fluidui.SelectOption{{Value: "paragraph", Label: "Paragraph"}, {Value: "h1", Label: "Heading 1"}, {Value: "h2", Label: "Heading 2"}, {Value: "quote", Label: "Quotation"}, {Value: "code-block", Label: "Code block"}, {Value: "task", Label: "Task list"}}).OnChange(func(v string) {
			switch v {
			case "h1":
				d.richText.SetHeading(1)
			case "h2":
				d.richText.SetHeading(2)
			case "quote":
				d.richText.SetBlockKind(fluidui.RichTextQuote)
			case "code-block":
				d.richText.SetBlockKind(fluidui.RichTextCodeBlock)
			case "task":
				d.richText.SetTaskList()
			default:
				d.richText.SetParagraph()
			}
		}),
		fluidui.Select().ID("rich-text-font").WithWidth(fluidui.TextPx(120)).Value("sans").Options([]fluidui.SelectOption{{Value: "sans", Label: "Sans"}, {Value: "mono", Label: "Monospace"}}).OnChange(func(v string) {
			d.richText.Format(func(a *fluidui.RichTextAttributes) {
				a.Family = fluidui.SansFont
				if v == "mono" {
					a.Family = fluidui.MonospaceFont
				}
			})
		}),
		fluidui.Select().ID("rich-text-size").WithWidth(fluidui.TextPx(80)).Value("14").Options([]fluidui.SelectOption{{Value: "12", Label: "12 px"}, {Value: "14", Label: "14 px"}, {Value: "18", Label: "18 px"}, {Value: "24", Label: "24 px"}}).OnChange(func(v string) {
			size, _ := strconv.ParseFloat(v, 64)
			d.richText.Format(func(a *fluidui.RichTextAttributes) { a.Size = size })
		}),
		fluidui.Select().ID("rich-text-color").WithWidth(fluidui.TextPx(128)).Value("inherit").Options([]fluidui.SelectOption{{Value: "inherit", Label: "Text colour"}, {Value: "blue", Label: "Blue"}, {Value: "purple", Label: "Purple"}}).OnChange(func(v string) {
			d.richText.Format(func(a *fluidui.RichTextAttributes) {
				a.Color = color.NRGBA{}
				if v == "blue" {
					a.Color = color.NRGBA{R: 64, G: 148, B: 192, A: 255}
				}
				if v == "purple" {
					a.Color = color.NRGBA{R: 157, G: 117, B: 218, A: 255}
				}
			})
		}),
		fluidui.Select().ID("rich-text-align").WithWidth(fluidui.TextPx(128)).Value("start").Options([]fluidui.SelectOption{{Value: "start", Label: "Align start"}, {Value: "center", Label: "Centre"}, {Value: "end", Label: "Align end"}}).OnChange(func(v string) {
			alignment := fluidui.RichTextAlignStart
			if v == "center" {
				alignment = fluidui.RichTextAlignCenter
			}
			if v == "end" {
				alignment = fluidui.RichTextAlignEnd
			}
			d.richText.SetAlignment(alignment)
		}),
		richTextAction(d, "rich-text-highlight", "Highlight", func() {
			d.richText.Format(func(a *fluidui.RichTextAttributes) { a.Background = color.NRGBA{R: 148, G: 112, B: 240, A: 70} })
		}),
		richTextAction(d, "rich-text-indent", "Indent", func() { d.richText.Indent(1) }),
		richTextAction(d, "rich-text-outdent", "Outdent", func() { d.richText.Indent(-1) }),
	).ID("rich-text-styles")
	links := fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, Wrap: fluidui.Wrap, NoShrink: true},
		fluidui.Input().ID("rich-text-link").Placeholder("https://example.com").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(240)}),
		richTextAction(d, "rich-text-link-apply", "Apply link", func() {
			w, _ := d.UI.Lookup("rich-text-link")
			if !d.richText.SetLink(w.Text) {
				d.status("Use an http, https or mailto link")
			}
		}),
		richTextAction(d, "rich-text-link-remove", "Remove link", func() { d.richText.SetLink("") }),
		richTextAction(d, "rich-text-attachment", "Attach example", func() {
			d.richText.InsertAttachment(fluidui.RichTextAttachment{Source: "review-notes.txt", Name: "Review notes · TXT", Width: 190, Height: 36})
		}),
	).ID("rich-text-links")
	return section("rich-text", "Rich Text", "Type in the document, select text, then format from the toolbar or keyboard", 720, 680,
		styles, toolbar, links,
		fluidui.Text("Ctrl+B / I / U · Ctrl+Z undo · Ctrl+click opens links · Click task markers to complete").ID("rich-text-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
}

func richTextAction(d *Demo, id, label string, action func()) fluidui.Element {
	return fluidui.Button(label).ID(id).Variant(fluidui.Secondary).OnClick(action)
}

func (d *Demo) addRichText() error {
	style := fluidui.FlexStyle{Width: fluidui.Percent(100), Grow: 1, MinHeight: fluidui.Px(180)}
	editor, err := d.UI.AddRichTextEditor(fluidui.RichTextEditorOptions{
		ID: "rich-text-editor", Parent: "rich-text::body", Document: RichTextSample(),
		Flex: &style, Placeholder: "Write a note…", Label: "Release notes",
		OnLink: func(link string) { d.status("Document link: " + link) },
		OnChange: func(document fluidui.RichTextDocument) {
			if document.Empty() {
				d.status("Rich text: empty document")
				return
			}
			d.status(fmt.Sprintf("Rich text: %d paragraphs", len(document.Blocks)))
		},
	})
	if err != nil {
		return err
	}
	d.richText = editor
	return nil
}
