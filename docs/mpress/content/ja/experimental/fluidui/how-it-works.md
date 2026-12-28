---
title: "FluidUI の仕組み"
description: "基本となる考え方：要素、コンテンツ関数、状態とバインディング、ID、スレッド、再ビルド後も保持されるもの。"
slug: "experimental/fluidui/how-it-works"
sourcePath: "experimental/fluidui/how-it-works.md"
---

このページでは、FluidUI アプリケーションの背景にある考え方を説明します。手順を示すものではありません。コードがなぜこのような形になっているのかを知りたいときに、[クイックスタート](/experimental/fluidui/first-app/)の後でお読みください。

## ウィンドウは要素のツリー

ウィンドウはツリーとして記述します。各ノードは `fluidui.Element` であり、関数を呼び出して作成します。

```go
fluidui.FlexColumn(
	fluidui.Text("Settings").FontSize(24),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Save"),
	).Gap(8),
).Padding(24).Gap(12)
```

`Padding` や `Variant` などの要素のメソッドは、その要素に何らかの設定を行って要素自体を返すため、呼び出しを連鎖できます。レイアウトには flexbox を使用します。[レイアウト](/experimental/fluidui/layout/)を参照してください。

独自のコンポーネントは、要素を返す関数です。[独自のコンポーネント](/experimental/fluidui/components-in-go/)を参照してください。

## 要素を作成する 2 つの方法

多くのウィジェットには、短い名前と `New` 形式の名前があります。

```go
fluidui.Button("Save").Variant(fluidui.Outline).OnClick(save)
fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: save})
```

- **短い名前**にはウィジェットに表示する内容を渡し、残りはメソッドを連鎖させて追加します。ガイドではこの形式を使用しています。
- **`New` 形式の名前**には、props または options 構造体を渡します。[コンポーネントのページ](/experimental/fluidui/reference/components/)ではこの形式を使用しています。また、`NewDataTable` などの一部の大規模なウィジェットには、この形式しかありません。

どちらも `Element` を返し、同じメソッドを使用できます。1 つのツリー内で両方を併用することもできます。

## コンテンツ関数は一度だけ実行される

`window.Content`には、ツリーを返す関数を渡します。FluidUI はウィンドウを開くときに、この関数を**各ウィンドウにつき一度だけ**呼び出します。これはレンダー関数ではありません。値を変更しても再度呼び出されず、古いツリーと新しいツリーが比較されることもありません。

この関数が返したものは実際のウィジェットになり、そのまま存続します。各ウィジェットは、フィールド内のテキストやリストのスクロール位置など、固有の状態を保持します。ウィンドウの表示内容を変更するには、ウィジェットがバインドされている値を変更します。要素のメソッドは要素を構築するためのものなので、ウィンドウに要素を渡す前に呼び出してください。

コードが再度実行される箇所の一つがリストです。`fluidui.List`は、表示範囲に入った行または変更された行ごとに行関数を呼び出します。[リスト、フォーム、データ](/experimental/fluidui/notes-app/)を参照してください。

## 状態はプロパティに保持される

`fluidui.Property`は値を保持します。**バインディング**は、プロパティをウィジェットの一つの要素に接続します。プロパティが変更されると、そのウィジェットがその場で更新されます。

```go
name := fluidui.NewProperty("")

fluidui.Input().BindValue(name) // both ways: typing sets name, and setting name fills the field
fluidui.Text("").BindText(name) // one way: the text follows name
```

プロパティはコンテンツ関数の外で作成します。そのウィンドウだけで使用する場合は、関数内で作成してもかまいません。2 つのウィンドウが同じプロパティをバインドすると、両方が一つの値に追従します。

新しい値が古い値と等しい場合、`Set`は何もしません。そのため、ポインターや map の参照先を変更してから、同じものを再度 `Set` しないでください。変更は通知されません。変更済みのコピーを作成し、それを `Set` してください。`Get`から取得するスライスはスライスのコピーなので、要素を追加して、その結果を `Set` できます。

その他のバインディングや、ほかの値から算出する値については、[状態とバインディング](/experimental/fluidui/state/)で説明しています。

## ID

