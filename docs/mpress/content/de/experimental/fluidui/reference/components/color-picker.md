---
title: "Farbauswahl"
description: "Eine Farbauswahl wählt eine Farbe über ein Quadrat für Sättigung und Helligkeit sowie einen Farbtonregler aus und bietet dazu ein Hexadezimalfeld und optional einen Alphakanal. NewColorPicker gibt einen Controller zurück, den Sie in ein Element umwandeln."
slug: "experimental/fluidui/reference/components/color-picker"
sourcePath: "experimental/fluidui/reference/components/color-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/color-picker-dark.webp?theme=dark" alt="Eine Farbauswahl mit einem violetten Sättigungsquadrat, einem Farbtonregler und einem Hexadezimalfeld mit dem Wert 7C3AED, oberhalb der Zeile Accent #7C3AED" width="403" height="408">
<img src="/assets/fluidui/reference/color-picker-light.webp?theme=light" alt="Eine Farbauswahl mit einem violetten Sättigungsquadrat, einem Farbtonregler und einem Hexadezimalfeld mit dem Wert 7C3AED, oberhalb der Zeile Accent #7C3AED" width="403" height="408">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func colorPickerExample() fluidui.Element {
	status := fluidui.NewText("Accent #7C3AED", fluidui.TextProps{})
	picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{
		Color: color.NRGBA{R: 0x7c, G: 0x3a, B: 0xed, A: 0xff},
		OnCommit: func(c color.NRGBA) {
			status.Widget.Text = fmt.Sprintf("Accent #%02X%02X%02X", c.R, c.G, c.B)
		},
	})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		picker.Element("accent"),
		status)
}
```

## API

### NewColorPicker

```go
func NewColorPicker(options ColorPickerOptions) *ColorPicker
```

NewColorPicker ist eine Auswahl für Farbton, Sättigung und Helligkeitswert mit einem Hexadezimalfeld, deren Ausgangsfarbe options.Color ist. Fügen Sie sie mit Element oder bei AddTree mit Widgets in einen Baum ein und lesen oder setzen Sie ihre Farbe mit Color und SetColor.

### ColorPickerOptions

```go
type ColorPickerOptions struct {
	Color              color.NRGBA
	Alpha, Compact     bool
	OnChange, OnCommit func(color.NRGBA)
}
```

ColorPickerOptions konfiguriert eine GPU-gerenderte HSV-Farbauswahl. Alpha aktiviert einen Deckkraftverlauf und achtstellige Hexadezimalwerte. Compact zeigt ein Farbfeld mit Hexadezimalfeld an, das die Farbauswahl in einem Popover öffnet. OnChange meldet Änderungen in Echtzeit; OnCommit meldet eine abgeschlossene Zeigergeste, einen Tastaturschritt oder eine gültige Änderung im Hexadezimalfeld. Wird die Zeigereingabe abgebrochen, wird die Ausgangsfarbe der Geste wiederhergestellt, ohne die Änderung zu übernehmen.

### ColorPicker

```go
type ColorPicker struct {
	// contains filtered or unexported fields
}
```

ColorPicker ist der vom Renderer unabhängige Zustand einer einzelnen eingebundenen Farbauswahl. Widgets bindet ihn an genau einen UI-Baum. Alle Methoden und Callbacks verwenden die Goroutine dieser UI.

#### Methoden

```go
func (p *ColorPicker) BindValue(r Ref[string]) (unbind func(), err error)
```

BindValue verbindet die Farbauswahl bidirektional als Hexadezimalfarbe mit r, so wie Element.BindValue dies bei einem Steuerelement tut. Eine Farbauswahl ist kein Element: Sie greift über Widgets auf den Baum zu. Rufen Sie diese Methode daher im UI-Thread auf, sobald die Widgets registriert sind. Ein leerer Wert lässt die Farbe unverändert.

```go
func (p *ColorPicker) Color() color.NRGBA
```

```go
func (p *ColorPicker) Element(id string) Element
```

Element stellt die Farbauswahl als Element bereit, das wie jedes andere in einen Baum eingefügt werden kann; id dient dabei als seine ID. Die Farbauswahl wird an die UI gebunden, der der Baum hinzugefügt wird. Wie Widgets ist es jeweils nur für einen eingebundenen Baum vorgesehen.

```go
func (p *ColorPicker) Open()
```

Open zeigt das Popover einer Compact-Farbauswahl unter ihrem Farbfeld an oder schließt es.

```go
func (p *ColorPicker) SetColor(value color.NRGBA)
```

SetColor aktualisiert die Farbauswahl, ohne Callbacks aufzurufen. Unbunte Farben behalten den zuletzt verwendeten Farbton bei, sodass das Ziehen durch Weiß oder Schwarz ihn nicht zurücksetzt.

```go
func (p *ColorPicker) Widgets(app *UI, id, parent string) []*Widget
```

Widgets gibt Definitionen in der Reihenfolge Eltern- vor Kindelement für AddTree oder Replace zurück. Das erste Widget ist ein Flex-Container, dessen Position und Breite vom Aufrufer geändert werden können. Binden Sie jede ColorPicker-Instanz jeweils nur an einen eingebundenen Baum.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewColorPicker` mit einem beliebigen der oben genannten Namen aus.
