---
title: "状態とバインディング"
description: "プロパティ、派生値、バインディングを使用して、FluidUI ウィンドウを最新の状態に保つ方法。"
slug: "experimental/fluidui/state"
sourcePath: "experimental/fluidui/state.md"
---

`window.Content` に渡した関数は、各ウィンドウの最初のフレームが表示される前に一度だけ実行されます。何かが変更されても、FluidUI はこの関数を再実行しません。代わりにウィジェットを値にバインドすると、値が変更されたときに、バインディングがその場でウィジェットを更新します。

そのため、ツリーの構築中に読み取った値は、その時点のまま変わりません。`fluidui.Text(name.Get())` はウィンドウを開いた時点の名前を表示します。`fluidui.Text("").BindText(name)` は名前の変更に追従します。

## プロパティ

`fluidui.Property` は、任意の型の値を1つ保持します。

```go
count := fluidui.NewProperty(0)

count.Set(5)
n := count.Get() // 5
```

- `Set` は値を保存し、監視しているすべての対象に通知します。現在の値と等しい値を設定しても、何も起こりません。
- どの goroutine からでも安全に使用できます。バインディングが変更を UI スレッドへ転送します。
- スライスは、`NewProperty`、`Set`、`Get` によってコピーされます。その後で元のスライスを変更しても、プロパティは変更されません。
- これは浅いコピーです。マップ、ポインター、およびスライスの各要素が指す対象は、プロパティと共有されます。

`Get` の後に `Set` を実行する処理は、2つのステップに分かれます。2つの goroutine がこの方法で同じカウントにそれぞれ1を加算すると、一方の加算が失われる可能性があります。`Update` は、どの goroutine からでも安全に、読み取りと書き込みを1つのステップとして実行します。

```go
count.Update(func(n int) int { return n + 1 })
```

この関数はプロパティがロックされている間に実行されるため、処理を短時間で終わらせ、関数内では同じプロパティを使用しないでください。

### プロパティを監視する

`Watch` は、変更のたびに指定した関数を呼び出します。戻り値として、監視を停止する関数を返します。

```go
cancel := count.Watch(func(n int) {
	log.Println("count is now", n)
})
defer cancel()
```

- 監視を開始した時点でプロパティが保持している値に対しては、関数は呼び出されません。
- この関数は、`Set` を呼び出した goroutine 上で実行されます。コントロールが値を書き込んだ場合、その goroutine は UI スレッドです。処理は短時間で終わらせ、この関数からウィジェットを操作しないでください。
- 複数の goroutine がプロパティを設定すると、呼び出しが順不同で到着することがあります。最新の値が必要な場合は、`Get` を呼び出してください。

値を画面に表示するために `Watch` は必要ありません。値をバインドしてください。

## Ref

`fluidui.Ref[T]` は、バインド可能なあらゆるものを表します。

```go
type Ref[T any] interface {
	Get() T
	Set(T)
	Watch(func(T)) (cancel func())
}
```

通常は `*fluidui.Property` を使用します。`Computed`、`Mapped`、`FieldOf`、`Lens` の戻り値も `Ref` であり、`fluidui.Nav` も同様です。データベースに保存される値など、独自のものを実装することもできます。その `Set` は、等しい値について監視側へ通知しないようにしてください。

## 派生値

`fluidui.Computed` は、別の1つの値から値を算出します。`Computed2` は、2つの値から同じ処理を行います。

```go
summary := fluidui.Computed(count, func(n int) string {
	return fmt.Sprintf("%d items", n)
})
greeting := fluidui.Computed2(first, last, func(a, b string) string {
	return "Hello, " + a + " " + b
})
```

- 結果は、読み取りはできても書き込みはできない `Ref` です。その `Set` は何もしません。
- 何かがこの値にバインドされているか、この値を監視している間は、ソースが変更されるたびに値を再計算し、結果が異なる場合にのみ伝達します。何も監視していない場合は、`Get` を呼び出したときに値を計算します。
- この関数は、ソースを設定した、または値を要求した goroutine 上で実行されます。計算だけを行うようにしてください。この関数内でプロパティを設定したり、ウィジェットを操作したりしないでください。

## 値を別の型として表示する

`fluidui.Mapped` はコピーを保持せずに、`Ref` を別の型として双方向に表現します。これにより、独自の型をコントロールに渡せます。

```go
type Mode string

mode := fluidui.NewProperty(Mode("light"))
choice := fluidui.Mapped(mode,
	func(m Mode) string { return string(m) },
	func(s string) Mode { return Mode(s) })
```

`choice` を `Select` にバインドすると、項目を選択したときに `mode` が設定されます。読み取り専用の値にするには、最後の引数として `nil` を渡します。

構造体の1つのフィールドを編集するには、`fluidui.FieldOf` を使用します。フィールドのアドレスを取得できない場合は、`fluidui.Lens` で同じ処理を行えます。対象部分を読み取る関数と、その部分を変更した構造体全体を返す関数を渡します。

## 要素にバインドする

以下はそれぞれ要素のメソッドです。示されている型の `Ref` を受け取ります。

