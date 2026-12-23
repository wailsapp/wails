---
title: "Janelas"
description: "Uma segunda janela, a aparência de uma janela, janelas web e FluidUI juntas e o que existe além da janela: menus, bandeja, caixas de diálogo e notificações."
slug: "experimental/fluidui/windows"
sourcePath: "experimental/fluidui/windows.md"
---

## Uma segunda janela

Uma segunda janela é uma segunda chamada. Cada janela tem seus próprios widgets e IDs, e uma propriedade vinculada por duas janelas tem o mesmo valor em ambas. Substitua `main.go` por isto:

<!-- compile: windows -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	pressed := fluidui.NewProperty(0)
	total := fluidui.Computed(pressed, func(n int) string { return fmt.Sprint("Pressed ", n, " times") })

	app := application.New(application.Options{
		Name: "Windows",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Button", Width: 300, Height: 200,
		Content: window.Content(func() fluidui.Element {
			return fluidui.FlexColumn(
				fluidui.Button("Press").Do(func() error {
					pressed.Set(pressed.Get() + 1)
					return nil
				}),
				fluidui.Button("One more window").Do(func() error {
					app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
						Title: "Another", Width: 240, Height: 120,
						Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(total).Padding(24) }),
					})
					return nil
				}),
			).Padding(24).Gap(12)
		}),
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Total", Width: 240, Height: 120,
		Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(total).Padding(24) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/windows-light.webp" dark="/assets/fluidui/windows-dark.webp" alt="A primeira janela, com Press e One more window" expand}

### Como abrir e localizar janelas

`NewFluidUIWindow` funciona antes de `app.Run` e a qualquer momento depois dele, como mostra o botão **One more window**. O valor retornado é uma janela do Wails; portanto, `SetTitle`, `Close` e o restante da API estão disponíveis, como em qualquer janela do Wails, e `app.Window.GetByName` e `GetAll` a localizam. Atribua a ela um `Name` para localizá-la por esse valor. `FluidUIWindowOptions` contém os campos de `WebviewWindowOptions` que não precisam de uma página web, com os mesmos nomes e valores padrão: `MinWidth`, `X`, `Frameless`, `Mac` e assim por diante. O tamanho padrão do Wails é 800 por 600. `Width` e `Height` correspondem ao tamanho do conteúdo em todos os sistemas, conforme desenhado pelo Constructor: no Windows, em que o tamanho de uma janela com visualização web inclui sua moldura, uma janela FluidUI é aberta com o tamanho adicional da moldura e da barra de título.

### Ajuste ao tamanho do conteúdo

Para ajustar uma janela ao que ela contém, defina `SizeToContent: true` e omita o tamanho. Ela é aberta nesse tamanho, sem nada visível fora dele, e a barra de título fica ao redor. Um `Width` permanece fixo e a altura é calculada; assim, o texto de `fluidui.Text` ou `fluidui.NewTypography` quebra linhas nesse ponto, a menos que `.Truncate()` o mantenha em uma única linha. `MinWidth` e opções semelhantes limitam o resultado, que também é ajustado à tela. Isso ocorre uma vez, quando a janela é aberta; depois, ela pode ser redimensionada normalmente. Uma lista solicita espaço para suas linhas, até 400 pixels de altura, e uma página que contenha apenas `Grow` não tem um tamanho a solicitar; portanto, recebe o padrão.

## Adicione um plano de fundo

Qualquer elemento aceita atrás de si uma cor, um gradiente ou uma imagem, em uma única linha, e as cores do tema acompanham os modos claro e escuro. [Planos de fundo](/experimental/fluidui/backgrounds/) apresenta um programa completo e todas as demais informações sobre eles.

## A aparência de uma janela

O restante de `FluidUIWindowOptions` funciona como em uma janela web, com algumas particularidades importantes.

### Como mover uma janela

Uma janela sem barra de título para arrastar, ou com a barra oculta, é movida pela área que você marcar: chame `.WindowDrag()` em um elemento, como `--wails-draggable` faz em uma página web. Os controles dentro dele continuam funcionando, e um clique duplo nessa área produz o mesmo efeito que um clique duplo na barra de título da plataforma. No macOS, uma barra de título oculta e recuada deixa os botões de controle sobre o conteúdo, como na web; portanto, reserve espaço para eles: cerca de 28 pixels na parte superior ou 52 com uma barra de ferramentas. O `titlebar` de uma visualização faz a mesma coisa.

### Janelas transparentes

No Windows e no Linux, uma janela transparente é `BackgroundType:
application.BackgroundTypeTranslucent` ou `Transparent`; no Windows, `Windows.BackdropType` seleciona Mica ou Acrylic. No macOS, `BackgroundType` não é o que importa: `Mac.Backdrop`, que pode ser Liquid Glass, torna a janela transparente. A página deixa de ser pintada, permitindo que o plano de fundo apareça, e seus widgets e textos são desenhados sobre ele normalmente. Esse é o `Background` do tema: ele fica transparente, a menos que seu tema lhe aplique alguma transparência própria, que então colore o plano de fundo. Pinte com `fluidui.ColorCard` o que deve permanecer opaco, como uma área de conteúdo.

