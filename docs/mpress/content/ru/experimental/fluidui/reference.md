---
title: "Справочник команд"
description: "Все команды wails3 для проектов FluidUI и порядок обновления."
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## Команды

| Команда | Что делает |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | Создаёт проект на Go, как описано в разделе [Создание приложения](/experimental/fluidui/#create-an-application). Добавьте `--look australis`, чтобы выбрать другой внешний вид, или `--no-git`, чтобы не создавать репозиторий |
| `wails3 init -n <name> -t fluid-sidebar` | Создаёт проект из макета: `fluid-sidebar`, `fluid-tray`, `fluid-navbar`, `fluid-list-detail`, `fluid-wizard` или `fluid-launcher`, как описано в разделе [Начало работы с макета](/experimental/fluidui/#start-from-a-layout) |
| `wails3 init -n <name> -t fluid-motion` | Создаёт обзор анимации — один `main.go` со всеми видами анимации |
| `wails3 init -n <name> -t fluid-components` | Создаёт галерею компонентов: [все компоненты](/experimental/fluidui/components/) в работающем виде с кодом на Go, который можно копировать |
| `wails3 init -n <name> -t demo-notes` | Создаёт пример: `demo-notes`, `demo-tasks`, `demo-dashboard`, `demo-chat`, `demo-gallery` или `demo-settings`. Каждый пример содержит демонстрационные данные и файл README с указанием, на что обратить внимание |
| `wails3 init -l --json` | Выводит список шаблонов в формате JSON |
| `wails3 docs` | Открывает в браузере документацию Wails на странице руководства по созданию первого приложения |
| `wails3 dev` | Запускает проект с автоматической перезагрузкой, как команда Run. Для каждого проекта допускается только один запуск. При пересборке состояние приложения сохраняется; `--fresh` ничего не сохраняет, а `n` с последующим нажатием Enter один раз перезапускает приложение без сохранения состояния: см. раздел [Сохранение состояния при пересборке](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | Собирает приложение |
| `wails3 package` | Создаёт `.app`, установщик или пакеты Linux |
| `wails3 shot` | Отрисовывает первое окно в `shot.png` без отображения окна: снимок создаётся реальным окном за пределами экрана в масштабе дисплея на доступном графическом устройстве. Параметры `--out`, `--dark`, `--width` и `--height` необязательны, а `--view <file>` отрисовывает представление без запуска проекта |
| `wails3 mcp` | Запускает MCP-сервер проекта: инструменты 34, включая инструменты представлений и инструменты `wails_data_*`, которые выполняют те же действия, что и `wails3 edit data` |

Команды для представлений и Constructor описаны в разделе [Команды Constructor](/experimental/constructor/commands/).

## Обновление FluidUI

Для обновления снова запустите `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`. Средство отрисовки входит в выпуск, как и остальные компоненты набора инструментов.

Далее: [Известные ограничения](/experimental/fluidui/what-to-expect/).