| メソッド | 値 | 要素 | 方向 |
| --- | --- | --- | --- |
| `BindText` | `string` | テキストとタイポグラフィ、ラベル、バッジ、ボタン、トグル、キーボードキー、アラート、ドロップダウンボタン、テキストエリア、テキストビュー、Markdown ビュー | 表示 |
| `BindValue` | `string` | 入力、テキストエリア、プロンプト入力、セレクト、ラジオグループ、トグルグループ、タブ、コンボボックス、コマンド、OTP 入力、ページネーション、パンくずリスト、ツリービュー、サイドバー、日付選択、カレンダー、時刻選択、アコーディオン | 双方向 |
| `BindValue` | `string` | ドロップダウンメニュー、コンテキストメニュー | 選択のたびに書き込み |
| `BindChecked` | `bool` | チェックボックス、スイッチ、トグル | 双方向 |
| `BindNumber` | `float64` | スライダー、カルーセル | 双方向 |
| `BindNumber` | 0 から 1 までの `float64` | プログレスバー | 表示 |
| `BindItems` | `[]string` | セレクト、ドロップダウンメニュー、コンテキストメニュー、コンボボックス、コマンド | 表示 |
| `BindItems` | `[]string` | タグ入力 | 双方向 |
| `BindOptions` | `[]fluidui.SelectOption` | セレクト、ドロップダウンメニュー、コンテキストメニュー | 表示 |
| `BindEnabled` | `bool` | 任意の要素 | 表示 |
| `BindVisible` | `bool` | 任意の要素。ダイアログまたはその他のオーバーレイが開閉される | 表示 |
| `BindOpen` | `bool` | ダイアログ、アラートダイアログ、シート、ドロワー、ポップオーバー、ホバーカード、折りたたみ、アコーディオン | 双方向 |
| `BindTitle` | `string` | ダイアログ、アラートダイアログ、シート、ポップオーバー、ホバーカード（ドロワーのタイトルは`DrawerOptions`から取得） | 表示 |
| `BindDescription` | `string` | ダイアログ、アラートダイアログ、シート、ポップオーバー、ホバーカード | 表示 |
| `BindError` | `string` | フォーム内の入力、テキストエリア、日付選択、または時刻選択。空の値を指定するとクリアされる | 表示 |
| `BindImage` | 画像ソースである `string` | 画像、アバター | 表示 |
| `BindMorphState` | `string` | モーフ状態を持つ要素 | 表示 |
| `BindMotionVariant` | `string` | `WithMotion` を持つ要素。`WithMotion` の後に呼び出す | 表示 |

- 日付は `YYYY-MM-DD`、時刻は `HH:MM:SS` です。複数の日付、トグル、またはアコーディオンセクションは、カンマ区切りの1つの文字列になります。
- フォーカスされているテキストフィールドは、ユーザーが入力中の内容を保持します。フォーカスを失ったとき、または次に編集したときに新しい値を受け取ります。
- 要素が表示できないものをバインドするとエラーになり、ウィンドウは開きません。
- カラーピッカーは要素ではありません。独自の `BindValue` メソッドがあります。

## ウィンドウの起動後にバインドする

`fluidui.Bind` は、すでにウィンドウ内にあるウィジェットを接続します。ウィンドウの `*fluidui.UI`、ウィジェットの ID、`Ref`、および変更対象を指定する `Target` が必要です。UI スレッド上で呼び出してください。

```go
_, err := fluidui.Bind(ui, "status", status, fluidui.Target[string]{Name: "text"})
```

バインドを解除する関数と、不明な ID、または対象を表示できないウィジェットに対するエラーを返します。[イベントとアクション](/experimental/fluidui/events/#reach-the-window-from-your-code)では、`ui`の取得方法を説明します。

## フォーム

構造体を編集するには、各コントロールを 1 つのプロパティの`fluidui.FieldOf`にバインドし、値全体を検証して送信する`fluidui.FormOf`に配置します。[リスト、フォーム、データ](/experimental/fluidui/notes-app/)を参照してください。

## 名前とシークレット

`Named`は、`wails3 dev`の配下で再ビルドしてもプロパティの値を保持し、`MarkSecret`はその値を開発時の記録に含めないようにします。[再ビルド後も状態を保持する](/experimental/fluidui/rebuild-state/)を参照してください。

## 完全なプログラム

ボタンを押すとカウントします。チェックボックスをオフにするとカウントが非表示になります。

<!-- compile: state -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const showBox = "show"

func main() {
	count, show := fluidui.NewProperty(0), fluidui.NewProperty(true)
	label := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("Pressed %d times", n)
	})
	counter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(label).BindVisible(show).FontSize(24),
			fluidui.Button("Add one").OnClick(func() {
				count.Set(count.Get() + 1)
			}),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(showBox).BindChecked(show),
				fluidui.NewLabel("Show the count").For(showBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "counter",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "counter", Width: 420, Height: 220,
		Content: window.Content(counter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- `count`と`show`が状態です。`label`は`count`から導出されるため、この 2 つの同期を維持する必要はありません。
- ボタンが変更するのは`count`だけです。テキストはその変更に追従します。
- チェックボックスを押すと`show`に値が書き込まれ、`BindVisible`がテキストの表示と非表示を切り替えます。
- `NewLabel`を`For`とともに使用すると、その文言がチェックボックスの一部になり、文言を押してもチェックが入ります。

## よくある間違い

- **ツリーの構築中に値を読み取る。** `.Disabled(busy.Get())`は一度しか決定されません。`BindEnabled`を`Ref`とともに使用してください。
- **`Get`が返した値を変更するだけで終える。** プロパティには変更が通知されていません。`Set`を呼び出してください。
- **マップまたはポインターが指す構造体をその場で変更し、それを指定して`Set`を呼び出す。** プロパティはすでにそのマップまたはポインターを保持しているため、両者は等しいと判定され、誰にも通知されません。ポインターのスライスでも同様です。代わりに新しい値を作成してください：

  ```go
  next := maps.Clone(scores.Get())
  next["Ada"] = 10
  scores.Set(next)
  ```

- **`Watch`内または`Computed`関数内で時間のかかる処理を行う。** これらは`Set`を呼び出した goroutine 上で実行されます。その goroutine が UI スレッドの場合があり、その場合はウィンドウがフリーズします。

次へ：[イベントとアクション](/experimental/fluidui/events/)
