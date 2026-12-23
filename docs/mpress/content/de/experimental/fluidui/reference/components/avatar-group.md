---
title: "Avatargruppe"
description: "Eine Avatargruppe zeigt mehrere Personen gleichzeitig, entweder überlappend gestapelt oder nebeneinander. Wenn die Gruppe mehr Mitglieder als Max enthält, zeigt sie Max Kreise an; der letzte enthält „+N“ für die übrigen Mitglieder."
slug: "experimental/fluidui/reference/components/avatar-group"
sourcePath: "experimental/fluidui/reference/components/avatar-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-group-dark.webp?theme=dark" alt="Ein überlappender Stapel aus vier Kreisen, drei mit Initialen und ein vierter mit der Aufschrift +3, über einer Reihe aus drei separaten größeren Avataren" width="237" height="190">
<img src="/assets/fluidui/reference/avatar-group-light.webp?theme=light" alt="Ein überlappender Stapel aus vier Kreisen, drei mit Initialen und ein vierter mit der Aufschrift +3, über einer Reihe aus drei separaten größeren Avataren" width="237" height="190">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func avatarGroupExample() fluidui.Element {
	people := []fluidui.AvatarMember{
		{Name: "Maya Kim", Fallback: "MK"}, {Name: "Alex Lee", Fallback: "AL"},
		{Name: "Jon Reyes", Fallback: "JR"}, {Name: "Sam Ortiz", Fallback: "SO"},
		{Name: "Priya Nair", Fallback: "PN"}, {Name: "Tom Berg", Fallback: "TB"},
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		// Max counts the overflow circle, so six people with Max 4 show three and "+3".
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Design team", Max: 4, Size: 40}, people...),
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Reviewers", Layout: fluidui.AvatarGroupRow, Size: 40}, people[:3]...))
}
```

## API

### NewAvatarGroup

```go
func NewAvatarGroup(props AvatarGroupProps, members ...AvatarMember) Element
```

NewAvatarGroup ordnet beibehaltene NewAvatar-Widgets in einer flexiblen Zeile an und fügt eine fokussierbare Überlaufschaltfläche hinzu, wenn die Anzahl der Mitglieder Max überschreitet. Die Gruppe stellt einen beschrifteten Gruppenknoten bereit, jeder dargestellte Avatar den Namen seines Mitglieds. Die Überlaufschaltfläche kann per Tastatur bedient werden; ihre barrierefreie Beschriftung und ihr Tooltip führen die ausgeblendeten Mitglieder und deren Anzahl auf.

Generierte untergeordnete IDs lauten „\<id>::avatar:\<index>“ und „\<id>::overflow“.

### AvatarGroupProps

```go
type AvatarGroupProps struct {
	Label      string
	Size       float64
	Max        int
	Layout     AvatarGroupLayout
	Overlap    float64
	Gap        float64
	Align      FlexAlign
	Ring       *color.NRGBA
	OnOverflow func()
}
```

AvatarGroupProps konfiguriert eine horizontale Avatargruppe. Size ist standardmäßig auf 32 logische Pixel festgelegt und wird auf \[16, 96] begrenzt. Der Standardwert von Align ist AlignCenter.

Im Modus AvatarGroupStack gibt Overlap den Anteil des Durchmessers eines Mitglieds an, der vom nächsten Mitglied verdeckt wird. Bei null wird 0.25 verwendet (acht Pixel bei der Standardgröße), und das Ergebnis wird auf \[0, 0.9] begrenzt. AvatarGroupRow verwendet stattdessen Gap mit einem Standardwert von vier Pixeln.

Max ist die Höchstzahl der dargestellten Kreise einschließlich der Überlaufanzeige. Bei null werden alle Mitglieder dargestellt. Beispielsweise werden bei acht Mitgliedern und Max 4 drei Avatare und eine „+5“-Anzeige dargestellt.

Label wird dem barrierefreien Namen der Gruppe vorangestellt; die Anzahl der Mitglieder wird automatisch angefügt. Ring legt die Farbe der Trennfläche hinter überlappenden Mitgliedern fest; nil übernimmt den Hintergrund des aktiven Themes.

### AvatarMember

```go
type AvatarMember struct {
	Name     string
	Fallback string
	Image    *Bitmap
	Fit      ImageFit
}
```

AvatarMember repräsentiert eine Person in einer AvatarGroup. Name wird für die barrierefreie Semantik und den Tooltip der Überlaufanzeige verwendet; ist Name leer, wird Fallback verwendet. Image und Fit werden an NewAvatar weitergegeben.

### AvatarGroupLayout

```go
type AvatarGroupLayout uint8
```

AvatarGroupLayout legt fest, wie die Mitglieder angeordnet werden.

```go
const (
	// AvatarGroupStack overlaps members from left to right. This is the default.
	AvatarGroupStack AvatarGroupLayout = iota
	// AvatarGroupRow places members side by side with AvatarGroupProps.Gap.
	AvatarGroupRow
)
```

Um diese API in einem Terminal zu lesen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatarGroup` mit einem beliebigen der oben genannten Namen aus.
