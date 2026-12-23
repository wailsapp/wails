---
title: "Planos de fundo"
description: "Dê a qualquer contêiner uma cor, um gradiente ou uma imagem, tanto em Go quanto em uma view JSON, com cores do tema que acompanham os modos claro e escuro"
slug: "experimental/fluidui/backgrounds"
sourcePath: "experimental/fluidui/backgrounds.md"
---

Qualquer elemento pode ter uma cor, um gradiente ou uma imagem atrás dele, em uma única linha:

<!-- compile: note -->
```go
func note() fluidui.Element {
	return fluidui.Card(fluidui.Text("Notes")).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12)
}
```

@image{light="/assets/fluidui/bg-note-light.webp" dark="/assets/fluidui/bg-note-dark.webp" alt="Um cartão com a cor suave ao fundo" expand}

@note{type="caution" title="Experimental"}
FluidUI é um experimento opcional. [Ative-o](/experimental/fluidui/#turn-it-on) antes de seguir esta página.
@end

`Background` define a pintura, não o layout: ele não altera o tamanho de um elemento. `Fill` é o modificador de layout e não tem relação com isso.

Em um `Card`, `Dialog`, `Sheet`, `Popover` ou `HoverCard`, `Background` substitui apenas o preenchimento. A borda, a sombra e os cantos da skin permanecem e acompanham as mudanças de skin ou tema.

## Um programa completo

Este é um aplicativo completo com dois planos de fundo: uma cor do tema em um cartão e um gradiente em um banner:

<!-- compile: background -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Card(fluidui.Text("A note").Weight(600)).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12),
			fluidui.FlexColumn().Height(fluidui.Px(120)).Fluid().Radius(16).
				Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))).Shadow(fluidui.Elevation(2)...),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "background",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "background", Width: 420, Height: 320,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/bg-background-light.webp" dark="/assets/fluidui/bg-background-dark.webp" alt="O programa completo em execução: um cartão na cor suave do tema e um banner com um gradiente da cor primária ao violeta e uma sombra" expand}

### As funções de preenchimento

`fluidui.Solid` é uma única cor, `fluidui.LinearFill` é um gradiente em um ângulo CSS e `fluidui.RadialFill` é um gradiente a partir do centro. `fluidui.BitmapFill` cobre a caixa com uma imagem e `fluidui.TileFill` repete uma imagem; ambos podem ser aplicados sobre uma cor com `Over`. `Background`, `Radius`, `Border` e `Shadow` funcionam em qualquer ordem, e nenhum deles altera o layout. `fluidui.ColorPrimary` e as outras cores do tema acompanham os modos claro e escuro, inclusive quando usadas como pontos de parada de um gradiente. Um `Background` em um `Card` ou `Dialog` substitui seu preenchimento, enquanto a skin mantém a borda, a sombra e os cantos, a menos que você também os defina. Os elementos filhos não são recortados conforme os cantos arredondados, a menos que você chame `ClipContent`.

### Execute todos os exemplos

Para ver tudo desta página em uma única janela, execute o seguinte em `v3`:

```sh
go run ./internal/fluidui/examples/backgrounds
```

## Cores

`fluidui.Solid` aceita qualquer `color.Color` ou uma cor do tema, que acompanha o tema:

<!-- compile: solid -->
```go
func solid() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.RGB(0x1e3a8a))),
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.ColorPrimary)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-solid-light.webp" dark="/assets/fluidui/bg-solid-dark.webp" alt="Duas caixas: uma com uma cor própria e outra com a cor primária do tema" expand}

Uma cor do tema é consultada toda vez que é desenhada; portanto, os modos claro e escuro não exigem nenhum código seu. Há uma para cada um de `ColorBackground`, `ColorForeground`, `ColorCard`, `ColorPopover`, `ColorPrimary`, `ColorSecondary`, `ColorMuted`, `ColorMutedForeground`, `ColorAccent`, `ColorDestructive`, `ColorBorder` e `ColorSidebar`. Um valor obtido de um tema em Go, como `theme.Primary`, é uma cor comum e permanece como está.

## Gradientes

`fluidui.LinearFill` aceita um ângulo em graus CSS: 0 segue para cima, 90 para a direita e 180 para baixo. `fluidui.RadialFill` é a elipse padrão do CSS a partir do centro. Ambos aceitam de duas a oito cores, distribuídas uniformemente, e as cores do tema podem ser usadas como pontos de parada:

<!-- compile: gradients -->
```go
func gradients() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))),
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.RadialFill(fluidui.RGB(0xfde68a), fluidui.RGB(0xf97316))),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-gradients-light.webp" dark="/assets/fluidui/bg-gradients-dark.webp" alt="Um gradiente linear da cor primária ao violeta e um gradiente radial a partir do âmbar" expand}

