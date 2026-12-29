# Wails v3.0.0 documentation

This documentation covers the Wails v3.0.0 release. Installation examples target
the published `v3.0.0` tag. For framework development, follow the
[source setup guide](mpress/content/contributing/setup.md) using the `master` branch.

The M-Press documentation lives in `docs/mpress/`, with English as the default
language at `/` and existing translations under their language codes.
[Correction PRs are welcome](mpress/CONTRIBUTING.md), including typos, links,
examples, and translations. No issue or failing code test is required for a
documentation-only correction.

## Download, install and contribute

Follow [Write documentation with M-Press](mpress/content/contributing/documentation.md)
for executable downloads, checksum verification, PATH setup on macOS/Linux/Windows,
live preview, adding pages and submitting a PR against `master`. The public site
links to this guide through **Contributing → Documentation** in its sidebar.

## Preview and validate

Install the [pinned M-Press v1.0.38 release](https://github.com/leaanthony/mpress/releases/tag/v1.0.38)
from a release archive, or use Go:

```sh
go install github.com/leaanthony/mpress/cmd/mpress@v1.0.38
```

From the repository root:

```sh
mpress version
mpress dev
```

Open `http://127.0.0.1:3000` and edit the Markdown sources. Stop the preview
with Ctrl+C before validation. With Python 3 also installed:

```sh
python3 docs/mpress/scripts/check_translations.py
mpress build --strict --no-purge-css
mpress check
python3 docs/mpress/scripts/check_site.py docs/mpress/site
```

Use `python` on Windows if that is the installed Python 3 command.

## Redraw the pictures

The FluidUI pictures are drawn by FluidUI itself, in light and dark, so redraw them
when the toolkit's look or an example changes rather than editing the files. Each
command runs from `v3/` and needs `cwebp` on the PATH. Translate the pages they
change afterwards.

The component reference pages and their pictures, from
`v3/internal/fluidui/componentref`:

```sh
go run ./internal/fluidui/cmd/componentref                      # every page and picture
go run ./internal/fluidui/cmd/componentref -only dialog,sheet   # some entries
go run ./internal/fluidui/cmd/componentref -no-pictures         # the pages only
```

The pages under `experimental/fluidui/reference/components/` and the componentref
block in `_nav.yaml` are written by it: change the entry in Go, not the Markdown.
`go test ./internal/fluidui/cmd/componentref` fails when a page is out of date.

The guides' pictures, such as the Layout diagrams in `static/assets/fluidui/guides/`,
are the guide entries in `v3/internal/fluidui/componentref/guides.go`:

```sh
go run ./internal/fluidui/cmd/componentref -guides
go run ./internal/fluidui/cmd/componentref -guides -only layout-grid
```

The layout templates' pictures in `static/assets/fluidui/templates/` are taken with
`wails3 shot`. Build `wails3` from this tree, make each project, and shoot it in
both themes:

```sh
go build -o /tmp/wails3 ./cmd/wails3
/tmp/wails3 init -n sidebar -t fluid-sidebar -d /tmp/tpl/sidebar
cd /tmp/tpl/sidebar/sidebar
/tmp/wails3 shot --out sidebar-light.png
/tmp/wails3 shot --dark --out sidebar-dark.png
cwebp -q 86 sidebar-light.png -o fluid-sidebar-light.webp
```

Do the same for `tray`, `navbar`, `list-detail`, `wizard` and `launcher`. Under
`wails3 shot` the desktop refuses the launcher's global shortcut, so it shows a note
saying so; for its picture, remove the `said.Set` line in `refused` in the generated
`main.go` first, so it shows its usual hint.

## Blog posts and videos

A post is a Markdown file in `docs/mpress/content/blog/`, and the blog index is made
from them, so there is nothing else to list it in. Copy the front matter of a recent
post, such as `wails-v3-released.md`: `title`, `description`, `authors`, `tags`,
`date`, `slug` (`blog/<file name>`), `sourcePath` and, for the picture shown when the
post is shared, `image`. Pictures go in `static/assets/blog-images/`. Posts are
translated like any other page.

To put two pictures side by side in a post, give each its own `@column` inside
`@columns`. `custom.css` lays them out in two columns, stacked on a phone. A carousel
shows one picture at a time, so use it for a set, not for two to compare.

Give a picture a caption with `@image`'s `caption` attribute, not a line of text under
it: the caption is centred under the picture and translated with the page. The alt text
still describes the picture, so give both.

A screenshot of a window has the same background as the page, so in a post give it a
window frame: `wails3 shot` draws the content alone. The v3.2.0 post's pictures in
`static/assets/blog-images/v3-2-*` have a macOS frame, a title bar with the traffic
lights, or for a frameless window only the rounded corners, and a shadow.

A video goes in `static/assets/videos/` as an AV1 file and an H.264 file, which a
browser that cannot play AV1 uses instead, and a poster, which shows before it plays:

```sh
ffmpeg -i source.mov -vf "fps=60,scale=1920:-2:flags=lanczos" -pix_fmt yuv420p \
  -c:v libsvtav1 -preset 5 -crf 36 -g 240 -an -movflags +faststart name-av1.mp4
ffmpeg -i source.mov -vf "fps=60,scale=1920:-2:flags=lanczos" -pix_fmt yuv420p \
  -c:v libx264 -preset slow -crf 24 -profile:v high -an -movflags +faststart name-h264.mp4
ffmpeg -ss 5 -i name-h264.mp4 -frames:v 1 -c:v libwebp -quality 82 name-poster.webp
```

Keep the frame rate and size of a screen recording unless it is larger than 1920
pixels wide: a Retina recording is scaled down, and its variable frame rate made a
steady 60. For a video with sound, use `-c:a aac -b:a 160k` in place of `-an`. To cut
one, add `-ss <start> -t <length>` before `-i`. Then show it with:

```text
@video{src="/assets/videos/name-av1.mp4, /assets/videos/name-h264.mp4" poster="/assets/videos/name-poster.webp" title="What it shows" width="1920" height="1080"}
```

Give `width` and `height` as the video's own size: without them it is taken to be
1280 by 720. The player still scales to the page.

## Site configuration

The root `mpress.yaml` points to `docs/mpress/content`, static assets, and CSS.
This entry point lets the contribution command work from a cloned repository.
`docs/mpress/mpress.yaml` also supports a standalone build from that directory;
its local contribution wizard is disabled because its paths are project-relative.
Keep both configurations aligned when changing site settings.

English source files live in `docs/mpress/content/`; translated files live under
folders such as `fr/`, `id/`, and `zh-cn/`. Output goes to `docs/mpress/site/`.
The build retains CSS because the imported home-page animation creates classes
at runtime. Contributors do not need deployment credentials, Node.js, private
services, or a translation provider to preview or edit the documentation.

See the [M-Press contribution guide](mpress/CONTRIBUTING.md) for the complete
correction and validation workflow.

M-Press is the only supported v3 documentation source. The nightly release
publisher writes `docs/mpress/content/changelog.md`, and generated release
notes use Markdown paths and metadata.
