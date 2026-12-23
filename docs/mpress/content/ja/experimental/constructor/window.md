---
title: "Constructor ウィンドウ"
description: "Constructor ウィンドウの構成図です。トップバー、4 つのステージとそのパネル、パネルのドッキングと非表示の方法、すべてのキーボードショートカットを説明します。"
slug: "experimental/constructor/window"
sourcePath: "experimental/constructor/window.md"
---

このページは、何がどこにあるかを確認したいときに参照できる Constructor ウィンドウの構成図です。[エディターの使用](/experimental/constructor/visual-editor/)では、プロジェクトを開いた状態で各部を順に説明します。

@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Design：左側にコンポーネントの Library、中央にビューとその接続先を表示するキャンバス、右側に Inspector" expand}

## トップバー

トップバーはウィンドウのタイトルバーです。空いている部分をドラッグすると、ウィンドウを移動できます。

- <strong>メニュー。</strong>Windows と Linux では、左端のボタンをクリックすると、File、Edit、View、Help のアプリケーションメニューが開きます。macOS では、これらはシステムのメニューバーにあります。
- 中央には、**ステージ**（Design、Code、Test、Deploy）があります。ステージ上の色付きの点は、次の状態を示します。
  - Design：未保存の変更があります。
  - Code：プロジェクトをコンパイルできない場合は赤、コードが未保存の場合は琥珀色になります。
  - Test：アプリケーションの実行中は緑になります。
  - Deploy：ビルドまたはパッケージ処理の実行中は琥珀色になります。

  コンポーネントを開いている間は、5 番目のステージである**Component**が表示されます。Go を含まず、`constructor.json`だけで構成されるプロジェクトでは、Design のみが表示されます。
- プロジェクトに複数のウィンドウがある場合は、ブランド表示の隣に**ウィンドウ選択メニュー**が表示されます。
- **右側**には、左から順に次の項目があります。
  - **Run**。アプリケーションの実行中は**Stop**に変わります。
  - **デバッグ**。Deploy を除き、何も実行されていない間に使用できます。
  - **状態をクリアして再起動**。Deploy を除き、アプリケーションの実行中に使用できます。Deploy ではアプリケーションを停止し、状態をクリアしてから再起動します。
  - Test では、**Show app**をクリックすると、実行中のアプリケーションウィンドウが前面に表示されます。
  - **Save all**。保存するものがない場合は淡色表示になります。
  - **Appearance**：System、Light、Dark から選択します。
  - **More**（**⋯**）：Project…、Settings…、Start screen…、Reset layout、チュートリアル、What's new があります。

各ステージに移動すると、ヒントが表示されます。たとえば Design では、「コンポーネントをウィンドウにドラッグ · テキストをダブルクリックして変更 · 右クリックでその他の操作」と表示されます。

## ステージとそのパネル

| ステージ | パネル | 用途 |
| --- | --- | --- |
| **Design** | Library、Canvas、Inspector | ビューをレイアウトします。Library からドラッグし、キャンバス上で選択して、Inspector で変更します |
| **Code** | Files、Editor、Problems | Go。デバッグ中は、デバッガーのパネルと Console が Problems に加わります |
| **Test** | Console、Timeline、State | 実行中のアプリケーションについて、その出力、実行内容、現在のプロパティを表示します |
| **Deploy** | Deploy、Pipeline、Console。Targets を開いている間は、最後の 2 つの代わりに Targets が表示されます | アプリケーションの命名、ビルド、パッケージ化、署名を行います |
| **Component** | Library、Canvas、Component、Inspector | 1 つのコンポーネントを単独で扱います |

### 各パネルの内容

各パネルの内容は次のとおりです。

