---
title: "Schaltfläche"
description: "Eine Schaltfläche führt eine Aktion aus, wenn sie mit dem Zeiger, der Eingabetaste oder der Leertaste betätigt wird. Sie ist in sechs Varianten verfügbar, kann Symbole enthalten und kann ausschließlich aus einem Symbol bestehen."
slug: "experimental/fluidui/reference/components/button"
sourcePath: "experimental/fluidui/reference/components/button.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/button-dark.webp?theme=dark" alt="Sieben Schaltflächen: Standard, Sekundär, Kontur, Transparent, Destruktiv, ein als farbiger Text dargestellter Link und eine abgeblendete deaktivierte Schaltfläche; darunter eine Reihe von Schaltflächen mit Symbolen und eine Zeile, die angibt, wie oft eine davon betätigt wurde" width="772" height="270">
<img src="/assets/fluidui/reference/button-light.webp?theme=light" alt="Sieben Schaltflächen: Standard, Sekundär, Kontur, Transparent, Destruktiv, ein als farbiger Text dargestellter Link und eine abgeblendete deaktivierte Schaltfläche; darunter eine Reihe von Schaltflächen mit Symbolen und eine Zeile, die angibt, wie oft eine davon betätigt wurde" width="772" height="270">
</figure>

## Beispiel

Dies ist der Code, mit dem die obige Abbildung erstellt wurde. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func buttonExample() fluidui.Element {
	presses := 0
	status := fluidui.NewText("Press any button", fluidui.TextProps{})
	press := func() {
		presses++
		status.Widget.Text = fmt.Sprintf("Pressed %d times", presses)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Default", fluidui.ButtonProps{OnClick: press}),
			fluidui.NewButton("Secondary", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: press}),
			fluidui.NewButton("Outline", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: press}),
			fluidui.NewButton("Ghost", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: press}),
			fluidui.NewButton("Destructive", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: press}),
			fluidui.NewButton("Link", fluidui.ButtonProps{Variant: fluidui.Link, OnClick: press}),
			fluidui.NewButton("Disabled", fluidui.ButtonProps{Disabled: true})),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Download", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Download}, OnClick: press}),
			fluidui.NewButton("Next", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Trailing: lucide.ChevronRight}, OnClick: press}),
			// An icon-only button keeps its text as its tooltip and accessible name.
			fluidui.NewButton("Add", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true, OnClick: press})),
		status)
}
```

## API

### NewButton

```go
func NewButton(text string, props ButtonProps) Element
```

NewButton ist eine mit text beschriftete Schaltfläche, die props.OnClick ausführt, wenn sie mit dem Zeiger, der Eingabetaste oder der Leertaste betätigt wird. Bei IconOnly dient text als Tooltip und als vom Screenreader vorgelesener Name.

### ButtonProps

```go
type ButtonProps struct {
	Variant  Variant
	Disabled bool
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square button. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly             bool
	Trigger, CloseTarget string
	OnClick              func()
}
```

ButtonProps konfiguriert eine Aktion. Trigger öffnet ein Overlay oder schaltet ein ein- und ausklappbares Element um; CloseTarget schließt ein Overlay. OnClick wird nach der Aktivierung ausgeführt.

### Variant

```go
type Variant string
```

Variant legt das Erscheinungsbild eines Steuerelements fest. Der Nullwert entspricht Default.

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlots stellt Lucide-Symbole vor und nach dem Text einer Komponente zusammen. Dies ist die bevorzugte Methode, ein Symbol in eine Komponente einzufügen: Die Symbole sind typisierte lucide.Icon-Werte, die beim Kompilieren des Codes geprüft werden. Element.Icon(name) bewirkt anhand eines Namens als Zeichenfolge dasselbe, und NewIcon erstellt ein eigenständiges Symbol. Die Komponente bestimmt Größe, Abstände, Zustandsfarben und Deckkraft im deaktivierten Zustand. Legen Sie für ein Steuerelement, das nur sein Symbol anzeigt, IconOnly in ButtonProps oder ToggleProps fest. Options überschreibt die Farbe oder Strichstärke der Symbole, nicht das Erscheinungsbild der Beschriftung. Typisierte Symbole erfordern ebenso wie Renderer.DrawIcon das GPU-IconBackend.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButton` mit einem beliebigen der oben genannten Namen aus.
