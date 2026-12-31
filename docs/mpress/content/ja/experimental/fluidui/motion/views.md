---
title: "ビューのモーション"
description: "FluidUI JSON ビューに、開始、終了、ホバー、プリセット、エフェクト、モーフ状態を追加する"
slug: "experimental/fluidui/motion/views"
sourcePath: "experimental/fluidui/motion/views.md"
---

ビューファイルでは、このガイドで説明する内容のほとんどを Go なしで実現できます。どのノードにも `motion` キーを指定でき、同じウィジェット上で、Go と同じ `MotionSpec`、コンポーネントトランジション、モーフ状態として扱われます。ファイルのほかの部分と同様に、アプリケーションの実行中に再読み込みされます。

## 開始と終了

`enter` はノードがビューにどのように現れるかを、`exit` はどのように消えるかを指定します。それぞれに、`preset` にある 97 アニメーションのいずれかを指定し、個別の `duration` と秒単位の `delay` を設定できます。

<!-- view: title -->
```json
{
  "id": "title",
  "type": "heading",
  "props": { "text": "Welcome", "level": 2 },
  "motion": {
    "enter": { "preset": "fadeInUp", "duration": 0.3, "delay": 0.1 },
    "exit": { "preset": "fadeOutDown", "duration": 0.2 }
  }
}
```

`visible` バインディングによってノードが非表示になると `exit` が再生され、再表示すると開始アニメーションがもう一度再生されます。

時間を省略すると `transition` の値が使われ、それも指定されていなければプリセット固有の値が使われます。終了時に待機するのは、`exit.delay` で指定されている場合だけです。

プリセットの代わりに、`enter` でノードの開始状態を、`exit` で終了状態を指定できます。その状態と、レイアウトされたノードの状態との間がアニメーションされます。

