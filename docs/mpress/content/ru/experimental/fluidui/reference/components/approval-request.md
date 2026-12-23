---
title: "Запрос на подтверждение"
description: "Запрос на подтверждение предлагает пользователю разрешить действие, которое хочет выполнить агент, например запустить команду, изменить файл или воспользоваться разрешением. В нём полностью показаны сведения о действии и его обоснование, а также доступны варианты «Отклонить», «Одобрить» и, в меню, «Всегда разрешать в этом сеансе»."
slug: "experimental/fluidui/reference/components/approval-request"
sourcePath: "experimental/fluidui/reference/components/approval-request.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/approval-request-dark.webp?theme=dark" alt="Карточка запроса на подтверждение команды: команда go test моноширинным шрифтом, обоснование, строка «Ожидание подтверждения» с кнопками «Отклонить» и «Одобрить» и меню «Ещё», а ниже — строка состояния" width="828" height="217">
<img src="/assets/fluidui/reference/approval-request-light.webp?theme=light" alt="Карточка запроса на подтверждение команды: команда go test моноширинным шрифтом, обоснование, строка «Ожидание подтверждения» с кнопками «Отклонить» и «Одобрить» и меню «Ещё», а ниже — строка состояния" width="828" height="217">
</figure>

## Пример

Это код, который сформировал изображение выше. Он возвращает `Element`, который можно поместить в любое место, где дерево окна принимает такой объект.

```go
func approvalRequestExample() fluidui.Element {
	status := fluidui.NewText("Waiting for a decision", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
			Kind:           fluidui.ApprovalCommand,
			Detail:         "go test ./pkg/config/... -run TestParseConfig -count=1",
			DetailLanguage: syntax.Shell,
			Reason:         "Run the config tests after the change",
			OnDecide:       func(value string) { status.Widget.Text = "Decision: " + value },
		}),
		status)
}
```

## API

### NewApprovalRequest

```go
func NewApprovalRequest(props ApprovalRequestProps) Element
```

NewApprovalRequest — это карточка в хронологии агента, которая предлагает пользователю разрешить действие. Она содержит значок соответствующего вида рядом с Detail; содержимое Detail переносится на новые строки, прокручивается при превышении ограниченной высоты, а также допускает выделение и копирование. Затем отображаются App и Reason, а после них — строка состояния «Ожидание подтверждения» с вариантами ответа в виде компактных кнопок. Слабый предупреждающий оттенок визуально отделяет карточку от окружающих вызовов инструментов.

Выбор ответа указателем, клавишей Enter или пробелом переводит запрос в состояние занятости, чтобы на него нельзя было ответить дважды, и вызывает OnDecide. Получив ответ, агент вызывает SetDecision, чтобы завершить запрос: кнопки исчезают, а в строке состояния отображается результат, например «Одобрено». Если отправить ответ не удалось, SetBusy(false) позволяет пользователю выбрать вариант снова. Используйте Into, чтобы получить доступ к \*ApprovalRequest:

	var request *fluidui.ApprovalRequest
	fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
		Kind: fluidui.ApprovalCommand, Detail: "rm -rf ./build", DetailLanguage: syntax.Shell,
		Reason: "Clean the build folder before rebuilding",
		OnDecide: func(value string) {
			go func() {
				err := agent.Respond(id, value)
				view.Post(func() { // back on the UI thread
					if err != nil {
						request.SetBusy(false)
						return
					}
					request.SetDecision(value, "")
				})
			}()
		},
	}).Into(&request)

### ApprovalRequestProps

```go
type ApprovalRequestProps struct {
	Kind           ApprovalKind
	Detail         string
	DetailLanguage syntax.Language
	App, Reason    string
	Options        []ApprovalOption
	OnDecide       func(value string)
}
```

