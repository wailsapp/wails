---
title: "背景、shadcn のインポート、モーション、ウィンドウ、ビルド"
description: "背景、shadcn/ui フロントエンドの変換、モーション、ウィンドウの追加、ビューを含むプロジェクトのビルド。"
slug: "experimental/constructor/more"
sourcePath: "experimental/constructor/more.md"
---

## ビューの背景

`background` には、CSS と同様に、色、`linear-gradient(...)`、`radial-gradient(...)`、
`url(file)`、およびそれらのレイヤーを指定できます。さらに、`background-size`、`background-repeat`、
`background-position`も併用できます。`var(--w-accent)`トークンはストップとして機能し、
テーマの変更にも追従します。

<!-- view: background -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px", "border-radius": "16px",
  "background": "#102030 url(photo.jpg)",
  "background-size": "cover", "background-repeat": "no-repeat", "background-position": "center"
} }
```

画像ファイルは、`image`コンポーネントの`src`と同様に検索、バンドル、追跡され、
見つからない場合は`background`に報告されます。画像は CSS と同様に配置されるため、
`background-size`を指定しなければ、元のサイズで繰り返し表示されます。コントロールは自身の領域を塗りつぶすので、
グラデーションや画像はコントロールを囲むコンテナに設定します。ビューにもその旨が示されます。`card`または`dialog`では、
`background`は塗りつぶしだけを置き換えます。スキンの境界線、影、角は維持されます。
`"overflow": "hidden"`は、子要素を角丸ボックスの内側に収めます。

## shadcn/ui フロントエンドを変換する

FluidUI は[shadcn/ui](https://ui.shadcn.com)の移植として始まったため、shadcn フロントエンドは
ほぼそのまま変換できます。既存のフロントエンドがある場合、2 つのコマンドで機械的な変換を行えます。これらは
`../my-app`にあるプロジェクトを使用するため、自分のプロジェクトを指定してください。

```sh
# Colours and radius, including oklch values, for light and dark
wails3 edit import theme ../my-app/src/index.css my-app

# A JSON work list: every component, icon, Tailwind class and hook, and what each becomes
wails3 edit import shadcn ../my-app/src > conversion.json
```

次に、`conversion.json`を`AGENTS.md`とともにエージェントへ渡します。
`missing`の下に列挙されたものには、まだ同等の機能がありません。また、`useState`、`useEffect`、ハンドラーは
Go に変換する必要があります。

## ビュー内で動かす

どのノードにも`motion`キーを設定できます。同じウィジェットで、Go と同じモーションが適用されます。

@image{light="/assets/constructor/motion-tab-light.webp" dark="/assets/constructor/motion-tab-dark.webp" alt="Save ボタンの Inspector の Motion タブ。表示時と非表示時、ホバー時と押下時の動作、およびタイミングが表示されている" expand}

```json
{
  "id": "card", "type": "card",
  "motion": {
    "preset": "fadeInUp",
    "exit": { "opacity": 0 },
    "hover": { "scale": 1.03 },
    "transition": { "duration": 0.4, "ease": "easeOut" }
  }
}
```

さらに、`enter`、`tap`、`focus`、`exitPreset`、`iris`などの`effect`、および
外観をモーフィングするための`state`バインディングを持つ`states`も指定できます。`wails3 edit check`はそれを検証し、
`wails3 edit list`は指定できる内容を`motion`の下に出力します。カスタムシェーダーは Go でのみ使用できます。

### 画面間を移動する

Library の Layout グループにある**Pages**ノードは、ページを一度に 1 つ表示します。その値を
ナビゲーションメニューまたはトグルグループと同じプロパティにバインドすると、項目を選ぶことで
ページが切り替わります。Layers で Pages ノードを選択し、**Motion**を開きます。その**Scene**セクションでは、
2 つのページで対応する要素が一方から他方へ飛ぶように移動し、キャンバス上で切り替えが再生されます。

@image{light="/assets/constructor/scene-section-light.webp" dark="/assets/constructor/scene-section-dark.webp" alt="Pages ノードの Scene セクション。Home から Projects への遷移、Play と Back、スクラブバー、下からスライドインするページ、および提案された 2 組のペアである見出しとカードが表示されている" expand}

コンポーネントの種類と位置に基づいてペアが提案され、何かを変更するまでは
何も書き込まれません。ペアを無効にしたり、フィット、フェード、遅延を設定したり、
各ページのコンポーネントから 1 つずつ選んでペアを追加したり、任意のコンポーネントに独自の登場モーションを設定したりできます。
スクラブバーをドラッグすると、シーンを特定の時点で止められます。ページ上のコンポーネントを選択すると、その Motion タブに
移動先が表示されます。また、シーンキーを指定して、名前でペアにできます。
[画面間の移動](/experimental/fluidui/motion/scenes/)を参照してください。

## 別のウィンドウを追加する

各ビューが 1 つのウィンドウになります。Constructor の Project タブで<strong>New view…</strong>を選択するか、
`wails3 edit new view billing`を実行します。どちらの場合も`views/billing.view.json`と
`views/billing.go`が作成され、`main.go`を変更する必要はありません。新しい型はコンパイル対象なので、
実行中のアプリケーションは再ビルドされます。

表示するには、ボタンを組み込みアクション`open:billing`に接続します。ボタンの<strong>On click…</strong>には
他のすべてのビューが表示されます。ファイルに直接記述することもできます。

```json
{ "id": "billing", "type": "button", "props": { "label": "Billing" },
  "events": { "click": "open:billing" } }
