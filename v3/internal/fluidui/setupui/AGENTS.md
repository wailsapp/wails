# Native setup wizard guide

Read the [FluidUI project guide](../AGENTS.md) first. This file scopes `setupui/` and its host, `../cmd/setup/`.

## Intent

`wails3 setup` opens this window. It is the web setup wizard (`internal/setupwizard/frontend`) drawn with the toolkit: the same steps, copy, layout and behaviour, on the same backend. The backend is `setupwizard.Wizard`, called in this process through the methods in `internal/setupwizard/service.go`; the HTTP handlers the web wizard uses call the same methods. `wails3 setup` compiles `../cmd/setup` from the toolkit checkout, as it does Constructor, and opens the browser wizard instead when the window cannot be built or shown. `wails3 setup --browser` always opens the browser wizard.

## How to work here

- The web wizard decides. A change to its pages (`App.tsx`, `components/SigningStep.tsx`) needs the same change here, and the reverse. Copy is verbatim, except where the web text speaks of a browser or a tab.
- Behaviour belongs in `setupwizard`'s service methods, not here, so both front ends keep it. Add a method to `Backend` and to `Fixture` together.
- Run work that waits on the backend through `App.do`, which runs it in the background, because a long action would bring up the toolkit's "Still working" notice.
- `brand.go` is generated from the web components' SVG paths. Regenerate it rather than editing a path by hand.
- Tests and pictures use `Fixture`, which changes nothing on the machine. Never point a test at `setupwizard.NewNative()`, because it reads and writes the real global defaults and keyring.

## Pictures

Build the host, then draw any step without a window, as `wails3 shot` does:

```sh
CGO_ENABLED=0 go build -tags purego -o /tmp/setup ./internal/fluidui/cmd/setup
WAILS_SHOT=/tmp/projects.png WAILS_SHOT_DARK=1 /tmp/setup -fixture -step projects
WAILS_SHOT=/tmp/linux.png /tmp/setup -fixture -scenario keys -step signing -signing linux:identity
```

`-scenario` chooses the made-up machine: `missing`, `docker`, `pulling`, `built`, `nodocker`, `stopped`, `failed` or `keys`. Compare with the web wizard at the same card size, 1080 by 720.
