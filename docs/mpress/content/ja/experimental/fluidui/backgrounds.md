---
title: "背景"
description: "Go と JSON ビューのどちらからでも、任意のコンテナーに色、グラデーション、画像を設定し、ライトテーマとダークテーマに追従するテーマカラーを使用できます"
slug: "experimental/fluidui/backgrounds"
sourcePath: "experimental/fluidui/backgrounds.md"
---

どの要素にも、1 行で色、グラデーション、画像のいずれかを背景として設定できます。

<!-- compile: note -->
```go
func note() fluidui.Element {
	return fluidui.Card(fluidui.Text("Notes")).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12)
}
```

@image{light="/assets/fluidui/bg-note-light.webp" dark="/assets/fluidui/bg-note-dark.webp" alt="ミュートカラーを背景にしたカード" expand}

@note{type="caution" title="実験的機能"}
FluidUI はオプトイン形式の実験的機能です。このページの手順を始める前に、[有効にしてください](/experimental/fluidui/#turn-it-on)。
@end

`Background` はレイアウトではなく描画を設定するため、要素のサイズは変わりません。レイアウトを変更するのは `Fill` であり、ここで説明する機能とは関係ありません。

`Card`、`Dialog`、`Sheet`、`Popover`、`HoverCard` のいずれかで `Background` を使用すると、塗りだけが置き換わります。スキンのボーダー、影、角は維持され、スキンやテーマの変更にも追従します。

## プログラム全体

次に示すのは、2 つの背景、カードに適用したテーマカラー、バナーに適用したグラデーションを含む完全なアプリケーションです。

<!-- compile: background -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Card(fluidui.Text("A note").Weight(600)).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12),
			fluidui.FlexColumn().Height(fluidui.Px(120)).Fluid().Radius(16).
				Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))).Shadow(fluidui.Elevation(2)...),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "background",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "background", Width: 420, Height: 320,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/bg-background-light.webp" dark="/assets/fluidui/bg-background-dark.webp" alt="実行中のプログラム全体。ミュートテーマカラーのカードと、プライマリからバイオレットへのグラデーションと影を持つバナー" expand}

### 塗りの関数

`fluidui.Solid` は単色、`fluidui.LinearFill` は CSS の角度によるグラデーション、`fluidui.RadialFill` は中心から広がるグラデーションです。`fluidui.BitmapFill` は画像でボックス全体を覆い、`fluidui.TileFill` は画像を繰り返します。どちらも `Over` を使って色の上に重ねられます。`Background`、`Radius`、`Border`、`Shadow` は任意の順序で使用でき、いずれもレイアウトを変更しません。`fluidui.ColorPrimary` などのテーマカラーはライトテーマとダークテーマに追従し、グラデーションのストップにも使用できます。`Card` または `Dialog` に `Background` を設定すると塗りが置き換わりますが、ボーダー、影、角も設定しない限り、それらはスキンのものが維持されます。`ClipContent` を呼び出さない限り、子要素は角丸に合わせてクリップされません。

### すべての例を実行する

このページの内容をすべて 1 つのウィンドウで確認するには、`v3` から次を実行します。

```sh
go run ./internal/fluidui/examples/backgrounds
```

## 色

`fluidui.Solid` には任意の `color.Color`、またはテーマに追従するテーマカラーを渡せます。

<!-- compile: solid -->
```go
func solid() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.RGB(0x1e3a8a))),
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.ColorPrimary)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-solid-light.webp" dark="/assets/fluidui/bg-solid-dark.webp" alt="独自の色を使ったボックスと、テーマのプライマリカラーを使ったボックス" expand}

テーマカラーは描画のたびに参照されるため、ライトテーマとダークテーマへの対応コードを記述する必要はありません。`ColorBackground`、`ColorForeground`、`ColorCard`、`ColorPopover`、`ColorPrimary`、`ColorSecondary`、`ColorMuted`、`ColorMutedForeground`、`ColorAccent`、`ColorDestructive`、`ColorBorder`、`ColorSidebar` のそれぞれに対応するテーマカラーがあります。`theme.Primary` のように Go でテーマから取得した値は通常の色であり、その後は変化しません。

## グラデーション

`fluidui.LinearFill` には CSS の度数で角度を渡します。0 は上向き、90 は右向き、180 は下向きです。`fluidui.RadialFill` は、中心から広がる CSS のデフォルトの楕円です。どちらにも 2～8 色を指定でき、各色は等間隔で配置されます。テーマカラーもストップとして使用できます。

<!-- compile: gradients -->
```go
func gradients() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))),
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.RadialFill(fluidui.RGB(0xfde68a), fluidui.RGB(0xf97316))),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-gradients-light.webp" dark="/assets/fluidui/bg-gradients-dark.webp" alt="プライマリからバイオレットへの線形グラデーションと、アンバーから広がる放射状グラデーション" expand}