### Pontos de parada do gradiente

`fluidui.Stop` posiciona uma cor entre 0 e 1, e as cores ao redor são espaçadas como no CSS. Dois pontos de parada na mesma posição criam uma transição abrupta:

<!-- compile: stops -->
```go
func stops() fluidui.Element {
	return fluidui.FlexColumn().Size(240, 40).Background(fluidui.LinearFill(90,
		fluidui.RGB(0x0ea5e9), fluidui.Stop(.4, fluidui.RGB(0x0ea5e9)), fluidui.Stop(.4, fluidui.ColorAccent), fluidui.ColorAccent))
}
```

@image{light="/assets/fluidui/bg-stops-light.webp" dark="/assets/fluidui/bg-stops-dark.webp" alt="Uma barra de progresso desenhada com pontos de parada de gradiente" expand}

Para qualquer outro caso, defina `fluidui.Paint{Gradient: &fluidui.Gradient{...}}` por conta própria. `fluidui.Gradient` pode começar e terminar em qualquer lugar da caixa, e sua variante `CircleGradient` é um círculo verdadeiro em uma caixa de qualquer formato.

## Imagens

`fluidui.BitmapFill` cobre a caixa com uma imagem, recortada para preservar sua proporção e centralizada, que é o comportamento adequado para uma foto. `fluidui.TileFill` repete uma imagem em seu tamanho natural, que é o comportamento adequado para um padrão. Carregue um bitmap uma vez e compartilhe-o:

<!-- compile: setup -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

var photo, paper *fluidui.Bitmap

func main() {
	var err error
	if photo, err = fluidui.LoadBitmap("photo.jpg"); err != nil {
		log.Fatal(err)
	}
	if paper, err = fluidui.LoadBitmap("paper.png"); err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Backgrounds",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Backgrounds", Width: 720, Height: 480,
		Content: window.Content(images),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

<!-- compile: images -->
```go
func images() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-images-light.webp" dark="/assets/fluidui/bg-images-dark.webp" alt="Uma foto cobrindo uma caixa com cantos arredondados e um padrão de papel repetido lado a lado em outra caixa" expand}

### Ajuste, repetição e posição

`Fit` aceita o mesmo `fluidui.ImageFit` que uma imagem; `Repeat` aceita `fluidui.Repeat`, `fluidui.RepeatX`, `fluidui.RepeatY` ou `fluidui.NoRepeat`; e `Position` posiciona a imagem como as porcentagens do CSS, desde 0,0 no canto superior esquerdo até 1,1 no canto inferior direito. Cada um retorna uma nova pintura, de modo que um bitmap pode ser usado de várias maneiras:

<!-- compile: placed -->
```go
func placed() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.BitmapFill(photo).Position(.5, 0))
}
```

@image{light="/assets/fluidui/bg-placed-light.webp" dark="/assets/fluidui/bg-placed-dark.webp" alt="Um banner mostrando a parte superior da foto" expand}

<!-- compile: band -->
```go
func band() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.TileFill(paper).Repeat(fluidui.RepeatX))
}
```

@image{light="/assets/fluidui/bg-band-light.webp" dark="/assets/fluidui/bg-band-dark.webp" alt="O padrão de papel repetido apenas ao longo de uma faixa" expand}

### Imagens incorporadas ao aplicativo

`fluidui.LoadBitmap` lê um arquivo durante a execução do aplicativo; portanto, o arquivo precisa ser distribuído junto dele. Para incorporar as imagens ao aplicativo, use o pacote `embed` do Go e decodifique-as com `fluidui.DecodeBitmap`, que aceita qualquer leitor. Assim, as imagens ficam no binário, onde quer que ele seja levado:

<!-- compile: embedded -->
```go
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// pictures is the images folder beside this file, built into the application.
//
//go:embed images
var pictures embed.FS

// picture decodes one of them. PNG, JPEG and GIF need nothing more.
func picture(name string) *fluidui.Bitmap {
	file, err := pictures.Open("images/" + name)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	bitmap, err := fluidui.DecodeBitmap(file)
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	return bitmap
}

