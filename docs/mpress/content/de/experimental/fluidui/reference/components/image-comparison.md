---
title: "Bildvergleich"
description: "Ein Bildvergleich legt zwei gleich große Bilder übereinander. Der Benutzer zieht eine Trennlinie, um das eine oder das andere sichtbar zu machen. Er eignet sich für Vorher-Nachher-Bilder; die Trennlinie lässt sich auch mit den Pfeiltasten bedienen."
slug: "experimental/fluidui/reference/components/image-comparison"
sourcePath: "experimental/fluidui/reference/components/image-comparison.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-comparison-dark.webp?theme=dark" alt="Eine zweimal dargestellte Landschaft, links von einer vertikalen Trennlinie in kühlen und rechts davon in warmen Farben, mit den Beschriftungen „Original“ und „Bearbeitet“ in den Ecken sowie einem runden Griff auf der Trennlinie" width="828" height="364">
<img src="/assets/fluidui/reference/image-comparison-light.webp?theme=light" alt="Eine zweimal dargestellte Landschaft, links von einer vertikalen Trennlinie in kühlen und rechts davon in warmen Farben, mit den Beschriftungen „Original“ und „Bearbeitet“ in den Ecken sowie einem runden Griff auf der Trennlinie" width="828" height="364">
</figure>

## Beispiel

Dieser Code hat das obige Bild erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// sampleScene draws a sky, a sun and a hill, in cool or warm colours.
func sampleScene(warm bool) *fluidui.Bitmap {
	sky, sun, hill := color.NRGBA{R: 0x7f, G: 0x9c, B: 0xb8, A: 255}, color.NRGBA{R: 0xf6, G: 0xd8, B: 0xa8, A: 255}, color.NRGBA{R: 0x32, G: 0x4b, B: 0x64, A: 255}
	if warm {
		sky, sun, hill = color.NRGBA{R: 0xe1, G: 0x9a, B: 0x68, A: 255}, color.NRGBA{R: 0xff, G: 0xe4, B: 0xaa, A: 255}, color.NRGBA{R: 0x7c, G: 0x45, B: 0x40, A: 255}
	}
	img := image.NewNRGBA(image.Rect(0, 0, 320, 180))
	draw.Draw(img, img.Bounds(), image.NewUniform(sky), image.Point{}, draw.Src)
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			dx, dy := x-238, y-48
			switch {
			case dx*dx+dy*dy < 23*23:
				img.SetNRGBA(x, y, sun)
			case y > 120+abs(x-96)/3:
				img.SetNRGBA(x, y, hill)
			}
		}
	}
	bitmap, err := fluidui.NewBitmap(img)
	if err != nil {
		panic(fmt.Sprint("sample scene: ", err))
	}
	return bitmap
}

