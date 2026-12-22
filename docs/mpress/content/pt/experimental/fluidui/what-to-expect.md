---
title: "Limitações conhecidas"
description: "O que o FluidUI ainda não faz."
slug: "experimental/fluidui/what-to-expect"
sourcePath: "experimental/fluidui/what-to-expect.md"
---

O FluidUI é experimental, e seus formatos de arquivo podem mudar.

## Limitações de edição e do kit de ferramentas

- **Listas em Go:** todas as linhas de `fluidui.List` e `fluidui.TableOf` têm a mesma altura: a do item mais alto exibido até então.
- **Combinação:** o Construtor representa um elemento Go como um espaço reservado e não edita interfaces criadas em Go. Não há como reverter após ejetar.
- **Desenho personalizado:** os componentes combinam controles existentes. Para desenhar por conta própria, `Widget` e `Renderer` são públicos, mas ainda não são estáveis.
- **Um novo estado exige Go:** um componente pode usar propriedades que sua aplicação já possui, mas adicionar uma nova exige editar o código Go e recompilar.

## Ambientes de desktop Linux

- **Linux sem sessão de desktop:** o GTK aguarda cerca de 25 segundos pelo portal do desktop quando nada consegue iniciá-lo, como ocorre via SSH ou em um servidor X básico. Por isso, o Construtor e cada execução de uma aplicação demoram esse tempo para abrir. Um ambiente de desktop inicia o portal, e ambos abrem em segundos.
- **Janelas translúcidas no Linux:** o ambiente de desktop desfoca o conteúdo atrás de uma janela translúcida somente quando o compositor oferece esse recurso, o que observamos no KDE Plasma 6.8 com GTK 4.24. Em outros ambientes, no GNOME ou em uma sessão X11, a barra lateral de uma dessas janelas aplica apenas uma tonalidade que deixa o desktop aparecer sem desfoque. O macOS exibe seu efeito de vidro fosco, e o Windows 11, seu efeito Mica. Consulte [A aparência de uma janela](/experimental/fluidui/windows/#how-a-window-looks).
- **Ícones da área de notificação no GNOME:** o GNOME não exibe ícones da área de notificação sem a extensão AppIndicator. Portanto, o ícone do modelo `fluid-tray` só aparece nesse ambiente depois que a extensão é instalada. O KDE os exibe sem alterações.
- **Atalhos globais no Wayland:** o ambiente de desktop pode recusar um atalho que funciona enquanto outra aplicação está em foco, como o registrado por `app.GlobalShortcut`, e só informa a recusa depois que a aplicação é iniciada, por meio de `ErrorHandler`. No KDE, em `wails3 dev`, ele é recusado com a mensagem "É necessário um ID de aplicação". O modelo `fluid-launcher` detecta isso; nesse caso, Esc encerra a aplicação em vez de ocultá-la, para que ela nunca permaneça oculta sem uma forma de recuperá-la.
- **Placas de vídeo NVIDIA:** com o driver da NVIDIA, uma aplicação FluidUI solicita ao GTK seu renderizador OpenGL, pois o renderizador Vulkan do GTK reduz pela metade a taxa de quadros de uma janela grande no Wayland. Se `GSK_RENDERER` já estiver definido quando a aplicação for iniciada, ele não será alterado; portanto, `GSK_RENDERER=vulkan` restaura a escolha do próprio GTK.

## Views, celulares e tablets

- **`dropzone` e `database-form`:** esses recursos ainda não são executados em uma view, por isso a Biblioteca não os oferece.
- **Celulares e tablets:** nada foi executado em um dispositivo Android até o momento. Em um iPhone, apenas a digitação e a instalação foram testadas: ainda não se observou a inicialização de uma aplicação instalada nele, e o recurso que mantém um campo livre do teclado ainda não foi executado nesse dispositivo. Girar um dispositivo Android remove a seleção de um campo, e o recurso de desfazer nele retrocede uma letra por vez. Uma janela flutuante do iPad sobre outras mantém branco o texto da barra de status. Apenas a primeira janela aparece, e uma view do sistema para conteúdo web dentro de uma janela FluidUI ainda não é exibida. Consulte [Celulares e tablets](/experimental/fluidui/mobile/).

## Assinatura no macOS

- **Assinatura:** `wails3 package` assina uma aplicação macOS de maneira ad hoc. Ela é executada no seu próprio Mac, mas outra pessoa que a receba verá uma caixa de diálogo intitulada "Não foi possível abrir", informando que a Apple não pôde verificar a aplicação, apenas com as opções **Mover para o Lixo** e **OK**. Em seguida, Ajustes do Sistema > Privacidade e Segurança lista a aplicação com um botão **Abrir Mesmo Assim**; observamos que esse botão é oferecido, mas não verificamos se pressioná-lo abre a aplicação. A solução real é usar um certificado Developer ID e a notarização: configure-os em `signing` e `notarization` no bloco `darwin` de `wails.yaml` e, em seguida, execute `wails3 sign`.

## GNOME no Wayland

- **Uma janela coberta para de desenhar.** O GNOME deixa de solicitar novos quadros a uma janela que não está visível. Por isso, uma ferramenta de automação MCP que precisa de um quadro, como uma captura de tela, não pode ser executada enquanto outra janela cobre a janela da aplicação. Primeiro, deixe-a visível.
- **`raise_window` não consegue trazer uma janela para a frente.** A prevenção de roubo de foco do GNOME recusa uma solicitação feita pela própria aplicação, então a janela permanece onde está.
- **A área de transferência é privada da sessão.** Na automação MCP, o que uma ferramenta copia ou cola permanece dentro da sessão por padrão e não afeta a área de transferência do desktop.

## Projetos antigos

### Taskfile e arquivos de build

Um projeto criado antes de os projetos nativos usarem o Wake possui um `Taskfile.yml` e um `build/config.yml`, e continua sendo compilado com eles: as páginas Build, Package, Run e Deploy continuam funcionando, e nada migra um projeto sem solicitação. Esses arquivos não são atualizados automaticamente. Portanto, se uma tarefa se comportar de forma diferente do descrito neste guia, compare-os com os arquivos anteriores de `wails3 init`.

`wails3 migrate`, que só está disponível quando `WAILS_EXP_USE_WAKE=1` está definido, ainda não migra esse tipo de projeto: ele considera o Taskfile nativo como personalizado e orienta você a mantê-lo.
Para migrá-lo manualmente, crie um novo projeto com `wails3 init`, copie para ele seus `main.go`, `views/` e imagens, bem como seu nome e sua versão.

A seguir: [Planos de fundo](/experimental/fluidui/backgrounds/).
