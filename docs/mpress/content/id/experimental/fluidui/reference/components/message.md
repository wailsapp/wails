---
title: "Pesan"
description: "Pesan adalah satu giliran dalam percakapan: avatar, pengirim, gelembung berisi teks, baris status, dan tindakan kecil seperti Balas. Peran menentukan di sisi mana pesan ditampilkan, sedangkan pesan sistem berupa pemberitahuan yang tidak mencolok."
slug: "experimental/fluidui/reference/components/message"
sourcePath: "experimental/fluidui/reference/components/message.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-dark.webp?theme=dark" alt="Tiga pesan: pesan pengguna di sebelah kanan, pesan dari Riley di sebelah kiri dengan status Dilihat serta tindakan Balas dan Salin, dan pemberitahuan sistem bahwa Riley telah bergabung" width="820" height="403">
<img src="/assets/fluidui/reference/message-light.webp?theme=light" alt="Tiga pesan: pesan pengguna di sebelah kanan, pesan dari Riley di sebelah kiri dengan status Dilihat serta tindakan Balas dan Salin, dan pemberitahuan sistem bahwa Riley telah bergabung" width="820" height="403">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam pohon jendela yang menerima nilai tersebut.

```go
func messageExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewMessage("Can you review my pull request?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
		fluidui.NewMessage("Sure. I left two comments on the parser.", fluidui.MessageProps{
			Author: "Riley", Initials: "RK", Status: "Seen 2:14 PM",
			Actions: []fluidui.MessageAction{{Label: "Reply"}, {Label: "Copy"}},
		}),
		fluidui.NewMessage("Riley joined the thread", fluidui.MessageProps{Role: fluidui.MessageSystem}))
}
```

## API

### NewMessage

```go
func NewMessage(text string, props MessageProps, children ...Element) Element
```

### MessageProps

```go
type MessageProps struct {
	Role                     MessageRole
	Author, Status, Initials string
	Avatar                   *Bitmap
	Bubble                   BubbleProps
	Actions                  []MessageAction
}
```

### MessageRole

```go
type MessageRole string
```

```go
const (
	MessageAssistant MessageRole = "assistant"
	MessageUser      MessageRole = "user"
	MessageSystem    MessageRole = "system"
)
```

### MessageAction

```go
type MessageAction struct {
	Label   string
	OnClick func()
}
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessage` dengan salah satu nama di atas.
