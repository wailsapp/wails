---
title: "Componentes"
description: "Todos os componentes do FluidUI, com imagem, exemplo e API."
slug: "experimental/fluidui/reference/components"
sourcePath: "experimental/fluidui/reference/components/index.md"
---

Todos os componentes estão no pacote `github.com/wailsapp/wails/v3/pkg/fluidui` e têm a aparência correta em
todos os temas. Cada página mostra o componente em execução, o código Go que o criou e sua API. Para ver
todos de uma vez, crie a [galeria de componentes](/experimental/fluidui/components/).

## Ações

@cards{cols="3"}
[Botão](/experimental/fluidui/reference/components/button/)
![Sete botões: Padrão, Secundário, Contorno, Fantasma, Destrutivo, um Link exibido como texto colorido e um botão Desabilitado esmaecido; depois, uma linha de botões com ícones e um texto informando quantas vezes um deles foi pressionado](/assets/fluidui/reference/button-dark.webp?theme=dark)
![Sete botões: Padrão, Secundário, Contorno, Fantasma, Destrutivo, um Link exibido como texto colorido e um botão Desabilitado esmaecido; depois, uma linha de botões com ícones e um texto informando quantas vezes um deles foi pressionado](/assets/fluidui/reference/button-light.webp?theme=light)
---
[Grupo de botões](/experimental/fluidui/reference/components/button-group/)
![Uma linha unida de três botões secundários, Lista, Grade e Quadro, com separadores finos; um segundo grupo unido com o rótulo Zoom e dois botões somente com ícones; e o texto Escolha um layout](/assets/fluidui/reference/button-group-dark.webp?theme=dark)
![Uma linha unida de três botões secundários, Lista, Grade e Quadro, com separadores finos; um segundo grupo unido com o rótulo Zoom e dois botões somente com ícones; e o texto Escolha um layout](/assets/fluidui/reference/button-group-light.webp?theme=light)
---
[Botão de alternância](/experimental/fluidui/reference/components/toggle/)
![Três botões de alternância contornados em uma linha: Negrito, Itálico (pressionado) e Sublinhado somente com ícone, acima do texto Negrito está desativado](/assets/fluidui/reference/toggle-dark.webp?theme=dark)
![Três botões de alternância contornados em uma linha: Negrito, Itálico (pressionado) e Sublinhado somente com ícone, acima do texto Negrito está desativado](/assets/fluidui/reference/toggle-light.webp?theme=light)
---
[Grupo de botões de alternância](/experimental/fluidui/reference/components/toggle-group/)
![Uma linha unida de três botões de alternância contornados com ícones: Esquerda (pressionado e realçado), Centro e Direita, acima do texto Alinhamento: esquerda; e uma segunda linha com Negrito, Itálico e Sublinhado, com Negrito e Itálico pressionados](/assets/fluidui/reference/toggle-group-dark.webp?theme=dark)
![Uma linha unida de três botões de alternância contornados com ícones: Esquerda (pressionado e realçado), Centro e Direita, acima do texto Alinhamento: esquerda; e uma segunda linha com Negrito, Itálico e Sublinhado, com Negrito e Itálico pressionados](/assets/fluidui/reference/toggle-group-light.webp?theme=light)
---
[Manter pressionado para confirmar](/experimental/fluidui/reference/components/hold-to-confirm/)
![Um botão vermelho Excluir projeto acima do texto Mantenha pressionado para excluir](/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark)
![Um botão vermelho Excluir projeto acima do texto Mantenha pressionado para excluir](/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light)
@end

## Formulários

