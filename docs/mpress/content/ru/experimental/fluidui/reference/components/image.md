---
title: "Изображение"
description: "Изображение отображает растровую графику или SVG из памяти либо загружает их в фоновом режиме из пути или URL-адреса data:image. По умолчанию можно загружать только файлы из рабочего каталога, а данные из сети не скачиваются; это поведение изменяется с помощью UI.SetImageLoader. SVG отрисовывается как векторное изображение при любом размере и после появления воспроизводит свои CSS-анимации, повторяя те, для которых задан повтор. Fit определяет, как изображение заполняет свой контейнер, а Radius скругляет углы."
slug: "experimental/fluidui/reference/components/image"
sourcePath: "experimental/fluidui/reference/components/image.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-dark.webp?theme=dark" alt="Градиентное изображение в синих, фиолетовых и бирюзовых тонах, дважды отрисованное со скруглёнными углами: один раз в виде широкого прямоугольника 16:9, а второй — в виде квадрата; оба изображения обрезаны для заполнения области, а рядом с ними находится SVG с фиолетовым кругом и белой галочкой внутри" width="722" height="244">
<img src="/assets/fluidui/reference/image-light.webp?theme=light" alt="Градиентное изображение в синих, фиолетовых и бирюзовых тонах, дважды отрисованное со скруглёнными углами: один раз в виде широкого прямоугольника 16:9, а второй — в виде квадрата; оба изображения обрезаны для заполнения области, а рядом с ними находится SVG с фиолетовым кругом и белой галочкой внутри" width="722" height="244">
</figure>

## Пример

Этот код отрисовал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой объект.

```go
func imageExample() fluidui.Element {
	// Any image.Image becomes a Bitmap. fluidui.LoadBitmap reads one from a file, and
	// ImageProps.Source loads one in the background by path or data:image URL.
	canvas := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for y := range 180 {
		for x := range 320 {
			canvas.Set(x, y, color.NRGBA{R: uint8(40 + x/3), G: uint8(90 + y/2), B: 200, A: 255})
		}
	}
	photo, _ := fluidui.NewBitmap(canvas)
	// An SVG draws as a vector, so it stays sharp at any size.
	tick, _ := fluidui.DecodeSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48">
		<circle cx="24" cy="24" r="22" fill="#6d4aff"/>
		<path d="M14 25l7 7 13-15" fill="none" stroke="#fff" stroke-width="4"/>
	</svg>`))
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(240)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(135)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: tick, Fit: fluidui.ImageContain}).
			WithWidth(fluidui.Px(72)).WithHeight(fluidui.Px(72)))
}
```

## API

### NewImage

```go
func NewImage(props ImageProps) Element
```

NewImage отображает изображение: растровое или SVG, которое отрисовывается как векторное и воспроизводит свои CSS-анимации. Передайте его через Image или укажите Source для загрузки в фоновом режиме, а размер задайте с помощью стиля flex; Fit определяет, как изображение заполняет этот контейнер.

### ImageProps

```go
type ImageProps struct {
	Image *Bitmap
	// Source names a picture to load, off the UI thread, as Widget.ImageSource does.
	// Image shows until it has loaded, and a placeholder if there is none.
	Source string
	Fit    ImageFit
	Radius float64
}
```

ImageProps определяет, что отображает изображение. SVG (см. DecodeSVG; его также можно задать через Source, оканчивающийся на .svg, или URL-адрес data:image/svg+xml) отрисовывается как векторное изображение при любом размере и с момента первого появления воспроизводит каждую CSS-анимацию указанное для неё число раз; если включено уменьшение движения, отображается конечное состояние анимаций. Значение currentColor в SVG соответствует цвету переднего плана темы.

### ImageFit

```go
type ImageFit string
```

ImageFit соответствует CSS-свойству object-fit при центрированном object-position.

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

### NewBitmap

```go
func NewBitmap(source image.Image) (*Bitmap, error)
```

### LoadBitmap

```go
func LoadBitmap(path string) (*Bitmap, error)
```

### DecodeBitmap

```go
func DecodeBitmap(reader io.Reader) (*Bitmap, error)
```

DecodeBitmap поддерживает PNG, JPEG, GIF (первый кадр) и SVG (см. DecodeSVG), а также форматы, зарегистрированные приложением с помощью image.RegisterFormat.

### DecodeSVG

```go
func DecodeSVG(data []byte) (*Bitmap, error)
```

DecodeSVG считывает SVG в растровое изображение, которое отрисовывается как вектор при любом размере и воспроизводит CSS-анимации при отображении в компоненте изображения. Его Size содержит ширину и высоту SVG либо его viewBox. Его Pixels содержит итоговое изображение в этом размере.

### Bitmap

```go
type Bitmap struct {
	// contains filtered or unexported fields
}
```

Bitmap — неизменяемая копия декодированных пикселей. Используйте её совместно в разных виджетах и средствах отрисовки; она не владеет нативными ресурсами и не требует вызова Close.

#### Методы

```go
func (b *Bitmap) Pixels() *image.RGBA
```

Pixels — декодированное изображение растровой графики для бэкенда отрисовки. Оно используется совместно и не должно изменяться.

```go
func (b *Bitmap) Size() (width, height int)
```


Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImage`, указав любое из приведённых выше имён.
