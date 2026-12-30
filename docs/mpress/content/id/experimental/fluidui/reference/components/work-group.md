---
title: "Grup kerja"
description: "Grup kerja melipat serangkaian pemanggilan alat menjadi satu baris, seperti Menjalankan 2 perintah dan membaca 2 file, serta dapat dibuka untuk menampilkannya. Saat pekerjaan berlangsung, baris tersebut berkilau."
slug: "experimental/fluidui/reference/components/work-group"
sourcePath: "experimental/fluidui/reference/components/work-group.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/work-group-dark.webp?theme=dark" alt="Grup kerja terlipat yang bertuliskan Menjalankan 2 perintah dan membaca 2 file, di atas grup aktif terbuka yang menampilkan operasi Read yang telah selesai dan go test yang sedang berjalan" width="794" height="222">
<img src="/assets/fluidui/reference/work-group-light.webp?theme=light" alt="Grup kerja terlipat yang bertuliskan Menjalankan 2 perintah dan membaca 2 file, di atas grup aktif terbuka yang menampilkan operasi Read yang telah selesai dan go test yang sedang berjalan" width="794" height="222">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima objek tersebut.

```go
func workGroupExample() fluidui.Element {
	step := func(id, name, summary string) fluidui.Element {
		return fluidui.NewToolCall(fluidui.ToolCallProps{Name: name, Summary: summary, Status: fluidui.ToolCallSucceeded, Quiet: true}).ID(id)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Ran 2 commands and read 2 files"},
			step("d1", "Read", "config.go"), step("d2", "Read", "config_test.go"),
			step("d3", "Bash", "go test ./..."), step("d4", "Bash", "go vet ./...")),
		fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Running go test ./...", Active: true, Open: true},
			step("l1", "Read", "main.go"),
			fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning, Quiet: true})))
}
```

## API

### NewWorkGroup

```go
func NewWorkGroup(props WorkGroupProps, entries ...Element) Element
```

NewWorkGroup melipat entri—langkah-langkah agen seperti baris ToolCall—di bawah ringkasan satu baris dan ikon chevron. Penunjuk, Enter, dan Space membukanya untuk mencantumkan entri tersebut. Grup dengan satu entri tidak memiliki apa pun untuk dilipat, sehingga hanya menampilkan entri itu; baris ringkasan muncul setelah entri kedua ditambahkan. Append menambahkan entri saat agen bekerja. Gunakan Into untuk mengakses \*WorkGroup miliknya:

	var work *fluidui.WorkGroup
	fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Running go test", Active: true}, read, test).Into(&work)
	// when the run ends
	work.SetActive(false)
	work.SetSummary("Ran 1 command and read 1 file")

### WorkGroupProps

```go
type WorkGroupProps struct {
	Summary              string
	Active, Failed, Open bool
	OnOpenChange         func(bool)
}
```

WorkGroupProps mengonfigurasi WorkGroup. Summary adalah baris yang mewakili entri terlipat, seperti "Menjalankan 3 perintah dan membaca 2 file" setelah semuanya selesai, atau langkah yang sedang berlangsung, seperti "Menjalankan go test", saat Active. Active menampilkan efek kilau yang menyapu ringkasan. Failed mewarnainya sebagai kesalahan untuk grup yang langkah terakhirnya gagal. Open membuatnya terbuka sejak awal. OnOpenChange dipanggil saat pengguna membuka atau menutupnya.

### WorkGroup

```go
type WorkGroup struct {
	// contains filtered or unexported fields
}
```

WorkGroup melipat langkah-langkah berurutan agen, biasanya baris ToolCall, di bawah satu baris sederhana sehingga rangkaian panjang dapat dibaca sebagai beberapa kalimat.

#### Metode

```go
func (g *WorkGroup) Active() bool
```

Active melaporkan apakah grup menampilkan pekerjaan yang sedang berlangsung.

```go
func (g *WorkGroup) Append(entries ...Element) error
```

Append menambahkan entri di akhir grup saat agen menjalankan langkah-langkah berikutnya.

```go
func (g *WorkGroup) Len() int
```

Len melaporkan jumlah entri yang terdapat dalam grup.

```go
func (g *WorkGroup) Open() bool
```

Open melaporkan apakah grup mencantumkan entri-entrinya. Grup dengan satu entri selalu menampilkan entri tersebut.

```go
func (g *WorkGroup) Root() *Widget
```

Root mengembalikan widget grup yang dapat diciutkan.

```go
func (g *WorkGroup) SetActive(active bool)
```

SetActive memulai atau menghentikan efek kilau pada ringkasan. Grup yang tidak aktif tidak meminta frame apa pun.

```go
func (g *WorkGroup) SetFailed(failed bool)
```

SetFailed mewarnai ringkasan sebagai kesalahan atau mengembalikannya ke warna semula.

```go
func (g *WorkGroup) SetOpen(open bool)
```

SetOpen membuka atau menutup grup seperti yang dilakukan pengguna sehingga OnOpenChange dipanggil.

```go
func (g *WorkGroup) SetSummary(summary string)
```

SetSummary mengganti baris ringkasan.

```go
func (g *WorkGroup) Summary() string
```

Summary mengembalikan baris yang mewakili entri terlipat.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkGroup` dengan nama mana pun di atas.
