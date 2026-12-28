---
title: "画像比較"
description: "画像比較では、同じサイズの2枚の画像を重ね、ユーザーが仕切りをドラッグして一方または他方を表示します。変更前後の画像の比較に適しており、仕切りは矢印キーでも操作できます。"
slug: "experimental/fluidui/reference/components/image-comparison"
sourcePath: "experimental/fluidui/reference/components/image-comparison.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-comparison-dark.webp?theme=dark" alt="同じ風景を2つ描き、垂直の仕切りの左側を寒色、右側を暖色で表現し、隅に「オリジナル」と「グレーディング後」のラベル、仕切り上に丸いハンドルを配置した画像" width="828" height="364">
<img src="/assets/fluidui/reference/image-comparison-light.webp?theme=light" alt="同じ風景を2つ描き、垂直の仕切りの左側を寒色、右側を暖色で表現し、隅に「オリジナル」と「グレーディング後」のラベル、仕切り上に丸いハンドルを配置した画像" width="828" height="364">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは`Element`を返します。ウィンドウのツリーでこれを受け取れる任意の場所に配置できます。

```go
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// sampleScene draws a sky, a sun and a hill, in cool or warm colours.
func sampleScene(warm bool) *fluidui.Bitmap {
	sky, sun, hill := color.NRGBA{R: 0x7f, G: 0x9c, B: 0xb8, A: 255}, color.NRGBA{R: 0xf6, G: 0xd8, B: 0xa8, A: 255}, color.NRGBA{R: 0x32, G: 0x4b, B: 0x64, A: 255}
	if warm {
		sky, sun, hill = color.NRGBA{R: 0xe1, G: 0x9a, B: 0x68, A: 255}, color.NRGBA{R: 0xff, G: 0xe4, B: 0xaa, A: 255}, color.NRGBA{R: 0x7c, G: 0x45, B: 0x40, A: 255}
	}
	img := image.NewNRGBA(image.Rect(0, 0, 320, 180))
	draw.Draw(img, img.Bounds(), image.NewUniform(sky), image.Point{}, draw.Src)
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			dx, dy := x-238, y-48
			switch {
			case dx*dx+dy*dy < 23*23:
				img.SetNRGBA(x, y, sun)
			case y > 120+abs(x-96)/3:
				img.SetNRGBA(x, y, hill)
			}
		}
	}
	bitmap, err := fluidui.NewBitmap(img)
	if err != nil {
		panic(fmt.Sprint("sample scene: ", err))
	}
	return bitmap
}

func imageComparisonExample() fluidui.Element {
	// In an app, load photos with fluidui.LoadBitmap; here two drawings stand in for them.
	original, graded := sampleScene(false), sampleScene(true)
	return fluidui.NewImageComparison(fluidui.ImageComparisonProps{
		Label:    "Colour grade",
		Before:   fluidui.ImageComparisonImage{Bitmap: original, Label: "Original"},
		After:    fluidui.ImageComparisonImage{Bitmap: graded, Label: "Graded"},
		Position: 45,
		Height:   220,
	})
}
```

## API

### NewImageComparison

```go
func NewImageComparison(props ImageComparisonProps) Element
```

NewImageComparisonは、位置を揃えた2つのビットマップビューを、スライダーで動かす1つの仕切りの背後に合成します。両方の画像は同じ描画先の矩形にクリップされるため、コンポーネントまたは画像のアスペクト比が異なる場合でも位置関係が維持されます。一方の画像が未指定、読み込み中、または読み込みに失敗している場合は、利用可能な画像全体を表示し、仕切りを無効にします。Intoを使用すると、その\*ImageComparisonにアクセスできます。

### ImageComparisonProps

```go
type ImageComparisonProps struct {
	Label    string
	Before   ImageComparisonImage
	After    ImageComparisonImage
	Position float64
	Step     float64
	Fit      ImageFit
	Height   float64
	OnChange func(float64)
}
```

ImageComparisonPropsは、保持型の変更前／変更後画像比較を設定します。BeforeとAfterは、同一のジオメトリと選択したImageFitを使用して描画されます。

Positionは、比較領域のうちBeforeを表示する割合で、\[0, 100]の範囲に制限されます。ゼロ値では0から始まり、After画像だけが表示されます。均等に分割するには50を使用します。Positionは、ポインター、矢印キー、Home、End、返されたコントローラー、またはアクセシビリティの増加／減少操作で変更できます。Stepのデフォルトは1パーセントポイントです。

FitのデフォルトはImageCoverです。Heightのデフォルトは220論理ピクセルです。Labelはグループのアクセシブル名であり、仕切りの名前の接頭辞にもなります。仕切りは実際のスライダーであるため、そのアクセシビリティノードは0..100の範囲と、「40% Before / 60% After」のような書式化された値を公開します。

Positionが変更されるたびに、OnChangeがUI goroutine上で実行されます。

### ImageComparisonImage

```go
type ImageComparisonImage struct {
	Bitmap  *Bitmap
	Label   string
	Loading bool
	Error   string
}
```

ImageComparisonImageは、画像比較の一方の側を表します。Bitmapはアプリケーションが所有するイミュータブルなアセットです。Labelはその側の名前で、位置に応じてデフォルトが「Before」または「After」になります。

LoadingとErrorは、アプリケーションが管理する読み込み状態を表します。LoadingはBitmapより優先され、空でないErrorはその両方より優先されます。一方の側の準備ができていない場合は、画像とプレースホルダーを比較せず、利用可能な画像全体を表示して仕切りを無効にします。

### ImageFit

```go
type ImageFit string
```

ImageFitは、object-positionを中央に設定したCSSのobject-fitに従います。

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

### ImageComparison

```go
type ImageComparison struct {
	// contains filtered or unexported fields
}
```

ImageComparisonは、フォーカス可能な保持型の画像比較です。Elementでマウントします。変更する場合は、UI goroutine上でそのメソッドを使用してください。

ポインター：画像内の任意の場所を押すかドラッグすると、仕切りが移動します。ポインターがコンポーネントの外に出てもキャプチャは維持され、リリース、キャンセル、フォーカス喪失、または削除時に終了します。キーボード：仕切りにフォーカスし、Left／Down、Right／Up、Home、またはEndを使用します。支援技術には、ネイティブスライダーと同じ範囲および増加／減少アクションが提供されます。

ジオメトリは描画イベントと入力イベントのたびに現在の境界から算出されるため、座標をキャッシュしなくても、分割位置がサイズ変更に追従します。生成されるスライダーIDは「\<id>::divider」です。各側のラベルは個別のウィジェットではなく、直接描画されます。

#### メソッド

```go
func (c *ImageComparison) Position() float64
```

Positionは、現在のBeforeの割合を\[0, 100]の範囲で返します。

```go
func (c *ImageComparison) Root() *Widget
```

Rootは、保持されている比較グループを返します。

```go
func (c *ImageComparison) SetImages(before, after ImageComparisonImage)
```

SetImagesは、両方のソースと、それぞれの読み込み状態または失敗状態を置き換えます。両方の準備が完了すると、仕切りが再び有効になります。nilのビットマップを持つソース、Loadingが設定されたソース、またはErrorが設定されたソースを渡すと、比較は利用不可時の表示のままになります。

```go
func (c *ImageComparison) SetPosition(position float64) bool
```

SetPositionは、Stepにスナップし、\[0, 100]の範囲に制限しながら仕切りを移動します。位置が変更されたかどうかを返し、UI goroutine上でOnChangeを呼び出します。

ターミナルでこのAPIを読むには、上記の任意の名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImageComparison`を実行します。