@cards{cols="3"}
[Campo de entrada](/experimental/fluidui/reference/components/input/)
![Um campo de texto com o rótulo Seu nome e o placeholder Ada Lovelace, uma saudação abaixo dele e um campo de e-mail rotulado contendo ada@example, contornado em vermelho por ser inválido](/assets/fluidui/reference/input-dark.webp?theme=dark)
![Um campo de texto com o rótulo Seu nome e o placeholder Ada Lovelace, uma saudação abaixo dele e um campo de e-mail rotulado contendo ada@example, contornado em vermelho por ser inválido](/assets/fluidui/reference/input-light.webp?theme=light)
---
[Rótulo](/experimental/fluidui/reference/components/label/)
![O rótulo Endereço de e-mail acima de um campo de texto vazio com o placeholder name@example.com](/assets/fluidui/reference/label-dark.webp?theme=dark)
![O rótulo Endereço de e-mail acima de um campo de texto vazio com o placeholder name@example.com](/assets/fluidui/reference/label-light.webp?theme=light)
---
[Campo](/experimental/fluidui/reference/components/field/)
![Três campos: E-mail, com um asterisco indicando obrigatoriedade, um campo de entrada e uma descrição abaixo; Nome de usuário, com um campo de entrada contornado em vermelho e uma mensagem vermelha abaixo; e Notificações, com um interruptor ao lado do rótulo](/assets/fluidui/reference/field-dark.webp?theme=dark)
![Três campos: E-mail, com um asterisco indicando obrigatoriedade, um campo de entrada e uma descrição abaixo; Nome de usuário, com um campo de entrada contornado em vermelho e uma mensagem vermelha abaixo; e Notificações, com um interruptor ao lado do rótulo](/assets/fluidui/reference/field-light.webp?theme=light)
---
[Área de texto](/experimental/fluidui/reference/components/textarea/)
![Uma área de texto com o rótulo Mensagem, texto de placeholder e um canto para redimensionamento, com um texto abaixo informando 0 caracteres](/assets/fluidui/reference/textarea-dark.webp?theme=dark)
![Uma área de texto com o rótulo Mensagem, texto de placeholder e um canto para redimensionamento, com um texto abaixo informando 0 caracteres](/assets/fluidui/reference/textarea-light.webp?theme=light)
---
[Grupo de entrada](/experimental/fluidui/reference/components/input-group/)
![Um único controle unido, com o texto https:// à esquerda, um campo de entrada com o placeholder example.com e um botão Ir à direita, acima do texto Digite um endereço](/assets/fluidui/reference/input-group-dark.webp?theme=dark)
![Um único controle unido, com o texto https:// à esquerda, um campo de entrada com o placeholder example.com e um botão Ir à direita, acima do texto Digite um endereço](/assets/fluidui/reference/input-group-light.webp?theme=light)
---
[Entrada numérica](/experimental/fluidui/reference/components/number-input/)
![Dois campos de entrada numérica: o primeiro exibe 240 com uma lista suspensa da unidade px, e o segundo exibe 0.3 com o sufixo s, acima do texto Largura: 240px](/assets/fluidui/reference/number-input-dark.webp?theme=dark)
![Dois campos de entrada numérica: o primeiro exibe 240 com uma lista suspensa da unidade px, e o segundo exibe 0.3 com o sufixo s, acima do texto Largura: 240px](/assets/fluidui/reference/number-input-light.webp?theme=light)
---
[Campo de pesquisa](/experimental/fluidui/reference/components/search-field/)
![Um campo de pesquisa com um ícone de lupa, o placeholder Localizar um arquivo e setas para o item anterior e o próximo à direita, acima de uma linha de status indicando 5 arquivos](/assets/fluidui/reference/search-field-dark.webp?theme=dark)
![Um campo de pesquisa com um ícone de lupa, o placeholder Localizar um arquivo e setas para o item anterior e o próximo à direita, acima de uma linha de status indicando 5 arquivos](/assets/fluidui/reference/search-field-light.webp?theme=light)
---
[Entrada de OTP](/experimental/fluidui/reference/components/input-otp/)
![Seis células de código em dois grupos de três, com 4, 2 e 8 nas três primeiras, acima do texto Digite o código de seis dígitos](/assets/fluidui/reference/input-otp-dark.webp?theme=dark)
![Seis células de código em dois grupos de três, com 4, 2 e 8 nas três primeiras, acima do texto Digite o código de seis dígitos](/assets/fluidui/reference/input-otp-light.webp?theme=light)
---
[Entrada de tags](/experimental/fluidui/reference/components/tag-input/)
![Um campo Tópicos com uma descrição abaixo do rótulo e três tags, go, gpu e desktop, cada uma com um botão para removê-la, seguidas por uma caixa vazia para adicionar outra](/assets/fluidui/reference/tag-input-dark.webp?theme=dark)
![Um campo Tópicos com uma descrição abaixo do rótulo e três tags, go, gpu e desktop, cada uma com um botão para removê-la, seguidas por uma caixa vazia para adicionar outra](/assets/fluidui/reference/tag-input-light.webp?theme=light)
---
[Caixa de seleção](/experimental/fluidui/reference/components/checkbox/)
![Três caixas de seleção rotuladas: Aceitar os termos e condições, desmarcada; Enviar novidades do produto, marcada; e Selecionar tudo, com um traço indicando o estado indeterminado, acima de um botão Continuar esmaecido](/assets/fluidui/reference/checkbox-dark.webp?theme=dark)
![Três caixas de seleção rotuladas: Aceitar os termos e condições, desmarcada; Enviar novidades do produto, marcada; e Selecionar tudo, com um traço indicando o estado indeterminado, acima de um botão Continuar esmaecido](/assets/fluidui/reference/checkbox-light.webp?theme=light)
---
[Interruptor](/experimental/fluidui/reference/components/switch/)
![Um interruptor desativado com o rótulo Modo avião, o texto Modo avião está desativado e um segundo interruptor ativado com o rótulo Wi-Fi](/assets/fluidui/reference/switch-dark.webp?theme=dark)
![Um interruptor desativado com o rótulo Modo avião, o texto Modo avião está desativado e um segundo interruptor ativado com o rótulo Wi-Fi](/assets/fluidui/reference/switch-light.webp?theme=light)
---
[Grupo de botões de opção](/experimental/fluidui/reference/components/radio-group/)
![Quatro opções: Starter (selecionada), Pro, Team e Enterprise esmaecida, acima do texto Plano: Starter](/assets/fluidui/reference/radio-group-dark.webp?theme=dark)
![Quatro opções: Starter (selecionada), Pro, Team e Enterprise esmaecida, acima do texto Plano: Starter](/assets/fluidui/reference/radio-group-light.webp?theme=light)
---
[Seletor](/experimental/fluidui/reference/components/select/)
![Um seletor exibindo Banana, com a janela pop-up aberta abaixo e listando Maçã, Banana (marcada), Cereja e Uva](/assets/fluidui/reference/select-dark.webp?theme=dark)
![Um seletor exibindo Banana, com a janela pop-up aberta abaixo e listando Maçã, Banana (marcada), Cereja e Uva](/assets/fluidui/reference/select-light.webp?theme=light)
---
[Seletor nativo](/experimental/fluidui/reference/components/native-select/)
![Uma caixa de lista suspensa com o placeholder Escolha um idioma e uma seta, acima do texto Selecione um idioma](/assets/fluidui/reference/native-select-dark.webp?theme=dark)
![Uma caixa de lista suspensa com o placeholder Escolha um idioma e uma seta, acima do texto Selecione um idioma](/assets/fluidui/reference/native-select-light.webp?theme=light)
---
[Caixa de combinação](/experimental/fluidui/reference/components/combobox/)
![Uma caixa de combinação com o placeholder Pesquise um framework e a lista aberta abaixo, exibindo Wails, Gio, Ebitengine e Fyne](/assets/fluidui/reference/combobox-dark.webp?theme=dark)
![Uma caixa de combinação com o placeholder Pesquise um framework e a lista aberta abaixo, exibindo Wails, Gio, Ebitengine e Fyne](/assets/fluidui/reference/combobox-light.webp?theme=light)
---
[Controle deslizante](/experimental/fluidui/reference/components/slider/)
![Dois controles deslizantes horizontais, o primeiro em 40 de 100, com a linha Volume: 40 abaixo dele, e o segundo um pouco antes do primeiro terço de sua trilha](/assets/fluidui/reference/slider-dark.webp?theme=dark)
![Dois controles deslizantes horizontais, o primeiro em 40 de 100, com a linha Volume: 40 abaixo dele, e o segundo um pouco antes do primeiro terço de sua trilha](/assets/fluidui/reference/slider-light.webp?theme=light)
---
[Controle giratório](/experimental/fluidui/reference/components/dial/)
![Um controle giratório redondo ajustado ao meio, ao lado do texto Tamanho do pincel: 50](/assets/fluidui/reference/dial-dark.webp?theme=dark)
![Um controle giratório redondo ajustado ao meio, ao lado do texto Tamanho do pincel: 50](/assets/fluidui/reference/dial-light.webp?theme=light)
---
[Seletor de data](/experimental/fluidui/reference/components/date-picker/)
![Um botão com o texto Escolher uma data de vencimento e um calendário pop-up aberto abaixo dele, exibindo outubro de 2026, acima da linha Nenhuma data escolhida](/assets/fluidui/reference/date-picker-dark.webp?theme=dark)
![Um botão com o texto Escolher uma data de vencimento e um calendário pop-up aberto abaixo dele, exibindo outubro de 2026, acima da linha Nenhuma data escolhida](/assets/fluidui/reference/date-picker-light.webp?theme=light)
---
[Calendário](/experimental/fluidui/reference/components/calendar/)
![Um calendário de outubro de 2026 com menus suspensos de mês e ano e os dias 12 a 16 destacados como um intervalo, acima da linha Escolher um intervalo](/assets/fluidui/reference/calendar-dark.webp?theme=dark)
![Um calendário de outubro de 2026 com menus suspensos de mês e ano e os dias 12 a 16 destacados como um intervalo, acima da linha Escolher um intervalo](/assets/fluidui/reference/calendar-light.webp?theme=light)
---
[Seletor de horário](/experimental/fluidui/reference/components/time-picker/)
![Um campo de horário exibindo 07:30, acima da linha Alarme às 07:30](/assets/fluidui/reference/time-picker-dark.webp?theme=dark)
![Um campo de horário exibindo 07:30, acima da linha Alarme às 07:30](/assets/fluidui/reference/time-picker-light.webp?theme=light)
---
[Seletor de cores](/experimental/fluidui/reference/components/color-picker/)
![Um seletor de cores com um quadrado de saturação roxo, um controle deslizante de matiz e um campo hexadecimal exibindo 7C3AED, acima da linha Destaque #7C3AED](/assets/fluidui/reference/color-picker-dark.webp?theme=dark)
![Um seletor de cores com um quadrado de saturação roxo, um controle deslizante de matiz e um campo hexadecimal exibindo 7C3AED, acima da linha Destaque #7C3AED](/assets/fluidui/reference/color-picker-light.webp?theme=light)
@end

## Exibição

@cards{cols="3"}
[Texto](/experimental/fluidui/reference/components/text/)
![Três linhas de texto: uma frase sem formatação, uma linha maior em negrito e uma linha longa truncada com reticências](/assets/fluidui/reference/text-dark.webp?theme=dark)
![Três linhas de texto: uma frase sem formatação, uma linha maior em negrito e uma linha longa truncada com reticências](/assets/fluidui/reference/text-light.webp?theme=light)
---
[Tipografia](/experimental/fluidui/reference/components/typography/)
![Um título grande, um título de seção menor, um parágrafo introdutório, texto do corpo, uma citação recuada e uma observação em tom suave, do maior para o menor](/assets/fluidui/reference/typography-dark.webp?theme=dark)
![Um título grande, um título de seção menor, um parágrafo introdutório, texto do corpo, uma citação recuada e uma observação em tom suave, do maior para o menor](/assets/fluidui/reference/typography-light.webp?theme=light)
---
[Selo](/experimental/fluidui/reference/components/badge/)
![Uma fileira de quatro selos, Padrão, Secundário, Contorno e Destrutivo, acima de uma fileira de três selos coloridos: Enviado em verde, Em análise em âmbar e Beta em roxo](/assets/fluidui/reference/badge-dark.webp?theme=dark)
![Uma fileira de quatro selos, Padrão, Secundário, Contorno e Destrutivo, acima de uma fileira de três selos coloridos: Enviado em verde, Em análise em âmbar e Beta em roxo](/assets/fluidui/reference/badge-light.webp?theme=light)
---
[Avatar](/experimental/fluidui/reference/components/avatar/)
![Três avatares redondos de tamanhos crescentes exibindo as iniciais MK, AL e JR](/assets/fluidui/reference/avatar-dark.webp?theme=dark)
![Três avatares redondos de tamanhos crescentes exibindo as iniciais MK, AL e JR](/assets/fluidui/reference/avatar-light.webp?theme=light)
---
[Grupo de avatares](/experimental/fluidui/reference/components/avatar-group/)
![Uma pilha sobreposta de quatro círculos, três com iniciais e um quarto exibindo +3, acima de uma fileira de três avatares maiores separados](/assets/fluidui/reference/avatar-group-dark.webp?theme=dark)
![Uma pilha sobreposta de quatro círculos, três com iniciais e um quarto exibindo +3, acima de uma fileira de três avatares maiores separados](/assets/fluidui/reference/avatar-group-light.webp?theme=light)
---
[Tecla do teclado](/experimental/fluidui/reference/components/kbd/)
![Duas linhas de texto, cada uma seguida por teclas: Salvar com Ctrl e S, e Paleta de comandos com as teclas Command, Shift e P](/assets/fluidui/reference/kbd-dark.webp?theme=dark)
![Duas linhas de texto, cada uma seguida por teclas: Salvar com Ctrl e S, e Paleta de comandos com as teclas Command, Shift e P](/assets/fluidui/reference/kbd-light.webp?theme=light)
---
[Ícone](/experimental/fluidui/reference/components/icon/)
![Quatro ícones em uma fileira: uma lupa, um coração vermelho, uma engrenagem de traço fino e uma estrela maior](/assets/fluidui/reference/icon-dark.webp?theme=dark)
![Quatro ícones em uma fileira: uma lupa, um coração vermelho, uma engrenagem de traço fino e uma estrela maior](/assets/fluidui/reference/icon-light.webp?theme=light)
---
[Imagem](/experimental/fluidui/reference/components/image/)
![Uma imagem com gradiente azul, roxo e verde-azulado, desenhada duas vezes com cantos arredondados: uma como um retângulo largo de 16:9 e outra como um quadrado, ambas cortadas para preencher, e ao lado delas um SVG de um círculo roxo com uma marca de seleção branca](/assets/fluidui/reference/image-dark.webp?theme=dark)
![Uma imagem com gradiente azul, roxo e verde-azulado, desenhada duas vezes com cantos arredondados: uma como um retângulo largo de 16:9 e outra como um quadrado, ambas cortadas para preencher, e ao lado delas um SVG de um círculo roxo com uma marca de seleção branca](/assets/fluidui/reference/image-light.webp?theme=light)
---
[Desenho personalizado](/experimental/fluidui/reference/components/custom/)
![Três barras identificadas: Armazenamento, 72% usado; Memória, 35% usada; e Bateria, 90% restante. Cada uma tem uma trilha cinza arredondada, preenchida com a cor de destaque na proporção correspondente](/assets/fluidui/reference/custom-dark.webp?theme=dark)
![Três barras identificadas: Armazenamento, 72% usado; Memória, 35% usada; e Bateria, 90% restante. Cada uma tem uma trilha cinza arredondada, preenchida com a cor de destaque na proporção correspondente](/assets/fluidui/reference/custom-light.webp?theme=light)
---
[Separador](/experimental/fluidui/reference/components/separator/)
![Um título e um slogan, uma linha horizontal e, abaixo dela, três links, Documentação, Código-fonte e Blog, divididos por linhas verticais curtas](/assets/fluidui/reference/separator-dark.webp?theme=dark)
![Um título e um slogan, uma linha horizontal e, abaixo dela, três links, Documentação, Código-fonte e Blog, divididos por linhas verticais curtas](/assets/fluidui/reference/separator-light.webp?theme=light)
---
[Esqueleto](/experimental/fluidui/reference/components/skeleton/)
![Um círculo cinza com duas barras cinza de comprimentos diferentes ao lado, formando o esboço de um avatar com título e subtítulo](/assets/fluidui/reference/skeleton-dark.webp?theme=dark)
![Um círculo cinza com duas barras cinza de comprimentos diferentes ao lado, formando o esboço de um avatar com título e subtítulo](/assets/fluidui/reference/skeleton-light.webp?theme=light)
---
[Indicador giratório](/experimental/fluidui/reference/components/spinner/)
![Um pequeno indicador giratório ao lado do texto Sincronizando sua biblioteca](/assets/fluidui/reference/spinner-dark.webp?theme=dark)
![Um pequeno indicador giratório ao lado do texto Sincronizando sua biblioteca](/assets/fluidui/reference/spinner-light.webp?theme=light)
---
[Progresso](/experimental/fluidui/reference/components/progress/)
![Duas barras de progresso com legendas: Enviando fotos, em 60 por cento, parcialmente preenchida, e Backup concluído, preenchida até o fim](/assets/fluidui/reference/progress-dark.webp?theme=dark)
![Duas barras de progresso com legendas: Enviando fotos, em 60 por cento, parcialmente preenchida, e Backup concluído, preenchida até o fim](/assets/fluidui/reference/progress-light.webp?theme=light)
---
[Ponto de status](/experimental/fluidui/reference/components/status-dot/)
![Quatro linhas, cada uma com um ponto colorido e um rótulo: um ponto âmbar para Compilação em andamento, verde para Testes aprovados, vermelho para Falha na implantação e cinza para Agente offline](/assets/fluidui/reference/status-dot-dark.webp?theme=dark)
![Quatro linhas, cada uma com um ponto colorido e um rótulo: um ponto âmbar para Compilação em andamento, verde para Testes aprovados, vermelho para Falha na implantação e cinza para Agente offline](/assets/fluidui/reference/status-dot-light.webp?theme=light)
---
[Alerta](/experimental/fluidui/reference/components/alert/)
![Dois banners com borda: Alterações salvas com uma descrição e Não foi possível conectar no estilo destrutivo vermelho](/assets/fluidui/reference/alert-dark.webp?theme=dark)
![Dois banners com borda: Alterações salvas com uma descrição e Não foi possível conectar no estilo destrutivo vermelho](/assets/fluidui/reference/alert-light.webp?theme=light)
---
[Notificação](/experimental/fluidui/reference/components/notification/)
![Três cartões de notificação empilhados: Atualização pronta como informação, Envio concluído como sucesso e Armazenamento quase cheio como aviso, cada um com um símbolo e um botão para dispensar](/assets/fluidui/reference/notification-dark.webp?theme=dark)
![Três cartões de notificação empilhados: Atualização pronta como informação, Envio concluído como sucesso e Armazenamento quase cheio como aviso, cada um com um símbolo e um botão para dispensar](/assets/fluidui/reference/notification-light.webp?theme=light)
---
[Estado vazio](/experimental/fluidui/reference/components/empty/)
![Um ícone de pasta acima do título Ainda não há projetos, uma linha de descrição e um botão Criar projeto, todos centralizados](/assets/fluidui/reference/empty-dark.webp?theme=dark)
![Um ícone de pasta acima do título Ainda não há projetos, uma linha de descrição e um botão Criar projeto, todos centralizados](/assets/fluidui/reference/empty-light.webp?theme=light)
---
[Cartão](/experimental/fluidui/reference/components/card/)
![Um cartão intitulado Plano para equipes, com um selo Popular à direita, uma descrição, um preço, uma linha sobre licenças e um botão Escolher plano](/assets/fluidui/reference/card-dark.webp?theme=dark)
![Um cartão intitulado Plano para equipes, com um selo Popular à direita, uma descrição, um preço, uma linha sobre licenças e um botão Escolher plano](/assets/fluidui/reference/card-light.webp?theme=light)
---
[Item](/experimental/fluidui/reference/components/item/)
![Duas linhas de lista: Documentação, com um ícone e um contorno, e Notas de versão, sem ícone nem contorno](/assets/fluidui/reference/item-dark.webp?theme=dark)
![Duas linhas de lista: Documentação, com um ícone e um contorno, e Notas de versão, sem ícone nem contorno](/assets/fluidui/reference/item-light.webp?theme=light)
---
[Proporção](/experimental/fluidui/reference/components/aspect-ratio/)
![Um cartão com o texto 16 : 9, mais largo do que alto, na proporção de 16 para 9](/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark)
![Um cartão com o texto 16 : 9, mais largo do que alto, na proporção de 16 para 9](/assets/fluidui/reference/aspect-ratio-light.webp?theme=light)
@end

## Sobreposições e menus

@cards{cols="3"}
[Caixa de diálogo](/experimental/fluidui/reference/components/dialog/)
![Uma caixa de diálogo aberta intitulada Editar perfil, com uma descrição, um campo de texto e um botão Concluir, sobre uma janela escurecida com o botão Abrir caixa de diálogo que a abriu](/assets/fluidui/reference/dialog-dark.webp?theme=dark)
![Uma caixa de diálogo aberta intitulada Editar perfil, com uma descrição, um campo de texto e um botão Concluir, sobre uma janela escurecida com o botão Abrir caixa de diálogo que a abriu](/assets/fluidui/reference/dialog-light.webp?theme=light)
---
[Caixa de diálogo de alerta](/experimental/fluidui/reference/components/alert-dialog/)
![Uma caixa de diálogo de alerta aberta perguntando Excluir este projeto?, com um aviso de que a ação não pode ser desfeita e os botões Cancelar e Excluir, sobre uma janela escurecida com um botão Excluir projeto](/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark)
![Uma caixa de diálogo de alerta aberta perguntando Excluir este projeto?, com um aviso de que a ação não pode ser desfeita e os botões Cancelar e Excluir, sobre uma janela escurecida com um botão Excluir projeto](/assets/fluidui/reference/alert-dialog-light.webp?theme=light)
---
[Painel lateral](/experimental/fluidui/reference/components/sheet/)
![Um painel aberto na borda direita, intitulado Configurações, com uma descrição, um campo de nome de exibição, um controle ativado de Notificações por e-mail e um botão Salvar alterações, sobre uma janela escurecida](/assets/fluidui/reference/sheet-dark.webp?theme=dark)
![Um painel aberto na borda direita, intitulado Configurações, com uma descrição, um campo de nome de exibição, um controle ativado de Notificações por e-mail e um botão Salvar alterações, sobre uma janela escurecida](/assets/fluidui/reference/sheet-light.webp?theme=light)
---
[Gaveta](/experimental/fluidui/reference/components/drawer/)
![Uma gaveta aberta na parte inferior da janela, com uma alça de arrastar, o título Meta diária de movimento, uma descrição, um controle deslizante e um botão Concluir, sobre uma janela escurecida](/assets/fluidui/reference/drawer-dark.webp?theme=dark)
![Uma gaveta aberta na parte inferior da janela, com uma alça de arrastar, o título Meta diária de movimento, uma descrição, um controle deslizante e um botão Concluir, sobre uma janela escurecida](/assets/fluidui/reference/drawer-light.webp?theme=light)
---
[Popover](/experimental/fluidui/reference/components/popover/)
![Um popover aberto sob um botão Dimensões, com o título Dimensões, uma dica em tom discreto e dois campos para largura e altura](/assets/fluidui/reference/popover-dark.webp?theme=dark)
![Um popover aberto sob um botão Dimensões, com o título Dimensões, uma dica em tom discreto e dois campos para largura e altura](/assets/fluidui/reference/popover-light.webp?theme=light)
---
[Dica de ferramenta](/experimental/fluidui/reference/components/tooltip/)
![Um botão Salvar com uma pequena dica abaixo, alinhada à borda esquerda do botão, com o texto Salvar o documento (Ctrl+S), ao lado de um botão Compartilhar](/assets/fluidui/reference/tooltip-dark.webp?theme=dark)
![Um botão Salvar com uma pequena dica abaixo, alinhada à borda esquerda do botão, com o texto Salvar o documento (Ctrl+S), ao lado de um botão Compartilhar](/assets/fluidui/reference/tooltip-light.webp?theme=light)
---
[Cartão ao passar o mouse](/experimental/fluidui/reference/components/hover-card/)
![Uma linha com o texto Lançado por e um link @wails, com um cartão aberto abaixo do link, intitulado A equipe do Wails e com uma breve descrição](/assets/fluidui/reference/hover-card-dark.webp?theme=dark)
![Uma linha com o texto Lançado por e um link @wails, com um cartão aberto abaixo do link, intitulado A equipe do Wails e com uma breve descrição](/assets/fluidui/reference/hover-card-light.webp?theme=light)
---
[Notificação temporária](/experimental/fluidui/reference/components/toast/)
![Uma janela com os botões Salvar e Falhar e, no canto inferior direito, dois cartões de notificação: Alterações salvas, com os botões Desfazer e Fechar, e um cartão vermelho Não foi possível salvar](/assets/fluidui/reference/toast-dark.webp?theme=dark)
![Uma janela com os botões Salvar e Falhar e, no canto inferior direito, dois cartões de notificação: Alterações salvas, com os botões Desfazer e Fechar, e um cartão vermelho Não foi possível salvar](/assets/fluidui/reference/toast-light.webp?theme=light)
---
[Menu suspenso](/experimental/fluidui/reference/components/dropdown-menu/)
![Um menu aberto sob um botão Minha conta, listando Perfil com um atalho, Cobrança, um separador, a opção Exibição compacta marcada e Ajuda com uma seta de submenu](/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark)
![Um menu aberto sob um botão Minha conta, listando Perfil com um atalho, Cobrança, um separador, a opção Exibição compacta marcada e Ajuda com uma seta de submenu](/assets/fluidui/reference/dropdown-menu-light.webp?theme=light)
---
[Menu de contexto](/experimental/fluidui/reference/components/context-menu/)
![Uma linha de arquivo chamada Quarterly report.pdf, com um menu aberto ao lado listando Abrir, Renomear, um separador e Mover para a lixeira em vermelho](/assets/fluidui/reference/context-menu-dark.webp?theme=dark)
![Uma linha de arquivo chamada Quarterly report.pdf, com um menu aberto ao lado listando Abrir, Renomear, um separador e Mover para a lixeira em vermelho](/assets/fluidui/reference/context-menu-light.webp?theme=light)
---
[Comando](/experimental/fluidui/reference/components/command/)
![Uma paleta de comandos com uma caixa de pesquisa contendo Digite um comando ou pesquise e dois grupos de ações, Arquivo e Exibir, com o atalho de teclado de cada ação](/assets/fluidui/reference/command-dark.webp?theme=dark)
![Uma paleta de comandos com uma caixa de pesquisa contendo Digite um comando ou pesquise e dois grupos de ações, Arquivo e Exibir, com o atalho de teclado de cada ação](/assets/fluidui/reference/command-light.webp?theme=light)
---
[Barra de menus](/experimental/fluidui/reference/components/menubar/)
![Uma linha com o texto Última ação: nenhuma acima de uma barra de menus com Arquivo, Editar e Exibir, e o menu Arquivo aberto abaixo dela, listando Nova janela, Abrir, um separador e Sair, cada item com um atalho](/assets/fluidui/reference/menubar-dark.webp?theme=dark)
![Uma linha com o texto Última ação: nenhuma acima de uma barra de menus com Arquivo, Editar e Exibir, e o menu Arquivo aberto abaixo dela, listando Nova janela, Abrir, um separador e Sair, cada item com um atalho](/assets/fluidui/reference/menubar-light.webp?theme=light)
@end

## Navegação

@cards{cols="3"}
[Abas](/experimental/fluidui/reference/components/tabs/)
![Uma linha de três abas, Conta, Senha e Cobrança, esta última esmaecida, com a aba Conta selecionada e, abaixo, seu cartão contendo um campo de nome de exibição](/assets/fluidui/reference/tabs-dark.webp?theme=dark)
![Uma linha de três abas, Conta, Senha e Cobrança, esta última esmaecida, com a aba Conta selecionada e, abaixo, seu cartão contendo um campo de nome de exibição](/assets/fluidui/reference/tabs-light.webp?theme=light)
---
[Acordeão](/experimental/fluidui/reference/components/accordion/)
![Uma lista de três perguntas com setas de expansão; a primeira, sobre envio, está aberta e mostra a resposta, enquanto as outras duas estão fechadas](/assets/fluidui/reference/accordion-dark.webp?theme=dark)
![Uma lista de três perguntas com setas de expansão; a primeira, sobre envio, está aberta e mostra a resposta, enquanto as outras duas estão fechadas](/assets/fluidui/reference/accordion-light.webp?theme=light)
---
[Recolhível](/experimental/fluidui/reference/components/collapsible/)
![Um botão contornado com o rótulo Mostrar arquivos alterados e um ícone de expansão e, abaixo dele, uma lista aberta com três nomes de arquivo](/assets/fluidui/reference/collapsible-dark.webp?theme=dark)
![Um botão contornado com o rótulo Mostrar arquivos alterados e um ícone de expansão e, abaixo dele, uma lista aberta com três nomes de arquivo](/assets/fluidui/reference/collapsible-light.webp?theme=light)
---
[Trilha de navegação](/experimental/fluidui/reference/components/breadcrumb/)
![Uma trilha com Início, Componentes e Trilha de navegação separados por setas, com o último item em texto destacado, acima de uma linha que orienta a clicar em um item da trilha](/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark)
![Uma trilha com Início, Componentes e Trilha de navegação separados por setas, com o último item em texto destacado, acima de uma linha que orienta a clicar em um item da trilha](/assets/fluidui/reference/breadcrumb-light.webp?theme=light)
---
[Barra de caminho](/experimental/fluidui/reference/components/path-bar/)
![Uma trilha de cinco etapas, Início, Projetos, website, assets e images, separadas por setas, com a última etapa destacada, acima de uma linha que orienta a clicar em uma pasta](/assets/fluidui/reference/path-bar-dark.webp?theme=dark)
![Uma trilha de cinco etapas, Início, Projetos, website, assets e images, separadas por setas, com a última etapa destacada, acima de uma linha que orienta a clicar em uma pasta](/assets/fluidui/reference/path-bar-light.webp?theme=light)
---
[Paginação](/experimental/fluidui/reference/components/pagination/)
![Uma linha de números de página de 1 a 12, com a página 4 contornada como a página atual, acima de uma linha com o texto Página 4 de 12](/assets/fluidui/reference/pagination-dark.webp?theme=dark)
![Uma linha de números de página de 1 a 12, com a página 4 contornada como a página atual, acima de uma linha com o texto Página 4 de 12](/assets/fluidui/reference/pagination-light.webp?theme=light)
---
[Menu de navegação](/experimental/fluidui/reference/components/navigation-menu/)
![Uma barra de menus com Guias, Componentes e Registro de alterações; o pop-up de Guias está aberto abaixo dela, com o título Conheça o kit de ferramentas e dois botões sem preenchimento, Instalação e Primeiro aplicativo](/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark)
![Uma barra de menus com Guias, Componentes e Registro de alterações; o pop-up de Guias está aberto abaixo dela, com o título Conheça o kit de ferramentas e dois botões sem preenchimento, Instalação e Primeiro aplicativo](/assets/fluidui/reference/navigation-menu-light.webp?theme=light)
---
[Barra lateral](/experimental/fluidui/reference/components/sidebar/)
![Uma barra lateral alta com o título Acme, listando Caixa de entrada, Projetos, Calendário e Configurações, com Caixa de entrada ativa e um rodapé indicando Conectado como Alex, ao lado de uma linha de texto que orienta a escolher um destino](/assets/fluidui/reference/sidebar-dark.webp?theme=dark)
![Uma barra lateral alta com o título Acme, listando Caixa de entrada, Projetos, Calendário e Configurações, com Caixa de entrada ativa e um rodapé indicando Conectado como Alex, ao lado de uma linha de texto que orienta a escolher um destino](/assets/fluidui/reference/sidebar-light.webp?theme=light)
---
[Lista de fontes](/experimental/fluidui/reference/components/source-list/)
![Uma barra lateral colorida com uma seção Favoritos contendo Recentes, Documentos e Downloads e uma seção Locais contendo Macintosh HD e Nuvem, com Recentes selecionado, ao lado do nome da seleção](/assets/fluidui/reference/source-list-dark.webp?theme=dark)
![Uma barra lateral colorida com uma seção Favoritos contendo Recentes, Documentos e Downloads e uma seção Locais contendo Macintosh HD e Nuvem, com Recentes selecionado, ao lado do nome da seleção](/assets/fluidui/reference/source-list-light.webp?theme=light)
---
[Carrossel](/experimental/fluidui/reference/components/carousel/)
![Um cartão intitulado Montanhas, Foto 1 de 4, em um carrossel, com um botão redondo de seta para voltar de um lado e outro para avançar do outro](/assets/fluidui/reference/carousel-dark.webp?theme=dark)
![Um cartão intitulado Montanhas, Foto 1 de 4, em um carrossel, com um botão redondo de seta para voltar de um lado e outro para avançar do outro](/assets/fluidui/reference/carousel-light.webp?theme=light)
---
[Pilha de cartões](/experimental/fluidui/reference/components/card-stack/)
![Um cartão intitulado Criar uma conta, Etapa 1 de 3, com as bordas de mais dois cartões visíveis atrás dele e, no canto inferior direito, um contador 1 / 3 com setas para voltar e avançar](/assets/fluidui/reference/card-stack-dark.webp?theme=dark)
![Um cartão intitulado Criar uma conta, Etapa 1 de 3, com as bordas de mais dois cartões visíveis atrás dele e, no canto inferior direito, um contador 1 / 3 com setas para voltar e avançar](/assets/fluidui/reference/card-stack-light.webp?theme=light)
@end

## Layout

@cards{cols="3"}
[Flex](/experimental/fluidui/reference/components/flex/)
![Um cartão de versão: uma linha com o título Versão 2.4 e os botões Compartilhar e Publicar à direita, uma linha de etiquetas com quebra automática, um separador e um rodapé com uma data à esquerda e um tamanho à direita](/assets/fluidui/reference/flex-dark.webp?theme=dark)
![Um cartão de versão: uma linha com o título Versão 2.4 e os botões Compartilhar e Publicar à direita, uma linha de etiquetas com quebra automática, um separador e um rodapé com uma data à esquerda e um tamanho à direita](/assets/fluidui/reference/flex-light.webp?theme=light)
---
[Grade](/experimental/fluidui/reference/components/grid/)
![Três cartões iguais em uma linha, Visitantes, Pedidos e Receita, cada um com um número grande, e um quarto cartão, Resumo, com uma linha de texto, ocupando toda a largura abaixo deles](/assets/fluidui/reference/grid-dark.webp?theme=dark)
![Três cartões iguais em uma linha, Visitantes, Pedidos e Receita, cada um com um número grande, e um quarto cartão, Resumo, com uma linha de texto, ocupando toda a largura abaixo deles](/assets/fluidui/reference/grid-light.webp?theme=light)
---
[Área de rolagem](/experimental/fluidui/reference/components/scroll-area/)
![Uma caixa contornada mostrando uma lista de versões a partir de 2.30.0 em ordem decrescente, cortada na parte inferior da caixa e com uma barra de rolagem, acima de uma linha que orienta a rolar a lista](/assets/fluidui/reference/scroll-area-dark.webp?theme=dark)
![Uma caixa contornada mostrando uma lista de versões a partir de 2.30.0 em ordem decrescente, cortada na parte inferior da caixa e com uma barra de rolagem, acima de uma linha que orienta a rolar a lista](/assets/fluidui/reference/scroll-area-light.webp?theme=light)
---
[Redimensionável](/experimental/fluidui/reference/components/resizable/)
![Dois cartões lado a lado, Pastas à esquerda e Mensagem à direita, com um divisor que possui uma alça de arrasto entre eles](/assets/fluidui/reference/resizable-dark.webp?theme=dark)
![Dois cartões lado a lado, Pastas à esquerda e Mensagem à direita, com um divisor que possui uma alça de arrasto entre eles](/assets/fluidui/reference/resizable-light.webp?theme=light)
---
[Espaço de trabalho acoplável](/experimental/fluidui/reference/components/dock-workspace/)
![Um espaço de trabalho com um grupo de abas Arquivos à esquerda, um grupo de editores main.go e notes.md no canto superior direito e um grupo Console abaixo dele, cada um com uma barra de abas](/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark)
![Um espaço de trabalho com um grupo de abas Arquivos à esquerda, um grupo de editores main.go e notes.md no canto superior direito e um grupo Console abaixo dele, cada um com uma barra de abas](/assets/fluidui/reference/dock-workspace-light.webp?theme=light)
---
[Direção](/experimental/fluidui/reference/components/direction/)
![Um formulário da direita para a esquerda: um rótulo em árabe para o nome de usuário à direita, um campo de texto com texto de espaço reservado em árabe e dois botões, Salvar e Cancelar em árabe, começando na borda direita](/assets/fluidui/reference/direction-dark.webp?theme=dark)
![Um formulário da direita para a esquerda: um rótulo em árabe para o nome de usuário à direita, um campo de texto com texto de espaço reservado em árabe e dois botões, Salvar e Cancelar em árabe, começando na borda direita](/assets/fluidui/reference/direction-light.webp?theme=light)
---
[Panorâmica e zoom](/experimental/fluidui/reference/components/pan-zoom/)
![Uma tela pontilhada contendo um cartão intitulado Pôster de lançamento, com uma linha de texto que orienta o leitor a usar a rolagem para aplicar zoom e arrastar o plano de fundo para movimentar a visualização](/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark)
![Uma tela pontilhada contendo um cartão intitulado Pôster de lançamento, com uma linha de texto que orienta o leitor a usar a rolagem para aplicar zoom e arrastar o plano de fundo para movimentar a visualização](/assets/fluidui/reference/pan-zoom-light.webp?theme=light)
@end

## Dados

@cards{cols="3"}
[Grade de dados](/experimental/fluidui/reference/components/data-grid/)
![Uma grade de dados de arquivos com as colunas Nome, Tipo, Tamanho e Modificado, um cabeçalho com controles de ordenação e redimensionamento e um rodapé com a contagem de linhas, o tamanho da página e os controles de paginação](/assets/fluidui/reference/data-grid-dark.webp?theme=dark)
![Uma grade de dados de arquivos com as colunas Nome, Tipo, Tamanho e Modificado, um cabeçalho com controles de ordenação e redimensionamento e um rodapé com a contagem de linhas, o tamanho da página e os controles de paginação](/assets/fluidui/reference/data-grid-light.webp?theme=light)
---
[Tabela](/experimental/fluidui/reference/components/table/)
![Uma tabela com quatro faturas e as colunas Fatura, Cliente, Status e Valor, com os valores alinhados à direita](/assets/fluidui/reference/table-dark.webp?theme=dark)
![Uma tabela com quatro faturas e as colunas Fatura, Cliente, Status e Valor, com os valores alinhados à direita](/assets/fluidui/reference/table-light.webp?theme=light)
---
[Tabela de dados](/experimental/fluidui/reference/components/data-table/)
![Uma tabela de dados de faturas com uma caixa de pesquisa, um botão Colunas, cabeçalhos de coluna ordenáveis, uma caixa de seleção em cada linha e um rodapé com os controles de paginação e a contagem de itens selecionados](/assets/fluidui/reference/data-table-dark.webp?theme=dark)
![Uma tabela de dados de faturas com uma caixa de pesquisa, um botão Colunas, cabeçalhos de coluna ordenáveis, uma caixa de seleção em cada linha e um rodapé com os controles de paginação e a contagem de itens selecionados](/assets/fluidui/reference/data-table-light.webp?theme=light)
---
[Exibição em árvore](/experimental/fluidui/reference/components/tree-view/)
![Uma árvore de um projeto Go com as pastas cmd e internal abertas, ícones de arquivo, o tamanho de cada arquivo após o nome e o arquivo server selecionado](/assets/fluidui/reference/tree-view-dark.webp?theme=dark)
![Uma árvore de um projeto Go com as pastas cmd e internal abertas, ícones de arquivo, o tamanho de cada arquivo após o nome e o arquivo server selecionado](/assets/fluidui/reference/tree-view-light.webp?theme=light)
---
[Lista virtual](/experimental/fluidui/reference/components/virtual-list/)
![Uma lista rolável de linhas de log numeradas em uma fonte monoespaçada, com uma linha abaixo indicando qual delas](/assets/fluidui/reference/virtual-list-dark.webp?theme=dark)
![Uma lista rolável de linhas de log numeradas em uma fonte monoespaçada, com uma linha abaixo indicando qual delas](/assets/fluidui/reference/virtual-list-light.webp?theme=light)
---
[Grade virtual](/experimental/fluidui/reference/components/virtual-grid/)
![Uma grade de cartões de fotos, cada um com uma visualização colorida e um nome de arquivo, com um cartão selecionado e uma linha abaixo indicando qual](/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark)
![Uma grade de cartões de fotos, cada um com uma visualização colorida e um nome de arquivo, com um cartão selecionado e uma linha abaixo indicando qual](/assets/fluidui/reference/virtual-grid-light.webp?theme=light)
---
[Gráfico](/experimental/fluidui/reference/components/chart/)
![Um gráfico de barras das visitas mensais durante seis meses, com uma barra azul Web e uma segunda barra Mobile para cada mês, uma legenda e uma linha abaixo do gráfico](/assets/fluidui/reference/chart-dark.webp?theme=dark)
![Um gráfico de barras das visitas mensais durante seis meses, com uma barra azul Web e uma segunda barra Mobile para cada mês, uma legenda e uma linha abaixo do gráfico](/assets/fluidui/reference/chart-light.webp?theme=light)
---
[Colmeia](/experimental/fluidui/reference/components/honeycomb/)
![Uma grade intitulada de blocos hexagonais, um para cada cidade, cada um mostrando seu número de pedidos e sombreado do roxo-claro ao roxo-escuro de acordo com esse número, com uma legenda abaixo que vai de 18 a 95](/assets/fluidui/reference/honeycomb-dark.webp?theme=dark)
![Uma grade intitulada de blocos hexagonais, um para cada cidade, cada um mostrando seu número de pedidos e sombreado do roxo-claro ao roxo-escuro de acordo com esse número, com uma legenda abaixo que vai de 18 a 95](/assets/fluidui/reference/honeycomb-light.webp?theme=light)
---
[Lista do inspetor](/experimental/fluidui/reference/components/inspector-list/)
![Uma lista de declarações CSS para button.primary, cada uma com uma caixa de seleção, um nome, um valor e uma linha de origem, sendo uma cor acompanhada de uma amostra azul e uma declaração riscada](/assets/fluidui/reference/inspector-list-dark.webp?theme=dark)
![Uma lista de declarações CSS para button.primary, cada uma com uma caixa de seleção, um nome, um valor e uma linha de origem, sendo uma cor acompanhada de uma amostra azul e uma declaração riscada](/assets/fluidui/reference/inspector-list-light.webp?theme=light)
---
[Exibição de estrutura de tópicos](/experimental/fluidui/reference/components/outline-view/)
![Uma estrutura de um documento HTML com html, body e main abertos, cada elemento representado como uma tag, e uma linha abaixo indicando qual elemento está selecionado](/assets/fluidui/reference/outline-view-dark.webp?theme=dark)
![Uma estrutura de um documento HTML com html, body e main abertos, cada elemento representado como uma tag, e uma linha abaixo indicando qual elemento está selecionado](/assets/fluidui/reference/outline-view-light.webp?theme=light)
---
[Modelo de caixa](/experimental/fluidui/reference/components/box-model/)
![Caixas aninhadas rotuladas como margem, borda e preenchimento ao redor de uma caixa de conteúdo de 320 por 96](/assets/fluidui/reference/box-model-dark.webp?theme=dark)
![Caixas aninhadas rotuladas como margem, borda e preenchimento ao redor de uma caixa de conteúdo de 320 por 96](/assets/fluidui/reference/box-model-light.webp?theme=light)
---
[Grade de pixels](/experimental/fluidui/reference/components/pixel-grid/)
![Uma grade de células na qual as células vermelhas formam um coração, com uma linha abaixo indicando qual linha e coluna está sob o ponteiro](/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark)
![Uma grade de células na qual as células vermelhas formam um coração, com uma linha abaixo indicando qual linha e coluna está sob o ponteiro](/assets/fluidui/reference/pixel-grid-light.webp?theme=light)
---
[Grafo de forças](/experimental/fluidui/reference/components/force-graph/)
![Um grafo de sete pacotes Go representados por círculos coloridos conectados por linhas, com o pacote server selecionado e uma linha abaixo mostrando seu nome](/assets/fluidui/reference/force-graph-dark.webp?theme=dark)
![Um grafo de sete pacotes Go representados por círculos coloridos conectados por linhas, com o pacote server selecionado e uma linha abaixo mostrando seu nome](/assets/fluidui/reference/force-graph-light.webp?theme=light)
---
[Fluxo](/experimental/fluidui/reference/components/flow/)
![Uma tela de fluxo de trabalho sobre um fundo pontilhado, com um nó Webhook conectado aos nós Validate e Save, ambos conectados a um nó Notify, além de setas e um rótulo em uma linha](/assets/fluidui/reference/flow-dark.webp?theme=dark)
![Uma tela de fluxo de trabalho sobre um fundo pontilhado, com um nó Webhook conectado aos nós Validate e Save, ambos conectados a um nó Notify, além de setas e um rótulo em uma linha](/assets/fluidui/reference/flow-light.webp?theme=light)
@end

## Documentos

@cards{cols="3"}
[Visualização de Markdown](/experimental/fluidui/reference/components/markdown-view/)
![Um documento Markdown com o título Primeiros passos, um link, uma tabela de comandos com duas colunas, um bloco de código Go e, abaixo, uma linha referente ao último link](/assets/fluidui/reference/markdown-view-dark.webp?theme=dark)
![Um documento Markdown com o título Primeiros passos, um link, uma tabela de comandos com duas colunas, um bloco de código Go e, abaixo, uma linha referente ao último link](/assets/fluidui/reference/markdown-view-light.webp?theme=light)
---
[Visualização de texto](/experimental/fluidui/reference/components/text-view/)
![Um arquivo de código-fonte Go com números de linha e palavras-chave, strings e chamadas de função coloridas de acordo com a sintaxe](/assets/fluidui/reference/text-view-dark.webp?theme=dark)
![Um arquivo de código-fonte Go com números de linha e palavras-chave, strings e chamadas de função coloridas de acordo com a sintaxe](/assets/fluidui/reference/text-view-light.webp?theme=light)
---
[Editor de rich text](/experimental/fluidui/reference/components/rich-text-editor/)
![Um editor contendo notas de versão com um título, um parágrafo com palavras em negrito e itálico e uma lista com marcadores, com a contagem de caracteres abaixo](/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark)
![Um editor contendo notas de versão com um título, um parágrafo com palavras em negrito e itálico e uma lista com marcadores, com a contagem de caracteres abaixo](/assets/fluidui/reference/rich-text-editor-light.webp?theme=light)
---
[Visualização de diferenças](/experimental/fluidui/reference/components/diff-view/)
![Uma comparação unificada de uma função Go, na qual uma linha é removida em vermelho e duas linhas são adicionadas em verde, com números de linha à esquerda](/assets/fluidui/reference/diff-view-dark.webp?theme=dark)
![Uma comparação unificada de uma função Go, na qual uma linha é removida em vermelho e duas linhas são adicionadas em verde, com números de linha à esquerda](/assets/fluidui/reference/diff-view-light.webp?theme=light)
---
[Terminal](/experimental/fluidui/reference/components/terminal/)
![Um botão Executar testes acima de um terminal com um prompt verde, o comando go test, uma linha indicando um pacote aprovado, outra linha com FAIL em vermelho e um novo prompt](/assets/fluidui/reference/terminal-dark.webp?theme=dark)
![Um botão Executar testes acima de um terminal com um prompt verde, o comando go test, uma linha indicando um pacote aprovado, outra linha com FAIL em vermelho e um novo prompt](/assets/fluidui/reference/terminal-light.webp?theme=light)
@end

## Mídia

@cards{cols="3"}
[Mapa](/experimental/fluidui/reference/components/map/)
![Um mapa da Europa Ocidental com três marcadores — Londres, Paris e Berlim —, botões de zoom em um dos cantos e uma linha de atribuição na parte inferior, acima de uma linha que orienta o leitor a arrastar, rolar e clicar em um marcador](/assets/fluidui/reference/map-dark.webp?theme=dark)
![Um mapa da Europa Ocidental com três marcadores — Londres, Paris e Berlim —, botões de zoom em um dos cantos e uma linha de atribuição na parte inferior, acima de uma linha que orienta o leitor a arrastar, rolar e clicar em um marcador](/assets/fluidui/reference/map-light.webp?theme=light)
---
[Visualizador de PDF](/experimental/fluidui/reference/components/pdf-viewer/)
![Um visualizador de PDF com uma barra de ferramentas contendo setas de navegação entre páginas, um campo de página e botões de zoom; uma coluna de miniaturas de páginas à esquerda; e, ao lado, a capa do folheto This is Wales, que mostra uma cidade portuária com casas coloridas sob a torre de uma igreja](/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark)
![Um visualizador de PDF com uma barra de ferramentas contendo setas de navegação entre páginas, um campo de página e botões de zoom; uma coluna de miniaturas de páginas à esquerda; e, ao lado, a capa do folheto This is Wales, que mostra uma cidade portuária com casas coloridas sob a torre de uma igreja](/assets/fluidui/reference/pdf-viewer-light.webp?theme=light)
---
[Comparação de imagens](/experimental/fluidui/reference/components/image-comparison/)
![Uma paisagem desenhada duas vezes, em cores frias à esquerda de um divisor vertical e em cores quentes à direita, com os rótulos Original e Com gradação nos cantos e uma alça redonda sobre o divisor](/assets/fluidui/reference/image-comparison-dark.webp?theme=dark)
![Uma paisagem desenhada duas vezes, em cores frias à esquerda de um divisor vertical e em cores quentes à direita, com os rótulos Original e Com gradação nos cantos e uma alça redonda sobre o divisor](/assets/fluidui/reference/image-comparison-light.webp?theme=light)
---
[Vídeo](/experimental/fluidui/reference/components/video/)
![O videoclipe Lion, de Casi, em reprodução, com uma fileira de controles abaixo: pausar, linha do tempo, tempo, silenciar, volume e tela cheia](/assets/fluidui/reference/video-dark.webp?theme=dark)
![O videoclipe Lion, de Casi, em reprodução, com uma fileira de controles abaixo: pausar, linha do tempo, tempo, silenciar, volume e tela cheia](/assets/fluidui/reference/video-light.webp?theme=light)
@end

## Conversa

@cards{cols="3"}
[Conversa](/experimental/fluidui/reference/components/conversation/)
![Uma conversa entre um usuário e um assistente: duas mensagens do usuário e uma resposta do assistente com uma linha Ler config.go marcada como concluída e uma linha Executar go test marcada como em execução](/assets/fluidui/reference/conversation-dark.webp?theme=dark)
![Uma conversa entre um usuário e um assistente: duas mensagens do usuário e uma resposta do assistente com uma linha Ler config.go marcada como concluída e uma linha Executar go test marcada como em execução](/assets/fluidui/reference/conversation-light.webp?theme=light)
---
[Rolagem de mensagens](/experimental/fluidui/reference/components/message-scroller/)
![Um histórico rolável com um marcador Hoje, seguido por mensagens alternadas de um usuário e da CI, com uma barra de rolagem à direita](/assets/fluidui/reference/message-scroller-dark.webp?theme=dark)
![Um histórico rolável com um marcador Hoje, seguido por mensagens alternadas de um usuário e da CI, com uma barra de rolagem à direita](/assets/fluidui/reference/message-scroller-light.webp?theme=light)
---
[Mensagem](/experimental/fluidui/reference/components/message/)
![Três mensagens: uma mensagem do usuário à direita, uma mensagem de Riley à esquerda com o status Visto e as ações Responder e Copiar, além de um aviso do sistema informando que Riley entrou](/assets/fluidui/reference/message-dark.webp?theme=dark)
![Três mensagens: uma mensagem do usuário à direita, uma mensagem de Riley à esquerda com o status Visto e as ações Responder e Copiar, além de um aviso do sistema informando que Riley entrou](/assets/fluidui/reference/message-light.webp?theme=light)
---
[Balão](/experimental/fluidui/reference/components/bubble/)
![Um balão recebido com a mensagem Almoço ao meio-dia e um balão enviado à direita com uma reação Curtir mostrando a contagem 2](/assets/fluidui/reference/bubble-dark.webp?theme=dark)
![Um balão recebido com a mensagem Almoço ao meio-dia e um balão enviado à direita com uma reação Curtir mostrando a contagem 2](/assets/fluidui/reference/bubble-light.webp?theme=light)
---
[Compositor](/experimental/fluidui/reference/components/composer/)
![Uma caixa de mensagem com o texto indicativo Escreva uma resposta, uma dica sobre Enter e Shift+Enter e um botão Enviar, com uma linha de status abaixo](/assets/fluidui/reference/composer-dark.webp?theme=dark)
![Uma caixa de mensagem com o texto indicativo Escreva uma resposta, uma dica sobre Enter e Shift+Enter e um botão Enviar, com uma linha de status abaixo](/assets/fluidui/reference/composer-light.webp?theme=light)
---
[Entrada de prompt](/experimental/fluidui/reference/components/prompt-input/)
![Uma caixa de prompt com várias linhas, o texto indicativo Peça ao assistente para alterar algo, uma dica no rodapé e um botão Enviar, com uma linha de status abaixo](/assets/fluidui/reference/prompt-input-dark.webp?theme=dark)
![Uma caixa de prompt com várias linhas, o texto indicativo Peça ao assistente para alterar algo, uma dica no rodapé e um botão Enviar, com uma linha de status abaixo](/assets/fluidui/reference/prompt-input-light.webp?theme=light)
---
[Anexo](/experimental/fluidui/reference/components/attachment/)
![Três chips de arquivo: report.pdf concluído e com um botão de remoção, design-assets.zip sendo enviado, com 60 por cento concluído, e contract.docx em estado de erro](/assets/fluidui/reference/attachment-dark.webp?theme=dark)
![Três chips de arquivo: report.pdf concluído e com um botão de remoção, design-assets.zip sendo enviado, com 60 por cento concluído, e contract.docx em estado de erro](/assets/fluidui/reference/attachment-light.webp?theme=light)
---
[Marcador](/experimental/fluidui/reference/components/marker/)
![Um marcador Hoje acima de uma mensagem e, abaixo dela, um marcador Mensagens não lidas com uma observação indicando que as novas atividades começam aqui](/assets/fluidui/reference/marker-dark.webp?theme=dark)
![Um marcador Hoje acima de uma mensagem e, abaixo dela, um marcador Mensagens não lidas com uma observação indicando que as novas atividades começam aqui](/assets/fluidui/reference/marker-light.webp?theme=light)
---
[Raciocínio](/experimental/fluidui/reference/components/reasoning/)
![Duas linhas de raciocínio: uma linha Pensamento aberta com dois parágrafos em Markdown e uma linha Pensando que ainda está em execução](/assets/fluidui/reference/reasoning-dark.webp?theme=dark)
![Duas linhas de raciocínio: uma linha Pensamento aberta com dois parágrafos em Markdown e uma linha Pensando que ainda está em execução](/assets/fluidui/reference/reasoning-light.webp?theme=light)
---
[Chamada de ferramenta](/experimental/fluidui/reference/components/tool-call/)
![Quatro linhas de chamadas de ferramenta: uma leitura concluída, uma edição aberta com um diff colorido, uma linha do Bash em execução e uma linha do Bash com falha](/assets/fluidui/reference/tool-call-dark.webp?theme=dark)
![Quatro linhas de chamadas de ferramenta: uma leitura concluída, uma edição aberta com um diff colorido, uma linha do Bash em execução e uma linha do Bash com falha](/assets/fluidui/reference/tool-call-light.webp?theme=light)
---
[Grupo de trabalho](/experimental/fluidui/reference/components/work-group/)
![Um grupo de trabalho recolhido com o texto Executou 2 comandos e leu 2 arquivos, acima de um grupo aberto em execução que mostra uma leitura concluída e um go test em execução](/assets/fluidui/reference/work-group-dark.webp?theme=dark)
![Um grupo de trabalho recolhido com o texto Executou 2 comandos e leu 2 arquivos, acima de um grupo aberto em execução que mostra uma leitura concluída e um go test em execução](/assets/fluidui/reference/work-group-light.webp?theme=light)
---
[Lista de tarefas](/experimental/fluidui/reference/components/task-list/)
![Uma lista de quatro etapas: a primeira marcada como concluída, a segunda como em execução e duas aguardando](/assets/fluidui/reference/task-list-dark.webp?theme=dark)
![Uma lista de quatro etapas: a primeira marcada como concluída, a segunda como em execução e duas aguardando](/assets/fluidui/reference/task-list-light.webp?theme=light)
---
[Cartão de plano](/experimental/fluidui/reference/components/plan-card/)
![Um cartão de plano com um título, três etapas numeradas, um botão de menu no cabeçalho e os botões Continuar planejando e Implementar plano, com uma linha de status abaixo](/assets/fluidui/reference/plan-card-dark.webp?theme=dark)
![Um cartão de plano com um título, três etapas numeradas, um botão de menu no cabeçalho e os botões Continuar planejando e Implementar plano, com uma linha de status abaixo](/assets/fluidui/reference/plan-card-light.webp?theme=light)
---
[Solicitação de aprovação](/experimental/fluidui/reference/components/approval-request/)
![Um cartão de aprovação para um comando, mostrando o comando go test em fonte monoespaçada, o motivo e uma linha Aguardando aprovação com os botões Recusar e Aprovar e um menu Mais, com uma linha de status abaixo](/assets/fluidui/reference/approval-request-dark.webp?theme=dark)
![Um cartão de aprovação para um comando, mostrando o comando go test em fonte monoespaçada, o motivo e uma linha Aguardando aprovação com os botões Recusar e Aprovar e um menu Mais, com uma linha de status abaixo](/assets/fluidui/reference/approval-request-light.webp?theme=light)
---
[Questionário](/experimental/fluidui/reference/components/questionnaire/)
![Um questionário na primeira pergunta, Escolha seu espaço de trabalho, com as opções Pessoal e Equipe, uma barra de progresso, os botões Voltar e Continuar e uma linha de status abaixo](/assets/fluidui/reference/questionnaire-dark.webp?theme=dark)
![Um questionário na primeira pergunta, Escolha seu espaço de trabalho, com as opções Pessoal e Equipe, uma barra de progresso, os botões Voltar e Continuar e uma linha de status abaixo](/assets/fluidui/reference/questionnaire-light.webp?theme=light)
@end
