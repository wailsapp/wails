---
title: "Motion in views"
description: "Add enter, exit, hover, presets, effects and morph states to FluidUI JSON views"
slug: "experimental/fluidui/motion/views"
sourcePath: "experimental/fluidui/motion/views.md"
---

A view file can do what most of this guide does, with no Go. Any node can have a `motion` key, which becomes the same `MotionSpec`, component transition and morph states as Go, on the same widgets. It reloads while the application runs, like the rest of the file.

## Enter and exit

`enter` says how a node comes into view, and `exit` how it leaves. Each names any of the 97 animations in `preset`, with its own `duration` and `delay` in seconds:

<!-- view: title -->
```json
{
  "id": "title",
  "type": "heading",
  "props": { "text": "Welcome", "level": 2 },
  "motion": {
    "enter": { "preset": "fadeInUp", "duration": 0.3, "delay": 0.1 },
    "exit": { "preset": "fadeOutDown", "duration": 0.2 }
  }
}
```

`exit` plays when a `visible` binding hides the node, and showing it plays the entrance again.

Leave a time out and `transition` gives it, or the preset's own if that says nothing either. An exit only waits if `exit.delay` says so.

Instead of a preset, `enter` can say what the node starts from, and `exit` what it ends at. It animates between that and how the node is laid out:

