package gallery

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// markdownSampleImage is generated once so the kitchen sink demonstrates a
// supported data: source without shipping a binary fixture. It is 480x160 so
// the configured maximum and a narrower viewer both change its displayed size.
var markdownSampleImage = sync.OnceValue(func() string {
	const width, height = 480, 160
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(64 + 150*x/width),
				G: uint8(80 + 100*y/height),
				B: uint8(190 - 90*x/width),
				A: 255,
			})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		panic(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
})

func markdownSample() string {
	return "# Native Markdown\n\n" +
		"A GPU-rendered document with **bold**, *italic*, `inline code`, ~~strikethrough~~ " +
		"and a [link to the issue](https://github.com/wailsapp/wails/issues/324).\n\n" +
		"> Block quotes keep their accent bar. Links inside a quote are still focusable: " +
		"[mail the team](mailto:team@example.com).\n\n" +
		"## Inline images\n\n" +
		"Images load off the UI thread and keep their aspect ratio inside the configured maximum. " +
		"Narrow the gallery to see this image reflow. Drag to select; Shift+Arrows extend selection. Ctrl/Cmd+C copies plain text; Ctrl/Cmd+Shift+C copies source:\n\n" +
		"![FluidUI gradient](<" + markdownSampleImage() + ">)\n\n" +
		"A rejected source keeps its alt text in a placeholder and never crashes the viewer:\n\n" +
		"![Missing preview](assets/missing-markdown-image.png)\n\n" +
		"## Lists\n\n" +
		"- Headings, paragraphs and thematic breaks\n" +
		"- Ordered and nested lists\n" +
		"  - Wrapping follows the viewport\n" +
		"- Links activate with the pointer, Enter or Space\n\n" +
		"| Feature | Status | Detail |\n" +
		"| :--- | :---: | ---: |\n" +
		"| Tables | **new** | aligned cells |\n" +
		"| Images | async | local and data sources |\n" +
		"| Keyboard | arrows | navigable cells |\n\n" +
		"1. First step in the native pipeline\n" +
		"2. Parse once, reflow on resize\n" +
		"3. Keep raw HTML inert\n\n" +
		"```go\n" +
		"func paint(r *Renderer, bounds Rect) {\n" +
		"\tr.Text(bounds, \"Markdown\", 15, 400, r.Theme.Foreground, false)\n" +
		"}\n" +
		"```\n\n" +
		"---\n\n" +
		"```html\n" +
		"<script>alert(\"rendered as inert text\")</script>\n" +
		"```\n\n" +
		"Raw HTML is shown as literal text: <b>no markup or scripts execute</b>.\n"
}

func (d *Demo) markdownSection() fluidui.Element {
	actions := fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, NoShrink: true},
		fluidui.Button("Copy text").ID("markdown-copy-text").Variant(fluidui.Secondary).OnClick(func() {
			if d.markdownView == nil {
				return
			}
			if err := d.markdownView.CopySelection(); err != nil {
				d.status("Markdown copy: " + err.Error())
			} else {
				d.status("Markdown selection copied as plain text")
			}
		}),
		fluidui.Button("Copy Markdown").ID("markdown-copy-source").Variant(fluidui.Secondary).OnClick(func() {
			if d.markdownView == nil {
				return
			}
			if err := d.markdownView.CopyMarkdownSelection(); err != nil {
				d.status("Markdown copy: " + err.Error())
			} else {
				d.status("Markdown source copied")
			}
		})).ID("markdown-actions")
	return section("markdown", "Markdown", "Select text, copy plain text or source, and activate links", 620, 620, actions)
}

func (d *Demo) addMarkdown() error {
	style := fluidui.FlexStyle{Width: fluidui.Percent(100), Grow: 1, MinHeight: fluidui.Px(0)}
	view, err := d.UI.AddMarkdownView(fluidui.MarkdownViewOptions{
		ID: "markdown-viewer", Parent: "markdown::body", Text: markdownSample(),
		Flex: &style,
		Images: fluidui.MarkdownImageOptions{
			MaxWidth: 320, MaxHeight: 160,
		},
		OnLink: func(url string) {
			d.status("Markdown link: " + url)
		},
	})
	if err != nil {
		return err
	}
	d.markdownView = view
	return nil
}

func (d *Demo) markdownImageStatus() string {
	images := d.markdownView.Images()
	loaded, failed := 0, 0
	for _, image := range images {
		switch {
		case image.Err != nil:
			failed++
		case image.Bitmap != nil:
			loaded++
		}
	}
	return fmt.Sprintf("Markdown images: %d loaded, %d unavailable", loaded, failed)
}
