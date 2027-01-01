---
title: "Tumpukan kartu"
description: "Tumpukan kartu menampilkan satu kartu di depan, sementara kartu-kartu berikutnya sedikit terlihat di belakangnya, dan memungkinkan perpindahan antarkartu menggunakan tombol, papan ketik, atau gestur geser. Komponen ini cocok untuk urutan singkat, seperti langkah-langkah penyiapan."
slug: "experimental/fluidui/reference/components/card-stack"
sourcePath: "experimental/fluidui/reference/components/card-stack.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/card-stack-dark.webp?theme=dark" alt="Kartu berjudul Buat akun, Langkah 1 dari 3, dengan tepi dua kartu lain terlihat di belakangnya, serta penghitung 1 / 3 dengan panah sebelumnya dan berikutnya di kanan bawah" width="833" height="345">
<img src="/assets/fluidui/reference/card-stack-light.webp?theme=light" alt="Kartu berjudul Buat akun, Langkah 1 dari 3, dengan tepi dua kartu lain terlihat di belakangnya, serta penghitung 1 / 3 dengan panah sebelumnya dan berikutnya di kanan bawah" width="833" height="345">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func cardStackExample() fluidui.Element {
	return fluidui.NewCardStack(fluidui.CardStackProps{Label: "Setup steps", Height: 200},
		fluidui.CardStackCard{Title: "Create an account", Description: "Step 1 of 3",
			Content: []fluidui.Element{fluidui.NewText("Choose a name and a password.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Verify your email", Description: "Step 2 of 3",
			Content: []fluidui.Element{fluidui.NewText("Follow the link we sent you.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Invite your team", Description: "Step 3 of 3",
			Content: []fluidui.Element{fluidui.NewText("Add colleagues by email address.", fluidui.TextProps{})}})
}
```

## API

### NewCardStack

```go
func NewCardStack(props CardStackProps, cards ...CardStackCard) Element
```

NewCardStack menyusun kartu flex yang dipertahankan dengan akar tumpukan yang dapat menerima fokus. Akar tersebut mengekspos posisi dan label aktif sebagai sebuah grup. Setiap kartu yang terlihat merupakan grup berlabel; teks judul dan deskripsinya dihilangkan dari pohon aksesibilitas agar label tidak diulang.

Papan ketik: Kiri/Atas dan Kanan/Bawah berpindah antarkartu, sedangkan Home/End melompat ke salah satu ujung. Penunjuk: menyeret kartu aktif secara horizontal akan mengganti kartu, dan menekan kartu di belakang kartu aktif akan membawanya ke depan. Kontrol sebelumnya dan berikutnya yang dihasilkan menyediakan aktivasi tombol biasa, termasuk tindakan aksesibilitas. ID yang dihasilkan adalah "\<id>::card:\<index>", "\<id>::previous", "\<id>::next", "\<id>::position", "\<id>::controls", dan "\<id>::focus-ring". Gunakan Into untuk mengakses \*CardStack miliknya.

### CardStackProps

```go
type CardStackProps struct {
	Label         string
	Active        int
	Depth         int
	Height        float64
	Loop          bool
	HideControls  bool
	ReducedMotion bool
	Motion        *Transition
	OnChange      func(CardStackState)
}
```

CardStackProps mengonfigurasi tumpukan kartu yang berurutan. Hanya kartu aktif yang interaktif; kartu-kartu di sebelahnya tetap terlihat di belakang sebagai konteks.

Depth adalah jumlah kartu yang terlihat di belakang kartu aktif. Nilai nol menggunakan nilai bawaan 3; nilai negatif hanya menampilkan kartu aktif. Jumlah kartu dibatasi sesuai jumlah yang tersedia. Height secara bawaan bernilai 240 piksel logis.

Navigasi berputar kembali dengan Loop. Tanpa Loop, Next dan Previous berhenti di ujung. Gerakan secara bawaan menggunakan transformasi ease-out selama 220ms; ReducedMotion langsung berpindah tanpa animasi. Kontrol dapat disembunyikan, sementara navigasi melalui papan ketik dan gestur geser tetap tersedia.

### CardStackCard

```go
type CardStackCard struct {
	ID, Title, Description string
	Content                []Element
}
```

CardStackCard adalah satu kartu yang dipertahankan. ID bersifat opsional; ID kosong menjadi "\<stack-id>::card:\<index>". Title dan Description digambar di atas Content serta menjadi label dan deskripsi aksesibel kartu.

### CardStackState

```go
type CardStackState struct {
	Index, Count         int
	ActiveID, Title      string
	CanPrevious, CanNext bool
}
```

CardStackState menjelaskan posisi aktif dan ketersediaan navigasi.

### CardStack

```go
type CardStack struct {
	// contains filtered or unexported fields
}
```

#### Metode

```go
func (s *CardStack) Active() int
```

Active mengembalikan indeks kartu aktif berbasis nol.

```go
func (s *CardStack) Next() bool
```

Next memilih kartu berikutnya. Metode ini melaporkan apakah posisi berubah.

```go
func (s *CardStack) Previous() bool
```

Previous memilih kartu sebelumnya. Metode ini melaporkan apakah posisi berubah.

```go
func (s *CardStack) SetActive(index int) bool
```

SetActive memilih kartu dan melaporkan apakah posisi aktif berubah. Tanpa Loop, indeks dibatasi ke rentang yang tersedia.

```go
func (s *CardStack) State() CardStackState
```

State mengembalikan posisi saat ini dan ketersediaan navigasi.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCardStack` dengan salah satu nama di atas.
