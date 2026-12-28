---
title: "タグ入力"
description: "タグ入力には、短いタグのリストが保持されます。Enter キーまたはカンマでタグを追加し、Backspace キーまたは削除ボタンでタグを削除できます。また、バリデーターはメッセージを添えてタグを拒否できます。"
slug: "experimental/fluidui/reference/components/tag-input"
sourcePath: "experimental/fluidui/reference/components/tag-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tag-input-dark.webp?theme=dark" alt="ラベルの下に説明があり、go、gpu、desktop の3つのタグが表示された Topics フィールド。各タグには削除ボタンがあり、その後に別のタグを追加するための空のボックスが続く" width="588" height="106">
<img src="/assets/fluidui/reference/tag-input-light.webp?theme=light" alt="ラベルの下に説明があり、go、gpu、desktop の3つのタグが表示された Topics フィールド。各タグには削除ボタンがあり、その後に別のタグを追加するための空のボックスが続く" width="588" height="106">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func tagInputExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewTagInput(fluidui.TagInputOptions{
			Label:       "Topics",
			Description: "Press Enter or comma to add a tag.",
			Placeholder: "Add a topic",
			Tags:        []string{"go", "gpu", "desktop"},
			MaxTags:     6,
			Validate: func(tag string) error {
				if len(tag) < 2 {
					return fmt.Errorf("tags need at least two characters")
				}
				return nil
			},
		}))
}
```

## API

### NewTagInput

```go
func NewTagInput(options TagInputOptions) Element
```

NewTagInput は、チップとして表示される短い値のリストを編集します。Options.ID は id に置き換えられます。Into を使用すると、その \*TagInput にアクセスできます。

### TagInputOptions

```go
type TagInputOptions struct {
	ID, Parent      string
	Tags            []string
	Separators      []rune
	Placeholder     string
	Label           string
	Description     string
	MaxTags         int
	AllowDuplicates bool
	Disabled        bool
	Invalid         bool
	Validate        func(string) error
	OnChange        func(TagInputState)
	Flex            *FlexStyle
}
```

TagInputOptions は、トークン化されたテキストコントロールを構成します。タグはウィジェットの子ではなく値であるため、その意味はアプリケーションが管理します。Enter キーおよび構成された区切り文字のいずれかで、入力中の値が確定されます。フィールドからフォーカスが外れた場合も確定されます。

Separators が nil の場合、デフォルトはカンマです。nil ではない空のスライスを指定すると、Enter キーでのみ確定できます。Validate は、前後の空白除去、重複チェック、および MaxTags チェックの後に実行されます。AllowDuplicates が設定されていない限り、重複の比較では大文字と小文字が区別されません。すべてのメソッドとコールバックは、UI 更新 goroutine 上で実行する必要があります。

### TagInput

```go
type TagInput struct {
	// contains filtered or unexported fields
}
```

TagInput は、状態が保持されるタグフィールドです。チップのボタンは、ポインター操作またはキーボード操作でタグを削除します。入力中のテキスト欄では、通常のテキスト編集が維持されます。

#### メソッド

```go
func (t *TagInput) AddTag(value string) error
```

AddTag はタグを検証して追加します。無効な値は Errors に保持され、OnChange を通じて報告されます。現在のタグが無効な値で置き換えられることはありません。

```go
func (t *TagInput) Error() error
```

Error は、直近の検証エラーを返します。エラーがない場合は nil を返します。

```go
func (t *TagInput) Errors() []TagInputError
```

Errors は、現在の検証エラーのコピーを返します。

```go
func (t *TagInput) RemoveTag(value string) bool
```

RemoveTag は、完全に一致する最初のタグを削除し、そのタグが存在したかどうかを返します。

```go
func (t *TagInput) Root() *Widget
```

Root は、保持されているルートウィジェットを返します。

```go
func (t *TagInput) SetTags(tags []string) error
```

SetTags は、検証後に受け入れられたタグを置き換えます。スライスが実際に変更された場合にのみ OnChange を発行します。

```go
func (t *TagInput) Tags() []string
```

Tags は、受け入れられたタグのコピーを表示順で返します。

### UI.AddTagInput

```go
func (ui *UI) AddTagInput(options TagInputOptions) (*TagInput, error)
```

AddTagInput はタグ入力をマウントし、そのコントローラーを返します。Parent と Flex によってルートが配置されます。チップが折り返されて行が増えると、フィールド自体も拡大します。

この API をターミナルで読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTagInput` を実行します。