func imageComparisonExample() fluidui.Element {
	// In an app, load photos with fluidui.LoadBitmap; here two drawings stand in for them.
	original, graded := sampleScene(false), sampleScene(true)
	return fluidui.NewImageComparison(fluidui.ImageComparisonProps{
		Label:    "Colour grade",
		Before:   fluidui.ImageComparisonImage{Bitmap: original, Label: "Original"},
		After:    fluidui.ImageComparisonImage{Bitmap: graded, Label: "Graded"},
		Position: 45,
		Height:   220,
	})
}
```

## API

### NewImageComparison

```go
func NewImageComparison(props ImageComparisonProps) Element
```

NewImageComparison kombiniert zwei ausgerichtete Bitmap-Ansichten hinter einer durch einen Schieberegler gesteuerten Trennlinie. Beide Bilder werden auf dasselbe Zielrechteck zugeschnitten und bleiben daher deckungsgleich, wenn die Komponente oder ihre Bilder unterschiedliche Seitenverhältnisse haben. Fehlt eine Seite, wird sie noch geladen oder konnte sie nicht geladen werden, wird das verfügbare Bild vollständig angezeigt und die Trennlinie deaktiviert. Verwenden Sie Into, um auf das zugehörige \*ImageComparison zuzugreifen.

### ImageComparisonProps

```go
type ImageComparisonProps struct {
	Label    string
	Before   ImageComparisonImage
	After    ImageComparisonImage
	Position float64
	Step     float64
	Fit      ImageFit
	Height   float64
	OnChange func(float64)
}
```

ImageComparisonProps konfiguriert einen persistenten Vorher-Nachher-Bildvergleich. Before und After werden mit identischer Geometrie und dem ausgewählten ImageFit dargestellt.

Position ist der von Before angezeigte prozentuale Anteil des Vergleichs und wird auf \[0, 100] begrenzt. Der Nullwert beginnt bei 0 (nur das After-Bild wird angezeigt); verwenden Sie 50 für eine gleichmäßige Aufteilung. Der Wert lässt sich mit dem Zeiger, den Pfeiltasten, Home, End, dem zurückgegebenen Controller oder den Barrierefreiheitsaktionen zum Erhöhen und Verringern ändern. Step ist standardmäßig ein Prozentpunkt von 1.

Fit ist standardmäßig ImageCover. Height beträgt standardmäßig 220 logische Pixel. Label ist der barrierefreie Name der Gruppe und wird dem Namen der Trennlinie vorangestellt. Die Trennlinie ist ein echter Schieberegler. Ihr Barrierefreiheitsknoten stellt daher den Bereich 0..100 und einen formatierten Wert wie „40 % Vorher / 60 % Nachher“ bereit.

OnChange wird auf der UI-Goroutine ausgeführt, sobald sich Position ändert.

### ImageComparisonImage

```go
type ImageComparisonImage struct {
	Bitmap  *Bitmap
	Label   string
	Loading bool
	Error   string
}
```

ImageComparisonImage ist eine Seite eines Bildvergleichs. Bitmap ist ein unveränderliches Asset im Besitz der Anwendung. Label benennt die Seite und lautet je nach Position standardmäßig „Vorher“ oder „Nachher“.

Loading und Error beschreiben den Ladezustand, den die Anwendung verwaltet. Loading hat Vorrang vor Bitmap; ein nicht leerer Error hat Vorrang vor beiden. Ist eine Seite nicht bereit, wird das verfügbare Bild vollständig angezeigt und die Trennlinie deaktiviert, statt ein Bild mit einem Platzhalter zu vergleichen.

### ImageFit

```go
type ImageFit string
```

ImageFit entspricht CSS object-fit mit zentrierter object-position.

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

### ImageComparison

```go
type ImageComparison struct {
	// contains filtered or unexported fields
}
```

ImageComparison ist ein persistenter, fokussierbarer Bildvergleich. Element bindet ihn ein. Ändern Sie ihn über seine Methoden auf der UI-Goroutine.

Zeiger: Drücken oder ziehen Sie an einer beliebigen Stelle im Bild, um die Trennlinie zu verschieben. Die Zeigererfassung bleibt bestehen, wenn der Zeiger die Komponente verlässt, und endet beim Loslassen, Abbrechen, Fokusverlust oder Entfernen. Tastatur: Fokussieren Sie die Trennlinie und verwenden Sie Links/Abwärts, Rechts/Aufwärts, Home oder End. Assistive Technologien erhalten dieselben Bereichsangaben und Aktionen zum Erhöhen und Verringern wie bei einem nativen Schieberegler.

Die Geometrie wird bei jedem Zeichen- und Eingabeereignis aus den aktuellen Begrenzungen abgeleitet. Dadurch folgt die Aufteilung Größenänderungen ohne zwischengespeicherte Koordinaten. Die generierte Schieberegler-ID lautet „\<id>::divider“; die Seitenbeschriftungen werden gezeichnet und sind keine separaten Widgets.

#### Methoden

```go
func (c *ImageComparison) Position() float64
```

Position gibt den aktuellen prozentualen Before-Anteil im Bereich \[0, 100] zurück.

```go
func (c *ImageComparison) Root() *Widget
```

Root gibt die persistente Vergleichsgruppe zurück.

```go
func (c *ImageComparison) SetImages(before, after ImageComparisonImage)
```

SetImages ersetzt beide Quellen sowie deren Lade- oder Fehlerzustand. Sobald beide Bilder bereit sind, wird die Trennlinie wieder aktiviert. Wird eine Quelle mit einer nil-Bitmap oder gesetztem Loading beziehungsweise Error übergeben, bleibt der Vergleich in seiner Darstellung für nicht verfügbare Bilder.

```go
func (c *ImageComparison) SetPosition(position float64) bool
```

SetPosition verschiebt die Trennlinie, richtet sie am Step-Raster aus und begrenzt sie auf \[0, 100]. Die Methode meldet, ob sich die Position geändert hat, und ruft OnChange auf der UI-Goroutine auf.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImageComparison` mit einem beliebigen der obigen Namen aus.
