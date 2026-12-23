---
title: "Wails v3.2.0: FluidUI and Constructor"
description: "FluidUI, a GPU-drawn UI toolkit for writing the whole application in Go, and Constructor, a visual editor built with it. Plus phones and wails3 mcp out of experimental, and 136 fixes."
authors: ["leaanthony"]
tags: ["wails", "v3", "release", "fluidui", "constructor"]
date: "2026-12-23"
slug: "blog/wails-v3-2-released"
image: "/assets/blog-images/v3-2-share.jpg"
sourcePath: "blog/wails-v3-2-released.md"
---

@video{src="/assets/videos/fluidui-release-av1.mp4, /assets/videos/fluidui-release-h264.mp4" poster="/assets/videos/fluidui-release-poster.webp" title="Introducing FluidUI, a Wails experiment" width="1280" height="720"}

It's a crazy time in desktop application land right now. It seems that each week brings a new framework, or a new language with a UI framework. When I first started Wails in 2018, the holy trifecta of HTML, JS and CSS was the best option available for rich desktop UIs. Today, through advances in AI, it's possible to build fast, beautiful UIs without the need for web technologies.

Wails has always been committed to bringing the best experience for developing desktop applications, and this release continues that commitment. Today we are releasing FluidUI, a GPU-rendered UI framework for Wails applications. It comes with 100+ components, but the API is flexible enough to port your existing Wails apps to use it. We did this for `wails3 setup`: we asked Claude to port it to FluidUI, and the results were incredible. Alongside FluidUI, we are also releasing Constructor, an IDE to help build apps using FluidUI. Constructor is an ambitious attempt to introduce better ways to build your app, greater insights into its operation and familiar developer tooling. There will be plenty of rough edges whilst they're in the experimental phase, but we hope you have as much fun with it as we are.

## Introducing FluidUI

FluidUI is a toolkit for building user interfaces in Go. You describe the window with Go functions, and FluidUI draws it on the GPU. There's no HTML, no JavaScript and no web view.

It's part of Wails, not a replacement for it. A FluidUI window is a Wails window, so menus, dialogs, the system tray, events and services all work as they do today. If you're happy with your web frontend, nothing changes for you. If you've ever wished you could stay in Go for the whole application, now you can.

Here's a complete application: a line of text and a button.