### Barras laterais

Um `fluidui.NewSidebar` funciona da mesma maneira, e o modelo `fluid-sidebar` é uma janela organizada dessa forma. Cada sistema faz isso à sua maneira. As imagens estão sobre um plano de fundo carregado para evidenciar o desfoque: nítido ao redor da janela e suave sob a barra lateral.

@tabs{sync-key="platform"}
[macOS]
Uma janela translúcida usa o vidro fosco do sistema, e a barra lateral é limpa para que o próprio vidro forme a barra lateral, como no Finder.

@image{src="/assets/fluidui/sidebar-macos.webp" alt="O modelo fluid-sidebar no macOS sobre listras vivas, círculos e uma faixa quadriculada: eles aparecem nítidos ao redor da janela e como formas coloridas suaves sob a barra lateral fosca, abaixo dos botões de controle e ao lado de uma área de conteúdo opaca" expand}

[Windows]
Uma janela translúcida usa o vidro fosco do sistema, Mica, e a barra lateral é limpa para que o próprio vidro forme a barra lateral. O Mica obtém sua cor da imagem da área de trabalho, e não das janelas que estão atrás, como faz o aplicativo Configurações do próprio sistema.

@image{src="/assets/fluidui/sidebar-windows.webp" alt="O modelo fluid-sidebar no Windows 11: a barra lateral e a barra de título usam Mica, levemente tonalizado pela imagem da área de trabalho, ao lado de uma área de conteúdo branca" expand}

[Linux]
Uma janela translúcida solicita ao compositor que desfoque o que está atrás dela, e a barra lateral aplica um tom de sua cor sobre esse desfoque. O KDE Plasma aplica o desfoque com GTK 4.24 ou mais recente, como observamos no Plasma 6.8. O GNOME e uma sessão X11 não o fazem; nesses ambientes, a barra lateral usa um tom mais intenso que deixa a área de trabalho aparecer discretamente. Este é o KDE Plasma:

@image{src="/assets/fluidui/sidebar-kde.webp" alt="O modelo fluid-sidebar no KDE Plasma sobre listras vivas, círculos e uma faixa quadriculada: eles aparecem nítidos ao redor da janela e desfocados em uma mancha suave sob a barra lateral, ao lado de uma área de conteúdo opaca" expand}

@end

### Soltura de arquivos

Com `EnableFileDrop: true`, a janela aceita arquivos arrastados do gerenciador de arquivos do sistema. `OnFileDrop` em um elemento recebe o que for solto sobre ele, e `WindowFilesDropped` na janela recebe cada soltura, com o ID do elemento em `DropTargetDetails`.

### Opções sem efeito

Uma opção sem significado nesse contexto informa isso no log, em vez de não fazer nada silenciosamente; chamadas como `ExecJS` fazem o mesmo.

| Opções | Em uma janela FluidUI |
| --- | --- |
| `Mac.Backdrop`, `DisableShadow`, `CornerRadius`, `TitleBar`, `Appearance`, `InvisibleTitleBarHeight`, `WindowLevel`, `CollectionBehavior`, `TabbingMode`, `LiquidGlass`, `WindowClass`, `PanelPreferences` | Funcionam. Uma janela sem moldura tem cantos quadrados, a menos que você defina `CornerRadius`; uma janela web tem cantos arredondados |
| `Mac.WebviewPreferences`, `Mac.EnableFraudulentWebsiteWarnings` | Somente web |
| `Windows.BackdropType`, `DisableIcon`, `Theme`, `CustomTheme`, `DisableFramelessWindowDecorations`, `WindowMask`, `HiddenOnTaskbar`, `Menu`, `DisableMenu`, `ExStyle`, `WindowDidMoveDebounceMS` | Funcionam |
| `Windows.NonClientRegionSupport`, `WebView2CompositionHosting`, `EnableSwipeGestures`, `Permissions`, `GeneralAutofillEnabled`, `PasswordAutosaveEnabled` | Somente web |
| `Linux.Menu`, `MenuStyle` | Funcionam |
| `Linux.WebviewGpuPolicy` | Somente web |
| `Linux.Icon`, `WindowIsTranslucent`, `WindowDidMoveDebounceMS` | Atualmente, não fazem nada em nenhuma janela no Linux: use o ícone do aplicativo e `BackgroundType` |

## Janelas web e FluidUI juntas

Uma janela web pode coexistir com essas janelas. `app.Window.NewWithOptions` abre uma na mesma aplicação, `app.Event.Emit` acessa ambas e `app.Event.On` recebe eventos de ambas. Chamadas que precisam de uma página web, como `ExecJS` ou `SetURL`, não fazem nada em uma janela FluidUI e registram um aviso no log.

## Além da janela