- **Library**：キャンバスにドラッグするコンポーネント、検索ボックス、**New component…**があります。ドロップダウンで、ページのツリーを表示する**Layers**に切り替えられます。
- <strong>Canvas</strong>：ビューを表示します。元に戻す、やり直し、ズームの各機能に加え、実際の動作どおりにインターフェイスを試せる<strong>Preview</strong>があります。<strong>Connections</strong>は、各コントロールが Go の何に接続されているかを線で示します。コントロールを右クリックすると、Cut、Copy、Paste、Duplicate、Move earlier、Move later、Delete、<strong>Make component…</strong>を実行できます。
- **Inspector**：選択したコントロールの**Properties**、**Style**、**Motion**、外観とテーマを設定する**Project**タブ、および**History**があります。
- **Files**：プロジェクトのファイルを表示します。ファイルをダブルクリックすると Editor で開きます。ドロップダウンで**Project**に切り替えられます。
- **Editor**：Go ファイルをタブで開きます。コード補完と検索を使用できます。
- **Problems**：コンパイルできない箇所を、各項目のファイルと行とともに表で表示します。行を押すと、その箇所が開きます。
- **Console**：Run、Build、Package の出力を表示します。**Clear**と**Copy**もあります。GTK と GLib からの無害な警告は折りたたまれ、ボタンの背後に隠れます。
- **Timeline**と**State**：[テストとデバッグ](/experimental/constructor/test/)を参照してください。
- **Threads & Variables**、**Goroutines**、**Breakpoints**：デバッガーのパネルです。[テストとデバッグ](/experimental/constructor/test/)でも説明しています。
- **Deploy**、**Pipeline**、**Targets**：[ビルド、パッケージ化、署名](/experimental/constructor/deploy/)を参照してください。

## パネルを配置する

各ステージはそれぞれ独自の配置を保持し、プロジェクトを開くと、前回そのプロジェクトを閉じたときのステージが表示されます。

- タブをドラッグすると別のグループに移動できます。グループの端にドラッグすると、グループを分割できます。
- タブの **×** をクリックすると、そのタブが閉じます。グループのタブリストボタン **タブを再度開く…** には、開いているタブの一覧が表示され、閉じたタブを再度開くこともできます。
- グループのメニューでは、グループをフローティング表示にしたり、最大化したり（Ctrl+Shift+Enter、macOS では ⌘⇧Enter）、**自動的に隠す**ように設定したりできます。自動的に隠すと、必要になるまでストリップに折りたたまれます。Escape キーを押すと、展開したストリップが閉じ、最大化したグループの最大化が解除されます。
- More メニューの**Reset layout**を実行すると、現在のステージが初期配置に戻ります。

## Constructor がデータを保存する場所

Constructor は、プロジェクトに属さないユーザー固有のデータを専用フォルダーに保存します。その中には次のものがあります。

- `settings.json`には設定が保存されます。
- `panels.json`には各ステージのレイアウトが保存されます。
- `recent-projects.json`には Start screen の一覧が保存されます。
- `tour.json` には、チュートリアルをどこまで進めたかが保存されます。
- `agent-token` には、コーディングエージェントが Constructor にアクセスするために使用するキーが保存されます。このキーを読み取れるのはあなただけです。

### フォルダーの場所

@tabs{sync-key="platform"}
[macOS]
`~/Library/Application Support/FluidUI/Constructor`

[Windows]
`%AppData%\FluidUI\Constructor`

[Linux]
`~/.config/FluidUI/Constructor`。設定した場合は `$XDG_CONFIG_HOME` の下にあります。

@end

### 別のフォルダーを使用する

代わりに独自のフォルダーを使用するには、`WAILS_CONSTRUCTOR_STATE` にそのフォルダーを設定します。たとえば、スタート画面に影響を与えずに何かを試す場合に使用できます。

## キーボードショートカット

@tabs{sync-key="platform"}
[macOS]
| キー | 機能 |
| --- | --- |
| ⌘1, ⌘2, ⌘3, ⌘4 | デザイン、コード、テスト、デプロイ。コンポーネントを開いている間は、⌘5 でコンポーネントを表示 |
| ⌘S | すべて保存 |
| ⌘O | プロジェクト… |
| ⌘, | 設定… |
| ⌘Z、⌘⇧Z | 元に戻す、やり直す。テキストフィールドでは、そのフィールド固有の |
| ⌘C、⌘X、⌘V | キャンバスまたはレイヤーでコンポーネントをコピー、切り取り、貼り付け |
| ⌘D | 選択したコンポーネントを複製 |
| Delete | 選択したコンポーネントを削除 |
| ⌥↑, ⌥↓ | 選択したコンポーネントを前または後ろへ移動 |
| 矢印キー | 親要素の方向に沿って移動。行では左右、列では上下 |
| Space を押したままにする | キャンバスをパン |
| ⌘0, ⌘⇧0 | 全体が収まるようにズーム、実際のサイズ |
| ⌘=, ⌘- | 拡大、縮小 |
| ⌘F | 開いているファイル内を検索。⌘G と ⌘⇧G で次および前の一致箇所へ移動 |
| Control-Space | エディターで補完候補を表示 |
| F5 | デバッグを開始。一時停止中は再開 |
| ⇧F5 | デバッグを停止 |
| F6 | 一時停止 |
| F9 | コードで、キャレットがある行にブレークポイントを設定 |
| F10、F11、⇧F11 | ステップオーバー、ステップイン、ステップアウト |
| ⌘⌃F | フルスクリーン |
| Escape | ドラッグ、サイズ変更、編集、または補完リストをキャンセル |