func main() {
	photo, paper := picture("photo.jpg"), picture("paper.png")
	content := func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
		).Gap(8).Padding(24)
	}
	app := application.New(application.Options{
		Name: "Embedded",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Embedded", Width: 560, Height: 240,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Decodifique cada imagem apenas uma vez, como neste exemplo, e compartilhe o bitmap. Um `Background` que faz referência a ele não tem custo adicional. As imagens de uma view são incorporadas automaticamente. Consulte [Em uma view](#em-uma-view).

### Como as imagens são desenhadas

Com `fluidui.ImageNone`, uma imagem usa um pixel lógico para cada pixel da imagem, como faz `TileFill`. Além disso, quando uma imagem grande está em uma caixa pequena, somente a redução necessária para a caixa é enviada, uma única vez; assim, a imagem permanece estável e seu custo corresponde ao da caixa. Um bitmap é desenhado no tamanho em que a caixa o exibe. As reduções são criadas na primeira vez em que são necessárias e ficam armazenadas.

## Camadas

Uma pintura contém uma cor, um gradiente sobre ela e uma imagem sobre ambos, como no CSS. `Over` coloca uma pintura sobre outra, de modo que uma imagem ou um ponto de parada transparente revele o que está abaixo:

<!-- compile: layers -->
```go
func layers() fluidui.Element {
	scrim := fluidui.LinearFill(180, color.NRGBA{}, color.NRGBA{A: 180})
	return fluidui.FlexColumn(fluidui.Text("Welcome")).Size(320, 120).Padding(16).
		Background(fluidui.BitmapFill(paper).Over(scrim.Over(fluidui.Solid(fluidui.ColorCard)))).Radius(16)
}
```

@image{light="/assets/fluidui/bg-layers-light.webp" dark="/assets/fluidui/bg-layers-dark.webp" alt="Uma imagem sobre uma cor, em camadas" expand}

## Borda, sombra e raio

`Border` e `Shadow` podem ser usados com `Background` e `Radius`, em qualquer ordem. Uma borda aceita uma pintura, portanto pode ser um gradiente, mas não uma imagem. Uma imagem faz `AddTree` retornar um erro que informa isso. `fluidui.Elevation` cria uma sombra a partir de um nível. Em um widget que desenha um painel, cada um deles substitui essa parte do painel e deixa o restante a cargo da skin.

<!-- compile: framed -->
```go
func framed() fluidui.Element {
	return fluidui.FlexColumn().Size(200, 120).
		Radius(14).
		Background(fluidui.Solid(fluidui.ColorCard)).
		Border(1, fluidui.Solid(fluidui.ColorBorder)).
		Shadow(fluidui.Elevation(2)...)
}
```

@image{light="/assets/fluidui/bg-framed-light.webp" dark="/assets/fluidui/bg-framed-dark.webp" alt="Um cartão com borda, sombra e cantos arredondados próprios" expand}

`WithSurface` define um `fluidui.SurfaceStyle` inteiro de uma só vez e substitui o que havia antes, inclusive o painel da skin.

## Recorte os elementos filhos conforme os cantos

Nada é recortado, a menos que você solicite. `ClipContent` mantém os elementos filhos dentro da caixa arredondada do elemento, de modo que uma imagem ou um elemento filho que ocupe toda a área termine nos cantos:

<!-- compile: clipped -->
```go
func clipped() fluidui.Element {
	return fluidui.Card(
		fluidui.Image(photo).Fit(fluidui.ImageCover).Fluid().Height(fluidui.Px(120)),
		fluidui.Text("A long way down"),
	).Padding(0).ClipContent()
}
```

@image{light="/assets/fluidui/bg-clipped-light.webp" dark="/assets/fluidui/bg-clipped-dark.webp" alt="Uma foto recortada conforme os cantos arredondados do cartão, acima de uma legenda" expand}

Os cantos são o `Radius` do elemento ou os cantos do painel desenhado pela skin. Os elementos filhos terminam dentro da borda, de modo que ela permanece inteira, e a sombra do próprio elemento fica fora da área de recorte. Um clique na parte recortada não chega ao elemento filho. O layout não muda, e um elemento filho que abre uma sobreposição continua abrindo-a sobre tudo.

## Em uma view

Em uma view JSON, `background` aceita os mesmos valores que a propriedade correspondente do CSS para cores, `linear-gradient(...)`, `radial-gradient(...)` e `url(file)`:

<!-- view: gradient -->
```json
{ "id": "banner", "type": "column", "style": {
  "height": "120px", "border-radius": "12px",
  "background": "linear-gradient(135deg, var(--w-accent), #7c3aed)"
} }
```

### Imagens em uma view

`url(file)` indica um arquivo da pasta da view. Mantenha as imagens na pasta
`views/assets` do projeto e referencie-as como `url(assets/photo.jpg)`. Essa pasta é incorporada junto com
as views, portanto as imagens também ficam disponíveis no aplicativo compilado. Arquivos PNG, JPEG e GIF localizados diretamente ao lado das
views também são incluídos. Uma imagem em qualquer outro local pode aparecer enquanto você trabalha na view, mas
não é incluída no binário.

### Tamanho, repetição e posição

Uma imagem se comporta como no CSS: usa seu tamanho natural, começa no canto superior esquerdo e se repete. Portanto, uma foto precisa de `background-size`:

<!-- view: photo -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px",
  "background": "url(assets/photo.jpg)",
  "background-size": "cover",
  "background-repeat": "no-repeat",
  "background-position": "center"
} }
```

| Propriedade | Valores |
| --- | --- |
| `background` | Uma cor, um gradiente, `url(file)` ou camadas desses elementos |
| `background-color` | Uma cor, sob o conteúdo mantido por `background` |
| `background-size` | `auto`, `cover`, `contain` ou `100% 100%` |
| `background-repeat` | `repeat`, `no-repeat`, `repeat-x` ou `repeat-y` |
| `background-position` | Palavras-chave ou porcentagens, como `center`, `top left` ou `50% 25%` |
| `overflow` | `hidden` ou `clip` mantém os elementos filhos dentro da caixa arredondada, assim como `ClipContent`. `visible` é o padrão |

### Camadas e gradientes

As camadas são interpretadas como no CSS, com uma cor na última. Uma imagem fica acima de um gradiente:

<!-- view: layers -->
```json
{ "id": "layered", "type": "column", "style": {
  "height": "120px",
  "background": "url(assets/leaf.png), var(--w-surface) linear-gradient(90deg, #7c3aed88, #7c3aed00)"
} }
```

Os ângulos de gradiente usam `deg`, `grad`, `rad` ou `turn`, ou `to right`, `to top left` e semelhantes. As posições das paradas são porcentagens de 0% a 100%. Os gradientes radiais aceitam `circle` ou `ellipse`, e `at` com uma posição. `conic-gradient`, `repeating-linear-gradient`, paradas em pixels e tamanhos como `closest-side` não são renderizados, e uma view que usa um deles informa isso.

### Tokens de tema

Os tokens de tema funcionam em qualquer lugar que aceite uma cor e acompanham as mudanças de tema, inclusive nas paradas de gradientes, tanto quando vêm da linha de uma lista ou de um binding quanto quando vêm do arquivo:

| Token | Cores |
| --- | --- |
| `--w-bg` | o plano de fundo da página |
| `--w-surface` | o plano de fundo de um card ou painel |
| `--w-surface-2` | o plano de fundo de um painel mais discreto, o plano de fundo atenuado |
| `--w-text` | texto |
| `--w-muted`, `--w-muted-foreground` | texto mais discreto, como renderizado pela propriedade `muted` de um texto |
| `--w-accent` | a cor da marca |
| `--w-border` | bordas e linhas divisórias |
| `--w-danger` | erros e ações que não podem ser desfeitas |

`--w-muted` é uma cor de texto; portanto, usá-la como plano de fundo não cria contraste com o texto sobre ela. Por isso, use `--w-surface-2`, como sugere `wails3 edit check`.

### Cards e arquivos de imagem

Uma view segue a mesma regra em um `card`, `dialog` ou `sheet`: `background` substitui o preenchimento, e a borda, a sombra e os cantos são os da aparência, salvo indicação em contrário de `border`, `box-shadow` ou `border-radius`. Para rolar o conteúdo que transborda, use um componente `scroll`: `overflow` apenas recorta.

Um `url` encontra seu arquivo da mesma forma que o `src` de um componente de imagem: ao lado da view ou em `assets/`. Ele é incluído no pacote do aplicativo da mesma forma; com `wails3 dev` em execução, uma alteração salva no arquivo aparece imediatamente; e um arquivo que não pode ser encontrado é relatado com a mesma mensagem, em `background`. O que estiver sob uma imagem ausente ainda será renderizado.

## O que um plano de fundo não faz

- **Os elementos filhos não são recortados.** Um elemento filho que alcança um canto arredondado é renderizado sobre ele, a menos que o elemento tenha `ClipContent`.
- **Os controles aceitam cores.** Um botão, um campo de entrada e componentes semelhantes preenchem a si mesmos; portanto, uma view relata o uso de um gradiente ou uma imagem em um deles e solicita um contêiner ao redor. Em Go, um `Background` aplicado a um deles fica sob o preenchimento que ele renderiza.
- **Uma imagem por renderização.** Uma transformação entre duas imagens desvanece a primeira, mostra a cor e o gradiente sob elas no ponto intermediário e faz a próxima aparecer gradualmente. Um instantâneo salvo da transformação preserva o ajuste e a posição de uma imagem, não seus pixels.
- **As janelas do FluidUI renderizam tudo isso.** No renderizador de CPU do FluidUI, um gradiente é renderizado por completo, mas uma imagem é desenhada uma única vez, sem repetição em mosaico.

Próximo: [Movimento](/experimental/fluidui/motion/).