<!-- view: card -->
```json
{
  "id": "card",
  "type": "card",
  "motion": {
    "enter": { "opacity": 0, "y": 24 },
    "exit": { "opacity": 0, "scale": 0.9 },
    "hover": { "scale": 1.03 },
    "tap": { "scale": 0.97 },
    "transition": { "duration": 0.3, "ease": "easeOut" }
  },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

`hover`、`tap`、`focus` は、値が true の間適用されます。

アニメーション可能なプロパティは、`opacity`、`x`、`y`、`xPercent`、`yPercent`、`scale`、`scaleX`、`scaleY`、`rotate`、`blur`、`brightness`、`saturation`、`contrast`、`grayscale`、`sepia` です。

ファイルでは、`enter` と `exit` の横に `"preset": "fadeInUp"` と `"exitPreset": "fadeOutDown"` を指定することもできます。これは同じ内容を記述する旧形式です。現在も機能し、Constructor で次に編集すると移動されます。

## トランジション

`transition` には、秒単位の `duration` と `delay`、`ease`、`repeat` を指定できます。-1 にすると無期限に継続します。`enter` と `exit` で省略された時間のほか、ホバー、押下、エフェクト、状態の時間を決定します。スプリングには `spring` を単独で使用し、`default`、`gentle`、`wobbly`、`stiff`、`slow`、`snappy`、`molasses` のいずれかを指定します。

`ease` には、`linear`、`easeIn`、`easeOut`、`easeInOut`、`sineOut`、`sineInOut`、`cubicOut`、`cubicInOut`、`expoOut`、`circOut`、`backOut`、`elasticOut`、`bounceOut` のいずれかを指定します。エフェクトまたは状態の動きには、`linear`、`easeOut`、`easeInOut`、またはスプリングを使用します。

## エフェクト

`effect` は [コンポーネントトランジション](/experimental/fluidui/motion/transitions/)です。`visible` バインディングが変化したときに再生され、ノードはレイアウト内の位置を維持します。指定できるのは、`fade`、`slide`、`scale`、`blur`、`wipe`、`iris`、`dissolve`、`pixelate`、`ripple`、`none` のいずれかです。

<!-- view: details -->
```json
{
  "id": "details",
  "type": "card",
  "motion": { "effect": "iris", "transition": { "duration": 0.6, "ease": "easeInOut" } },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

カスタムシェーダーは、Go の `fluidui.TransitionShader` からのみ使用できます。これはプログラムですが、`wails3 edit check` にはコンパイル用の GPU がなく、ビューファイルはファイルを書き込めるものなら何からでも作成できるためです。

## 状態

`states` はノードの外観に名前を付け、`state` は開始時の外観を指定します。`state` バインディングで外観を1つ選択すると、その変化が [モーフ](/experimental/fluidui/motion/morphing/)になります。状態の `style` には、ファイルのほかの部分と同じスタイルプロパティを使って、ノード自体と異なる点を指定します。`parts` は、その内部のノードに対して同じ役割を果たします。

<!-- view: panel -->
```json
{
  "id": "panel",
  "type": "card",
  "style": { "width": "220px", "height": "90px", "background": "#3b4cca", "border-radius": "10px" },
  "motion": {
    "state": "small",
    "states": {
      "small": {},
      "large": {
        "style": { "width": "460px", "height": "170px", "background": "#d64678", "border-radius": "40px" },
        "parts": { "panel-text": { "style": { "opacity": "0.6" } } }
      }
    },
    "transition": { "duration": 0.6, "ease": "easeInOut" }
  },
  "bindings": { "state": { "source": "home.look", "mode": "oneWay" } },
  "children": [
    { "id": "panel-text", "type": "text", "props": { "text": "A morph between view states" } }
  ]
}
```

@image{src="/assets/guides/motion/view-morph.gif" alt="2つの状態間でモーフするビュー" expand}

ビューの背後にある Go 型に `Look fluidui.Property[string]` を追加し、その値を `large` に設定するとモーフが実行されます。空の値は開始状態です。コンポーネントファイル内では、内部ノードの名前が使用のたびに変更されるため、状態でスタイルを変更できるのはコンポーネント自身のルートだけです。

## ページとシーン

`pages` ノードは、アプリケーションの画面として、子のうち1つを一度に表示します。`value` バインディングには、表示するページを ID または名前で指定します。同じプロパティにバインドされたトグルグループやナビゲーションメニューの最上位項目を使って、ページ間を移動できます。`motion.scene` は [シーントランジション](/experimental/fluidui/motion/scenes/)です。ページの動作と、2つのページ上で対応するノードが一方から他方へどのように飛んで移動するかを指定します。

<!-- view: screens -->
```json
{
  "id": "pages_1",
  "type": "pages",
  "bindings": { "value": { "source": "home.page", "mode": "oneWay" } },
  "motion": {
    "scene": {
      "effect": "slide",
      "angle": 90,
      "transition": { "duration": 0.5, "ease": "easeInOut" },
      "links": [ { "from": "text_1", "to": "text_2", "fade": "through" } ],
      "parts": [ { "id": "text_3", "effect": "slide", "delay": 0.15 } ]
    }
  },
  "children": [
    { "id": "column_1", "type": "column", "name": "Home", "children": [
      { "id": "heading_1", "type": "heading", "props": { "text": "Good morning" } },
      { "id": "card_1", "type": "card", "children": [ { "id": "text_1", "type": "text", "props": { "text": "Recent project" } } ] }
    ] },
    { "id": "column_2", "type": "column", "name": "Projects", "children": [
      { "id": "heading_2", "type": "heading", "props": { "text": "Projects" } },
      { "id": "card_2", "type": "card", "children": [ { "id": "text_2", "type": "text", "props": { "text": "Open project" } } ] },
      { "id": "text_3", "type": "text", "props": { "text": "Website · Mobile app · Brand" } }
    ] }
  ]
}
```

ペアはノードの指定ではなく、常にファイルから推定されます。まず `motion.sceneKey` が同じ2つのノード、次に同じプロジェクトコンポーネントの2つのインスタンス、続いて各ページで同種の要素内の位置が同じ、同一カタログコンポーネントの2つがペアになります。ここでは、各ページで最初の見出し同士がペアになり、カード同士もペアになります。見出し、カード、画像、アバター、統計、チャート、テーブル、リスト、プログレスバー、バッジ、アイコンは位置によってペアになりますが、レイアウトと通常のテキストはペアになりません。ペア内のノードは、そのペアと一緒に移動します。

ファイルには、推定結果を変更するものだけが保持されます。`"off": true` を持つリンクはペアを除外し、本来ペアにならない2つのノード間のリンクはペアを追加します。リンクには、`fit`（`stretch`、`width`、`position` のいずれか）、`fade`（`through`、またはシーン全体を横切る `across`。テキストはデフォルトで横切ります）、`delay`、`transition` も指定できます。パートにはノード固有の開始アニメーションとして `effect`、`delay`、`transition` を指定でき、エフェクトと同様に `distance`、`angle`、`scale`、`blur` も指定できます。シーンの `effect` には、`fade`、`slide`、`scale`、`blur`、`none` のいずれかを指定し、`noMorph` を指定すると推定されたペアが除外されます。

Constructor でページノードを選択し、**モーション**を開くと、これらすべてを表示および変更し、キャンバス上で再生できます。

## 確認する

`wails3 edit check` はファイルのほかの部分と同様にモーションを検証し、誤っている箇所と、意図した可能性のある内容を示します。

```text
home.view.json node card property motion.enter.opcity: unknown property; did you mean opacity?
```

`wails3 edit list` は、`motion` が受け付ける内容を `motion` の下に出力します。これには、キー、プロパティ、プリセット、一般的な開始と終了、イージング、スプリング、エフェクトが含まれます。`wails3 mcp` の `wails_view_catalog` ツールはエージェントに同じ情報を提供し、`wails_view_check` はその内容を検証します。

Constructor のキャンバスではノードが静止状態で表示されるため、モーションが編集の妨げになりません。また、保存時にも `motion` キーが維持されます。Inspector には Motion タブがあり、Enter と Exit を設定できます。Play を使用すると、ファイルを変更せずにキャンバス上で両方を確認できます。`wails3 shot` と `wails_view_shot` は、モーションの終了位置を示します。モーションの抑制は、[Go の場合](/experimental/fluidui/motion/#reduced-motion)と同様に機能します。

`wails3 edit eject` はモーションを Go として `WithMotion` および `WithAnimationPreset` の形で書き出し、ページノードを `fluidui.Pages` として、シーンのペアを明示して書き出します。モーフ状態には変更内容を示す Go コードが必要なため、それらの名前を列挙した `TODO` が残されます。

ビューでは、`blur` や `brightness` などのフィルターをアニメーション化でき、前述の `wipe` エフェクトも使用できます。一部の機能は Go でのみ利用できます。テキストモーション、`WithWipe`、バリアント、ドラッグ、タイムライン、パーティクル、ガラス、シェーダーが該当します。`go-element` ノードを使用すると、これらのどれでもビューに配置できます。プロジェクトの `AGENTS.md` にあるビューガイドを参照してください。

次へ: [スクリーンショットと AI エージェント](/experimental/fluidui/agents/)。
