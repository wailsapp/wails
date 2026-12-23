---
title: "カードスタック"
description: "カードスタックは、1枚のカードを手前に表示し、その背後から次のカードが一部見えるようにします。ボタン、キーボード、またはスワイプでカード間を移動できます。セットアップ手順など、短い一連の項目に適しています。"
slug: "experimental/fluidui/reference/components/card-stack"
sourcePath: "experimental/fluidui/reference/components/card-stack.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/card-stack-dark.webp?theme=dark" alt="「アカウントを作成」というタイトルと「3ステップ中の1」という表示があるカード。その背後にはさらに2枚のカードの端が見え、右下には前へ／次へ矢印付きの「1 / 3」カウンターがある" width="833" height="345">
<img src="/assets/fluidui/reference/card-stack-light.webp?theme=light" alt="「アカウントを作成」というタイトルと「3ステップ中の1」という表示があるカード。その背後にはさらに2枚のカードの端が見え、右下には前へ／次へ矢印付きの「1 / 3」カウンターがある" width="833" height="345">
</figure>

## 例

これは、上の図を描画したコードです。`Element`を返すため、ウィンドウのツリーでこれを受け取る任意の場所に配置できます。

```go
func cardStackExample() fluidui.Element {
	return fluidui.NewCardStack(fluidui.CardStackProps{Label: "Setup steps", Height: 200},
		fluidui.CardStackCard{Title: "Create an account", Description: "Step 1 of 3",
			Content: []fluidui.Element{fluidui.NewText("Choose a name and a password.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Verify your email", Description: "Step 2 of 3",
			Content: []fluidui.Element{fluidui.NewText("Follow the link we sent you.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Invite your team", Description: "Step 3 of 3",
			Content: []fluidui.Element{fluidui.NewText("Add colleagues by email address.", fluidui.TextProps{})}})
}
```

## API

### NewCardStack

```go
func NewCardStack(props CardStackProps, cards ...CardStackCard) Element
```

NewCardStackは、保持型のフレックスカードと、フォーカス可能なスタックルートを組み合わせます。ルートは、アクティブな位置とラベルをグループとして公開します。表示される各カードはラベル付きグループです。ラベルが重複しないように、カードのタイトルと説明テキストはアクセシビリティツリーから除外されます。

キーボード：左／上キーと右／下キーでカード間を移動し、Home／Endキーで端へジャンプします。ポインター：アクティブなカードを水平方向にドラッグするとカードが切り替わり、アクティブなカードの背後にあるカードを押すとそのカードが手前に移動します。生成される前へ／次へコントロールは、アクセシビリティアクションを含む通常のボタン操作に対応します。生成されるIDは、"\<id>::card:\<index>"、"\<id>::previous"、"\<id>::next"、"\<id>::position"、"\<id>::controls"、"\<id>::focus-ring"です。Intoを使用して、その\*CardStackにアクセスします。

### CardStackProps

```go
type CardStackProps struct {
	Label         string
	Active        int
	Depth         int
	Height        float64
	Loop          bool
	HideControls  bool
	ReducedMotion bool
	Motion        *Transition
	OnChange      func(CardStackState)
}
```

CardStackPropsは、順序付きカードのスタックを構成します。操作できるのはアクティブなカードだけです。隣接するカードは、コンテキストを示すためにその背後に表示されたままになります。

Depthは、アクティブなカードの背後に表示するカードの枚数です。ゼロの場合はデフォルト値の3を使用し、負の値の場合はアクティブなカードだけを表示します。カード数は、利用可能な枚数の範囲に制限されます。Heightのデフォルト値は240論理ピクセルです。

Loopを指定すると、ナビゲーションは端から反対側へ循環します。指定しない場合、NextとPreviousは両端で停止します。モーションのデフォルトは、220msのイーズアウト変形です。ReducedMotionでは、代わりに即座に切り替わります。コントロールを非表示にしても、キーボードとスワイプによるナビゲーションは引き続き使用できます。

### CardStackCard

```go
type CardStackCard struct {
	ID, Title, Description string
	Content                []Element
}
```

CardStackCardは、保持型カードの1枚です。IDは省略可能です。空のIDは"\<stack-id>::card:\<index>"になります。TitleとDescriptionはContentの上に描画され、カードのアクセシブルなラベルと説明にもなります。

### CardStackState

```go
type CardStackState struct {
	Index, Count         int
	ActiveID, Title      string
	CanPrevious, CanNext bool
}
```

CardStackStateは、アクティブな位置とナビゲーションの可否を表します。

### CardStack

```go
type CardStack struct {
	// contains filtered or unexported fields
}
```

#### メソッド

```go
func (s *CardStack) Active() int
```

Activeは、ゼロ始まりのアクティブなカードのインデックスを返します。

```go
func (s *CardStack) Next() bool
```

Nextは次のカードを選択します。位置が変更されたかどうかを返します。

```go
func (s *CardStack) Previous() bool
```

Previousは前のカードを選択します。位置が変更されたかどうかを返します。

```go
func (s *CardStack) SetActive(index int) bool
```

SetActiveはカードを選択し、アクティブな位置が変更されたかどうかを返します。Loopを指定しない場合、インデックスは利用可能な範囲に制限されます。

```go
func (s *CardStack) State() CardStackState
```

Stateは、現在の位置とナビゲーションの可否を返します。

このAPIをターミナルで読むには、上記の任意の名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCardStack`を実行します。