ApprovalRequestProps настраивает ApprovalRequest. Detail описывает, что агент хочет сделать: команду, путь или запрос. Содержимое показывается полностью моноширинным шрифтом с подсветкой на языке DetailLanguage, например syntax.Shell для команды. App задаёт имя запрашивающей программы или инструмента, а Reason содержит объяснение агента; каждое из этих полей отображается, только если оно задано. Options задаёт варианты ответа; при nil используются «Отклонить», «Всегда разрешать в этом сеансе» и «Одобрить». OnDecide получает Value выбранного пользователем ответа.

### ApprovalKind

```go
type ApprovalKind string
```

ApprovalKind указывает, на что агент запрашивает разрешение. От него зависят значок запроса и имя, которое используют для него вспомогательные технологии.

```go
const (
	// ApprovalCommand asks to run a command. Its Detail is the command line.
	ApprovalCommand ApprovalKind = "command"
	// ApprovalFileChange asks to write a file. Its Detail is the path or a patch.
	ApprovalFileChange ApprovalKind = "file-change"
	// ApprovalFileRead asks to read a file. Its Detail is the path.
	ApprovalFileRead ApprovalKind = "file-read"
	// ApprovalPermission asks for anything else, such as access to a tool.
	ApprovalPermission ApprovalKind = "permission"
)
```

Пустой вид соответствует ApprovalPermission — запросу общего назначения.

### ApprovalOption

```go
type ApprovalOption struct {
	Value, Label string
	Primary      bool
	Warning      string
}
```

ApprovalOption — один из вариантов ответа на ApprovalRequest. Value — значение, которое получает OnDecide, а Label — текст, который видит пользователь; оба поля обязательны, и каждое значение Value используется один раз. Primary отмечает ответ, который выбирает большинство пользователей, обычно «Одобрить»: он отображается как кнопка по умолчанию, причём основным может быть не более одного варианта. Warning описывает риск, например «Разрешает все команды до завершения работы»: рядом с вариантом отображается предупреждающий знак, а текст используется как всплывающая подсказка и доступное описание.

Вариант со значением Value «decline», «deny», «reject» или «cancel» считается отказом. Варианты отказа и основной вариант отображаются как кнопки в строке состояния запроса; если вариантов больше двух, остальные перечисляются в меню «Ещё». Завершённый отказом запрос отмечается крестиком.

### ApprovalRequest

```go
type ApprovalRequest struct {
	// contains filtered or unexported fields
}
```

ApprovalRequest — это встроенный в хронологию запрос агента на разрешение: он показывает, что агент хочет сделать и какие ответы может дать пользователь.

#### Методы

```go
func (a *ApprovalRequest) Busy() bool
```

Busy сообщает, отправляется ли ответ; в это время кнопки отключены.

```go
func (a *ApprovalRequest) Decision() string
```

Decision возвращает значение, с которым был завершён запрос, или «», пока запрос ожидает ответа.

```go
func (a *ApprovalRequest) Kind() ApprovalKind
```

Kind возвращает то, на что запрос запрашивает разрешение.

```go
func (a *ApprovalRequest) Root() *Widget
```

Root возвращает карточку запроса.

```go
func (a *ApprovalRequest) SetBusy(busy bool)
```

SetBusy отключает варианты ответа на время отправки одного из них и показывает индикатор выполнения вместо щита. После выбора запрос сам переходит в состояние занятости; если отправить ответ не удалось, SetBusy(false) позволяет пользователю выбрать вариант снова.

```go
func (a *ApprovalRequest) SetDecision(value, label string)
```

SetDecision завершает запрос выбранным ответом: кнопки исчезают, а в строке состояния рядом с галочкой отображается label либо, в случае отказа, рядом с крестиком (см. ApprovalOption). Для ответов по умолчанию при пустом label отображается «Одобрено», «Отклонено» или «Всегда разрешено в этом сеансе»; в остальных случаях — метка выбранного варианта. Необязательно отвечать на запрос именно здесь: ответ, заданный в редакторе сообщения или восстановленный из истории, завершает его таким же образом. SetDecision("", "") возвращает запрос в состояние ожидания. Если фокус клавиатуры находился на исчезнувшей кнопке, он перемещается на сведения о действии.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewApprovalRequest`, указав любое из приведённых выше имён.
