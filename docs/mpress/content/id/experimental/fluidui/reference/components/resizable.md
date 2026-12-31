---
title: "Dapat Diubah Ukurannya"
description: "Panel yang dapat diubah ukurannya disusun berdampingan atau bertumpuk, dengan pemisah yang dapat diseret di antaranya. Panel dapat memiliki batas ukuran dan diciutkan, serta pemisah juga dapat dioperasikan dengan papan ketik."
slug: "experimental/fluidui/reference/components/resizable"
sourcePath: "experimental/fluidui/reference/components/resizable.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/resizable-dark.webp?theme=dark" alt="Dua kartu berdampingan, Folder di sebelah kiri dan Pesan di sebelah kanan, dengan pemisah bergagang di antaranya" width="828" height="308">
<img src="/assets/fluidui/reference/resizable-light.webp?theme=light" alt="Dua kartu berdampingan, Folder di sebelah kiri dan Pesan di sebelah kanan, dengan pemisah bergagang di antaranya" width="828" height="308">
</figure>

## Contoh

Berikut adalah kode yang menggambar ilustrasi di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada hierarki jendela yang menerima nilai tersebut.

```go
func resizableExample() fluidui.Element {
	return fluidui.NewResizable(fluidui.ResizableProps{
		Options: fluidui.ResizableOptions{
			WithHandle: true,
			// Sizes are percentages, keyed by the panel's ID.
			Panels: map[string]fluidui.ResizablePanelOptions{
				"folders": {Size: 35, MinSize: 20, MaxSize: 60},
			},
		},
	},
		fluidui.NewCard(fluidui.CardProps{Title: "Folders", Description: "Drag the divider."},
			fluidui.NewText("Inbox, Sent, Drafts", fluidui.TextProps{})),
		fluidui.NewCard(fluidui.CardProps{Title: "Message", Description: "Or focus it and use the arrow keys."},
			fluidui.NewText("Hello, the new build is ready for review.", fluidui.TextProps{})).ID("message")).
		WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)})
}
```

## API

### NewResizable

```go
func NewResizable(props ResizableProps, panels ...Element) Element
```

### ResizableProps

```go
type ResizableProps struct {
	Options            ResizableOptions
	OnChange, OnCommit func([]ResizablePanelSize)
}
```

### ResizableOptions

```go
type ResizableOptions struct {
	Vertical, WithHandle bool
	KeyboardStep         float64
	Panels               map[string]ResizablePanelOptions
	// contains filtered or unexported fields
}
```

ResizableOptions menyusun turunan langsung grup sebagai panel yang dipotong. Panels menggunakan ID turunan sebagai kunci; turunan yang tidak dicantumkan memiliki ukuran otomatis yang sama dan tanpa batasan. Ukuran dipertahankan sebagai persentase saat ukuran grup/jendela berubah. Pemisah mendukung penyeretan dengan penunjuk, tombol panah (KeyboardStep%, nilai bawaan 5), Home/End, dan Enter untuk menciutkan/memulihkan panel sebelumnya. Escape membatalkan penyeretan yang aktif.

### ResizablePanelOptions

```go
type ResizablePanelOptions struct {
	Size, MinSize, MaxSize float64
	Collapsible, Collapsed bool
	CollapsedSize          float64
}
```

ResizablePanelOptions menjelaskan porsi persentase ruang grup setelah dikurangi pemisah selebar satu piksel. Size=0 berarti otomatis; MaxSize=0 berarti 100. Panel yang diciutkan menggunakan CollapsedSize, sedangkan jika tidak diciutkan, ukurannya tetap berada di antara MinSize dan MaxSize.

### ResizablePanelSize

```go
type ResizablePanelSize struct {
	ID        string
	Size      float64
	Collapsed bool
}
```

ResizablePanelSize adalah satu entri dalam salinan \[]ResizablePanelSize yang dibawa oleh peristiwa Change dan Commit. Change terjadi setelah tata letak baru diterapkan; Commit mengakhiri perubahan ukuran melalui penunjuk atau papan ketik. CancelPointer/Escape memulihkan tata letak asli sebelum penyeretan.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewResizable` dengan salah satu nama di atas.
