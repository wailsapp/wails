---
title: "Visualizar arquivos"
description: "As views são telas descritas em arquivos JSON simples, compostas pelos mesmos widgets da FluidUI em Go, e são atualizadas enquanto o aplicativo está em execução."
slug: "experimental/constructor/views"
sourcePath: "experimental/constructor/views.md"
---

Uma view é um arquivo simples que descreve uma tela. Ela é compilada nos mesmos widgets usados no seu código Go, e o aplicativo em execução a redesenha quando você salva, sem precisar compilar. Esta seção usa o projeto que você criou com o Constructor.

@image{light="/assets/constructor/view-json-light.webp" dark="/assets/constructor/view-json-dark.webp" alt="preferences.view.json aberto na etapa Code do Constructor: o JSON da view, ao lado dos arquivos do projeto" expand}

## Os arquivos de um projeto

Explore o projeto. Estes são os arquivos com os quais você trabalhará:

| Arquivo | O que é |
| --- | --- |
| `views/preferences.view.json` | A interface |
| `views/preferences.go` | O estado e as ações por trás dela |
| `main.go` | Inicia o aplicativo e abre a janela |
| `AGENTS.md` | Instruções para agentes de IA que trabalham no projeto |

Todo o restante em `views/` é gerado.

## Altere enquanto está em execução

Deixe o aplicativo em execução. Abra `views/preferences.view.json` no seu editor, localize o título e altere o texto dele:

```json
{ "id": "title", "type": "heading", "props": { "text": "Hello from a file", "level": 2 } }
```

Salve. A janela é atualizada imediatamente, sem compilação, e o que você digitou no formulário permanece lá, pois o estado fica no Go e apenas a view foi redesenhada. Uma alteração no Go reinicia o aplicativo, e a maior parte do que ele mantinha é restaurada, conforme descrito em [Manter o estado após uma recompilação](/experimental/fluidui/rebuild-state/).

### Cometa um erro

Agora, cometa um erro: altere `"heading"` para `"headng"` e salve. A janela mantém a última versão válida e mostra o que deu errado. Corrija o erro e salve novamente.

Próximo: [Conectar views ao Go](/experimental/constructor/go/).
