---
title: "クイックスタート"
description: "Wails アプリケーション、FluidUI ウィンドウ、レイアウト、状態、アクションを一つずつ追加しながら、fluid-starter アプリケーションを構築します。"
slug: "experimental/fluidui/first-app"
sourcePath: "experimental/fluidui/first-app.md"
---

Wails アプリケーションを作成したことがあれば、ここで扱う内容のほとんどはすでにご存じでしょう。FluidUI が変えるのはウィンドウ内の内容であり、その周囲のアプリケーションではありません。このページでは、`fluid-starter` アプリケーションを一つずつ組み立てながら、各行の役割を説明します。

`wails3 init -n hello -t fluid-starter` には完成済みの `main.go` が用意されています。手順を追うには、`main` を空にし、読み進めながら各部分を追加してください。

## アプリケーション

```go
app := application.New(application.Options{
	Name: "hello",
	Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
})
if err := app.Run(); err != nil {
	log.Fatal(err)
}
```

- `application.New` と `app.Run` は、通常の Wails アプリケーションと同じです。メニュー、ダイアログ、サービス、イベントは、いずれも従来どおり動作します。
- `Assets` は設定しません。FluidUI ウィンドウはウィジェットを自ら描画するため、配信する Web フロントエンドはありません。
- `Mac` の行は、最後のウィンドウが閉じられたときに終了するよう macOS に指示します。Windows と Linux では、もともとそのように動作します。

## ウィンドウ

`app.Run` の前で、ウィンドウを作成します。

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "hello", Width: 420, Height: 220,
	Content: window.Content(func() fluidui.Element {
		return fluidui.Text("Who are you?")
	}),
})
```

- `NewFluidUIWindow` は `NewWithOptions` の代わりになります。そのオプションは `WebviewWindowOptions` でおなじみのものから、Web ページにしか意味がないものを除いたものです。
- `Content` は `URL` を置き換えます。これは、ウィンドウに表示する内容を返す関数です。`window.Content` は、最初のフレームの前にウィンドウごとにこの関数を一度実行します。
- `fluidui.Text` は要素です。ここでは、1 行のテキストを表す一つのウィジェットです。

`wails3 dev` を実行すると、質問を表示したウィンドウが開きます。

## レイアウト

`Text` を、三つのウィジェットを並べた列に置き換えます。

```go
return fluidui.FlexColumn(
	fluidui.Text("Who are you?").FontSize(24).Weight(600),
	fluidui.Input().Placeholder("Your name").Fluid(),
	fluidui.Button("Greet"),
).Padding(24).Gap(12)
```

- 各コンストラクターは、ウィジェットに表示する内容を受け取り、`Element` を返します。
- 要素のメソッドは、その外観や動作を設定して要素自身を返すため、連鎖して呼び出せます。`FontSize` と `Weight` はテキストのスタイルを設定し、`Placeholder` は空のフィールドにヒントを表示し、`Fluid` はフィールドを列と同じ幅にします。
- レイアウトには flexbox を使用します。`FlexColumn` は子要素を縦に積み重ね、`Padding` は子要素を端から内側に配置し、`Gap` は子要素の間隔を空けます。

保存すると、`wails3 dev` がフィールドとボタンを含むアプリケーションを再ビルドします。

## 状態

フィールドはまだ何も行いません。`main` の先頭で、二つのプロパティを作成します。

```go
name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
```

次に、見出しとフィールドをそれぞれのプロパティにバインドします。

```go
fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
```

- `fluidui.Property` は値を保持し、そこにバインドされたものはすべてその値に追従します。どの goroutine からでも安全に使用できます。状態は Go 内にとどまるため、生成されるバインディングはなく、同期を保つべき JavaScript もありません。
- `BindText` は一方向です。`greeting` が変わると、見出しも変わります。見出しのテキストはプロパティから与えられるため、見出し自体のテキストは空になっています。
- `BindValue` は双方向です。入力すると `name` が変わり、`name` を設定するとフィールドが変わります。

## アクション

ボタンに処理を追加します。

```go
fluidui.Button("Greet").Do(func() error {
	greeting.Set("Hello, " + name.Get())
	return nil
}),
```

- ボタンが押されると、`Do` がその関数を実行します。関数は UI スレッドの外で、アクションが発生した順に一つずつ実行されるため、処理が遅くてもウィンドウはフリーズしません。
- プロパティを設定すると、アクション内かそれ以外の場所かを問わず、そこにバインドされたものが更新されます。
- 返したエラーはユーザーに表示されます。

名前を入力し、**Greet** を押してください。

## ファイル全体

これが、`wails3 init` によって作成される `main.go` です。コンテンツを構築する関数には `hello` という名前があり、`window.Content` に渡されます。

<!-- compile: hello -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
	hello := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
			fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello, " + name.Get())
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(hello),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/greeted-light.webp" dark="/assets/fluidui/greeted-dark.webp" alt="Ada Lovelace と入力して Greet を押した後のスターターアプリケーション。見出しには Hello, Ada Lovelace と表示されている" expand}

## 変更して再ビルドする

名前を入力してから、`"Greet"` を `"Say hello"` に変更して保存してください。`wails3 dev` がアプリケーションを再ビルドして再起動しても、入力した名前はフィールドに残ります。それまで実行されていたビルドが、置き換わるビルドに状態を引き渡すためです。コンパイルに失敗した場合は、ターミナルにエラーが表示され、修正するまでアプリケーションは開いたままになります。

フィールドをバインドすると、そのプロパティに名前が付き、名前のあるプロパティは保持されるため、入力した名前が復元されました。どこにもバインドされていないプロパティでも、`fluidui.NewProperty(0).Named("count")` のように `Named` で名前を付ければ復元されます。`fluidui.NewProperty("")` の `""` など、コード内でプロパティの初期値を変更すると、保持された値ではなく新しい値が表示されます。何も保持されていない状態から開始するには、`wails3 dev` のターミナルで `n` と入力し、Enter キーを押してください。詳しくは、[再ビルド後も状態を保持する](/experimental/fluidui/rebuild-state/)を参照してください。

## 要素に ID を付ける

このアプリケーションには ID が付いたものはなく、ID は必要ありません。ウィンドウは、最初の列にある最初のフィールドを表す `@flex1/input1` のように、各ウィジェットをその位置によって識別します。次のように、何かが要素を再び見つける必要がある場合は、`ID` で要素に ID を付けます。

- `Focus`、`Lookup`、`ScrollTo`、およびその他の `UI` メソッドを介して要素を見つけるコード。
- 別の要素。`Trigger`、`CloseTarget`、`For` は、それぞれが開くもの、閉じるもの、またはラベルを付けるものを名前で指定します。
- ID を使ってウィジェットを操作する AI エージェントまたはテスト。
- 要素を移動した後の再ビルド。フィールドの上に別のフィールドを追加すると、そのフィールドの位置が変わり、ID が付いている場合に限りテキストが復元されます。

入力ミスによって何も見つからない状態になるのではなく、コンパイルに失敗するよう、ID は定数として宣言します。

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name").BindValue(name).Fluid()
```

ID はウィンドウ内で一意でなければならず、空にすることも、`@` で始めることもできません。

## ほかに何があるか調べる

Go に確認します。

```sh
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.BindValue
go doc github.com/wailsapp/wails/v3/pkg/fluidui/window
```

次へ：[チュートリアル：メモアプリ](/tutorials/05-notes-fluidui/)。または、先に概念を学ぶ場合は、[FluidUI の仕組み](/experimental/fluidui/how-it-works/)。
