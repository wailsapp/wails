---
title: "Eintrag"
description: "Ein Eintrag ist eine Zeile einer Liste: ein Symbol, ein Titel und eine Beschreibung. Verwenden Sie ihn für Einstellungen, Suchergebnisse und alle Listen, in denen jeder Eintrag etwas benennt."
slug: "experimental/fluidui/reference/components/item"
sourcePath: "experimental/fluidui/reference/components/item.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/item-dark.webp?theme=dark" alt="Zwei Listenzeilen: „Dokumentation“ mit Symbol und Umrandung sowie „Versionshinweise“ ohne Symbol und ohne Umrandung" width="644" height="263">
<img src="/assets/fluidui/reference/item-light.webp?theme=light" alt="Zwei Listenzeilen: „Dokumentation“ mit Symbol und Umrandung sowie „Versionshinweise“ ohne Symbol und ohne Umrandung" width="644" height="263">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func itemExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(420)},
		fluidui.NewItem("Documentation", fluidui.ItemProps{Description: "Guides and the API reference.", Icon: "info", Variant: fluidui.Outline}),
		fluidui.NewItem("Release notes", fluidui.ItemProps{Description: "What changed in version 3.2."}))
}
```

## API

### NewItem

```go
func NewItem(title string, props ItemProps) Element
```

### ItemProps

```go
type ItemProps struct {
	Description, Icon string
	Variant           Variant
}
```

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewItem` mit einem beliebigen der oben genannten Namen aus.
