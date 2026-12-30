---
title: "Сравнение изображений"
description: "Компонент сравнения накладывает друг на друга два изображения одинакового размера. Пользователь перетаскивает разделитель, чтобы открыть одно или другое изображение. Компонент подходит для снимков «до» и «после», а разделителем также можно управлять клавишами со стрелками."
slug: "experimental/fluidui/reference/components/image-comparison"
sourcePath: "experimental/fluidui/reference/components/image-comparison.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-comparison-dark.webp?theme=dark" alt="Дважды изображённый пейзаж: слева от вертикального разделителя — в холодных тонах, справа — в тёплых; по углам расположены подписи Original и Graded, а на разделителе — круглый маркер" width="828" height="364">
<img src="/assets/fluidui/reference/image-comparison-light.webp?theme=light" alt="Дважды изображённый пейзаж: слева от вертикального разделителя — в холодных тонах, справа — в тёплых; по углам расположены подписи Original и Graded, а на разделителе — круглый маркер" width="828" height="364">
</figure>

## Пример

Этот код создаёт показанное выше изображение. Он возвращает `Element`, который можно поместить
в любое место дерева окна, где принимается такой объект.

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

NewImageComparison объединяет два выровненных представления растровых изображений за одним разделителем, управляемым ползунком. Оба изображения обрезаются по одному и тому же целевому прямоугольнику, поэтому сохраняют взаимное выравнивание, даже если компонент или изображения имеют разные соотношения сторон. Если одна из сторон отсутствует, загружается или не загрузилась из-за ошибки, доступное изображение показывается целиком, а разделитель отключается. Используйте Into, чтобы получить доступ к соответствующему \*ImageComparison.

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

ImageComparisonProps настраивает сохраняемый компонент сравнения изображений «до» и «после». Before и After отрисовываются с одинаковой геометрией и выбранным значением ImageFit.

Position — процент области сравнения, занимаемый изображением Before; значение ограничивается диапазоном \[0, 100]. При нулевом значении компонент начинает с 0 (показывается только изображение After); для равного разделения используйте 50. Значение можно изменить указателем, клавишами со стрелками, клавишами Home и End, возвращённым контроллером или командами увеличения и уменьшения специальных возможностей. По умолчанию Step равен 1 процентному пункту.

По умолчанию Fit имеет значение ImageCover, а Height — 220 логических пикселей. Label задаёт доступное имя группы и служит префиксом имени разделителя. Разделитель представляет собой настоящий ползунок, поэтому его узел специальных возможностей предоставляет диапазон 0..100 и форматированное значение, например «40% Before / 60% After».

OnChange выполняется в UI-горути́не при каждом изменении Position.

### ImageComparisonImage

```go
type ImageComparisonImage struct {
	Bitmap  *Bitmap
	Label   string
	Loading bool
	Error   string
}
```

ImageComparisonImage представляет одну сторону сравнения изображений. Bitmap — принадлежащий приложению неизменяемый ресурс. Label задаёт имя стороны; по умолчанию это «Before» или «After» в зависимости от её положения.

Loading и Error описывают управляемое приложением состояние загрузки. Loading имеет приоритет над Bitmap, а непустое значение Error — над ними обоими. Если одна из сторон не готова, доступное изображение показывается целиком, а разделитель отключается, чтобы изображение не сравнивалось с заполнителем.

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

### ImageComparison

```go
type ImageComparison struct {
	// contains filtered or unexported fields
}
```

ImageComparison — сохраняемый компонент сравнения изображений, который может получать фокус. Element монтирует его. Изменяйте компонент с помощью его методов в UI-горути́не.

Указатель: нажмите или перетащите указатель в любом месте изображения, чтобы переместить разделитель. Захват сохраняется, когда указатель покидает компонент, и прекращается при отпускании, отмене, потере фокуса или удалении компонента. Клавиатура: установите фокус на разделитель и используйте Left/Down, Right/Up, Home или End. Вспомогательные технологии получают тот же диапазон и те же действия увеличения и уменьшения, что и для стандартного ползунка.

Геометрия вычисляется из текущих границ при каждой отрисовке и каждом событии ввода, поэтому положение разделителя при изменении размера обновляется без кэшированных координат. Созданный идентификатор ползунка имеет вид «\<id>::divider»; подписи сторон отрисовываются, а не создаются как отдельные виджеты.

#### Методы

```go
func (c *ImageComparison) Position() float64
```

Position возвращает текущую долю Before в процентах в диапазоне \[0, 100].

```go
func (c *ImageComparison) Root() *Widget
```

Root возвращает сохраняемую группу сравнения.

```go
func (c *ImageComparison) SetImages(before, after ImageComparisonImage)
```

SetImages заменяет оба источника и их состояния загрузки или ошибки. Когда оба источника готовы, разделитель снова включается. Если передать источник с nil-значением bitmap либо с установленным Loading или Error, компонент сравнения останется в состоянии недоступности.

```go
func (c *ImageComparison) SetPosition(position float64) bool
```

SetPosition перемещает разделитель, привязывая позицию к Step и ограничивая её диапазоном \[0, 100]. Метод сообщает, изменилась ли позиция, и вызывает OnChange в UI-горути́не.

Чтобы ознакомиться с этим API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImageComparison`, указав любое из приведённых выше имён.