### グラデーションストップ

`fluidui.Stop` は、0 から 1 までの位置に色を配置します。その前後の色は CSS と同じ方法で間隔が設定されます。同じ位置に 2 つのストップを置くと、境界がくっきりします。

<!-- compile: stops -->
```go
func stops() fluidui.Element {
	return fluidui.FlexColumn().Size(240, 40).Background(fluidui.LinearFill(90,
		fluidui.RGB(0x0ea5e9), fluidui.Stop(.4, fluidui.RGB(0x0ea5e9)), fluidui.Stop(.4, fluidui.ColorAccent), fluidui.ColorAccent))
}
```

@image{light="/assets/fluidui/bg-stops-light.webp" dark="/assets/fluidui/bg-stops-dark.webp" alt="グラデーションストップで描画した進捗バー" expand}

それ以外の設定が必要な場合は、`fluidui.Paint{Gradient: &fluidui.Gradient{...}}` を直接設定してください。`fluidui.Gradient` の開始位置と終了位置はボックス内の任意の場所に設定でき、その `CircleGradient` 種別はどのような形状のボックスでも真円になります。

## 画像

`fluidui.BitmapFill` は、画像の縦横比を保ちながら中央に配置してトリミングし、ボックス全体を覆います。写真にはこの設定が適しています。`fluidui.TileFill` は画像を自然なサイズで繰り返します。パターンにはこの設定が適しています。ビットマップは一度だけ読み込み、共有してください。

<!-- compile: setup -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

var photo, paper *fluidui.Bitmap

func main() {
	var err error
	if photo, err = fluidui.LoadBitmap("photo.jpg"); err != nil {
		log.Fatal(err)
	}
	if paper, err = fluidui.LoadBitmap("paper.png"); err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Backgrounds",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Backgrounds", Width: 720, Height: 480,
		Content: window.Content(images),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

<!-- compile: images -->
```go
func images() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-images-light.webp" dark="/assets/fluidui/bg-images-dark.webp" alt="角丸のボックス全体を覆う写真と、別のボックス全体にタイル表示された紙のパターン" expand}

### フィット、繰り返し、位置

`Fit` には画像と同じ `fluidui.ImageFit` を渡します。`Repeat` には `fluidui.Repeat`、`fluidui.RepeatX`、`fluidui.RepeatY`、`fluidui.NoRepeat` のいずれかを渡します。`Position` は、CSS のパーセント指定と同様に、左上の 0,0 から右下の 1,1 までの範囲で画像を配置します。どの関数も新しいペイントを返すため、1 つのビットマップをさまざまな方法で使用できます。

<!-- compile: placed -->
```go
func placed() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.BitmapFill(photo).Position(.5, 0))
}
```

@image{light="/assets/fluidui/bg-placed-light.webp" dark="/assets/fluidui/bg-placed-dark.webp" alt="写真の上部を表示するバナー" expand}

<!-- compile: band -->
```go
func band() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.TileFill(paper).Repeat(fluidui.RepeatX))
}
```

@image{light="/assets/fluidui/bg-band-light.webp" dark="/assets/fluidui/bg-band-dark.webp" alt="帯の範囲内だけで繰り返される紙のパターン" expand}

### アプリケーションに組み込む画像

`fluidui.LoadBitmap` はアプリケーションの実行時にファイルを読み込むため、そのファイルをアプリケーションと一緒に配布する必要があります。代わりに画像をアプリケーションへ組み込むには、Go の `embed` パッケージで埋め込み、任意の reader を受け取る `fluidui.DecodeBitmap` でデコードします。これにより、アプリケーションをどこへ移動しても画像はバイナリに含まれます。

<!-- compile: embedded -->
```go
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// pictures is the images folder beside this file, built into the application.
//
//go:embed images
var pictures embed.FS

// picture decodes one of them. PNG, JPEG and GIF need nothing more.
func picture(name string) *fluidui.Bitmap {
	file, err := pictures.Open("images/" + name)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	bitmap, err := fluidui.DecodeBitmap(file)
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	return bitmap
}

