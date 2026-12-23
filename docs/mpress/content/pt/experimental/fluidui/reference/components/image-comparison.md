---
title: "Comparação de imagens"
description: "Uma comparação de imagens sobrepõe duas imagens do mesmo tamanho, com um divisor que o usuário arrasta para revelar uma ou outra. Ela é adequada para imagens de antes e depois, e o divisor também pode ser controlado pelas teclas de seta."
slug: "experimental/fluidui/reference/components/image-comparison"
sourcePath: "experimental/fluidui/reference/components/image-comparison.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-comparison-dark.webp?theme=dark" alt="Uma paisagem desenhada duas vezes, em cores frias à esquerda de um divisor vertical e em cores quentes à direita, com os rótulos Original e Graded nos cantos e uma alça redonda no divisor" width="828" height="364">
<img src="/assets/fluidui/reference/image-comparison-light.webp?theme=light" alt="Uma paisagem desenhada duas vezes, em cores frias à esquerda de um divisor vertical e em cores quentes à direita, com os rótulos Original e Graded nos cantos e uma alça redonda no divisor" width="828" height="364">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que pode ser colocado
em qualquer lugar da árvore de uma janela que aceite esse tipo.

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

NewImageComparison combina duas visualizações de bitmap alinhadas atrás de um único divisor controlado por um controle deslizante. Ambas as imagens são recortadas para o mesmo retângulo de destino, portanto permanecem alinhadas quando o componente ou suas imagens têm proporções diferentes. Se um dos lados estiver ausente, carregando ou tiver falhado, a imagem disponível será exibida inteira e o divisor será desativado. Use Into para acessar seu \*ImageComparison.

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

ImageComparisonProps configura uma comparação persistente de imagens de antes e depois. Before e After são desenhadas com geometria idêntica e o ImageFit selecionado.

Position é a porcentagem da comparação exibida por Before, limitada ao intervalo \[0, 100]. O valor zero inicia em 0 (somente a imagem After é exibida); use 50 para uma divisão uniforme. Ele pode ser alterado com o ponteiro, as teclas de seta, Home, End, o controlador retornado ou o incremento/decremento de acessibilidade. O valor padrão de Step é 1 ponto percentual.

O valor padrão de Fit é ImageCover. O valor padrão de Height é 220 pixels lógicos. Label é o nome acessível do grupo e serve como prefixo do nome do divisor. O divisor é um controle deslizante real, portanto seu nó acessível expõe o intervalo 0..100 e um valor formatado, como "40% Before / 60% After".

OnChange é executado na goroutine da interface do usuário sempre que Position é alterado.

### ImageComparisonImage

```go
type ImageComparisonImage struct {
	Bitmap  *Bitmap
	Label   string
	Loading bool
	Error   string
}
```

ImageComparisonImage representa um dos lados de uma comparação de imagens. Bitmap é um recurso imutável pertencente à aplicação. Label nomeia o lado e, por padrão, é "Before" ou "After", conforme sua posição.

Loading e Error descrevem o estado de carregamento gerenciado pela aplicação. Loading tem precedência sobre Bitmap; um Error não vazio tem precedência sobre ambos. Quando um dos lados não está pronto, a imagem disponível é exibida inteira e o divisor é desativado, em vez de comparar uma imagem com um espaço reservado.

### ImageFit

```go
type ImageFit string
```

ImageFit segue o comportamento de object-fit do CSS com object-position centralizado.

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

ImageComparison é uma comparação de imagens persistente que pode receber foco. Element a monta. Altere-a por meio de seus métodos na goroutine da interface do usuário.

Ponteiro: pressione ou arraste em qualquer ponto da imagem para mover o divisor. A captura é mantida quando o ponteiro sai do componente e termina ao soltar, cancelar, perder o foco ou remover o componente. Teclado: coloque o foco no divisor e use Esquerda/Baixo, Direita/Cima, Home ou End. As tecnologias assistivas recebem o mesmo intervalo e as mesmas ações de incremento/decremento de um controle deslizante nativo.

A geometria é derivada dos limites atuais em cada evento de desenho e entrada, portanto a divisão acompanha o redimensionamento sem usar coordenadas armazenadas em cache. O ID gerado do controle deslizante é "\<id>::divider"; os rótulos dos lados são desenhados, em vez de serem widgets separados.

#### Métodos

```go
func (c *ImageComparison) Position() float64
```

Position retorna a porcentagem atual de Before no intervalo \[0, 100].

```go
func (c *ImageComparison) Root() *Widget
```

Root retorna o grupo persistente da comparação.

```go
func (c *ImageComparison) SetImages(before, after ImageComparisonImage)
```

SetImages substitui ambas as fontes e seus estados de carregamento ou falha. Quando o par está pronto, o divisor é reativado. Fornecer uma fonte com bitmap nil, Loading definido ou Error definido mantém a comparação em sua apresentação indisponível.

```go
func (c *ImageComparison) SetPosition(position float64) bool
```

SetPosition move o divisor, ajustando-o a Step e limitando-o ao intervalo \[0, 100]. Ele informa se a posição foi alterada e chama OnChange na goroutine da interface do usuário.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImageComparison` com qualquer um dos nomes acima.
