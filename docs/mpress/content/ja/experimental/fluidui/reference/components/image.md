---
title: "画像"
description: "画像には、メモリ上のビットマップまたは SVG、あるいはパスや data:image URL からバックグラウンドで読み込んだビットマップまたは SVG が表示されます。デフォルトでは、作業ディレクトリ配下のファイルのみ読み込み可能で、何もダウンロードされません。この動作は UI.SetImageLoader で変更できます。SVG はどのサイズでもベクターとして描画され、表示されると CSS アニメーションを再生します。繰り返しが設定されたアニメーションは反復再生されます。Fit は画像がボックスをどのように満たすかを選択し、Radius は角を丸めます。"
slug: "experimental/fluidui/reference/components/image"
sourcePath: "experimental/fluidui/reference/components/image.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-dark.webp?theme=dark" alt="青、紫、青緑のグラデーション画像を角丸で 2 回描画したもの。一方は横長の 16:9 長方形、もう一方は正方形で、どちらも領域を満たすように切り抜かれており、その横には白いチェックマークが入った紫色の円の SVG がある" width="722" height="244">
<img src="/assets/fluidui/reference/image-light.webp?theme=light" alt="青、紫、青緑のグラデーション画像を角丸で 2 回描画したもの。一方は横長の 16:9 長方形、もう一方は正方形で、どちらも領域を満たすように切り抜かれており、その横には白いチェックマークが入った紫色の円の SVG がある" width="722" height="244">
</figure>

## 例

上の画像を描画したコードです。`Element` を返すため、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

```go
func imageExample() fluidui.Element {
	// Any image.Image becomes a Bitmap. fluidui.LoadBitmap reads one from a file, and
	// ImageProps.Source loads one in the background by path or data:image URL.
	canvas := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for y := range 180 {
		for x := range 320 {
			canvas.Set(x, y, color.NRGBA{R: uint8(40 + x/3), G: uint8(90 + y/2), B: 200, A: 255})
		}
	}
	photo, _ := fluidui.NewBitmap(canvas)
	// An SVG draws as a vector, so it stays sharp at any size.
	tick, _ := fluidui.DecodeSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48">
		<circle cx="24" cy="24" r="22" fill="#6d4aff"/>
		<path d="M14 25l7 7 13-15" fill="none" stroke="#fff" stroke-width="4"/>
	</svg>`))
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(240)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(135)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: tick, Fit: fluidui.ImageContain}).
			WithWidth(fluidui.Px(72)).WithHeight(fluidui.Px(72)))
}
```

## API

### NewImage

```go
func NewImage(props ImageProps) Element
```

NewImage は、ビットマップまたは SVG の画像を表示します。SVG はベクターとして描画され、CSS アニメーションを再生します。Image を指定するか、Source を指定してバックグラウンドで読み込み、flex スタイルでサイズを設定します。Fit は、画像がそのボックスをどのように満たすかを選択します。

### ImageProps

```go
type ImageProps struct {
	Image *Bitmap
	// Source names a picture to load, off the UI thread, as Widget.ImageSource does.
	// Image shows until it has loaded, and a placeholder if there is none.
	Source string
	Fit    ImageFit
	Radius float64
}
```

ImageProps は、画像に何を表示するかを指定します。SVG（DecodeSVG、または .svg で終わる Source、もしくは data:image/svg+xml URL を参照）は、どのサイズでもベクターとして描画され、初めて表示された時点から CSS アニメーションをそれぞれに指定された回数だけ再生します。モーションを減らす設定の場合は、各アニメーションの終了状態を表示します。SVG 内の currentColor には、テーマの前景色が使用されます。

### ImageFit

```go
type ImageFit string
```

ImageFit は、object-position を中央に設定した CSS の object-fit に従います。

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

### NewBitmap

```go
func NewBitmap(source image.Image) (*Bitmap, error)
```

### LoadBitmap

```go
func LoadBitmap(path string) (*Bitmap, error)
```

### DecodeBitmap

```go
func DecodeBitmap(reader io.Reader) (*Bitmap, error)
```

DecodeBitmap は、PNG、JPEG、GIF（最初のフレーム）、SVG（DecodeSVG を参照）に加え、アプリケーションが image.RegisterFormat で登録した形式をサポートします。

### DecodeSVG

```go
func DecodeSVG(data []byte) (*Bitmap, error)
```

DecodeSVG は SVG を読み込み、どのサイズでもベクターとして描画されるビットマップに変換します。画像に表示されると、CSS アニメーションが再生されます。Size は SVG の幅と高さ、または viewBox の幅と高さです。Pixels は、そのサイズで完成した画像です。

### Bitmap

```go
type Bitmap struct {
	// contains filtered or unexported fields
}
```

Bitmap は、デコードされたピクセルの不変コピーです。ウィジェットやレンダラー間で共有できます。ネイティブリソースを所有しないため、Close を呼び出す必要はありません。

#### メソッド

```go
func (b *Bitmap) Pixels() *image.RGBA
```

Pixels は、描画バックエンドで使用する、ビットマップのデコード済み画像です。共有されるため、変更してはなりません。

```go
func (b *Bitmap) Size() (width, height int)
```


この API をターミナルで読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImage` を実行します。
