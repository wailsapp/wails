---
title: "Planos de fundo, importação do shadcn, movimento, janelas e builds"
description: "Planos de fundo, conversão de um frontend shadcn/ui, movimento, mais janelas e build de um projeto com views."
slug: "experimental/constructor/more"
sourcePath: "experimental/constructor/more.md"
---

## Planos de fundo em uma view

`background` aceita o mesmo que a propriedade CSS: cores, `linear-gradient(...)`, `radial-gradient(...)`,
`url(file)` e camadas desses elementos, com `background-size`, `background-repeat` e
`background-position` ao lado. Os tokens `var(--w-accent)` funcionam como pontos de parada e acompanham
uma mudança de tema:

<!-- view: background -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px", "border-radius": "16px",
  "background": "#102030 url(photo.jpg)",
  "background-size": "cover", "background-repeat": "no-repeat", "background-position": "center"
} }
```

O arquivo de uma imagem é localizado, incluído no pacote e monitorado da mesma forma que o `src` de um componente `image`; se ele não existir, o erro será informado em `background`. Uma imagem é posicionada como no CSS; portanto, sem
`background-size`, ela fica em seu tamanho natural e se repete. Um controle preenche a si próprio; portanto, um gradiente
ou uma imagem deve ser aplicado a um contêiner ao redor dele, e uma view indica isso. Em um `card` ou `dialog`,
`background` substitui somente o preenchimento. O tema visual mantém a borda, a sombra e os cantos.
`"overflow": "hidden"` mantém os elementos filhos dentro da caixa arredondada.

## Converter um frontend shadcn/ui

O FluidUI começou como um porte do [shadcn/ui](https://ui.shadcn.com), portanto a conversão de um frontend shadcn
é bastante direta. Se você já tiver um, dois comandos cuidam da parte mecânica. Eles usam um
projeto em `../my-app`; portanto, aponte-os para o seu:

```sh
# Colours and radius, including oklch values, for light and dark
wails3 edit import theme ../my-app/src/index.css my-app

# A JSON work list: every component, icon, Tailwind class and hook, and what each becomes
wails3 edit import shadcn ../my-app/src > conversion.json
```

Depois, forneça `conversion.json` a um agente com `AGENTS.md`. Tudo o que ele listar em
`missing` ainda não tem equivalente, e `useState`, `useEffect` e os manipuladores precisam
ser convertidos para Go.

## Adicionar movimento a uma view

Qualquer nó pode ter uma chave `motion`, que representa o mesmo movimento que em Go, nos mesmos widgets:

@image{light="/assets/constructor/motion-tab-light.webp" dark="/assets/constructor/motion-tab-dark.webp" alt="A guia Motion do Inspector para o botão Save: como ele entra e sai, o que faz ao passar o ponteiro e ao pressioná-lo, e sua temporização" expand}

```json
{
  "id": "card", "type": "card",
  "motion": {
    "preset": "fadeInUp",
    "exit": { "opacity": 0 },
    "hover": { "scale": 1.03 },
    "transition": { "duration": 0.4, "ease": "easeOut" }
  }
}
```

Ele também aceita `enter`, `tap`, `focus`, `exitPreset`, `effect`, como `iris`, e `states`
com um binding `state` para transformar gradualmente uma aparência em outra. `wails3 edit check` faz a validação, e
`wails3 edit list` imprime em `motion` os valores aceitos. Um shader personalizado só pode ser criado em Go.

### Navegar entre telas

Um nó **Pages**, no grupo Layout da Library, exibe uma de suas páginas por vez. Vincule seu
valor à mesma propriedade de um menu de navegação ou grupo de alternância; ao escolher um item,
a página muda. Selecione o nó de páginas em Layers e abra **Motion**. A seção **Scene**
reproduz a mudança na tela de desenho, fazendo os elementos correspondentes nas duas páginas voarem de uma
para a outra.

@image{light="/assets/constructor/scene-section-light.webp" dark="/assets/constructor/scene-section-dark.webp" alt="A seção Scene de um nó de páginas: de Home para Projects, Play e Back, uma barra de navegação temporal, as páginas deslizando para dentro de baixo para cima e os dois pares sugeridos, os títulos e os cartões" expand}

Ela sugere os pares com base no que são os componentes e onde estão, e não grava nada
até que você faça uma alteração. Desative um par, atribua a ele um ajuste, um esmaecimento ou um atraso, adicione um
par formado por um componente de cada página ou dê a qualquer componente uma entrada própria. Arraste a
barra de navegação temporal para manter a cena em um determinado momento. Selecione um componente em uma página; sua guia Motion
indica para onde ele voa e aceita uma chave de cena para emparelhá-lo pelo nome. Consulte
[Navegação entre telas](/experimental/fluidui/motion/scenes/).

## Adicionar outra janela

Cada view é uma janela. Escolha **Nova view…** na guia Project do Constructor ou execute
`wails3 edit new view billing`. Ambas as opções criam `views/billing.view.json` e
`views/billing.go`, e `main.go` não precisa ser alterado. O novo tipo exige compilação; portanto, um
aplicativo em execução será recompilado.

Para exibi-la, conecte um botão à ação integrada `open:billing`. A opção **Ao clicar…** de um botão
oferece todas as outras views; você também pode escrever isso no arquivo:

```json
{ "id": "billing", "type": "button", "props": { "label": "Billing" },
  "events": { "click": "open:billing" } }
```

Ela é aberta em sua própria janela e vem para a frente se já estiver visível. Em Go, chame
`OpenView("billing")` em uma view que esteja em uma janela. `main.go` exibe a primeira view da mesma forma
que exibe qualquer janela, com `Content: view.Content(page)` em `app.Window.NewFluidUIWindow`. Se você omitir
o título ou o tamanho nesse local, o valor virá do arquivo da view.

`wails3 edit --view billing.view.json` a abre no Constructor.

## Fazer o build de um projeto com views

Build e Package, na parte inferior do painel Deploy, correspondem a `wails3 build` e `wails3 package`. Suas
views, seus componentes e seus temas são incorporados ao aplicativo; portanto, ele não precisa de outros arquivos
e não monitora alterações. O Pipeline da página Deploy desenha as etapas do plano do
[Wake](/experimental/wake/), o sistema de build configurado por `wails.yaml`,
e as acompanha à medida que são executadas: clique em uma etapa concluída para ver o que ela produziu ou em uma etapa com falha
para saber o motivo.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="A página Deploy: o que Package produz, com Build e Package na parte inferior do painel, e o Pipeline" expand}

Quando um deles termina, o Console oferece **Abrir aplicativo compilado** para executá-lo, e a linha de status informa qual era o arquivo: depois de usar Package, o AppImage no Linux, o `.app` no macOS e o `.exe` no Windows. Se esta sessão usar renderização por software, o aplicativo também a usará, para que um computador já identificado como sem GPU não pergunte novamente. Caso contrário, ele será executado como seria a cópia de um cliente. **Revelar** seleciona o arquivo em um gerenciador de arquivos. Package também lista tudo o que produziu, com **Abrir** e **Revelar** para cada item. A opção Abrir em um `.deb` ou `.rpm` o encaminha ao programa responsável por instalar esses arquivos. O que Run compila permanece em `.wails/`, fora da lista. Apenas um comando é executado por vez; portanto, enquanto o aplicativo estiver em execução, Build e Package oferecem a opção de interrompê-lo primeiro.

Próximo: [Comandos do Constructor](/experimental/constructor/commands/).
