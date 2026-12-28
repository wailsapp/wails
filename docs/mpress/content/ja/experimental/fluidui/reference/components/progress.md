---
title: "進捗"
description: "プログレスバーは、タスクがどこまで進んでいるかを、0 から 1 までの割合で示します。作業の進行に合わせて Widget.Value を変更するか、数値にバインドします。"
slug: "experimental/fluidui/reference/components/progress"
sourcePath: "experimental/fluidui/reference/components/progress.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/progress-dark.webp?theme=dark" alt="キャプション付きの2本のプログレスバー：写真を 60 パーセントまでアップロード中で一部が塗りつぶされたものと、バックアップが完了して末尾まで塗りつぶされたもの" width="560" height="184">
<img src="/assets/fluidui/reference/progress-light.webp?theme=light" alt="キャプション付きの2本のプログレスバー：写真を 60 パーセントまでアップロード中で一部が塗りつぶされたものと、バックアップが完了して末尾まで塗りつぶされたもの" width="560" height="184">
</figure>

## 例

上の画像を描画したコードを示します。このコードは `Element` を返すため、ウィンドウツリーでそれを受け取る任意の場所に配置できます。

```go
func progressExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewText("Uploading photos, 60%", fluidui.TextProps{}),
		fluidui.NewProgress(0.6),
		fluidui.NewText("Backup complete", fluidui.TextProps{}),
		fluidui.NewProgress(1))
}
```

## API

### NewProgress

```go
func NewProgress(value float64) Element
```

NewProgress は、タスクがどこまで進んだかを、0（未着手）から 1（完了）までの値で示します。作業の進行に合わせて Widget.Value を変更するか、BindNumber でバインドします。

この API をターミナルで読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewProgress` を実行します。
