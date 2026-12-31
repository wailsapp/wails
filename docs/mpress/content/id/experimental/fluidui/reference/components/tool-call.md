---
title: "Pemanggilan alat"
description: "Pemanggilan alat adalah satu baris pekerjaan agen: nama alat, ringkasan satu baris, dan status. Membukanya akan menampilkan input dan output yang diwarnai sesuai format JSON, diff, atau kode."
slug: "experimental/fluidui/reference/components/tool-call"
sourcePath: "experimental/fluidui/reference/components/tool-call.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tool-call-dark.webp?theme=dark" alt="Empat baris pemanggilan alat: Read yang selesai, Edit terbuka dengan diff berwarna, baris Bash yang sedang berjalan, dan baris Bash yang gagal" width="828" height="488">
<img src="/assets/fluidui/reference/tool-call-light.webp?theme=light" alt="Empat baris pemanggilan alat: Read yang selesai, Edit terbuka dengan diff berwarna, baris Bash yang sedang berjalan, dan baris Bash yang gagal" width="828" height="488">
</figure>

## Contoh

Ini adalah kode yang menggambar ilustrasi di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func toolCallExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Read", Summary: "pkg/config/config.go", Status: fluidui.ToolCallSucceeded}),
		fluidui.NewToolCall(fluidui.ToolCallProps{
			Name: "Edit", Summary: "config.go, +2 -1", Status: fluidui.ToolCallSucceeded, Open: true,
			Output:         "@@ -10,3 +10,4 @@\n-\tcfg, err := load(path)\n+\tcfg := defaults()\n+\terr := load(path, &cfg)\n \treturn cfg, err",
			OutputLanguage: syntax.Diff,
		}).ID("edit"),
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning}),
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go vet ./...", Status: fluidui.ToolCallFailed}))
}
```

## API

### NewToolCall

```go
func NewToolCall(props ToolCallProps) Element
```

NewToolCall adalah baris untuk satu pemanggilan alat oleh agen. Saat tertutup, tampilannya berupa satu baris: indikator berputar ketika pemanggilan berjalan dan tanda centang atau silang setelah berhasil atau gagal, nama alat dalam font monospace, ringkasan dengan tampilan redup, serta chevron. Pointer, Enter, dan Space akan membukanya untuk menampilkan Input dan Output dalam blok monospace hanya-baca yang dapat digulir jika melampaui batas tinggi. Output pemanggilan yang gagal diberi bingkai berwarna destruktif. BindOpen membuka dan menutupnya, sedangkan BindEnabled menonaktifkan barisnya. Gunakan Into untuk mengakses \*ToolCall miliknya:

	var call *fluidui.ToolCall
	fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...",
		Input: `{"command": "go test ./..."}`, InputLanguage: syntax.JSON}).Into(&call)
	// when the result arrives
	call.SetOutput(result)
	call.SetStatus(fluidui.ToolCallSucceeded)

### ToolCallProps

```go
type ToolCallProps struct {
	Name, Summary                 string
	Status                        ToolCallStatus
	Input, Output                 string
	InputLanguage, OutputLanguage syntax.Language
	Open, Quiet                   bool
	OnOpenChange                  func(bool)
}
```

ToolCallProps mengonfigurasi ToolCall. Name adalah nama alat, seperti Bash atau Edit, dan wajib diisi. Summary adalah satu baris tentang pemanggilan ini, seperti perintah atau file, yang dipotong agar muat. Input dan Output ditampilkan saat baris terbuka, masing-masing hanya jika berisi teks, dengan penyorotan sesuai InputLanguage dan OutputLanguage: syntax.JSON untuk argumen, syntax.Diff untuk pengeditan. Open membuat baris terbuka sejak awal. OnOpenChange dipanggil ketika pengguna membuka atau menutupnya. Quiet menghilangkan kartu dari baris tertutup, tetapi mempertahankan baris dan efek hover-nya, untuk linimasa dengan banyak pemanggilan; baris terbuka tetap diberi bingkai pada kedua pengaturan.

### ToolCallStatus

```go
type ToolCallStatus string
```

ToolCallStatus menunjukkan tahap yang telah dicapai oleh pemanggilan alat agen.

```go
const (
	ToolCallRunning   ToolCallStatus = "running"
	ToolCallSucceeded ToolCallStatus = "succeeded"
	ToolCallFailed    ToolCallStatus = "failed"
)
```

Status kosong adalah ToolCallRunning: pemanggilan dianggap sedang berjalan sampai melaporkan statusnya.

### ToolCall

```go
type ToolCall struct {
	// contains filtered or unexported fields
}
```

ToolCall adalah satu pemanggilan alat dalam linimasa agen: baris ringkas yang dapat dibuka untuk menampilkan input dan outputnya.

#### Metode

```go
func (c *ToolCall) Open() bool
```

Open melaporkan apakah baris sedang terbuka.

```go
func (c *ToolCall) Output() string
```

Output mengembalikan output pemanggilan.

```go
func (c *ToolCall) Root() *Widget
```

Root mengembalikan widget baris yang dapat diciutkan.

```go
func (c *ToolCall) SetOpen(open bool)
```

SetOpen membuka atau menutup baris sebagaimana jika dilakukan oleh pengguna, sehingga OnOpenChange dipanggil.

```go
func (c *ToolCall) SetOutput(output string)
```

SetOutput mengganti output, yang akan muncul setelah berisi teks, seiring hasil dialirkan masuk. Posisi gulir pembaca tetap dipertahankan.

```go
func (c *ToolCall) SetStatus(status ToolCallStatus)
```

SetStatus mengubah ikon status dan nama aksesibel. Status yang tidak dikenal akan diabaikan.

```go
func (c *ToolCall) SetSummary(summary string)
```

SetSummary mengganti ringkasan satu baris, seperti "3 file diubah" setelah pemanggilan selesai.

```go
func (c *ToolCall) Status() ToolCallStatus
```

Status mengembalikan tahap yang telah dicapai oleh pemanggilan.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToolCall` dengan salah satu nama di atas.
