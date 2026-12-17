Move this project from GPU UI's names to FluidUI's. GPU UI is now called FluidUI. Its
package is `github.com/wailsapp/wails/v3/pkg/fluidui` (package `fluidui`, which was `ui`),
`app.Window.NewGPUWindow` is `NewFluidWindow` and `application.GPUWindowOptions` is
`FluidWindowOptions`. Change names only, and nothing about how the application behaves.

1. Before changing anything, run `wails3 shot --out before.png` so there is something to
   compare with. If it does not build now, say so and stop.
2. Run `wails3 migrate fluidui --dry-run` and read the list. Then run `wails3 migrate fluidui`.
   It rewrites the Go imports and every use of the package (a variable called `ui` stays as
   it is), the window API, go.mod's paths into the toolkit (the `replace` lines for
   `github.com/hajimehoshi/ebiten/v2` and `github.com/go-text/typesetting` go, because the renderer
   and text shaper are part of the v3 module now),
   the environment variables
   (`WAILS_AURORA_*` is `WAILS_FLUIDUI_*`, `GPU_UI_*` and `GPUUI_*` are `FLUIDUI_*`, `WAILS_EXP_AURORA` is
   `WAILS_EXP_FLUIDUI`), template names (`gpu-starter` is `fluid-starter`, and so on) and
   the project's Markdown.
3. Run `go mod tidy`, then `go build ./...`, and fix what is left. A file that imported the package under an
   alias of its own keeps that alias: leave it, or change it to `fluidui` if the project
   would read better.
4. If the project has views (a `views` folder), run `wails3 edit sync` and
   `wails3 edit check` on each `.view.json`.
5. Look for what the command leaves in comments, scripts and notes:
   `grep -rnE 'pkg/ui\b|\bui\.[A-Z]|GPU UI|gpu-ui|WAILS_AURORA_|GPU_UI_|GPUUI_|GPUWindow' --exclude-dir=.git .`
   and change what refers to the toolkit. Leave the project's own names alone.
6. Run `wails3 shot --out after.png` and compare it with `before.png`. They should be the
   same picture. Delete both when they are.
7. Say what changed, file by file, and anything you were not sure of.
