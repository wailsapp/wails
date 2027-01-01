---
title: "ビューファイル"
description: "ビューはプレーンな JSON ファイルで記述する画面です。Go の FluidUI と同じウィジェットで構成され、アプリケーションの実行中にも変更できます。"
slug: "experimental/constructor/views"
sourcePath: "experimental/constructor/views.md"
---

ビューは画面を記述するプレーンファイルです。Go コードと同じウィジェットにコンパイルされ、実行中のアプリケーションは、コンパイルすることなく、保存時にビューを再描画します。このセクションでは、Constructor で作成したプロジェクトを使用します。

@image{light="/assets/constructor/view-json-light.webp" dark="/assets/constructor/view-json-dark.webp" alt="Constructor の Code ステージで開いた preferences.view.json。ビューの JSON と、その横に表示されたプロジェクトのファイル" expand}

## プロジェクト内のファイル

プロジェクトの中を見てみましょう。作業するファイルは次のとおりです。

| ファイル | 役割 |
| --- | --- |
| `views/preferences.view.json` | ユーザーインターフェース |
| `views/preferences.go` | ユーザーインターフェースを支える状態とアクション |
| `main.go` | アプリケーションを起動してウィンドウを開く |
| `AGENTS.md` | プロジェクトで作業する AI エージェント向けの手順 |

`views/` 内のほかのファイルはすべて生成されたものです。

## 実行中に変更する

アプリケーションは実行したままにします。エディターで `views/preferences.view.json` を開き、見出しを見つけて、そのテキストを変更します。

```json
{ "id": "title", "type": "heading", "props": { "text": "Hello from a file", "level": 2 } }
```

保存します。コンパイルすることなくウィンドウがすぐに更新され、フォームに入力した内容もそのまま残ります。状態は Go 側にあり、ビューだけが再描画されたためです。Go コードを変更するとアプリケーションが再起動し、保持されていた内容の大半が復元されます。詳しくは、[再ビルド後も状態を維持する](/experimental/fluidui/rebuild-state/)を参照してください。

### 間違えてみる

今度は意図的に間違えてみましょう。`"heading"` を `"headng"` に変更して保存します。ウィンドウには最後に正常だったバージョンが表示されたままになり、問題の内容も表示されます。修正して、もう一度保存します。

次へ：[ビューを Go に接続する](/experimental/constructor/go/)