```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	greeting := fluidui.NewProperty("Hello")
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello from Go")
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@columns
@column
@image{light="/assets/blog-images/v3-2-hello-light.webp" dark="/assets/blog-images/v3-2-hello-dark.webp" alt="The hello window when it opens: Hello above a wide Greet button" caption="When it opens."}
@end
@column
@image{light="/assets/blog-images/v3-2-hello-greeted-light.webp" dark="/assets/blog-images/v3-2-hello-greeted-dark.webp" alt="The hello window after pressing Greet: Hello from Go above the Greet button" caption="After pressing Greet."}
@end
@end

`greeting` is a `Property`, a value the window follows. Press the button, the property changes, and the text changes with it. That's the whole model: your state lives in Go, and the window keeps up.

### What's in it

- **Components.** Buttons, fields, tables, data grids, trees, charts, dialogs, docking panels, a PDF viewer, video, maps and many more, with a [reference page for each](/experimental/fluidui/reference/).
- **Two looks, light and dark.** Borealis and Australis, each with light and dark themes, or your own colours.
- **Motion.** Entrances, exits, transitions and morphs on any element, and your own shaders, written in Kage, for the rest.
- **State and actions.** Properties, bindings, forms and lists, plus `Job` for long work with progress and cancel, and `ReportError` for the errors that happen off the UI thread.
- **Every desktop, and phones.** macOS, Windows and Linux, with the same app running on iOS and Android.
- **Built for agents.** `wails3 shot` draws a window to a PNG with no screen, and while you develop, an AI agent can look at your running application and use it.

@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="The component gallery: a sidebar of sections with a search box above it, and a dashboard of stat tiles, charts, a calendar and a task table" expand}

*The component gallery, from `wails3 init -t fluid-components`. Every section is live, and its Go is there to copy.*

### What the GPU makes possible

Because FluidUI draws every pixel itself, a window doesn't have to be a rectangle that sits still. This is Forma, a small gradient studio. Its inspector pops out into a window of its own and docks back again, with the transition drawn by a shader:

@video{src="/assets/videos/forma-shaders-av1.mp4, /assets/videos/forma-shaders-h264.mp4" poster="/assets/videos/forma-shaders-poster.webp" title="Forma: an inspector that pops out into its own window and docks back, drawn with shaders" width="1920" height="1202"}

And this one is just showing off. Press the button and the whole window becomes a flag in the wind. The controls on it still work: change the colour, and the cloth changes with you.

@video{src="/assets/videos/flag-demo-av1.mp4, /assets/videos/flag-demo-h264.mp4" poster="/assets/videos/flag-demo-poster.webp" title="A FluidUI window turning into a waving flag, still clickable while it moves" width="1920" height="1202"}

### Built with FluidUI

FluidUI isn't only for small tools. Firebird is a tool for porting games from Windows, or from Intel Macs, to Apple silicon, and it's built with FluidUI: its library, search, downloads and conversion progress are all drawn on the GPU.

@video{src="/assets/videos/firebird-demo-av1.mp4, /assets/videos/firebird-demo-h264.mp4" poster="/assets/videos/firebird-demo-poster.webp" title="Firebird, built with FluidUI, finding a game, downloading it and porting it to Apple silicon" width="1920" height="1268"}

### Start from a layout

`wails3 init` has templates for the shapes most desktop applications take:

@carousel{label="The layout templates, as wails3 init makes them"}
@image{light="/assets/blog-images/v3-2-fluid-sidebar-light.webp" dark="/assets/blog-images/v3-2-fluid-sidebar-dark.webp" alt="A new fluid-sidebar project: a sidebar with the project name and Home, Projects and Settings, beside the Home page"}

**`fluid-sidebar`.** A sidebar of pages beside the page you chose.
---
@image{light="/assets/blog-images/v3-2-fluid-tray-light.webp" dark="/assets/blog-images/v3-2-fluid-tray-dark.webp" alt="The fluid-tray panel: the project name, how long it has been running, Running and Notifications switches, and Quit"}

**`fluid-tray`.** The small panel the tray icon opens.
---
@image{light="/assets/blog-images/v3-2-fluid-navbar-light.webp" dark="/assets/blog-images/v3-2-fluid-navbar-dark.webp" alt="A new fluid-navbar project: a top bar with search, Help and an avatar, over a sidebar of pages and an Overview with three figures"}

**`fluid-navbar`.** A navbar across the top, over a sidebar and the page.
---
@image{light="/assets/blog-images/v3-2-fluid-list-detail-light.webp" dark="/assets/blog-images/v3-2-fluid-list-detail-dark.webp" alt="A new fluid-list-detail project: a list of contacts on the left and the chosen contact's details on the right, with a divider between"}

**`fluid-list-detail`.** A list beside the chosen entry, with a divider to drag.
---
@image{light="/assets/blog-images/v3-2-fluid-wizard-light.webp" dark="/assets/blog-images/v3-2-fluid-wizard-dark.webp" alt="The first step of a new fluid-wizard project: Step 1 of 4 with a progress bar, a Welcome page, and Back and Next buttons"}

**`fluid-wizard`.** Steps with a progress bar, Back and Next.
---
@image{light="/assets/blog-images/v3-2-fluid-launcher-light.webp" dark="/assets/blog-images/v3-2-fluid-launcher-dark.webp" alt="The fluid-launcher window: a search field over a list of commands, and a hint that Ctrl+Shift+Space brings it back"}

**`fluid-launcher`.** A command launcher that a global shortcut brings back.
@end

### On your phone

The same app runs on iPhone, iPad and Android. On a narrow screen, the gallery's sidebar becomes a picker, and each section fills the width. Nothing in the code is for one platform.

@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="The component gallery on two Android phones: one shows the dashboard of stat tiles and a profile card, the other the charts section, each under the Wails logo and a section picker" expand}

## Introducing Constructor

Constructor is a visual editor for FluidUI, and it's built with FluidUI. You lay out a screen from a library of components, wire it to your Go, run it, and watch what happens inside it.

It follows an application from start to finish:

- **Design.** Drag components onto the canvas, and set their properties, style and motion in the Inspector. A screen is a plain JSON view file that lives in your project, next to your Go.
- **Code.** Edit the Go behind the view, with completion and problems from gopls.
- **Test.** Run the application and follow a click through the actions, property changes and controls it led to. Set a breakpoint, and hover to see a variable's value.
- **Deploy.** Build, package and sign for macOS, Windows and Linux, and for iOS and Android.

@carousel{label="Constructor's stages"}
@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Design: the Library of components on the left, the canvas in the middle with the view and what it is wired to, and the Inspector on the right"}

**Design.** The Library, the canvas and the Inspector.
---
@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Test: the Timeline of a running application, with a Save click selected and the action, property change and control it led to"}

**Test.** The Timeline of a running application.
---
@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy: the application's identity and what Package makes on the left, with Build and Package at its foot, and on the right the Pipeline, from the views through the compile to each Linux package"}

**Deploy.** What Package makes, and the pipeline that makes it.
@end

The first time you open it, the Start screen has six short tutorials of two to four minutes each, from your first screen to packaging it for someone else. Constructor can also hand a component to an AI agent: describe what you want, and the agent builds it in Constructor while you watch.

```sh
wails3 constructor
```

## Try it

FluidUI and Constructor are **experimental**. Their APIs and file formats may change between releases, and there are rough edges, which are listed honestly in [Known limits](/experimental/fluidui/what-to-expect/). That's exactly why we want you to try them now.

[Install Go and `wails3`](/experimental/fluidui/install/), then:

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

Swap `fluid-starter` for `fluid-components` to get the whole gallery. On macOS you need the Xcode Command Line Tools; on Windows you need nothing else, not even a C compiler. Builds use cgo on macOS and Linux, as web projects do, and a project can switch to the Go-only backend, which builds for macOS and Linux from any computer without a container.

From there:

- [Quick start](/experimental/fluidui/first-app/), for your first application.
- [Notes in Go with FluidUI](/tutorials/05-notes-fluidui/), a tutorial that builds a real application step by step.
- [Constructor](/experimental/constructor/), for the visual editor.

## Also in v3.2.0

- **Phones are no longer experimental.** iOS and Android are supported platforms from this release. iOS apps now use the UIScene lifecycle, so they launch on iOS 27 [#6636](https://github.com/wailsapp/wails/pull/6636), and pages with `viewport-fit=cover` fill the screen [#6738](https://github.com/wailsapp/wails/pull/6738). See the [mobile guide](/guides/mobile/).
- **`wails3 mcp` is no longer experimental.** It now offers FluidUI's tools as well: an agent can create a project, add components and take screenshots. See [LLM control](/guides/mcp-service/).
- **`wails3 update` updates itself.** On its own, it replaces the running CLI and stays on your channel, stable or nightly [#6702](https://github.com/wailsapp/wails/pull/6702).
- **A frontend call that panics no longer crashes the app.** It returns an error instead [#6716](https://github.com/wailsapp/wails/pull/6716).

## This release's fixes and improvements

Since v3.1.0, this release brings **136 fixes, 25 new features, six performance improvements and two security hardening changes**. Some of the highlights:

- **Linux.** A tray with a menu and no click action opens the menu on left-click [#6687](https://github.com/wailsapp/wails/pull/6687), and tray menus refresh on `Menu.Update` [#6314](https://github.com/wailsapp/wails/pull/6314). Apps without a session bus now run instead of exiting [#6281](https://github.com/wailsapp/wails/pull/6281), a blocked WebKit sandbox is detected and explained by `wails3 doctor` [#6310](https://github.com/wailsapp/wails/pull/6310), and a position set on a hidden GTK4 window is applied when it is shown [#6736](https://github.com/wailsapp/wails/pull/6736).
- **Windows.** WebView2 can sign in with the Windows account [#6612](https://github.com/wailsapp/wails/pull/6612), `app.SetIcon` works [#6502](https://github.com/wailsapp/wails/pull/6502), shutdown hooks run when the last window closes [#6507](https://github.com/wailsapp/wails/pull/6507), and context menus open below the cursor [#6335](https://github.com/wailsapp/wails/pull/6335).
- **macOS.** Choose the material of a translucent backdrop with `Mac.TranslucentMaterial` [#6648](https://github.com/wailsapp/wails/pull/6648), and the Fn/Globe key now reaches input methods, so hold-to-dictate works [#6035](https://github.com/wailsapp/wails/pull/6035).
- **Android.** Bindings include your services [#6642](https://github.com/wailsapp/wails/pull/6642), and Go's user config and data folders work.
- **Shutdown.** Quitting destroys every window [#6615](https://github.com/wailsapp/wails/pull/6615), and in server mode, shutdown hooks run when a signal stops the server [#6379](https://github.com/wailsapp/wails/pull/6379).
- **Build assets.** `wails3 update build-assets` keeps your own plist files [#6740](https://github.com/wailsapp/wails/pull/6740) and the Windows manifest's execution level [#6731](https://github.com/wailsapp/wails/pull/6731).
- **Security.** The updater drops credentials when a redirect leaves HTTPS [#6715](https://github.com/wailsapp/wails/pull/6715), and dependencies were updated for security alerts [#6684](https://github.com/wailsapp/wails/pull/6684).

The [changelog](/changelog/) has every change.

## Upgrading

There are no breaking API changes in this release, but a few behaviours have changed:

- **iOS projects need new build assets to launch on iOS 27.** Run `wails3 update build-assets` to add the scene entry to `Info.plist`.
- **The iOS Simulator app is now `bin/<name>-ios.app`**, so it no longer overwrites the macOS app. Update any script that expects `bin/<name>.app`.
- **`wails3 generate icons` writes `build/darwin/icons.icns`** by default, not `icon.icns` [#6180](https://github.com/wailsapp/wails/pull/6180).
- **On Linux, left-click on a tray with no click action opens its menu**, and Backspace no longer triggers the Edit menu's Delete item [#6735](https://github.com/wailsapp/wails/pull/6735).
- **Without a session bus, a single-instance app runs without its lock**, so two copies can run [#6281](https://github.com/wailsapp/wails/pull/6281).
- **Shutdown hooks run in cases where they were skipped before** [#6507](https://github.com/wailsapp/wails/pull/6507), [#6379](https://github.com/wailsapp/wails/pull/6379). Check that yours are safe to run there.

## Thank you

A big thank you to everyone who contributed to this release: Damon Blais, Grant Martin, DangTAnh, Julian Storer, Aloneangel20, Anguel, Caleb Jasik, catinkayak, Cyril Tovena, GeiserX, gilad-ch, HypherionSA, Ivan Mercedes, John Maguire, lethusang, Melon, Stefan and Yuval Meshorer. Damon, ten pull requests in one release is amazing. Thank you!

Thank you also to the early testers who tried FluidUI while it was still in pieces and told us where it hurt. And thank you to the sponsors who give us the time to build things like this.

## Final words

FluidUI is the most ambitious thing we've ever built for Wails. Try it, build something, break it, and tell us what you think. Come and say hello on [Discord](https://discord.gg/JDdSxwjhGf), [GitHub Discussions](https://github.com/wailsapp/wails/discussions) or the [subreddit](https://www.reddit.com/r/wails/).

Enjoy!

&dash;&nbsp;Lea

PS: If you or your company find Wails useful, please consider [sponsoring the project](https://github.com/sponsors/leaanthony). Thanks!
