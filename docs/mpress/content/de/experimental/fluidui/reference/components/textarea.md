---
title: "Textbereich"
description: "Ein Textbereich ist ein mehrzeiliges Textfeld. Wenn der Text nicht mehr hineinpasst, wird der Inhalt scrollbar. Der Textbereich kann außerdem so konfiguriert werden, dass Benutzer seine Größe durch Ziehen an einer Ecke ändern können."
slug: "experimental/fluidui/reference/components/textarea"
sourcePath: "experimental/fluidui/reference/components/textarea.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/textarea-dark.webp?theme=dark" alt="Ein mit „Nachricht“ beschrifteter Textbereich mit Platzhaltertext und einer Ecke zum Ändern der Größe sowie darunter eine Zeile mit der Angabe „0 Zeichen“" width="588" height="274">
<img src="/assets/fluidui/reference/textarea-light.webp?theme=light" alt="Ein mit „Nachricht“ beschrifteter Textbereich mit Platzhaltertext und einer Ecke zum Ändern der Größe sowie darunter eine Zeile mit der Angabe „0 Zeichen“" width="588" height="274">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func textareaExample() fluidui.Element {
	count := fluidui.NewText("0 characters", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(380)},
		fluidui.NewLabel("Message").For("message"),
		fluidui.NewTextarea(fluidui.TextareaProps{
			Placeholder: "Tell us what you think",
			Resizable:   true,
			OnChange: func(text string) {
				count.Widget.Text = fmt.Sprintf("%d characters", len([]rune(text)))
			},
		}).ID("message").WithHeight(fluidui.Px(110)),
		count)
}
```

## API

### NewTextarea

```go
func NewTextarea(props TextareaProps) Element
```

### TextareaProps

```go
type TextareaProps = InputProps
```

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextarea` mit einem beliebigen der obigen Namen aus.
