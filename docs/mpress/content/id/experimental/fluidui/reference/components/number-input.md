---
title: "Input angka"
description: "Input angka memungkinkan pengguna mengedit angka dengan papan ketik, tombol panah, atau menyeret pada kolom. Input ini dapat memiliki satuan, kata kunci seperti auto, nilai langkah, dan batas."
slug: "experimental/fluidui/reference/components/number-input"
sourcePath: "experimental/fluidui/reference/components/number-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/number-input-dark.webp?theme=dark" alt="Dua input angka, yang pertama menampilkan 240 dengan menu tarik-turun satuan px dan yang kedua menampilkan 0.3 dengan akhiran s, di atas baris Lebar: 240px" width="392" height="214">
<img src="/assets/fluidui/reference/number-input-light.webp?theme=light" alt="Dua input angka, yang pertama menampilkan 240 dengan menu tarik-turun satuan px dan yang kedua menampilkan 0.3 dengan akhiran s, di atas baris Lebar: 240px" width="392" height="214">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima objek tersebut.

```go
func numberInputExample() fluidui.Element {
	status := fluidui.NewText("Width: 240px", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(240)},
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label: "Width",
			Value: fluidui.NumberValue{Number: 240, Unit: "px"},
			Units: []fluidui.NumberUnit{
				{Value: "px", Precision: 0, Factor: 1},
				{Value: "%", Precision: 1},
				{Value: "rem", Step: 0.1, Precision: 2, Factor: 16},
			},
			Keywords: []string{"auto"},
			Min:      fluidui.NumberLimit(0),
			OnCommit: func(v fluidui.NumberValue) { status.Widget.Text = "Width: " + v.String() },
		}),
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label:  "Duration",
			Value:  fluidui.NumberValue{Number: 0.3},
			Suffix: "s",
			Step:   0.05,
			Min:    fluidui.NumberLimit(0),
		}),
		status)
}
```

## API

### NewNumberInput

```go
func NewNumberInput(options NumberInputOptions) Element
```

NewNumberInput mengedit angka, biasanya dengan satuan. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*NumberInput miliknya.

### NumberInputOptions

```go
type NumberInputOptions struct {
	ID, Parent  string
	Value       NumberValue
	Units       []NumberUnit
	Suffix      string
	Keywords    []string
	Min, Max    *float64
	Step        float64
	Precision   int
	AllowEmpty  bool
	Default     float64
	Placeholder string
	Label       string
	Description string
	Tooltip     string
	Disabled    bool
	Invalid     bool
	OnChange    func(NumberValue)
	OnCommit    func(NumberValue)
	OnText      func(string) bool
	Flex        *FlexStyle
}
```

NumberInputOptions mengonfigurasi bidang angka dengan satuan opsional di sampingnya yang digabungkan menjadi satu kontrol. Units menyediakan menu tarik-turun, sedangkan Suffix merupakan alternatif untuk satu satuan tetap. Keywords adalah nilai tanpa angka, seperti auto: nilai tersebut ditambahkan ke menu tarik-turun, dan memilih salah satunya akan menonaktifkan angka hingga satuan dipilih kembali.

Nilai bawaan Step adalah 1, sedangkan Precision adalah jumlah maksimum angka desimal yang dipertahankan oleh nilai, dan tidak pernah kurang dari yang diperlukan oleh Step. Min atau Max yang nil tidak membatasi sisi tersebut. Value dibatasi ke rentang saat diketik atau diseret, bukan saat diberikan, sehingga nilai di luar rentang dalam sebuah berkas tetap ditampilkan.

OnChange dipicu untuk setiap nilai yang dilalui suatu gestur, sedangkan OnCommit dipicu sekali pada akhirnya, sehingga satu OnCommit merupakan satu langkah pembatalan. Penyeretan, pengeditan melalui pengetikan, penekanan tombol panah, dan setiap takik roda masing-masing merupakan satu gestur. Menekan Escape saat menyeret akan memulihkan nilai; pemulihan ini dilaporkan oleh OnChange dan diakhiri oleh OnCommit seperti gestur lainnya. Pengetikan saja tidak memicu apa pun hingga Enter ditekan atau fokus meninggalkan bidang.

AllowEmpty memungkinkan pengguna mengosongkan bidang sehingga menghasilkan nilai Empty, dan Default adalah titik awal perubahan bertahap ketika bidang kosong. OnText menerima teks yang diketik tetapi bukan merupakan nilai, seperti calc(100% - 8px); mengembalikan true akan menerimanya, sedangkan jika tidak, bidang ditandai tidak valid dan teks dibiarkan agar dapat diperbaiki.

### NumberValue

```go
type NumberValue struct {
	Number  float64
	Unit    string
	Keyword string
	Empty   bool
}
```

NumberValue adalah nilai yang disimpan oleh NumberInput: angka beserta satuannya; kata kunci tanpa angka, seperti auto; atau, jika AllowEmpty diaktifkan, kosong. Number dan Unit tidak memiliki arti ketika Keyword ditetapkan atau Empty bernilai true.

### NumberUnit

```go
type NumberUnit struct {
	Value, Label string
	Step         float64
	Precision    int
	Factor       float64
}
```

NumberUnit adalah salah satu pilihan dalam menu tarik-turun satuan NumberInput. Value adalah nilai yang dibawa oleh NumberValue dan yang diketik pengguna setelah angka; Label secara bawaan menggunakan nilai tersebut. Step dan Precision menggantikan milik bidang untuk satuan ini: satu rem berubah dengan langkah yang lebih kecil daripada satu piksel. Factor adalah ukuran satuan dalam basis apa pun yang digunakan bersama di seluruh daftar, seperti px 1 dan rem 16. Dua satuan yang memiliki Factor dapat saling dikonversi saat satuan dipilih dan dalam perhitungan yang diketik, seperti 1rem+4px. Satuan tanpa Factor mempertahankan angka apa adanya.

### NumberLimit

```go
func NumberLimit(value float64) *float64
```

NumberLimit membuat Min atau Max untuk NumberInputOptions.

### UI.AddNumberInput

```go
func (ui *UI) AddNumberInput(options NumberInputOptions) (*NumberInput, error)
```

AddNumberInput memasang input angka dan mengembalikan pengontrolnya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNumberInput` dengan salah satu nama di atas.
