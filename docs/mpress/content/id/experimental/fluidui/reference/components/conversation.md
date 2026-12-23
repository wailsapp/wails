---
title: "Percakapan"
description: "Percakapan menampilkan riwayat obrolan dari data giliran biasa: siapa mengatakan apa, beserta avatar, status, tindakan, dan baris alat yang dijalankan asisten. Percakapan dapat digulir, mempertahankan posisinya saat pesan masuk, dan mengikuti pesan terbaru."
slug: "experimental/fluidui/reference/components/conversation"
sourcePath: "experimental/fluidui/reference/components/conversation.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/conversation-dark.webp?theme=dark" alt="Obrolan antara pengguna dan asisten: dua pesan pengguna dan satu balasan asisten dengan baris Read config.go yang ditandai selesai serta baris Run go test yang ditandai sedang berjalan" width="783" height="439">
<img src="/assets/fluidui/reference/conversation-light.webp?theme=light" alt="Obrolan antara pengguna dan asisten: dua pesan pengguna dan satu balasan asisten dengan baris Read config.go yang ditandai selesai serta baris Run go test yang ditandai sedang berjalan" width="783" height="439">
</figure>

## Contoh

Ini adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon sebuah jendela menerimanya.

```go
func conversationExample() fluidui.Element {
	return fluidui.NewConversation(fluidui.ConversationOptions{
		Label:   "Support chat",
		Follow:  true,
		Padding: fluidui.AllEdges(12),
		Flex:    &fluidui.FlexStyle{Height: fluidui.Px(300)},
		Messages: []fluidui.ConversationMessage{
			{ID: "q1", Role: fluidui.MessageUser, Initials: "ME", Text: "Why does the config ignore my defaults?"},
			{ID: "a1", Role: fluidui.MessageAssistant, Initials: "AI", Text: "It reads the file before the defaults are applied, so an empty value wins. I'll check the loader.",
				// Activities are the tool rows an assistant turn shows under its text.
				Activities: []fluidui.ConversationActivity{
					{Label: "Read config.go", Detail: "pkg/config", Status: fluidui.ConversationActivityComplete},
					{Label: "Run go test", Detail: "./pkg/config/...", Status: fluidui.ConversationActivityRunning},
				}},
			{ID: "q2", Role: fluidui.MessageUser, Initials: "ME", Text: "Thanks, please fix it."},
		},
	})
}
```

## API

### NewConversation

```go
func NewConversation(options ConversationOptions) Element
```

NewConversation adalah riwayat pesan: giliran beserta penulis, avatar, status, dan aktivitasnya, yang mengikuti pesan baru kecuali pembaca telah menggulir menjauh. Semua data pesan diperiksa sebelum apa pun dibuat. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*Conversation miliknya.

### ConversationOptions

```go
type ConversationOptions struct {
	ID, Parent    string
	Bounds        Rect
	Flex          *FlexStyle
	Gap           float64
	Padding       Edges
	Follow        bool
	TailThreshold float64
	Label         string
	Messages      []ConversationMessage
	OnChange      func(MessageScrollerState)
}
```

ConversationOptions mengonfigurasi riwayat percakapan vertikal. Opsi ini menggunakan kembali MessageScroller native untuk mempertahankan posisi gulir, perilaku mengikuti, dan penjangkaran. Label yang kosong menggunakan "Conversation".

### ConversationMessage

```go
type ConversationMessage struct {
	ID                   string
	Role                 MessageRole
	Text, Author, Status string
	Initials             string
	Avatar               *Bitmap
	Bubble               BubbleProps
	Actions              []MessageAction
	Activities           []ConversationActivity
}
```

ConversationMessage adalah data giliran yang dimiliki aplikasi. Data ini dikonversi menjadi widget NewMessage persisten saat percakapan dipasang atau ditambahi pesan; komponen tidak pernah memiliki model transportasi, riwayat, atau eksekusi.

ID widget yang dihasilkan adalah:

  - giliran: Message.ID
  - pesan native: Message.ID + "::message"
  - setiap baris aktivitas: ConversationActivity.ID, atau Message.ID + "::activity:\<index>"

### ConversationActivity

```go
type ConversationActivity struct {
	ID, Label, Detail string
	Status            ConversationActivityStatus
}
```

ConversationActivity adalah satu baris aktivitas atau alat opsional yang dilampirkan ke sebuah pesan. Label adalah baris utama, sedangkan Detail adalah teks sekunder. ID bersifat opsional; baris yang dihasilkan menggunakan "\<message-id>::activity:\<index>".

### UI.AddConversation

```go
func (ui *UI) AddConversation(options ConversationOptions) (*Conversation, error)
```

AddConversation menambahkan percakapan ke UI, seperti yang dilakukan NewConversation dan AddTree.

### Conversation

```go
type Conversation struct {
	// contains filtered or unexported fields
}
```

Conversation adalah percakapan yang telah dipasang. Datanya tetap dimiliki aplikasi; pemanggil meneruskan nilai ConversationMessage ke Append dan Prepend.

#### Metode

```go
func (c *Conversation) Append(messages ...ConversationMessage) error
```

Append menambahkan pesan aplikasi ke akhir riwayat.

```go
func (c *Conversation) JumpToLatest()
```

JumpToLatest mengaktifkan fitur mengikuti dan berpindah ke pesan terbaru.

```go
func (c *Conversation) Prepend(messages ...ConversationMessage) error
```

Prepend menambahkan pesan aplikasi ke awal riwayat.

```go
func (c *Conversation) Root() *Widget
```

Root mengembalikan akar penggulung persisten.

```go
func (c *Conversation) ScrollToMessage(messageID string) error
```

ScrollToMessage menyelaraskan giliran pesan dengan bagian atas area pandang.

```go
func (c *Conversation) SetFollow(enabled bool)
```

SetFollow mengaktifkan atau menonaktifkan fitur mengikuti pesan baru secara otomatis.

```go
func (c *Conversation) State() MessageScrollerState
```

State melaporkan riwayat dan status mengikuti saat ini dari penggulung native.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewConversation` dengan salah satu nama di atas.
