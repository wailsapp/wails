---
title: "コマンド"
description: "コマンドパレットは、アクションの一覧を対象とする検索ボックスです。入力すると一覧が絞り込まれ、矢印キーで項目間を移動し、Enter キーで選択したアクションを実行します。"
slug: "experimental/fluidui/reference/components/command"
sourcePath: "experimental/fluidui/reference/components/command.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/command-dark.webp?theme=dark" alt="「コマンドを入力または検索」と表示された検索ボックスと、「ファイル」および「表示」という 2 つのアクショングループを備え、各アクションにキーボードショートカットが表示されているコマンドパレット" width="644" height="567">
<img src="/assets/fluidui/reference/command-light.webp?theme=light" alt="「コマンドを入力または検索」と表示された検索ボックスと、「ファイル」および「表示」という 2 つのアクショングループを備え、各アクションにキーボードショートカットが表示されているコマンドパレット" width="644" height="567">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返すため、ウィンドウツリーでこれを受け取れる任意の場所に配置できます。

```go
func commandExample() fluidui.Element {
	status := fluidui.NewText("Type to search, Enter to run", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewCommand(fluidui.CommandProps{
			Options: fluidui.CommandOptions{
				Placeholder: "Type a command or search...",
				EmptyText:   "No results found.",
				Groups: []fluidui.CommandGroup{
					{ID: "file", Heading: "File"},
					{ID: "view", Heading: "View", SeparatorBefore: true},
				},
				Items: []fluidui.CommandItem{
					{ID: "new", Text: "New file", Group: "file", Shortcut: "Ctrl+N"},
					{ID: "open", Text: "Open folder", Group: "file", Shortcut: "Ctrl+O"},
					{ID: "save", Text: "Save all", Group: "file", Shortcut: "Ctrl+Shift+S"},
					{ID: "sidebar", Text: "Toggle sidebar", Group: "view", Shortcut: "Ctrl+B"},
					{ID: "zoom", Text: "Zoom in", Group: "view", Keywords: []string{"bigger"}},
				},
			},
			OnSelect: func(selection fluidui.CommandSelection) { status.Widget.Text = "Ran " + selection.Text },
		}).WithWidth(fluidui.Px(420)),
		status)
}
```

## API

### NewCommand

```go
func NewCommand(props CommandProps) Element
```

### CommandProps

```go
type CommandProps struct {
	Options  CommandOptions
	Disabled bool
	OnChange func(CommandState)
	OnSelect func(CommandSelection)
}
```

### CommandOptions

```go
type CommandOptions struct {
	Items                                       []CommandItem
	Groups                                      []CommandGroup
	Query, Selected, Placeholder, EmptyText     string
	Loop, DisableFiltering                      bool
	DisablePointerSelection, DisableVimBindings bool
	Filter                                      func(value, search string, keywords []string) float64
	// contains filtered or unexported fields
}
```

CommandOptions は、検索可能なアクション一覧を設定します。生成される InputKind の子要素 ID+"::input" がキーボードフォーカスを保持し、通常のテキスト編集 API とクリップボード API をサポートします。Selected は項目 ID です。Query と Selected は、SetCommandQuery と SetCommandSelected で変更できます。Filter は、一致した場合に正のスコアを返します（スコアが高いものから先に並びます）。nil の場合は、cmdk のデフォルトのあいまい検索スコアラーを使用します。DisableFiltering を指定すると、すべての項目が宣言順に表示されます。

### CommandItem

```go
type CommandItem struct {
	ID, Text, Value, Group, Icon, Shortcut string
	Icons                                  IconSlots
	Keywords                               []string
	Disabled                               bool
	// PaintIcon draws custom content in the 16px icon slot. When present it
	// takes precedence over Icons.Leading and Icon and inherits clipping and opacity.
	PaintIcon func(*Renderer, Rect)
}
```

CommandItem は、コマンドメニュー内のアクションです。ID は、そのメニュー内で一意でなければなりません。Value のデフォルトは Text です。Keywords は追加の検索別名です。Group には CommandGroup の ID を指定します。グループに属さないアクションの場合は空にします。Shortcut は表示上のヒントであり、自動的に登録されるグローバルキーボードショートカットではありません。

### CommandGroup

```go
type CommandGroup struct {
	ID, Heading     string
	SeparatorBefore bool
}
```

CommandGroup は、グループの前に見出しと任意の区切り線を表示します。クエリがない場合、グループは宣言順を維持します。絞り込み中は、グループ内で最も一致度の高い項目に基づいて順位付けされます。絞り込み中は区切り線が非表示になります。

### CommandSelection

```go
type CommandSelection struct {
	ID, Value, Text, Query string
}
```

Enter キーを押すか、項目のクリックが完了すると、CommandSelection が Commit とともに発行されます。アクティブな結果を移動したりクエリを編集したりするだけでは、アクションは呼び出されません。

### CommandState

```go
type CommandState struct {
	Query, Selected string
	VisibleIDs      []string
}
```

クエリまたはアクティブな結果が変更されると、CommandState が Change とともに発行されます。VisibleIDs は表示順のコピーです。無効な結果も表示されたままになります。

ターミナルでこの API を読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCommand` を実行します。
