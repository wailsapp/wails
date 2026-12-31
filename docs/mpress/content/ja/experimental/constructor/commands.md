---
title: "Constructor コマンド"
description: "Constructor 用の wails3 コマンドと、それらが編集する JSON ビュー。"
slug: "experimental/constructor/commands"
sourcePath: "experimental/constructor/commands.md"
---

以下は、Constructor 用のコマンドと、それらが編集するビューです。`wails3 dev`や`wails3 build`など、すべての FluidUI プロジェクトで使用するコマンドについては、[コマンドリファレンス](/experimental/fluidui/reference/)を参照してください。

## Constructor を開く

| コマンド | 機能 |
| --- | --- |
| `wails3 constructor [path] [--start]` | 現在の場所にあるプロジェクトを開きます。プロジェクトを作成する場合は、スタート画面を開きます。`--start`を指定すると、そのパスが「新規プロジェクト」の開始場所になります |
| `wails3 init -n <name> -t fluid-views` | プロジェクトを作成します。別の外観にするには`--look australis`を、リポジトリを含めない場合は`--no-git`を追加します |
| `wails3 edit` | Constructor を開きます。ビューを選択するには`--view <file>`を追加します |

## ビューとプロパティを追加する

| コマンド | 機能 |
| --- | --- |
| `wails3 edit sync` | Go の変更後にバインディングを再生成します。`wails3 dev`を使うと自動的に実行されます |
| `wails3 edit new view\|component\|theme <name>` | 開始ファイルを追加します |
| `wails3 edit add property <model>.<Name> <type>` | ビューの Go コードにプロパティを追加し、同期します。`<type>`には、`string`、`bool`、`float64`、`[]string`、または`Note`か`[]Note`の形式で構造体を指定します。構造体が存在しない場合は、`ID`と`Title`を付けて記述されます |
| `wails3 edit add action [--trigger <text>] [--takes <Struct>] <model>.<Name>` | `func() error`メソッドを追加し、同期します。`--trigger`はそのコメントを完成させます。`--takes Note`を指定すると`func(row Note) error`になり、リストの行からその行を渡して呼び出します |

## Go コードを読み取り、変更する

| コマンド | 機能 |
| --- | --- |
| `wails3 edit code get <model>.<Name>` | アクションの Go コードを、`set`に必要なハッシュとともに JSON として出力します |
| `wails3 edit code set --hash <hash> <model>.<Name>` | 標準入力からアクションの Go コードを置き換えます。`get`以降にファイルが変更されている場合は拒否されます |
| `wails3 edit code get-file <file.go\|model\|model.Name>` | 解析できないファイルも含め、Go ファイル全体を JSON として出力します |
| `wails3 edit code set-file --hash <hash> <file.go\|model\|model.Name>` | 標準入力から Go ファイル全体を置き換えます。解析できないテキストも書き込まれ、結果には問題の内容が示されます |
| `wails3 edit code where <model>.<Name>` | プロパティまたはアクションの宣言場所を出力します |
| `wails3 edit code uses <name.view.json>` | ビューのモデルの各メンバーを削除できるかどうかと、削除できない場合はその理由を出力します |
| `wails3 edit remove property [--type <type>] <model>.<Name>` | プロジェクト内のどこからも使用されていないプロパティを削除し、同期します。ビューまたは Go コードで使用されている場合や、コメントがある場合は、理由を示して拒否されます |
| `wails3 edit remove action <model>.<Name>` | `add action`が生成したスタブのままのアクションを削除し、同期します。コードが含まれているアクションは残ります |

## データオブジェクトを操作する

| コマンド | 機能 |
| --- | --- |
| `wails3 edit data new [--fields <fields>] <object>` | データオブジェクトと、それに対応する生成済み構造体を作成します。フィールドは`title!,body:text,done:bool`で指定し、`!`を付けると必須になります。型には`string`、`text`、`bool`、`int`、`float64`、`time`、`[]string`を指定できます。結果は JSON です |
| `wails3 edit data list\|show` | オブジェクトの一覧を表示するか、1 つのデータファイルを出力します |
| `wails3 edit data add-field [--required] <object> <name[:type]>` | フィールドを追加するか、削除済みのフィールドを復元します |
| `wails3 edit data rename-field <object> <field> <name>` | フィールドの ID と値を維持したまま名前を変更し、そのフィールドを使用するビューも変更します |
| `wails3 edit data remove-field [--force] <object> <field>` | フィールドを削除します。ビューで使用されている場合や、レコードに値が保持されている場合は拒否されます。その列は残ります |
| `wails3 edit data scaffold [--view <name>] [--replace] <object>` | リスト、フォーム、「新規」、「保存」、「削除」を備えたビューを書き込みます |
| `wails3 edit data hook <object> <BeforeSave\|BeforeDelete>` | 手書きの Go コードにフック用のスタブを追加します |

## プロジェクトを検証し、プレビューする

| コマンド | 機能 |
| --- | --- |
| `wails3 edit toolkit` | プロジェクトを移動した後に、プロジェクトから FluidUI へのリンクを修復します |
| `wails3 edit eject [--view <file>]` | ビューを Go コードとして`views/<name>_view.go`に一方向で書き込みます |
| `wails3 edit check --json` | ビュー、コンポーネント、テーマを検証します |
| `wails3 edit list --json` | コンポーネント、プロパティ、テーマトークンの一覧を表示します |
| `wails3 edit shot --out <file>` | ビューを PNG に描画します。バインドされたテキストには、そのプロパティ名が表示されます。`--view`、`--dark`、`--width`、`--height`は省略可能です |

## テーマをインポートする

| コマンド | 機能 |
| --- | --- |
| `wails3 edit import theme <css> <name>` | shadcn スタイルシートを変換します |
| `wails3 edit import shadcn <directory>` | 変換作業リストを生成します |
