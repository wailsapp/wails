---
title: "Группа аватаров"
description: "Группа аватаров отображает несколько человек одновременно: аватары либо частично перекрывают друг друга в стопке, либо располагаются рядом. Если количество участников превышает Max, отображается Max кругов, последний из которых содержит +N, обозначающее остальных участников."
slug: "experimental/fluidui/reference/components/avatar-group"
sourcePath: "experimental/fluidui/reference/components/avatar-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-group-dark.webp?theme=dark" alt="Стопка из четырёх перекрывающихся кругов: в трёх указаны инициалы, а в четвёртом — +3; ниже расположен ряд из трёх отдельных аватаров большего размера" width="237" height="190">
<img src="/assets/fluidui/reference/avatar-group-light.webp?theme=light" alt="Стопка из четырёх перекрывающихся кругов: в трёх указаны инициалы, а в четвёртом — +3; ниже расположен ряд из трёх отдельных аватаров большего размера" width="237" height="190">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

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

NewAvatarGroup компонует сохраняемые виджеты NewAvatar в гибкую строку и добавляет доступную для фокусировки кнопку переполнения, если количество участников превышает Max. Группа предоставляет узел группы с меткой, каждый отображаемый аватар — имя соответствующего участника, а кнопка переполнения доступна с клавиатуры; её метка специальных возможностей и всплывающая подсказка содержат список скрытых участников и их количество.

Дочерним элементам назначаются идентификаторы вида «\<id>::avatar:\<index>» и «\<id>::overflow».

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

AvatarGroupProps настраивает горизонтальную группу аватаров. По умолчанию Size равен 32 логическим пикселям и ограничивается диапазоном \[16, 96]. По умолчанию Align имеет значение AlignCenter.

В режиме AvatarGroupStack параметр Overlap задаёт долю диаметра участника, скрытую следующим участником; при нулевом значении используется 0.25 (восемь пикселей при размере по умолчанию), а результат ограничивается диапазоном \[0, 0.9]. В AvatarGroupRow вместо него используется Gap, по умолчанию равный четырём пикселям.

Max задаёт максимальное количество отображаемых кругов, включая индикатор переполнения. При нулевом значении отображаются все участники. Например, для восьми участников и Max, равного 4, отображаются три аватара и индикатор «+5».

Label задаёт префикс доступного имени группы; количество участников добавляется автоматически. Ring задаёт цвет разделителя за перекрывающимися участниками; при значении nil используется фон активной темы.

### AvatarMember

```go
type AvatarMember struct {
	Name     string
	Fallback string
	Image    *Bitmap
	Fit      ImageFit
}
```

AvatarMember представляет одного человека в AvatarGroup. Name используется в семантике специальных возможностей и всплывающей подсказке индикатора переполнения; если Name пуст, используется Fallback. Image и Fit передаются в NewAvatar.

### AvatarGroupLayout

```go
type AvatarGroupLayout uint8
```

AvatarGroupLayout определяет способ расположения участников.

```go
const (
	// AvatarGroupStack overlaps members from left to right. This is the default.
	AvatarGroupStack AvatarGroupLayout = iota
	// AvatarGroupRow places members side by side with AvatarGroupProps.Gap.
	AvatarGroupRow
)
```

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatarGroup`, указав любое из приведённых выше имён.
