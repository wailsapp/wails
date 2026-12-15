package componentref

import "github.com/wailsapp/wails/v3/pkg/fluidui"

var documentEntries = []Entry{
	{
		ID: "markdown-view", Name: "Markdown view",
		Summary: "A Markdown view shows formatted text: headings, lists, tables, code blocks, links and images. It wraps to its width, scrolls, lets the user select text, and hands link clicks to your code instead of opening them.",
		Alt:     "A Markdown document with a Getting started heading, a link, a two-column table of commands, a Go code block, and a line below for the last link",
		API:     []string{"NewMarkdownView", "MarkdownViewOptions", "UI.AddMarkdownView", "MarkdownView"},
		Example: markdownViewExample,
	},
	{
		ID: "text-view", Name: "Text view",
		Summary: "A text view shows read-only text in a monospaced face, optionally with line numbers and syntax colors. The user can scroll and select text, and your code keeps the copy.",
		Alt:     "A Go source file with line numbers and syntax-colored keywords, strings and function calls",
		API:     []string{"NewTextView", "TextViewOptions", "UI.AddTextView", "TextView"},
		Example: textViewExample,
	},
	{
		ID: "rich-text-editor", Name: "Rich text editor",
		Summary: "A rich text editor edits formatted text with headings, bold, italic, lists and links. The document is a plain value you can save as Markdown or HTML, and you hear about every change.",
		Alt:     "An editor holding release notes with a heading, a paragraph with bold and italic words, and a bulleted list, with a character count below",
		API:     []string{"NewRichTextEditor", "RichTextEditorOptions", "RichTextDocument", "ParseRichTextMarkdown", "UI.AddRichTextEditor", "RichTextEditor"},
		Example: richTextEditorExample,
	},
	{
		ID: "diff-view", Name: "Diff view",
		Summary: "A diff view shows what changed between two texts, line by line, with old and new line numbers, plus and minus markers and shaded rows. Added and removed lines keep their syntax colors.",
		Alt:     "A unified diff of a Go function where one line is removed in red and two lines are added in green, with line numbers on the left",
		API:     []string{"NewDiffView", "DiffViewOptions", "CompareText", "TextDiff", "UI.AddDiffView", "DiffView"},
		Example: diffViewExample,
	},
	{
		ID: "terminal", Name: "Terminal",
		Summary: "A terminal shows the output of a command-line program, with colors, cursor movement and scrollback, and sends the user's keystrokes to your code. It does not start a process: you connect it to a pseudo-terminal of your own.",
		Alt:     "A Run tests button above a terminal with a green prompt, the command go test, one passing package line and one line with FAIL in red, and a new prompt",
		API:     []string{"NewTerminal", "TerminalOptions", "UI.AddTerminal", "Terminal"},
		Example: terminalExample,
		Open: func(u *fluidui.UI) error {
			if err := u.Focus("run"); err != nil {
				return err
			}
			u.KeyDown(fluidui.KeyEnter, false)
			u.KeyUp(fluidui.KeyEnter, false)
			return nil
		},
	},
}
