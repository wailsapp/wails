---
title: "Tooltip"
description: "Ein Tooltip ist ein kurzer Hinweis, der neben einem Steuerelement erscheint, wenn der Mauszeiger darauf ruht oder es den Tastaturfokus erhält. Mit WithTooltip kann jedes Element einen Tooltip erhalten; WithTooltipOptions legt dessen Seite, Ausrichtung und Breite fest."
slug: "experimental/fluidui/reference/components/tooltip"
sourcePath: "experimental/fluidui/reference/components/tooltip.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tooltip-dark.webp?theme=dark" alt="Eine Schaltfläche „Speichern“ mit einem kleinen Hinweis darunter, der an ihrer linken Kante ausgerichtet ist und „Dokument speichern (Strg+S)“ lautet, neben einer Schaltfläche „Teilen“" width="313" height="151">
<img src="/assets/fluidui/reference/tooltip-light.webp?theme=light" alt="Eine Schaltfläche „Speichern“ mit einem kleinen Hinweis darunter, der an ihrer linken Kante ausgerichtet ist und „Dokument speichern (Strg+S)“ lautet, neben einer Schaltfläche „Teilen“" width="313" height="151">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func tooltipExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		// Any element can have a tooltip. It shows on hover, and at once on keyboard focus.
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline}).ID("save").
			WithTooltip("Save the document (Ctrl+S)").
			WithTooltipOptions(fluidui.TooltipOptions{Side: fluidui.HoverBottom, Align: fluidui.HoverStart}),
		fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Outline}).
			WithTooltip("Anyone with the link can view").
			WithTooltipOptions(fluidui.TooltipOptions{MaxWidth: 160}))
}
```

## API

### Element.WithTooltip

```go
func (e Element) WithTooltip(text string) Element
```

WithTooltip fügt dem Stamm-Widget des Elements einen Tooltip hinzu.

### Element.WithTooltipOptions

```go
func (e Element) WithTooltipOptions(options TooltipOptions) Element
```

WithTooltipOptions konfiguriert die Platzierung, Verzögerung und das Hover-Verhalten von WithTooltip.

### TooltipOptions

```go
type TooltipOptions struct {
	Side              TooltipSide
	Align             TooltipAlign
	SideOffset        float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
	// MaxWidth limits the content's border-box width in logical pixels. Zero
	// preserves the natural width. A positive limit also fits the viewport.
	MaxWidth float64
	// OpenDelay overrides UI.TooltipTiming.OpenDelay; nil inherits it.
	OpenDelay *time.Duration
	// DisableHoverableContent closes the tooltip when the pointer leaves its trigger.
	DisableHoverableContent bool
}
```

TooltipOptions steuert einen angefügten Tooltip. Die Standardwerte entsprechen Australis: oben, zentriert, kein seitlicher Versatz und aktivierte Kollisionsbehandlung mit dem Viewport. Der gemessene 10px große Pfeil wird zu SideOffset addiert. Start und Ende richten sich nach der Textrichtung des auslösenden Elements. Explizit positive Werte für Breite und Höhe von TooltipBounds behalten die manuelle Platzierung bei.

### TooltipTiming

```go
type TooltipTiming struct {
	OpenDelay time.Duration
	SkipDelay time.Duration
}
```

TooltipTiming konfiguriert alle angefügten Tooltips in einer Benutzeroberfläche. OpenDelay ist standardmäßig null (Australis). NewUI verwendet eine SkipDelay von 300ms: Nachdem sich ein Tooltip geschlossen hat, wird ein anderer Tooltip sofort geöffnet, wenn der Mauszeiger innerhalb dieses Zeitraums über dessen auslösendes Element bewegt wird. Null deaktiviert dieses Überspringen. Bei Tastaturfokus wird der Tooltip immer sofort geöffnet. Negative Zeitspannen werden wie null behandelt.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.WithTooltip` mit einem beliebigen der oben genannten Namen aus.