```

ビューは独自のウィンドウで開き、すでに表示されている場合は前面に移動します。Go からは、ウィンドウ内にあるビューで
`OpenView("billing")`を呼び出します。`main.go`は、`app.Window.NewFluidUIWindow`の`Content: view.Content(page)`を使用して、
他のウィンドウと同じ方法で最初のビューを表示します。そこでタイトルまたはサイズを省略した場合は、
ビューファイルの値が使用されます。

`wails3 edit --view billing.view.json`は Constructor でそのビューを開きます。

## ビューを含むプロジェクトをビルドする

Deploy パネルの下部にある Build と Package は、`wails3 build`と`wails3 package`です。ビュー、
コンポーネント、テーマはアプリケーションに埋め込まれるため、他のファイルは必要なく、
変更も監視されません。Deploy ページの Pipeline には、`wails.yaml`が構成するビルドシステム
[Wake](/experimental/wake/)のプランに基づく手順が描画され、実行に合わせて進行状況が示されます。完了した手順をクリックすると生成物が表示され、
失敗した手順をクリックするとその理由を確認できます。

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy ページ。Package の生成物、パネル下部の Build と Package、および Pipeline が表示されている" expand}

処理が完了すると、Console に **ビルドしたアプリを開く** が表示され、実行できます。ステータス行には対象のファイルも表示されます。Package の実行後は、Linux では AppImage、macOS では `.app`、Windows では `.exe` です。このセッションでソフトウェアレンダリングを使用している場合、その設定はアプリケーションにも適用されるため、GPU がないことがすでに判明しているコンピューターでは再確認されません。それ以外の場合は、顧客の環境にあるアプリケーションと同じように実行されます。**表示** を選択すると、ファイルマネージャー内でそのファイルが選択されます。Package では生成されたすべてのファイルも一覧表示され、それぞれに **開く** と **表示** が用意されています。`.deb` または `.rpm` で「開く」を選択すると、その形式をインストールするアプリケーションに渡されます。Run でビルドしたものは一覧には表示されず、`.wails/` に保存されます。同時に実行できるコマンドは1つだけなので、アプリケーションの実行中に Build または Package を選択すると、先にアプリケーションを停止するよう促されます。

次へ：[Constructor のコマンド](/experimental/constructor/commands/)。
