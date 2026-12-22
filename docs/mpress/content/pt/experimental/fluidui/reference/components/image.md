---
title: "Imagem"
description: "Uma imagem exibe um bitmap ou um SVG, armazenado na memória ou carregado em segundo plano a partir de um caminho ou de uma URL data:image. Por padrão, somente arquivos no diretório de trabalho podem ser carregados e nada é baixado; UI.SetImageLoader altera esse comportamento. Um SVG é renderizado como vetor em qualquer tamanho e, quando exibido, reproduz suas animações CSS, repetindo as configuradas para se repetir. Fit define como a imagem preenche sua caixa, e Radius arredonda os cantos."
slug: "experimental/fluidui/reference/components/image"
sourcePath: "experimental/fluidui/reference/components/image.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-dark.webp?theme=dark" alt="Uma imagem com gradiente azul, roxo e verde-azulado, desenhada duas vezes com cantos arredondados: uma como um retângulo largo de 16:9 e outra como um quadrado, ambas recortadas para preencher; ao lado delas, um SVG de um círculo roxo com uma marca de seleção branca" width="722" height="244">
<img src="/assets/fluidui/reference/image-light.webp?theme=light" alt="Uma imagem com gradiente azul, roxo e verde-azulado, desenhada duas vezes com cantos arredondados: uma como um retângulo largo de 16:9 e outra como um quadrado, ambas recortadas para preencher; ao lado delas, um SVG de um círculo roxo com uma marca de seleção branca" width="722" height="244">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse tipo.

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

NewImage exibe uma imagem: um bitmap ou um SVG, que é renderizado como vetor e reproduz suas animações CSS. Forneça Image ou um Source para carregamento em segundo plano e defina o tamanho com o estilo flex; Fit determina como a imagem preenche essa caixa.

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

ImageProps define o que uma imagem exibe. Um SVG (consulte DecodeSVG ou use um Source terminado em .svg ou uma URL data:image/svg+xml) é renderizado como vetor em qualquer tamanho e reproduz suas animações CSS a partir da primeira vez que é exibido, pelo número de vezes definido por cada animação; quando o movimento é reduzido, exibe o estado final delas. O currentColor usado nele corresponde à cor de primeiro plano do tema.

### ImageFit

```go
type ImageFit string
```

ImageFit segue a propriedade CSS object-fit com object-position centralizado.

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

DecodeBitmap oferece suporte a PNG, JPEG, GIF (seu primeiro quadro) e SVG (consulte DecodeSVG), além dos formatos registrados pelo aplicativo com image.RegisterFormat.

### DecodeSVG

```go
func DecodeSVG(data []byte) (*Bitmap, error)
```

DecodeSVG lê um SVG em um bitmap que é desenhado como vetor em qualquer tamanho e reproduz suas animações CSS quando uma imagem o exibe. Seu Size corresponde à largura e à altura do SVG ou às dimensões de seu viewBox. Seus Pixels contêm a imagem finalizada nesse tamanho.

### Bitmap

```go
type Bitmap struct {
	// contains filtered or unexported fields
}
```

Bitmap é uma cópia imutável dos pixels decodificados. Compartilhe-o entre widgets e renderizadores; ele não possui recursos nativos e não requer uma chamada a Close.

#### Métodos

```go
func (b *Bitmap) Pixels() *image.RGBA
```

Pixels é a imagem decodificada do bitmap, destinada a um backend de desenho. Ela é compartilhada e não deve ser alterada.

```go
func (b *Bitmap) Size() (width, height int)
```


Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImage` com qualquer um dos nomes acima.