func main() {
	photo, paper := picture("photo.jpg"), picture("paper.png")
	content := func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
		).Gap(8).Padding(24)
	}
	app := application.New(application.Options{
		Name: "Embedded",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Embedded", Width: 560, Height: 240,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

ここで示すように各画像を一度だけデコードし、ビットマップを共有してください。そのビットマップを指定する `Background` に追加コストはありません。ビューの画像は自動的に組み込まれます。[ビュー内で使用する](#heading-13)を参照してください。

### 画像の描画方法

`fluidui.ImageNone` では、画像の 1 ピクセルが論理ピクセル 1 個に対応します。`TileFill` もこの設定を使用します。小さなボックスに大きな画像を表示する場合、ボックスに必要な縮小画像だけが一度アップロードされるため、表示は安定し、コストもボックスの大きさに応じたものになります。ビットマップは、ボックスに表示されるサイズで描画されます。縮小画像は最初に必要になった時点で生成され、その後保持されます。

## レイヤー

CSS と同様に、ペイントには色、その上のグラデーション、さらにその両方の上に重なる画像を保持できます。`Over` は一方を他方の上に重ねるため、透明な画像やストップから下の内容が見えます。

<!-- compile: layers -->
```go
func layers() fluidui.Element {
	scrim := fluidui.LinearFill(180, color.NRGBA{}, color.NRGBA{A: 180})
	return fluidui.FlexColumn(fluidui.Text("Welcome")).Size(320, 120).Padding(16).
		Background(fluidui.BitmapFill(paper).Over(scrim.Over(fluidui.Solid(fluidui.ColorCard)))).Radius(16)
}
```

@image{light="/assets/fluidui/bg-layers-light.webp" dark="/assets/fluidui/bg-layers-dark.webp" alt="色の上に画像を重ねたレイヤー" expand}

## ボーダー、影、角丸

`Border` と `Shadow` は、`Background` および `Radius` と任意の順序で使用できます。ボーダーにはペイントを渡すためグラデーションを使用できますが、画像は使用できません。画像を渡すと、`AddTree` からその旨を示すエラーが返されます。`fluidui.Elevation` はレベルから影を生成します。パネルを描画するウィジェットでは、これらはそれぞれパネルの該当部分だけを置き換え、残りの部分はスキンに委ねます。

<!-- compile: framed -->
```go
func framed() fluidui.Element {
	return fluidui.FlexColumn().Size(200, 120).
		Radius(14).
		Background(fluidui.Solid(fluidui.ColorCard)).
		Border(1, fluidui.Solid(fluidui.ColorBorder)).
		Shadow(fluidui.Elevation(2)...)
}
```

@image{light="/assets/fluidui/bg-framed-light.webp" dark="/assets/fluidui/bg-framed-dark.webp" alt="独自のボーダー、影、角丸を持つカード" expand}

`WithSurface` は `fluidui.SurfaceStyle` 全体を一度に設定し、スキンのパネルを含め、既存の内容を置き換えます。

## 子要素を角に合わせてクリップする

明示的に指定しない限り、何もクリップされません。`ClipContent` は要素の子要素を角丸のボックス内に収めるため、画像や端まで広がる子要素が角で途切れるようになります。

<!-- compile: clipped -->
```go
func clipped() fluidui.Element {
	return fluidui.Card(
		fluidui.Image(photo).Fit(fluidui.ImageCover).Fluid().Height(fluidui.Px(120)),
		fluidui.Text("A long way down"),
	).Padding(0).ClipContent()
}
```

@image{light="/assets/fluidui/bg-clipped-light.webp" dark="/assets/fluidui/bg-clipped-dark.webp" alt="キャプションの上にあり、カードの角丸に合わせてクリップされた写真" expand}

角には、要素の `Radius`、またはスキンが描画するパネルの角が使われます。子要素はボーダーの内側で止まるため、ボーダー全体が保たれます。要素自身の影はクリップ領域の外側にあります。クリップされて見えない部分をクリックしても、子要素には届きません。レイアウトは変わらず、オーバーレイを開く子要素は引き続きすべての上にオーバーレイを開きます。

## ビュー内で使用する

JSON ビューの `background` には、色、`linear-gradient(...)`、`radial-gradient(...)`、`url(file)` について CSS の同名プロパティと同じ値を指定できます。

<!-- view: gradient -->
```json
{ "id": "banner", "type": "column", "style": {
  "height": "120px", "border-radius": "12px",
  "background": "linear-gradient(135deg, var(--w-accent), #7c3aed)"
} }
```

### ビュー内の画像

`url(file)` には、ビューのフォルダー内にあるファイルを指定します。画像はプロジェクトの
`views/assets` フォルダーに置き、`url(assets/photo.jpg)` のように指定してください。このフォルダーは
ビューとともに埋め込まれるため、ビルド済みアプリケーションにも画像が含まれます。ビューと同じフォルダーに直接置かれた PNG、JPEG、GIF ファイルもバンドルされます。それ以外の場所にある画像は、ビューの作業中には表示されることがありますが、バイナリには含まれません。

### サイズ、繰り返し、位置

画像は CSS と同様に、左上を起点として自然なサイズで配置され、繰り返されます。そのため、写真には `background-size` が適しています。

<!-- view: photo -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px",
  "background": "url(assets/photo.jpg)",
  "background-size": "cover",
  "background-repeat": "no-repeat",
  "background-position": "center"
} }
```

| プロパティ | 値 |
| --- | --- |
| `background` | 色、グラデーション、`url(file)`、またはそれらを重ねたレイヤー |
| `background-color` | `background`が配置される下の色 |
| `background-size` | `auto`、`cover`、`contain`、または`100% 100%` |
| `background-repeat` | `repeat`、`no-repeat`、`repeat-x`、または`repeat-y` |
| `background-position` | `center`、`top left`、`50% 25%`などのキーワードまたはパーセント値 |
| `overflow` | `hidden`または`clip`は、`ClipContent`と同様に、子要素を角丸のボックス内に収めます。デフォルトは`visible`です |

### レイヤーとグラデーション

レイヤーはCSSと同じ順序で解釈され、最後のレイヤーには色を指定します。画像はグラデーションの上に配置されます。

<!-- view: layers -->
```json
{ "id": "layered", "type": "column", "style": {
  "height": "120px",
  "background": "url(assets/leaf.png), var(--w-surface) linear-gradient(90deg, #7c3aed88, #7c3aed00)"
} }
```

グラデーションの角度には、`deg`、`grad`、`rad`、`turn`、または`to right`、`to top left`などを使用します。ストップ位置は0%から100%までのパーセント値です。放射状グラデーションには`circle`または`ellipse`を指定し、位置とともに`at`を指定します。`conic-gradient`、`repeating-linear-gradient`、ピクセル単位のストップ、および`closest-side`のようなサイズは描画されず、それらを使用するビューにはその旨が表示されます。

### テーマトークン

テーマトークンは、色を指定できる場所ならどこでも使用でき、テーマの変更に追従します。これはグラデーションストップでも同様で、ファイルだけでなく、リストの行やバインディングから指定した場合も同じです。

| トークン | 色 |
| --- | --- |
| `--w-bg` | ページの背景 |
| `--w-surface` | カードまたはパネルの背景 |
| `--w-surface-2` | 控えめなパネルの背景、ミュートされた背景 |
| `--w-text` | テキスト |
| `--w-muted`, `--w-muted-foreground` | 控えめなテキスト。テキストの`muted`プロパティで描画される色 |
| `--w-accent` | ブランドカラー |
| `--w-border` | 境界線と区切り線 |
| `--w-danger` | エラーと取り消せない操作 |

`--w-muted`はテキスト色なので、背景に使用すると、その上のテキストと見分けがつきません。そのため、`wails3 edit check`が示すように、`--w-surface-2`を使用してください。

### カードと画像ファイル

ビューでは、`card`、`dialog`、`sheet`のいずれでも同じ規則に従います。`background`は塗りを置き換えます。`border`、`box-shadow`、`border-radius`で別途指定しない限り、境界線、影、角はスキンのものが使用されます。はみ出した内容をスクロールするには、`scroll`コンポーネントを使用してください。`overflow`はクリップするだけです。

`url`は、画像コンポーネントの`src`と同じ方法で、ビューと同じ場所または`assets/`からファイルを探します。同じ方法でアプリケーションにバンドルされます。実行中の`wails3 dev`にはファイルの保存内容がすぐに反映され、ファイルが見つからない場合は、`background`に同じ文言で報告されます。画像が見つからなくても、その下にあるものは引き続き描画されます。

## 背景が行わないこと

- **子要素はクリップされません。** 要素に`ClipContent`が指定されていない限り、角丸部分に達した子要素はその上に描画されます。
- **コントロールには色が適用されます。** ボタンや入力フィールドなどは自身を塗りつぶすため、ビューはそれらに指定されたグラデーションまたは画像について報告し、それらを囲むコンテナを使用するよう求めます。Goでは、それらに指定した`Background`は、そのコントロール自身が描画する塗りの下に配置されます。
- **1回の描画につき画像は1枚です。** 2枚の画像間をモーフィングすると、最初の画像がフェードアウトし、中間地点ではその下の色とグラデーションが表示され、その後、次の画像がフェードインします。保存されたモーフのスナップショットには、画像のピクセルではなく、フィット方法と位置が保持されます。
- **FluidUIウィンドウでは、そのすべてが描画されます。** FluidUIのCPUレンダラーでは、グラデーションはすべて描画されますが、画像はタイル表示されず、1回だけ描画されます。

次へ：[モーション](/experimental/fluidui/motion/)。
