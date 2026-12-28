---
title: "Componentes e temas"
description: "Crie seus próprios componentes a partir de visualizações e seus próprios temas."
slug: "experimental/constructor/components-themes"
sourcePath: "experimental/constructor/components-themes.md"
---

## Crie seu próprio componente

Um componente é um arquivo que combina outros componentes. Para criar um no Constructor, abra a guia **Projeto** do Inspetor e selecione **Novo componente…**. Ele será aberto ao lado do design; posteriormente, **Editar stat-tile**, na mesma guia, permitirá reabri-lo. Ou, em um terminal:

@image{light="/assets/constructor/component-wizard-light.webp" dark="/assets/constructor/component-wizard-dark.webp" alt="A primeira etapa de Novo componente: começar do zero, clonar um componente existente ou pedir a um agente que o crie" expand}

```sh
wails3 edit new component stat-tile
```

### Escreva o arquivo do componente

Substitua todo o conteúdo de `views/components/stat-tile.component.json` pelo seguinte e salve:

```json
{
  "version": 1,
  "description": "A number with a caption",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "events": ["press"],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 3 } },
      { "id": "open", "type": "button", "props": { "label": "Open" }, "events": { "click": "{press}" } }
    ]
  }
}
```

### Use-o em uma visualização

Adicione-o à lista `children` da sua visualização como qualquer outro componente. Você pode definir `value` diretamente ou vinculá-lo; a vinculação alcança todas as propriedades internas que sejam exatamente `{value}`:

```json
{
  "id": "taps",
  "type": "stat-tile",
  "props": { "caption": "Taps" },
  "bindings": { "value": { "source": "preferences.count", "mode": "oneWay" } }
}
```

Ele aparece assim que você salva e passa a integrar a Biblioteca do Constructor, em Projeto. Funciona em todos os temas porque usa apenas controles padrão. Um nó `{ "type": "slot" }` marca onde os filhos são inseridos. Para reutilizá-lo em outro projeto, copie o arquivo.

### Eventos de componentes

Os eventos de um componente funcionam antes mesmo de existir qualquer código Go. `events` declara `press`, e o botão o dispara com `{press}`. Pressione Abrir, e `component event` aparecerá no Console. Quando estiver tudo pronto, conecte-o a uma ação com `"events": { "press": "preferences.tap" }` ou, para escutar todos os componentes, adicione o seguinte a `main.go`, após `LoadView`:

```go
page.OnComponentEvent(func(event view.ComponentEvent) {
	log.Printf("%s %q raised %s", event.Component, event.Node, event.Event)
})
```

### Adicione um componente durante a execução

Componentes são dados; portanto, um aplicativo também pode receber um componente de qualquer origem durante a execução, como um arquivo escolhido pelo usuário ou uma resposta de um servidor. Em `main.go`, com `bindings` já presente e `data` contendo o conteúdo de um arquivo de componente como `[]byte`:

```go
err := bindings.RegisterComponent("stat-tile", data)
```

A partir daí, ele é um componente como qualquer outro, e as visualizações abertas que o utilizam são redesenhadas. Isso também funciona em aplicativos compilados, permitindo que um plugin ou um LLM adicione conteúdo a um deles.

## Crie seu próprio tema

### Compare as aparências integradas

Há duas aparências integradas: `borealis` e `australis`. Para compará-las, selecione uma em **Aparência**, na guia **Projeto** do Inspetor. A tela muda imediatamente, enquanto os painéis do próprio Constructor permanecem como estão. Pressione **Salvar tudo** para registrá-la no arquivo da visualização; o aplicativo em execução acompanhará a alteração. Manualmente, use `theme.family` no início da visualização. Os modos claro e escuro fazem uma transição suave: experimente **Aparência** no aplicativo em execução.

@image{light="/assets/constructor/project-tab-light.webp" dark="/assets/constructor/project-tab-dark.webp" alt="A guia Projeto do Inspetor: a aparência, a cor primária e o raio dos cantos do tema, além de novas visualizações, componentes e temas" expand}

### Escreva seu próprio tema

Para criar seu próprio tema, selecione **Novo tema…** na guia Projeto, que abrirá o arquivo ao lado do design, ou crie um arquivo de tema. Em Go, `skins.ParseTheme` lê o mesmo formato, e `window.Theme` recebe o valor retornado. Para criar o arquivo pelo terminal:

```sh
wails3 edit new theme brand
```

Substitua todo o conteúdo de `views/themes/brand.theme.json` pelo seguinte:

```json
{
  "extends": "australis",
  "tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
  "dark": { "primary": "#a78bfa" },
  "metrics": { "buttonHeight": 40 }
}
```

### Aplique o tema

Selecione **Marca** em Aparência ou defina `"theme": { "family": "brand" }` na sua visualização e salve. Todos os controles acompanham a alteração porque um tema modifica os mesmos widgets em vez de substituí-los. Se um token estiver escrito incorretamente, o erro será informado junto com os nomes que você pode usar.

Um aplicativo também pode alterar o tema durante a execução, por exemplo, em uma tela de configurações, usando `page.SetFamily("brand")` na visualização carregada. Os controles mantêm seu estado.

Próximo: [Trabalhe com um agente de IA](/experimental/constructor/agents/).
