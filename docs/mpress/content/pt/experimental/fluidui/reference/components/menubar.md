---
title: "Barra de menus"
description: "Uma barra de menus é a fileira de menus na parte superior de um aplicativo: Arquivo, Editar, Exibir. Cada um abre um menu de ações e, depois que um deles é aberto, os demais se abrem quando o ponteiro ou as teclas de seta passam sobre eles."
slug: "experimental/fluidui/reference/components/menubar"
sourcePath: "experimental/fluidui/reference/components/menubar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/menubar-dark.webp?theme=dark" alt="Uma linha com o texto Última ação: nenhuma acima de uma barra de menus com Arquivo, Editar e Exibir, e o menu Arquivo aberto abaixo dela, listando Nova janela, Abrir, um separador e Sair, cada item com um atalho" width="645" height="320">
<img src="/assets/fluidui/reference/menubar-light.webp?theme=light" alt="Uma linha com o texto Última ação: nenhuma acima de uma barra de menus com Arquivo, Editar e Exibir, e o menu Arquivo aberto abaixo dela, listando Nova janela, Abrir, um separador e Sair, cada item com um atalho" width="645" height="320">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar
em qualquer lugar da árvore de uma janela que aceite esse tipo.

```go
func menubarExample() fluidui.Element {
	status := fluidui.NewText("Last action: none", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		status,
		fluidui.NewMenubar(fluidui.MenubarOptions{
			Menus: []fluidui.MenubarMenu{
				{ID: "file", Label: "File", Items: []fluidui.SelectOption{
					{Value: "new", Label: "New window", Shortcut: "Ctrl+N"},
					{Value: "open", Label: "Open...", Shortcut: "Ctrl+O"},
					{Value: "sep", Kind: fluidui.MenuSeparator},
					{Value: "quit", Label: "Quit", Shortcut: "Ctrl+Q"}}},
				{ID: "edit", Label: "Edit", Items: []fluidui.SelectOption{
					{Value: "undo", Label: "Undo", Shortcut: "Ctrl+Z"}, {Value: "redo", Label: "Redo", Shortcut: "Ctrl+Shift+Z"}}},
				{ID: "view", Label: "View", Items: []fluidui.SelectOption{
					{Value: "sidebar", Label: "Sidebar", Kind: fluidui.MenuCheckbox, Checked: true}, {Value: "zoom", Label: "Zoom in"}}},
			},
			OnAction: func(value string) { status.Widget.Text = "Last action: " + value },
		}).ID("bar"))
}
```

## API

### NewMenubar

```go
func NewMenubar(options MenubarOptions) Element
```

NewMenubar é uma barra de menus do aplicativo. Options.ID é substituído por id. Use Into para acessar seu \*Menubar.

### MenubarOptions

```go
type MenubarOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Menus      []MenubarMenu
	OnAction   func(string)
	OnChange   func(MenuChange)
}
```

### MenubarMenu

```go
type MenubarMenu struct {
	ID, Label string
	Disabled  bool
	Items     []SelectOption
}
```

### Menubar

```go
type Menubar struct {
	// contains filtered or unexported fields
}
```

#### Métodos

```go
func (m *Menubar) Root() *Widget
```


### SelectOption

```go
type SelectOption struct {
	Value, Label string
	// Icons occupies the label row; selection marks, shortcuts and submenu arrows retain their own slots.
	Icons    IconSlots
	Disabled bool
	Kind     MenuItemKind
	Checked  bool
	Group    string
	Variant  Variant
	// Children turn an action into a submenu trigger. Values are unique across
	// the whole menu tree so Click and Change identify a single item.
	Children     []SelectOption
	SubmenuWidth float64
	Shortcut     string
	Inset        bool
}
```

SelectOption separa o valor enviado ao Go do rótulo exibido.

### UI.AddMenubar

```go
func (ui *UI) AddMenubar(options MenubarOptions) (*Menubar, error)
```

### UI.OpenMenu

```go
func (ui *UI) OpenMenu(id string) error
```

OpenMenu abre um menu suspenso. Os itens compartilham com Select o tratamento de teclado, roda do mouse e colisões; os itens de ação emitem Click com sua string de valor.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMenubar` com qualquer um dos nomes acima.
