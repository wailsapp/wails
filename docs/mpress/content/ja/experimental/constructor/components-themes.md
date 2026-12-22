---
title: "コンポーネントとテーマ"
description: "ビューから独自のコンポーネントを作成し、独自のテーマも作成します。"
slug: "experimental/constructor/components-themes"
sourcePath: "experimental/constructor/components-themes.md"
---

## 独自のコンポーネントを作成する

コンポーネントは、ほかのコンポーネントを組み合わせたファイルです。Constructor で作成するには、Inspector の **Project** タブを開き、**New component…** を選択します。ファイルはデザインの横に開きます。後で再度開くには、同じタブの **Edit stat-tile** を使用します。または、ターミナルで次のように実行します。

@image{light="/assets/constructor/component-wizard-light.webp" dark="/assets/constructor/component-wizard-dark.webp" alt="New component の最初の手順：空の状態から始めるか、既存のコンポーネントを複製するか、エージェントに作成を依頼します" expand}

```sh
wails3 edit new component stat-tile
```

### コンポーネントファイルを記述する

`views/components/stat-tile.component.json` の内容をすべて次の内容に置き換え、保存します。

```json
{
  "version": 1,
  "description": "A number with a caption",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "events": ["press"],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 3 } },
      { "id": "open", "type": "button", "props": { "label": "Open" }, "events": { "click": "{press}" } }
    ]
  }
}
```

### ビューで使用する

ほかのコンポーネントと同様に、ビューの `children` リストに追加します。`value` は直接設定することも、バインドすることもできます。バインディングは、値が厳密に `{value}` であるすべての内部プロパティに適用されます。

```json
{
  "id": "taps",
  "type": "stat-tile",
  "props": { "caption": "Taps" },
  "bindings": { "value": { "source": "preferences.count", "mode": "oneWay" } }
}
```

保存するとすぐに表示され、Constructor の Library の Project セクションにも追加されます。標準コントロールだけを使用しているため、どのテーマでも機能します。`{ "type": "slot" }` ノードは、子要素を配置する場所を示します。別のプロジェクトで再利用するには、ファイルをコピーします。

### コンポーネントのイベント

コンポーネントのイベントは、Go コードがなくても機能します。`events` で `press` を宣言し、ボタンから `{press}` を使って発生させます。Open を押すと、Console に `component event` が表示されます。準備ができたら、`"events": { "press": "preferences.tap" }` を使ってアクションに接続します。または、`main.go` の `LoadView` の後に次の内容を追加して、すべてのコンポーネントをリッスンします。

```go
page.OnComponentEvent(func(event view.ComponentEvent) {
	log.Printf("%s %q raised %s", event.Component, event.Node, event.Event)
})
```

### 実行中にコンポーネントを追加する

コンポーネントはデータなので、アプリケーションは実行中にも、ユーザーが選択したファイルやサーバーからのレスポンスなど、任意の場所からコンポーネントを受け取れます。`bindings` がすでに存在し、`data` にコンポーネントファイルの内容が `[]byte` として格納されている場合、`main.go` で次のように記述します。

```go
err := bindings.RegisterComponent("stat-tile", data)
```

それ以降は、ほかのコンポーネントと同様に扱われ、そのコンポーネントを使用している開いているビューは再描画されます。これはビルド済みのアプリケーションでも機能し、プラグインや LLM はこの仕組みを使ってアプリケーションに機能を追加できます。

## 独自のテーマを作成する

### 組み込みの外観を比較する

組み込みの外観には、`borealis` と `australis` の 2 種類があります。比較するには、Inspector の **Project** タブにある **Look** でいずれかを選択します。キャンバスはすぐに変わりますが、Constructor 自体のパネルは変わりません。**Save all** を押すとビューのファイルに保存され、実行中のアプリケーションにも反映されます。手動で設定する場合は、ビューの先頭に `theme.family` を記述します。ライトとダークは滑らかに切り替わります。実行中のアプリケーションで **Appearance** を試してください。

@image{light="/assets/constructor/project-tab-light.webp" dark="/assets/constructor/project-tab-dark.webp" alt="Inspector の Project タブ：外観、テーマのプライマリカラーと角の半径、および新しいビュー、コンポーネント、テーマ" expand}

### 独自のテーマを記述する

独自のテーマを作成するには、Project タブで<strong>新しいテーマ…</strong>を選択します。これにより、デザインの隣にあるファイルが開きます。または、テーマファイルを作成します。Go では、`skins.ParseTheme`が同じ形式を読み取り、`window.Theme`がその戻り値を受け取ります。ターミナルからファイルを作成するには、次のようにします。

```sh
wails3 edit new theme brand
```

`views/themes/brand.theme.json` の内容をすべて次の内容に置き換えます。

```json
{
  "extends": "australis",
  "tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
  "dark": { "primary": "#a78bfa" },
  "metrics": { "buttonHeight": 40 }
}
```

### テーマを適用する

Look で **Brand** を選択するか、ビューで `"theme": { "family": "brand" }` を設定して保存します。テーマはウィジェットを置き換えるのではなく、同じウィジェットを変更するため、すべてのコントロールに反映されます。トークンのスペルを間違えると、使用可能な名前とともにエラーが報告されます。

アプリケーションは、設定画面などから、読み込まれたビューの `page.SetFamily("brand")` を使って実行中にテーマを変更することもできます。コントロールの状態は保持されます。

次へ：[AI エージェントを活用する](/experimental/constructor/agents/)。