[Windows]
| キー | 機能 |
| --- | --- |
| Ctrl+1、Ctrl+2、Ctrl+3、Ctrl+4 | デザイン、コード、テスト、デプロイ。コンポーネントを開いている間は、Ctrl+5 でコンポーネントを表示 |
| Ctrl+S | すべて保存 |
| Ctrl+O | プロジェクト… |
| Ctrl+, | 設定… |
| Ctrl+Z、Ctrl+Shift+Z または Ctrl+Y | 元に戻す、やり直す。テキストフィールドでは、そのフィールド固有の |
| Ctrl+C、Ctrl+X、Ctrl+V | キャンバスまたはレイヤーでコンポーネントをコピー、切り取り、貼り付け |
| Ctrl+D | 選択したコンポーネントを複製 |
| Delete または Backspace | 選択したコンポーネントを削除 |
| Alt+Up、Alt+Down | 選択したコンポーネントを前または後ろへ移動 |
| 矢印キー | 親要素の方向に沿って移動。行では左右、列では上下 |
| Space を押したままにする | キャンバスをパン |
| Ctrl+0、Ctrl+Shift+0 | 全体が収まるようにズーム、実際のサイズ |
| Ctrl+=、Ctrl+- | 拡大、縮小 |
| Ctrl+F | 開いているファイル内を検索。Ctrl+G と Ctrl+Shift+G で次および前の一致箇所へ移動 |
| Ctrl+Space | エディターで補完候補を表示 |
| F5 | デバッグを開始。一時停止中は再開 |
| Shift+F5 | デバッグを停止 |
| F6 | 一時停止 |
| F9 | コードで、キャレットがある行にブレークポイントを設定 |
| F10、F11、Shift+F11 | ステップオーバー、ステップイン、ステップアウト。一時停止中でない場合、F11 でフルスクリーン表示 |
| Ctrl+Q | 終了 |
| Escape | ドラッグ、サイズ変更、編集、または補完リストをキャンセル |

[Linux]
| キー | 機能 |
| --- | --- |
| Ctrl+1、Ctrl+2、Ctrl+3、Ctrl+4 | デザイン、コード、テスト、デプロイ。コンポーネントを開いている間は、Ctrl+5 でコンポーネントを表示 |
| Ctrl+S | すべて保存 |
| Ctrl+O | プロジェクト… |
| Ctrl+, | 設定… |
| Ctrl+Z、Ctrl+Shift+Z または Ctrl+Y | 元に戻す、やり直す。テキストフィールドでは、そのフィールド固有の |
| Ctrl+C、Ctrl+X、Ctrl+V | キャンバスまたは Layers でコンポーネントをコピー、切り取り、貼り付け |
| Ctrl+D | 選択したコンポーネントを複製 |
| Delete または Backspace | 選択したコンポーネントを削除 |
| Alt+Up、Alt+Down | 選択したコンポーネントを前または後ろに移動 |
| 矢印キー | 親の方向に沿って移動：行では左右、列では上下 |
| Space を押したままにする | キャンバスをパン |
| Ctrl+0、Ctrl+Shift+0 | 全体表示、実際のサイズ |
| Ctrl+=、Ctrl+- | 拡大、縮小 |
| Ctrl+F | 開いているファイル内を検索。Ctrl+G で次の一致箇所、Ctrl+Shift+G で前の一致箇所に移動 |
| Ctrl+Space | Editor で入力候補を表示 |
| F5 | デバッグを開始。一時停止中は続行 |
| Shift+F5 | デバッグを停止 |
| F6 | 一時停止 |
| F9 | Code で、キャレットがある行にブレークポイントを設定 |
| F10、F11、Shift+F11 | ステップオーバー、ステップイン、ステップアウト。一時停止中でない場合、F11 は全画面表示 |
| Ctrl+Q | 終了 |
| Escape | ドラッグ、サイズ変更、編集、または入力候補リストをキャンセル |

@end

次へ：[テストとデバッグ](/experimental/constructor/test/)。
