---
title: "コンポーネントギャラリー"
description: "ボタン、チャート、地図、PDF ビューアーなどの FluidUI コンポーネントを実際に操作できるギャラリーを備えたプロジェクトを作成し、任意のコンポーネントの Go コードをコピーできます。"
slug: "experimental/fluidui/components"
sourcePath: "experimental/fluidui/components.md"
---

1 つのテンプレートで、実際に動作する多数のコンポーネントを確認できます。このテンプレートからプロジェクトを作成します。

```sh
wails3 init -n components -t fluid-components
cd components
wails3 dev
```

## ギャラリーを見る

@carousel{label="コンポーネントギャラリー"}
@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="コンポーネントギャラリー：上部に検索ボックスがあるセクションのサイドバーと、統計タイル、チャート、カレンダー、タスクテーブルを備えたダッシュボード" expand}

<strong>ダッシュボード。</strong>サイドバーには各セクションが一覧表示されます。<strong>コンポーネントを検索</strong>に入力して絞り込み、移動先のセクションを選択します。
---
@image{light="/assets/fluidui/components-buttons-light.webp" dark="/assets/fluidui/components-buttons-dark.webp" alt="4 種類のボタン、長押しで確定するボタン、アバターグループ、区切り線付きの画像比較、入力欄、タグ入力、日付と時刻の選択ツール、スライダー、ダイヤル" expand}

<strong>コントロール。</strong>ボタン、長押しした場合にのみ確定するボタン、アバター、画像比較、入力欄、タグ、日付と時刻、スライダー、ダイヤル。
---
@image{light="/assets/fluidui/components-charts-light.webp" dark="/assets/fluidui/components-charts-dark.webp" alt="地域別の週間アクティビティを示す棒グラフ、合計値付きのドーナツグラフ、ワークスペースのストレージを示すツリーマップ" expand}

<strong>チャート。</strong>棒グラフ、ドーナツグラフ、ツリーマップ。ホバー、選択、凡例に対応しています。
---
@image{light="/assets/fluidui/components-data-grid-light.webp" dark="/assets/fluidui/components-data-grid-dark.webp" alt="列のサイズ変更とページングに対応した 800 個のファイルのデータグリッド、ハートを描いたピクセルグリッド、ツールバー付きのリッチテキストエディター" expand}

<strong>データグリッドとリッチテキスト。</strong>並べ替え、サイズ変更、順序変更、ページング、ピクセルグリッド、編集可能なリッチテキスト。
---
@image{light="/assets/fluidui/components-graph-light.webp" dark="/assets/fluidui/components-graph-dark.webp" alt="関係グラフ、接続されたノードとミニマップを備えたワークフロービルダー、カードの仮想グリッド、編集可能なグリッド" expand}

<strong>グラフとグリッド。</strong>関係グラフ、ワークフロービルダー、1,200枚のカードを表示する仮想グリッド、セルを編集できるグリッド。
---
@image{light="/assets/fluidui/components-inspectors-light.webp" dark="/assets/fluidui/components-inspectors-dark.webp" alt="検索ボックス、パスバー、アウトライン、プロパティリスト、ボックスモデルを備え、その下にドッキング可能なワークスペースがあるインスペクター" expand}

<strong>インスペクターとドッキング。</strong>検索、アウトライン、プロパティリスト、ボックスモデル、さらに分離して元に戻せるドラッグ可能なパネル。
---
@image{light="/assets/fluidui/components-terminal-light.webp" dark="/assets/fluidui/components-terminal-dark.webp" alt="ANSI カラー対応のターミナル、アイコンボタンとトグル、ダイアログランチャー、3 種類のトーンの通知、進捗表示、カードスタック" expand}

<strong>ターミナルとフィードバック。</strong>ターミナル、アイコンツール、ダイアログ、通知、進捗表示、カードスタック。
---
@image{light="/assets/fluidui/components-conversation-light.webp" dark="/assets/fluidui/components-conversation-dark.webp" alt="通知、進捗表示、カードスタック、タイポグラフィのサンプル、メッセージ、アクティビティ行、入力欄を備えた会話" expand}

<strong>会話。</strong>アバターとアクティビティを伴うメッセージ、および次のメッセージを書くための入力欄。
---
@image{light="/assets/fluidui/components-map-light.webp" dark="/assets/fluidui/components-map-dark.webp" alt="地図セクション：シドニーの OpenStreetMap タイルの上に都市検索ボックスがあり、地図上には都市を示すマーカーとズームボタンが表示されている" expand}

<strong>地図。</strong>地図を移動すると OpenStreetMap タイルが読み込まれ、検索ボックスで都市を検索できます。
---
@image{light="/assets/fluidui/components-pdf-light.webp" dark="/assets/fluidui/components-pdf-dark.webp" alt="パンフレット「This is Wales」を表示する PDF ビューアー：左側に縦長ページのサムネイルとその下のページ番号があり、ページ操作とズーム操作の下に、それらと並んで表紙が 173% で表示されている" expand}

<strong>PDF ビューアー。</strong>Go でドキュメントを読み込んで描画し、ページのサムネイル、ページ操作、ズーム操作を提供します。
@end

### ライトとダークを切り替える

ヘッダーのスイッチでライトモードとダークモードを切り替えられ、ウィンドウはデスクトップの設定に従います。スイッチを操作した後は、デスクトップの設定が次に変更されるまで、選択したモードが維持されます。

## 含まれるもの

- コントロール：ボタン、長押しした場合にのみ確定するボタン、トグル、スライダー、ダイヤル、入力欄、タグ、日付と時刻、色、メニュー、コンテキストメニュー。
- データ：並べ替え、サイズ変更、順序変更、ページングに対応したデータグリッドと、セルを編集できるデータグリッド、1,200 枚のカードを表示する仮想グリッド、ツリー、プロパティリスト、アウトライン。
- チャート：棒グラフ、ドーナツグラフ、ツリーマップ、トーンカーブ、関係グラフ。
- ドキュメント：編集可能なリッチテキスト、Markdown、unified diff、ターミナル、PDF ビューアー。
- レイアウト：分離して元に戻せるドラッグ可能なドッキングパネル、グリッドレイアウト、カードスタック、ダイアログ。
- 会話：アバターとアクティビティを伴うメッセージ、および次のメッセージを書くための入力欄。
- メディア：スライダー付きの画像比較、アバター、アイコン。

## コードを探す

`main.go`がウィンドウを開きます。ウィンドウ内のすべての要素は `github.com/wailsapp/wails/v3/pkg/fluidui` のみで構築された `gallery` パッケージのものであり、Wails のほかの機能は使用していません。各セクションは `Demo` のメソッドであり、ウィンドウ内の該当部分を返します。実装方法を確認するには、`gallery/maps.go` にある `func (d *Demo) maps()` など、そのセクションのメソッドを探し、必要な部分を自分のプロジェクトにコピーしてください。

ギャラリーでは全体を通してツールキット自体のウィジェットを使用しているため、ここに表示されるウィジェットは実際に使用できます。`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid`などに、それぞれの説明があります。

次へ: [コンポーネント](/experimental/fluidui/reference/components/)。各コンポーネントの画像、使用例、API を個別のページで確認できます。