<!-- view: card -->
```json
{
  "id": "card",
  "type": "card",
  "motion": {
    "enter": { "opacity": 0, "y": 24 },
    "exit": { "opacity": 0, "scale": 0.9 },
    "hover": { "scale": 1.03 },
    "tap": { "scale": 0.97 },
    "transition": { "duration": 0.3, "ease": "easeOut" }
  },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

`hover`, `tap` and `focus` apply while they are true.

These properties can animate: `opacity`, `x`, `y`, `xPercent`, `yPercent`, `scale`, `scaleX`, `scaleY`, `rotate`, `blur`, `brightness`, `saturation`, `contrast`, `grayscale` and `sepia`.

A file can also say `"preset": "fadeInUp"` and `"exitPreset": "fadeOutDown"` beside `enter` and `exit`. That is the older way to write the same thing. It still works, and the next edit in Constructor moves it.

## Transition

`transition` takes `duration` and `delay` in seconds, `ease`, and `repeat`, where -1 goes on for ever. It times whatever `enter` and `exit` leave out, and hover, press, effects and states. For a spring, use `spring` on its own: `default`, `gentle`, `wobbly`, `stiff`, `slow`, `snappy` or `molasses`.

`ease` is one of `linear`, `easeIn`, `easeOut`, `easeInOut`, `sineOut`, `sineInOut`, `cubicOut`, `cubicInOut`, `expoOut`, `circOut`, `backOut`, `elasticOut` or `bounceOut`. An effect or a state moves with `linear`, `easeOut` or `easeInOut`, or a spring.

## Effects

`effect` is a [component transition](/experimental/fluidui/motion/transitions/), which plays when a `visible` binding changes, and the node keeps its place in the layout. It is one of `fade`, `slide`, `scale`, `blur`, `wipe`, `iris`, `dissolve`, `pixelate`, `ripple` or `none`:

<!-- view: details -->
```json
{
  "id": "details",
  "type": "card",
  "motion": { "effect": "iris", "transition": { "duration": 0.6, "ease": "easeInOut" } },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

A custom shader is only available from Go, in `fluidui.TransitionShader`. It is a program, which `wails3 edit check` has no GPU to compile, and a view file can be written by anything that can write a file.

## States

`states` names the looks of a node, and `state` says which it starts in. A `state` binding chooses one, and the change is a [morph](/experimental/fluidui/motion/morphing/). A state's `style` is what differs from the node's own, in the same style properties as the rest of the file, and `parts` does the same for nodes inside it:

<!-- view: panel -->
```json
{
  "id": "panel",
  "type": "card",
  "style": { "width": "220px", "height": "90px", "background": "#3b4cca", "border-radius": "10px" },
  "motion": {
    "state": "small",
    "states": {
      "small": {},
      "large": {
        "style": { "width": "460px", "height": "170px", "background": "#d64678", "border-radius": "40px" },
        "parts": { "panel-text": { "style": { "opacity": "0.6" } } }
      }
    },
    "transition": { "duration": 0.6, "ease": "easeInOut" }
  },
  "bindings": { "state": { "source": "home.look", "mode": "oneWay" } },
  "children": [
    { "id": "panel-text", "type": "text", "props": { "text": "A morph between view states" } }
  ]
}
```

@image{src="/assets/guides/motion/view-morph.gif" alt="A view morphing between two states" expand}

Add `Look fluidui.Property[string]` to the Go type behind the view, and setting it to `large` runs the morph. An empty value is the starting state. Inside a component file a state can only restyle the component's own root, because the nodes inside it are renamed each time it is used.

## Pages and scenes

A `pages` node shows one of its children at a time, as the screens of an application. Its `value` binding names the page to show, by its ID or its name, so a toggle group, or a navigation menu's top-level items, bound to the same property moves between them. `motion.scene` is a [scene transition](/experimental/fluidui/motion/scenes/): what the pages do, and how matching nodes on two pages fly from one to the other:

<!-- view: screens -->
```json
{
  "id": "pages_1",
  "type": "pages",
  "bindings": { "value": { "source": "home.page", "mode": "oneWay" } },
  "motion": {
    "scene": {
      "effect": "slide",
      "angle": 90,
      "transition": { "duration": 0.5, "ease": "easeInOut" },
      "links": [ { "from": "text_1", "to": "text_2", "fade": "through" } ],
      "parts": [ { "id": "text_3", "effect": "slide", "delay": 0.15 } ]
    }
  },
  "children": [
    { "id": "column_1", "type": "column", "name": "Home", "children": [
      { "id": "heading_1", "type": "heading", "props": { "text": "Good morning" } },
      { "id": "card_1", "type": "card", "children": [ { "id": "text_1", "type": "text", "props": { "text": "Recent project" } } ] }
    ] },
    { "id": "column_2", "type": "column", "name": "Projects", "children": [
      { "id": "heading_2", "type": "heading", "props": { "text": "Projects" } },
      { "id": "card_2", "type": "card", "children": [ { "id": "text_2", "type": "text", "props": { "text": "Open project" } } ] },
      { "id": "text_3", "type": "text", "props": { "text": "Website · Mobile app · Brand" } }
    ] }
  ]
}
```

The pairs are suggested from the file, never from what nodes say: two nodes with the same `motion.sceneKey`, then two instances of the same project component, then two of the same catalogue component in the same place among their kind on each page. Here the headings pair, being each page's first, and so do the cards. Headings, cards, images, avatars, stats, charts, tables, lists, progress bars, badges and icons pair by place; layout and running text do not. A node inside a pair goes with it.

The file keeps only what changes the suggestion. A link with `"off": true` leaves a pair out, and one between two nodes that would not pair adds it. A link can also say `fit` (`stretch`, `width` or `position`), `fade` (`through`, or `across` to cross over the whole scene; text crosses by default), `delay` and `transition`. A part gives a node an entrance of its own: `effect`, `delay` and `transition`, with `distance`, `angle`, `scale` and `blur` as for an effect. `effect` on the scene is one of `fade`, `slide`, `scale`, `blur` or `none`, and `noMorph` leaves out the suggestions.

In Constructor, select the pages node and open **Motion** to see and change all of this, and to play it on the canvas.

## Check it

`wails3 edit check` validates motion like the rest of the file, and names what is wrong and what you might have meant:

```text
home.view.json node card property motion.enter.opcity: unknown property; did you mean opacity?
```

`wails3 edit list` prints what `motion` takes, under `motion`: its keys, properties, presets, the common entrances and exits, eases, springs and effects. The `wails_view_catalog` tool in `wails3 mcp` gives agents the same, and `wails_view_check` validates it.

Constructor's canvas shows a node at rest, so motion does not get in the way of editing, and it keeps the `motion` key when it saves. Its Inspector has a Motion tab, with Enter and Exit, and Play shows both on the canvas without changing the file. `wails3 shot` and `wails_view_shot` show where motion ends. Reduced motion works as it does [in Go](/experimental/fluidui/motion/#reduced-motion).

`wails3 edit eject` writes motion as Go, as `WithMotion` and `WithAnimationPreset`, and a pages node as `fluidui.Pages` with its scene's pairs written out. Morph states need Go that says what changes, so it leaves a `TODO` that names them.

Views can animate filters such as `blur` and `brightness`, and have a `wipe` effect, described above. Some things are only in Go: text motion, `WithWipe`, variants, dragging, timelines, particles, glass and shaders. A `go-element` node can put any of them in a view: see the view guide in your project's `AGENTS.md`.

Next: [Screenshots and AI agents](/experimental/fluidui/agents/).