ほとんどの要素に ID は必要ありません。FluidUI は、ツリー内の位置に基づいて各ウィジェットに名前を付けます。コード、別の要素（ダイアログを開くボタンなど）、テスト、AI エージェントが要素を後で見つける必要がある場合は、`.ID(...)`を使って ID を付けてください。

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name")
```

ID はウィンドウ内で一意です。

## アクションとスレッド

ウィンドウには、描画と入力処理を行う**UI スレッド**があります。ウィジェットに応答する方法は 2 つあり、それぞれ異なる場所で実行されます。

| 記述するもの | 実行場所 | 用途 |
| --- | --- | --- |
| `OnClick`, `OnChange` | UI スレッド上 | プロパティの設定やフォーカスの移動など、すぐに完了する処理 |
| `Do`, `DoWith` | UI スレッド外。ウィンドウごとに一度に一つずつ、順番に実行 | 時間がかかる可能性や失敗する可能性がある処理（ファイル、ネットワーク、データベースなど） |

`OnClick`の処理が遅いと、ウィンドウがフリーズします。アクションの処理が遅くてもフリーズはしませんが、後続のアクションは待機します。アクションから返されたエラーはユーザーに表示されます。

```go
fluidui.Button("Clear").OnClick(func() { name.Set("") })
fluidui.Button("Save").DoWith(fluidui.With(name, save))
```

`DoWith`は、ボタンが押された時点の値を関数に渡します。ここで `save` は `func(string) error` です。

プロパティはどの goroutine から設定しても安全なので、アクションや独自の goroutine からそのまま `Set` を呼び出せます。`Focus`など、ウィンドウ自体に対する呼び出しは UI スレッド上で行う必要があります。それ以外の場所からは、次のセクションに示すように `Post` に渡してください。[イベントとアクション](/experimental/fluidui/events/)を参照してください。

## Element、Widget、UI

API には 3 つの名前が登場します。主に必要なのは最初のものです。

- <strong>`Element`</strong>は、何を作成するかを記述します。これらを使ってツリーを構築します。
- <strong>`Widget`</strong>は、要素の背後にある動作中のコントロールです。公開されていますが安定した API ではないため、バインディングを優先してください。
- <strong>`UI`</strong>は、一つのウィンドウに属する動作中のウィジェットの集合です。ID を指定してウィジェットを操作する場合や、処理を UI スレッドで実行する場合に使用します。

`window.WithView`を使うと、ウィンドウが開くときにそのウィンドウの `UI` を取得できます。

```go
var ui *fluidui.UI

content := window.Content(build, window.WithView(func(v *window.View) { ui = v.UI }))
```

後でアクションから行う場合：

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

## 再ビルド時の動作

`wails3 dev`では、Go ファイルを保存すると新しいプログラムがビルドされ、再起動します。新しいプログラムではコンテンツ関数が再度実行されます。古いプログラムは停止する前に、名前付きプロパティと、入力、選択、スクロールの状態を引き渡します。プロパティをバインドすると、そのプロパティに名前が付きます。復元されるものとされないものについては、[再ビルド後も状態を保持する](/experimental/fluidui/rebuild-state/)を参照してください。

## React、Flutter、SwiftUI の経験がある場合

関数で構築するツリーという点では見慣れたコードですが、動作は異なります。

| 想定しがちな動作 | FluidUI での動作 |
| --- | --- |
| 状態が変わるたびに、レンダー関数、`build`関数、または `body` 関数が再度実行される | コンテンツ関数は各ウィンドウにつき一度だけ実行される |
| フレームワークがツリーを比較し、異なる部分を更新する | バインディングがウィジェットを直接更新する |
| コンポーネント内で状態を宣言する | `Property`は通常の Go の値です。任意の場所に保持して渡せます |
| レンダー中に派生値が再計算される | `fluidui.Computed`は、読み取り元の値に追従する |
| ツリー内の `if` を使って何かを表示する | 構築したうえで、`BindVisible`を使って表示または非表示にする |

コンテンツ関数内の `if` やループも通常どおり機能します。これはウィンドウの初期状態を決定するものであり、再度実行されることはありません。

次へ：[レイアウト](/experimental/fluidui/layout/)。
