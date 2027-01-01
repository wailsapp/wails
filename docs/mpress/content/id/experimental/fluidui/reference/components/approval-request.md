---
title: "Permintaan persetujuan"
description: "Permintaan persetujuan meminta pengguna mengizinkan sesuatu yang ingin dilakukan agen, seperti menjalankan perintah, mengubah file, atau menggunakan izin. Permintaan ini menampilkan detail lengkap beserta alasannya, serta menawarkan opsi Tolak, Setujui, dan, dalam sebuah menu, Selalu izinkan selama sesi ini."
slug: "experimental/fluidui/reference/components/approval-request"
sourcePath: "experimental/fluidui/reference/components/approval-request.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/approval-request-dark.webp?theme=dark" alt="Kartu persetujuan untuk sebuah perintah, yang menampilkan perintah go test dengan font monospace, alasan, serta baris Menunggu persetujuan dengan tombol Tolak dan Setujui serta menu Lainnya, dengan baris status di bawahnya" width="828" height="217">
<img src="/assets/fluidui/reference/approval-request-light.webp?theme=light" alt="Kartu persetujuan untuk sebuah perintah, yang menampilkan perintah go test dengan font monospace, alasan, serta baris Menunggu persetujuan dengan tombol Tolak dan Setujui serta menu Lainnya, dengan baris status di bawahnya" width="828" height="217">
</figure>

## Contoh

Ini adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada hierarki jendela yang menerima nilai tersebut.

```go
func approvalRequestExample() fluidui.Element {
	status := fluidui.NewText("Waiting for a decision", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
			Kind:           fluidui.ApprovalCommand,
			Detail:         "go test ./pkg/config/... -run TestParseConfig -count=1",
			DetailLanguage: syntax.Shell,
			Reason:         "Run the config tests after the change",
			OnDecide:       func(value string) { status.Widget.Text = "Decision: " + value },
		}),
		status)
}
```

## API

### NewApprovalRequest

```go
func NewApprovalRequest(props ApprovalRequestProps) Element
```

NewApprovalRequest adalah kartu dalam linimasa agen yang meminta pengguna mengizinkan sesuatu: ikon jenis permintaan di samping Detail, yang membungkus teks dan dapat digulir ketika melampaui batas tinggi serta dapat dipilih dan disalin, lalu App dan Reason, serta baris status bertuliskan "Menunggu persetujuan" dengan jawaban sebagai tombol ringkas. Semburat peringatan yang samar membedakannya dari pemanggilan alat di sekitarnya.

Memilih jawaban dengan penunjuk, Enter, atau Space membuat permintaan berada dalam status sibuk agar tidak dapat dijawab dua kali, lalu memanggil OnDecide. Setelah agen menerima jawaban, SetDecision menyelesaikan kartu: tombol-tombol menghilang dan baris status menampilkan hasil, seperti "Disetujui". Jika pengiriman jawaban gagal, SetBusy(false) memungkinkan pengguna memilih lagi. Gunakan Into untuk mengakses \*ApprovalRequest miliknya:

	var request *fluidui.ApprovalRequest
	fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
		Kind: fluidui.ApprovalCommand, Detail: "rm -rf ./build", DetailLanguage: syntax.Shell,
		Reason: "Clean the build folder before rebuilding",
		OnDecide: func(value string) {
			go func() {
				err := agent.Respond(id, value)
				view.Post(func() { // back on the UI thread
					if err != nil {
						request.SetBusy(false)
						return
					}
					request.SetDecision(value, "")
				})
			}()
		},
	}).Into(&request)

### ApprovalRequestProps

```go
type ApprovalRequestProps struct {
	Kind           ApprovalKind
	Detail         string
	DetailLanguage syntax.Language
	App, Reason    string
	Options        []ApprovalOption
	OnDecide       func(value string)
}
```

ApprovalRequestProps mengonfigurasi ApprovalRequest. Detail adalah hal yang ingin dilakukan agen: perintah, jalur, atau permintaan, yang ditampilkan secara lengkap dengan font monospace dan disorot menggunakan DetailLanguage, seperti syntax.Shell untuk perintah. App menyebutkan program atau alat yang meminta, sedangkan Reason adalah penjelasan agen; masing-masing hanya ditampilkan jika ditetapkan. Options berisi pilihan jawaban; jika nil, pilihannya adalah Tolak, "Selalu izinkan selama sesi ini", dan Setujui. OnDecide menerima Value dari jawaban yang dipilih pengguna.

