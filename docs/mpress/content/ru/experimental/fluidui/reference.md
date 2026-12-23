---
title: "Справочник команд"
description: "Все команды wails3 для проектов FluidUI и порядок обновления."
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## Команды

| Команда | Назначение |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | Создаёт проект на Go, как описано в разделе [Создание приложения](/experimental/fluidui/#create-an-application). Добавьте `--look australis`, чтобы выбрать другое оформление, или `--no-git`, чтобы не создавать репозиторий |
| `wails3 init -n <name> -t fluid-sidebar` | Создаёт проект из макета: `fluid-sidebar`, `fluid-tray`, `fluid-navbar`, `fluid-list-detail`, `fluid-wizard` или `fluid-launcher`, как описано в разделе [Начало работы с макетом](#---) |
| `wails3 init -n <name> -t fluid-motion` | Создаёт обзор анимации — один `main.go` со всеми видами анимации |
| `wails3 init -n <name> -t fluid-components` | Создайте галерею компонентов: [галерею компонентов](/experimental/fluidui/components/), работающую в реальном времени, с примерами на Go, которые можно копировать |
| `wails3 init -n <name> -t demo-notes` | Создаёт пример: `demo-notes`, `demo-tasks`, `demo-dashboard`, `demo-chat`, `demo-gallery` или `demo-settings`. Каждый пример содержит демонстрационные данные и README с указанием, на что обратить внимание |
| `wails3 init -l --json` | Выводит список шаблонов в формате JSON |
| `wails3 docs` | Открывает в браузере документацию Wails на странице руководства по созданию первого приложения |
| `wails3 dev` | Запускает приложение с автоматической перезагрузкой, как команда Run. Для каждого проекта допускается один запуск. При повторной сборке состояние приложения сохраняется; `--fresh` ничего не сохраняет, а `n` с последующим нажатием Enter однократно перезапускает приложение без сохранения состояния: см. [Сохранение состояния при повторной сборке](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | Собирает приложение |
| `wails3 package` | Создаёт `.app`, установщик или пакеты Linux |
| `wails3 shot` | Отрисовывает первое окно в `shot.png` без отображения окна: настоящее окно за пределами экрана создаёт снимок с масштабом дисплея на доступном графическом устройстве. Параметры `--out`, `--dark`, `--width` и `--height` необязательны, а `--view <file>` отрисовывает представление без запуска проекта |
| `wails3 mcp` | Запускает MCP-сервер проекта: инструменты 34, включая инструменты представлений и инструменты `wails_data_*`, которые выполняют те же действия, что и `wails3 edit data` |

Команды для представлений и Constructor описаны в разделе [Команды Constructor](/experimental/constructor/commands/).

## Начало работы с макетом

Эти шаблоны также относятся к `main.go`. В каждом уже подготовлена типовая структура приложения, которую остаётся наполнить. Используйте один из них вместо `fluid-starter`, например:
`wails3 init -n hello -t fluid-sidebar`:

| Шаблон | Описание |
| --- | --- |
| `fluid-sidebar` | Стандартное окно: боковая панель со страницами на системном полупрозрачном фоне рядом с непрозрачной областью содержимого |
| `fluid-tray` | Приложение в системном трее или строке меню macOS, значок которого открывает небольшую панель |
| `fluid-navbar` | Верхняя панель навигации над боковой панелью со страницами и выбранной страницей |
| `fluid-list-detail` | Список рядом с подробными сведениями о выбранном элементе и перетаскиваемый разделитель между ними |
| `fluid-wizard` | Мастер настройки: шаги, индикатор выполнения и кнопки «Назад» и «Далее» |
| `fluid-launcher` | Средство запуска команд без рамки, подобное Spotlight, которое можно повторно вызвать глобальным сочетанием клавиш |

@carousel{label="Шаблоны макетов в том виде, в котором их создаёт wails3 init"}
@image{light="/assets/fluidui/templates/fluid-sidebar-light.webp" dark="/assets/fluidui/templates/fluid-sidebar-dark.webp" alt="Новый проект fluid-sidebar: боковая панель с названием проекта и пунктами «Главная», «Проекты» и «Настройки» рядом с главной страницей"}

**`fluid-sidebar`.** Боковая панель со страницами рядом с выбранной страницей.
---
@image{light="/assets/fluidui/templates/fluid-tray-light.webp" dark="/assets/fluidui/templates/fluid-tray-dark.webp" alt="Панель fluid-tray: название проекта, время его работы, переключатели «Запущено» и «Уведомления», а также кнопка «Выйти»"}

**`fluid-tray`.** Небольшая панель, которая открывается по значку в области уведомлений.
---
@image{light="/assets/fluidui/templates/fluid-navbar-light.webp" dark="/assets/fluidui/templates/fluid-navbar-dark.webp" alt="Новый проект fluid-navbar: верхняя панель с поиском, пунктом «Справка» и аватаром над боковой панелью со страницами и страницей обзора с тремя показателями"}

**`fluid-navbar`.** Панель навигации сверху, над боковой панелью и страницей.
---
@image{light="/assets/fluidui/templates/fluid-list-detail-light.webp" dark="/assets/fluidui/templates/fluid-list-detail-dark.webp" alt="Новый проект fluid-list-detail: список контактов слева и сведения о выбранном контакте справа, разделённые перегородкой"}

**`fluid-list-detail`.** Список рядом с выбранной записью и перетаскиваемый разделитель между ними.
---
@image{light="/assets/fluidui/templates/fluid-wizard-light.webp" dark="/assets/fluidui/templates/fluid-wizard-dark.webp" alt="Первый шаг нового проекта fluid-wizard: шаг 1 из 4 с индикатором выполнения, страницей приветствия и кнопками «Назад» и «Далее»"}

**`fluid-wizard`.** Шаги с индикатором выполнения и кнопками «Назад» и «Далее».
---
@image{light="/assets/fluidui/templates/fluid-launcher-light.webp" dark="/assets/fluidui/templates/fluid-launcher-dark.webp" alt="Окно fluid-launcher: поле поиска над списком команд и подсказка о том, что сочетание Ctrl+Shift+Space снова открывает окно"}

**`fluid-launcher`.** Панель запуска команд, которую можно снова открыть глобальным сочетанием клавиш.
@end

В README каждого проекта указано, что где находится и что следует изменить в первую очередь.

## Обновление FluidUI

Для обновления снова выполните `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`. Средство визуализации входит в выпуск, как и остальная часть набора инструментов.

Далее: [Состояние при повторной сборке](/experimental/fluidui/rebuild-state/).