Tudo ao redor da janela é fornecido pelo Wails; portanto, a documentação do Wails se aplica. Este é um programa completo com uma confirmação, um atalho, um menu, um ícone na bandeja e um seletor de arquivos:

<!-- compile: beyond -->
```go
package main

import (
	"log"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	chosen := fluidui.NewProperty("No file chosen")
	asking := fluidui.NewProperty(false)
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})

	// A file picker waits for an answer, so it runs in an action.
	choose := func() error {
		path, err := app.Dialog.OpenFile().SetTitle("Open a note").
			AttachToWindow(app.Window.Current()).PromptForSingleSelection()
		if err == nil && path != "" {
			chosen.Set(path)
		}
		return err
	}

	// CloseTarget and CancelID name these, so they have IDs.
	const (
		confirmDialog = "confirm"
		keepButton    = "keep"
	)

	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(chosen).Muted(),
			fluidui.Button("Open").Do(choose),
			fluidui.Button("Delete").Variant(fluidui.Outline).OnClick(func() { asking.Set(true) }),
			fluidui.AlertDialog(
				fluidui.FlexRow(
					fluidui.Button("Keep").ID(keepButton).Variant(fluidui.Outline).CloseTarget(confirmDialog),
					fluidui.Button("Delete").CloseTarget(confirmDialog).
						OnClick(func() { chosen.Set("No file chosen") }),
				),
			).ID(confirmDialog).Title("Forget this file?").Description("The file stays where it is.").
				CancelID(keepButton).BindOpen(asking),
		).Padding(24).Gap(12)
	}

	// CmdOrCtrl is Command on macOS and Control elsewhere.
	app.KeyBinding.Add("CmdOrCtrl+K", func(application.Window) { asking.Set(true) })

	menu := app.Menu.New()
	if runtime.GOOS == "darwin" {
		menu.AddRole(application.AppMenu)
	}
	menu.AddSubmenu("File").Add("Forget").SetAccelerator("CmdOrCtrl+D").
		OnClick(func(*application.Context) { asking.Set(true) })
	app.Menu.Set(menu)

	tray := app.SystemTray.New()
	tray.SetLabel("Notes")
	tray.SetMenu(menu)

	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", UseApplicationMenu: true,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/beyond-light.webp" dark="/assets/fluidui/beyond-dark.webp" alt="Uma caixa de diálogo de confirmação, Forget this file?, com Keep e Delete, sobre a janela" expand}

### Caixas de diálogo, menus e teclas

Uma única linha em um `AlertDialog` é seu rodapé, e `CancelID` é o botão que recebe o foco, para que Enter não confirme. Um `Dialog` empilha seus filhos e usa a última linha de botões como rodapé. `UseApplicationMenu` coloca o menu de `app.Menu.Set` em uma janela no Windows e no Linux, como faz em uma janela web; no macOS, o menu fica no alto da tela de qualquer maneira. `KeyBinding` funciona em qualquer parte da janela: `UI.OnKey` recebe primeiro uma tecla, e o que for digitado em um campo com foco vai para esse campo. Uma caixa de diálogo que aguarda uma resposta deve ficar em uma ação, e `AttachToWindow` a mantém sobre a janela no Linux. Um ícone na bandeja também pode abrir uma janela FluidUI com `tray.AttachWindow`.

### Vinculação de títulos de caixas de diálogo

Um título que depende da escolha do usuário acompanha uma propriedade com `BindTitle`, e `BindDescription` faz o mesmo com a linha abaixo dele. Eles funcionam, em uma única direção, em um `Dialog`, `AlertDialog`, `Sheet`, `Popover` e cartão exibido ao passar o ponteiro; se um deles estiver aberto, mostrará a alteração imediatamente:

```go
name := fluidui.NewProperty("gaming-pc")
title := fluidui.Computed(name, func(n string) string { return "Remove " + n + "?" })

fluidui.AlertDialog(keep, remove).BindTitle(title).CancelID(keepButton).BindOpen(asking)
```

Qualquer outro tipo de elemento os rejeita, assim como `BindText` rejeita o que não contém texto.

### Serviços

Um serviço é incluído em `application.Options` como em qualquer aplicativo Wails, com
`Services: []application.Service{application.NewService(&Store{})}`, e é iniciado e
interrompido junto com o aplicativo. O código Go em uma janela pode chamá-lo diretamente; portanto, ele pode atender a uma janela web ao lado dela ou compartilhar um ciclo de vida.

### Encerramento no macOS

No macOS, `app.Run` não retorna quando o aplicativo é encerrado. Portanto, feche o que `main` abriu
com `OnShutdown`, e não com `defer`. Nesse momento, os salvamentos de `fluidui.Keep` e as ações enfileiradas já foram concluídos
ou tiveram alguns segundos para isso:

```go
app := application.New(application.Options{
	Name:       "Notes",
	Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	OnShutdown: func() { db.Close() },
})
```

Próximo: [Temas e skins](/experimental/fluidui/themes/).
