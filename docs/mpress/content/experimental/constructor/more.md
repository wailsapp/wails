---
title: "Backgrounds, shadcn import, motion, windows and builds"
description: "Backgrounds, converting a shadcn/ui frontend, motion, more windows, and building a project with views."
slug: "experimental/constructor/more"
sourcePath: "experimental/constructor/more.md"
---

## Backgrounds in a view

`background` takes what CSS's does: colours, `linear-gradient(...)`, `radial-gradient(...)`,
`url(file)`, and layers of them, with `background-size`, `background-repeat` and
`background-position` beside it. The `var(--w-accent)` tokens work as stops, and follow a
theme change:

<!-- view: background -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px", "border-radius": "16px",
  "background": "#102030 url(photo.jpg)",
  "background-size": "cover", "background-repeat": "no-repeat", "background-position": "center"
} }
```

An image's file is found, bundled and followed as an `image` component's `src` is, and one
that is missing is reported on `background`. An image sits as it does in CSS, so without
`background-size` it is at its natural size, repeating. A control fills itself, so a gradient
or image goes on a container around it, and a view says so. On a `card` or `dialog`,
`background` replaces the fill alone. The skin keeps its border, shadow and corners.
`"overflow": "hidden"` keeps children inside the rounded box.

## Convert a shadcn/ui frontend

FluidUI began as a port of [shadcn/ui](https://ui.shadcn.com), so a shadcn frontend
converts closely. If you have one, two commands do the mechanical part. These use a
project in `../my-app`, so point them at yours:

```sh
# Colours and radius, including oklch values, for light and dark
wails3 edit import theme ../my-app/src/index.css my-app

# A JSON work list: every component, icon, Tailwind class and hook, and what each becomes
wails3 edit import shadcn ../my-app/src > conversion.json
```

Then give `conversion.json` to an agent with `AGENTS.md`. Anything it lists under
`missing` has no equivalent yet, and `useState`, `useEffect` and handlers have to
become Go.

## Make it move in a view

Any node can have a `motion` key, which is the same motion as Go, on the same widgets:

![The Inspector's Motion tab for the Save button: how it enters and leaves, what it does on hover and press, and its timing](/assets/constructor/motion-tab-dark.webp?theme=dark)
![The Inspector's Motion tab for the Save button: how it enters and leaves, what it does on hover and press, and its timing](/assets/constructor/motion-tab-light.webp?theme=light)

```json
{
  "id": "card", "type": "card",
  "motion": {
    "preset": "fadeInUp",
    "exit": { "opacity": 0 },
    "hover": { "scale": 1.03 },
    "transition": { "duration": 0.4, "ease": "easeOut" }
  }
}
```

It also takes `enter`, `tap`, `focus`, `exitPreset`, `effect` such as `iris`, and `states`
with a `state` binding to morph between looks. `wails3 edit check` validates it, and
`wails3 edit list` prints what it takes under `motion`. A custom shader is Go only.

### Move between screens

A **Pages** node, in the Library's Layout group, shows one of its pages at a time. Bind its
value to the same property as a navigation menu or toggle group, and picking an item
changes page. Select the pages node in Layers and open **Motion**. Its **Scene** section
plays the change on the canvas, with what matches on the two pages flying from one to the
other.

![The Scene section for a pages node: From Home to Projects, Play and Back, a scrub bar, the pages sliding in from below, and the two pairs it suggests, the headings and the cards](/assets/constructor/scene-section-dark.webp?theme=dark)
![The Scene section for a pages node: From Home to Projects, Play and Back, a scrub bar, the pages sliding in from below, and the two pairs it suggests, the headings and the cards](/assets/constructor/scene-section-light.webp?theme=light)

It suggests the pairs, by what the components are and where they are, and writes nothing
until you change something. Switch a pair off, give it a fit, a fade or a delay, add one
from a component on each page, or give any component an entrance of its own. Drag the
scrub bar to hold the scene at a moment. Select a component on a page, and its Motion tab
says what it flies to and takes a scene key, to pair it by name. See
[Moving between screens](/experimental/fluidui/motion/scenes/).

## Add another window

Each view is a window. Choose **New view…** in Constructor's Project tab, or run
`wails3 edit new view billing`. Either creates `views/billing.view.json` and
`views/billing.go`, and `main.go` needs no change. The new type is a compile, so a
running application rebuilds.

To show it, connect a button to the built-in action `open:billing`. A button's **On click…**
offers every other view, or write it in the file:

```json
{ "id": "billing", "type": "button", "props": { "label": "Billing" },
  "events": { "click": "open:billing" } }
```

It opens in its own window, and comes forward if it is already showing. From Go, call
`OpenView("billing")` on a view that is in a window. `main.go` shows the first view the way
it shows any window, with `Content: view.Content(page)` in `app.Window.NewFluidWindow`. A
title or size you leave out there comes from the view file.

`wails3 edit --view billing.view.json` opens it in Constructor.

## Build a project with views

Build and Package, at the foot of the Deploy panel, are `wails3 build` and `wails3 package`. Your
views, components and themes are embedded in the application, so it needs no other files,
and it does not watch for changes. The Deploy page's Pipeline draws the steps from Wake's plan
and follows them as they happen: click a finished step to reveal what it made, or a failed one
to read why.

![The Deploy page: what Package makes, with Build and Package at the foot of the panel, and the Pipeline](/assets/constructor/deploy-dark.webp?theme=dark)
![The Deploy page: what Package makes, with Build and Package at the foot of the panel, and the Pipeline](/assets/constructor/deploy-light.webp?theme=light)

When one finishes, the Console offers **Open built app** to run it, and the status line says
which file that was: after Package, the AppImage on Linux, the `.app` on macOS and the `.exe`
on Windows. It runs as a customer's copy would, without Constructor's software rendering
setting, so on a machine with no GPU you see the application's own dialog. **Reveal** selects
it in a file manager. Package also lists everything it made, with **Open** and **Reveal** for
each. Open on a `.deb` or `.rpm` hands it to whatever installs those. What Run builds stays
in `.wails/`, out of the list. One command runs at a time, so while the application is
running, Build and Package offer to stop it first.

Next: [Constructor commands](/experimental/constructor/commands/).
