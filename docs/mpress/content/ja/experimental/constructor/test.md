---
title: "テストとデバッグ"
description: "Constructor からアプリケーションを実行し、Console の出力と状態を確認しながら、ブレークポイント、ステップ実行、コード内の値を使用して Go コードをデバッグします。"
slug: "experimental/constructor/test"
sourcePath: "experimental/constructor/test.md"
---

**Test** ステージでは、アプリケーションを実行します。どのステージからでも **Run** を押すと、Constructor は未保存の内容を保存し、アプリケーションをビルドして専用のウィンドウで開きます。実行中は、保存するたびに再ビルドされます。

@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Test：実行中のアプリケーションの Timeline。Save のクリックが選択され、それによって発生したアクション、プロパティの変更、コントロールが表示されている" expand}

## 実行する

Run はプロジェクトのフォルダーで `wails3 dev` を実行します。**Console** にはその出力が表示され、見出しには現在の状況として「起動中…」「実行中」、または停止した理由が表示されます。

- アプリケーションの実行中は、Run の代わりに **Stop** が表示されます。
- **Restart fresh** はアプリケーションを停止し、状態をクリアしてから再起動します。
- Test の **Show app** は、アプリケーションのウィンドウを前面に表示します。Windows では、システムによってウィンドウが背面に留まり、代わりにタスクバーのボタンが点滅する場合があります。
- 同時に実行できるコマンドは 1 つだけです。Build または Package の実行中は、Run が無効になります。アプリケーションの実行中に Build または Package を押すと、先にアプリケーションを停止するか確認されます。
- ターミナルですでに `wails3 dev` がプロジェクトを実行している場合、Console にその旨と **Stop it and run** が表示されます。

変更した内容をコンパイルできない場合、アプリケーションは最後に正常にビルドされたバージョンで動作し続けます。Console には「最後にコンパイルに成功したビルドを実行中」と表示され、**Open file** から問題の箇所に移動できます。また、Code の **Problems** には、問題のある行がすべて表示されます。

仮想マシン内などでアプリケーションが GPU を検出できない場合、アプリケーションは停止し、Console に **Use software rendering** が表示されます。

## 実行内容を確認する

Run は、アプリケーションの動作も記録します。Console の横にある **Timeline** には、各クリック、アクション、プロパティの変更が時間軸上に表示されます。項目を選択すると、その動作に至った経緯と対応するコードの場所を確認できます。**State** パネルにはアプリケーションの名前付きプロパティが一覧表示され、実行中に値を変更できます。詳しくは、[Debug with the Timeline](/experimental/constructor/visual-editor/#debug-with-the-timeline)および[The State panel](/experimental/constructor/visual-editor/#the-state-panel)を参照してください。

記録はコンピューター内にのみ保存され、プロダクションビルドでは記録できません。

## Go コードをデバッグする

**Debug** は、すべての変数を読み取れるよう最適化せずにビルドし、Go デバッガーの [Delve](https://github.com/go-delve/delve) でアプリケーションを実行します。初回に Delve が見つからない場合、Console に `go install github.com/go-delve/delve/cmd/dlv@latest` を実行する **Install Delve** が表示されます。

特定の箇所で停止するには、**Code** でファイルを開いて行番号をクリックするか、その行にキャレットを置いて F9 を押します。次に **Debug** または F5 を押し、その箇所に到達するまでアプリケーションを操作します。Constructor は Code に移動して該当行をマークし、エディターの下に次の 3 つのパネルを開きます。

- **Threads & Variables**：停止した goroutine、そのコールスタック、ローカル変数、引数が表示されます。ボックスに式を入力すると評価でき、Enter を押すとウォッチ式に追加できます。
- **Goroutines**：すべての goroutine が、その実行位置ごとにグループ化されて表示されます。**Show the runtime's goroutines** を有効にすると、Go ランタイム自体の goroutine も追加されます。
- **Breakpoints**：各ブレークポイントが表示され、チェックボックスで無効にしたり、**×** で削除したりできます。ブレークポイントを選択すると、条件付きにする（「count > 3 など、この条件が真の場合にのみ停止」）、指定回数の通過後にのみ停止する、またはメッセージをログに記録して実行を続けるよう設定できます。

一時停止中はコードの横に値が表示され、名前にポインターを重ねるとその値を確認できます。**Settings** では、どちらの表示も無効にできます。

| キー | 動作 |
| --- | --- |
| F5 | デバッグを開始。一時停止中は実行を続行 |
| Shift+F5 | 停止 |
| F6 | 一時停止 |
| F9 | キャレットがある行にブレークポイントを設定 |
| F10 | ステップオーバー |
| F11 | ステップイン |
| Shift+F11 | ステップアウト |

デバッガーのツールバーと Settings にある **Pause on panics** は、アプリケーションが終了する前に panic が発生した箇所で停止するため、原因を確認できます。

一時停止中に保存した場合、状態を保持するにはアプリケーションの実行を続ける必要があるため、再ビルドされたアプリケーションが起動するまでブレークポイントは無効になります。

## サイズを試す

アプリケーションのウィンドウサイズは Design で設定します。ウィンドウを選択し、Inspector で「Compact desktop · 800 × 600」から「Phone · 390 × 844」「Tablet · 820 × 1180」までの **Viewport preset** を選ぶか、幅と高さを入力します。**Rotate orientation** を使用すると、幅と高さが入れ替わります。ウィンドウサイズの単位は論理ピクセルです。

次へ：[Build, package and sign](/experimental/constructor/deploy/)。
