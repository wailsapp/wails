---
title: "Components and themes"
description: "Make components of your own from views, and themes of your own."
slug: "experimental/constructor/components-themes"
sourcePath: "experimental/constructor/components-themes.md"
---

## Make your own component

A component is a file that combines other components. To create one in Constructor,
open the Inspector's **Project** tab and choose **New component…**. It opens beside the
design, and **Edit stat-tile** in the same tab brings it back later. Or in a terminal:

@image{light="/assets/constructor/component-wizard-light.webp" dark="/assets/constructor/component-wizard-dark.webp" alt="The first step of New component: start blank, clone an existing component, or ask an agent to build it" expand}

```sh
wails3 edit new component stat-tile
```

### Write the component file

Replace everything in `views/components/stat-tile.component.json` with this, and Save:

```json
{
  "version": 1,
  "description": "A number with a caption",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "events": ["press"],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 3 } },
      { "id": "open", "type": "button", "props": { "label": "Open" }, "events": { "click": "{press}" } }
    ]
  }
}
```

### Use it in a view

Add it to the `children` list of your view like any other component. You can set `value`
directly or bind it, and the binding reaches every inner property that is exactly
`{value}`:

```json
{
  "id": "taps",
  "type": "stat-tile",
  "props": { "caption": "Taps" },
  "bindings": { "value": { "source": "preferences.count", "mode": "oneWay" } }
}
```

It appears as soon as you save, and it joins Constructor's Library under Project. It
works in every theme, because it only uses standard controls. A `{ "type": "slot" }`
node marks where children go. To reuse it in another project, copy the file.

### Component events

A component's events work before any Go exists. `events` declares `press`, and the
button raises it with `{press}`. Press Open and `component event` appears in the Console.
When you are ready, connect it to an action with
`"events": { "press": "preferences.tap" }`, or listen for every component by adding this to
`main.go`, after `LoadView`:

```go
page.OnComponentEvent(func(event view.ComponentEvent) {
	log.Printf("%s %q raised %s", event.Component, event.Node, event.Event)
})
```

### Add a component while it runs

Components are data, so an application can also accept one while it runs, from anywhere,
such as a file a user chose or a response from a server. In `main.go`, with the `bindings`
already there, and `data` holding a component file's contents as `[]byte`:

```go
err := bindings.RegisterComponent("stat-tile", data)
```

From then on it is a component like any other, and open views that use it redraw. This
works in built applications too, which is how a plugin or an LLM can add to one.

## Make your own theme

### Compare the built-in looks

There are two built-in looks, `borealis` and `australis`. To compare them, choose one
under **Look** in the Inspector's **Project** tab. The canvas changes at once, and
Constructor's own panels stay as they are. Press **Save all** to put it in the view file, and the
running application follows. By hand, it is `theme.family` at the top of your view. Light
and dark morph smoothly: try **Appearance** in the running application.

@image{light="/assets/constructor/project-tab-light.webp" dark="/assets/constructor/project-tab-dark.webp" alt="The Inspector's Project tab: the look, the theme's primary colour and corner radius, and new views, components and themes" expand}

### Write your own theme

To make your own, choose **New theme…** in the Project tab, which opens the file beside
the design, or create a theme file. In Go, `skins.ParseTheme` reads the same format, and
`window.Theme` takes what it returns. To create the file from a terminal:

```sh
wails3 edit new theme brand
```

Replace everything in `views/themes/brand.theme.json` with this:

```json
{
  "extends": "australis",
  "tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
  "dark": { "primary": "#a78bfa" },
  "metrics": { "buttonHeight": 40 }
}
```

### Apply the theme

Choose **Brand** under Look, or set `"theme": { "family": "brand" }` in your view, and
save. Every control follows, because a theme changes the same widgets rather than
replacing them. A misspelt token is reported with the names you can use.

An application can also change theme while it runs, such as from a settings screen,
with `page.SetFamily("brand")` on the loaded view. Controls keep their state.

Next: [Work with an AI agent](/experimental/constructor/agents/).