### ApprovalKind

```go
type ApprovalKind string
```

ApprovalKind menunjukkan hal yang izinnya diminta oleh agen. Nilai ini menentukan ikon permintaan dan nama yang diberikan oleh alat bantu aksesibilitas.

```go
const (
	// ApprovalCommand asks to run a command. Its Detail is the command line.
	ApprovalCommand ApprovalKind = "command"
	// ApprovalFileChange asks to write a file. Its Detail is the path or a patch.
	ApprovalFileChange ApprovalKind = "file-change"
	// ApprovalFileRead asks to read a file. Its Detail is the path.
	ApprovalFileRead ApprovalKind = "file-read"
	// ApprovalPermission asks for anything else, such as access to a tool.
	ApprovalPermission ApprovalKind = "permission"
)
```

Jenis kosong adalah ApprovalPermission, yaitu permintaan umum.

### ApprovalOption

```go
type ApprovalOption struct {
	Value, Label string
	Primary      bool
	Warning      string
}
```

ApprovalOption adalah salah satu jawaban untuk ApprovalRequest. Value adalah nilai yang diterima OnDecide dan Label adalah teks yang dibaca pengguna; keduanya wajib diisi, dan setiap Value digunakan satu kali. Primary menandai jawaban yang dipilih kebanyakan orang, biasanya Setujui: jawaban ini digambar sebagai tombol default, dan maksimal satu opsi boleh menjadi primary. Warning menjelaskan risiko, seperti "Mengizinkan setiap perintah hingga Anda keluar": opsi tersebut menampilkan tanda peringatan serta teks itu sebagai tooltip dan deskripsi aksesibilitasnya.

Opsi dengan Value "decline", "deny", "reject", atau "cancel" merupakan penolakan. Opsi penolakan dan opsi primary menjadi tombol pada baris status permintaan; jika terdapat lebih dari dua opsi, opsi lainnya dicantumkan dalam menu Lainnya. Permintaan yang ditolak diselesaikan dengan tanda silang.

### ApprovalRequest

```go
type ApprovalRequest struct {
	// contains filtered or unexported fields
}
```

ApprovalRequest adalah agen yang meminta izin secara langsung dalam linimasanya: hal yang ingin dilakukannya dan jawaban yang dapat diberikan pengguna.

#### Metode

```go
func (a *ApprovalRequest) Busy() bool
```

Busy melaporkan apakah sebuah jawaban sedang dikirim sehingga tombol-tombol dinonaktifkan.

```go
func (a *ApprovalRequest) Decision() string
```

Decision mengembalikan nilai yang digunakan untuk menyelesaikan permintaan, atau "" selama permintaan masih menunggu.

```go
func (a *ApprovalRequest) Kind() ApprovalKind
```

Kind mengembalikan hal yang izinnya diminta oleh permintaan.

```go
func (a *ApprovalRequest) Root() *Widget
```

Root mengembalikan kartu permintaan.

```go
func (a *ApprovalRequest) SetBusy(busy bool)
```

SetBusy menonaktifkan pilihan jawaban saat salah satunya sedang dikirim dan menampilkan indikator pemuatan sebagai pengganti perisai. Pemilihan jawaban dengan sendirinya membuat permintaan berada dalam status sibuk; setelah pengiriman jawaban gagal, SetBusy(false) memungkinkan pengguna memilih lagi.

```go
func (a *ApprovalRequest) SetDecision(value, label string)
```

SetDecision menyelesaikan permintaan dengan sebuah jawaban: tombol-tombol menghilang, dan baris status menampilkan label di samping tanda centang, atau di samping tanda silang untuk penolakan (lihat ApprovalOption). Untuk jawaban default, label kosong ditampilkan sebagai "Disetujui", "Ditolak", atau "Selalu diizinkan selama sesi ini"; untuk jawaban lainnya, label opsi yang dipilih akan ditampilkan. Permintaan tidak harus dijawab di sini: jawaban yang diberikan melalui composer atau dipulihkan dari riwayat akan menyelesaikannya dengan cara yang sama. SetDecision("", "") mengembalikannya ke status menunggu. Jika fokus papan ketik berada pada tombol yang kemudian menghilang, fokus akan berpindah ke detail.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewApprovalRequest` dengan salah satu nama di atas.
