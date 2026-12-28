---
title: "スケルトン"
description: "スケルトンは、読み込み中のコンテンツの場所を確保する薄いグレーのブロックです。コンテンツが表示されたときにページがずれるのを防ぎます。"
slug: "experimental/fluidui/reference/components/skeleton"
sourcePath: "experimental/fluidui/reference/components/skeleton.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/skeleton-dark.webp?theme=dark" alt="長さの異なる2本のグレーのバーが横に並ぶグレーの円。タイトルとサブタイトルを伴うアバターの輪郭を表しています" width="840" height="134">
<img src="/assets/fluidui/reference/skeleton-light.webp?theme=light" alt="長さの異なる2本のグレーのバーが横に並ぶグレーの円。タイトルとサブタイトルを伴うアバターの輪郭を表しています" width="840" height="134">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーでこれを受け取れる場所なら、どこにでも配置できます。

```go
func skeletonExample() fluidui.Element {
	// A skeleton holds the place of content that is still loading.
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSkeleton().ID("avatar").WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
			fluidui.NewSkeleton().WithWidth(fluidui.Px(260)).WithHeight(fluidui.Px(16)),
			fluidui.NewSkeleton().WithWidth(fluidui.Px(190)).WithHeight(fluidui.Px(16))))
}
```

## API

### NewSkeleton

```go
func NewSkeleton() Element
```

この API をターミナルで参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSkeleton` を実行します。
