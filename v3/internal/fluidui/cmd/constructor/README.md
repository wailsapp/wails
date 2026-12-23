# Constructor

This is the host for Constructor, FluidUI's visual designer. The editor itself lives in [`../../constructor`](../../constructor). [Constructor](../../docs/constructor.md) describes what it does, and [onboarding](../../docs/constructor-onboarding.md) describes how `wails3 constructor` starts it.

## Run it from source

People start Constructor with `wails3 constructor`. To run this checkout's copy directly, work from `v3/` and build the way that command does:

| System  | Command |
| ------- | ------- |
| Linux   | `CGO_ENABLED=0 go run -tags purego ./internal/fluidui/cmd/constructor` |
| Windows | `set CGO_ENABLED=0` then `go run ./internal/fluidui/cmd/constructor` |
| macOS   | `CGO_ENABLED=1 go run ./internal/fluidui/cmd/constructor` |

Only macOS needs a C compiler (the Command Line Tools). On Linux, purego opens GTK while the app runs, so you need neither a compiler nor development packages.

These flags are the ones you'll use most:

| Flag | Effect |
| ---- | ------ |
| `-project path` | Opens a view file or a `constructor.json` (default `constructor.json`). |
| `-start` | Shows the Start screen instead of a project. |
| `-wails3 path` | Gives the `wails3` that Run, Build and Package use. The default is the one on `PATH`. |
| `-state dir` | Keeps recents, panel layout and template previews out of your own config. |
| `-mcp 127.0.0.1:8765` | Drives the app through MCP, the same tools as the gallery. Physical input is suspended. |
| `-output shot.png` | Draws one GPU frame to a PNG, then exits. |
| `-stage code` | Opens on `design`, `code`, `test` or `deploy`. |

`-h` lists all of them. Most of the rest exist to set up a state for automation or for documentation pictures.

## Tests

Constructor's tests come in three levels. Run them from `v3/`.

| What | Command | Time | Needs |
| ---- | ------- | ---- | ----- |
| Quick unit run | `task test:constructor` | about 4 min | nothing |
| Full unit run | `task test:constructor:all` | about 6 min | nothing |
| Live app | `task test:constructor:live` | tens of minutes | a display and a GPU |

- **The quick run** adds `-short`, which skips the tests that take a second or more (`skipSlow` in `constructor/testmain_test.go`). Before a change lands, run the full run.
- **Unit tests** need no display, because they lay the editor out without drawing it. The package's `TestMain` points the user config folder at a temporary one, so tests never touch your recents or layout.
- **Memory:** the full package uses several GB. On a machine where a runaway test could take others down with it, cap it, for example `systemd-run --user --scope -p MemoryMax=16G go test ./internal/fluidui/constructor/`.

The live tests start the real app and drive it through MCP. They skip unless the variables they need are set:

| Variable | Used for |
| -------- | -------- |
| `FLUIDUI_CONSTRUCTOR_LIVE` | Absolute path to a built Constructor. Every live test needs it. |
| `FLUIDUI_CONSTRUCTOR_WAILS3` | Absolute path to a `wails3` built from this checkout, for the tests that create, run or package a project. The older name `FLUIDUI_WAILS3` still works. |
| `FLUIDUI_CONSTRUCTOR_ARTIFACTS` | A folder that keeps screenshots and videos. Without it they go to a temporary folder. |
| `FLUIDUI_CONSTRUCTOR_FAMILY` | Limits the skin tests to one family. |
| `FLUIDUI_CONSTRUCTOR_NO_GPU` | Runs the test that checks a project starts without a GPU. |
| `WAILS_FLUIDUI_SOFTWARE` | Says the renderer is software, which relaxes timing checks. |
| `FLUIDUI_EXPECT_REDUCED_MOTION` | Says the system has reduced motion on. |
| `FLUIDUI_GOPLS` | Runs the tests against the real `gopls` (`go install golang.org/x/tools/gopls@latest`). |

`task test:constructor:live` builds Constructor and `wails3` into `v3/bin/` and sets the first two variables for you. To run one live test, use the same variables with `-run`:

```sh
FLUIDUI_CONSTRUCTOR_LIVE=$PWD/bin/constructor FLUIDUI_CONSTRUCTOR_WAILS3=$PWD/bin/wails3 \
  go test ./internal/fluidui/cmd/constructor -run TestLiveConstructor -count=1 -v
```
