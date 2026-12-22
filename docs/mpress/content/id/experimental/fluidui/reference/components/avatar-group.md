---
title: "Grup avatar"
description: "Grup avatar menampilkan beberapa orang sekaligus, baik bertumpuk dan saling tumpang tindih maupun berjajar. Jika jumlah anggota melebihi Max, grup menampilkan Max lingkaran, dengan lingkaran terakhir berisi +N yang menunjukkan jumlah anggota lainnya."
slug: "experimental/fluidui/reference/components/avatar-group"
sourcePath: "experimental/fluidui/reference/components/avatar-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-group-dark.webp?theme=dark" alt="Tumpukan empat lingkaran yang saling tumpang tindih, tiga berisi inisial dan lingkaran keempat bertuliskan +3, di atas deretan tiga avatar terpisah yang lebih besar" width="237" height="190">
<img src="/assets/fluidui/reference/avatar-group-light.webp?theme=light" alt="Tumpukan empat lingkaran yang saling tumpang tindih, tiga berisi inisial dan lingkaran keempat bertuliskan +3, di atas deretan tiga avatar terpisah yang lebih besar" width="237" height="190">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func avatarGroupExample() fluidui.Element {
	people := []fluidui.AvatarMember{
		{Name: "Maya Kim", Fallback: "MK"}, {Name: "Alex Lee", Fallback: "AL"},
		{Name: "Jon Reyes", Fallback: "JR"}, {Name: "Sam Ortiz", Fallback: "SO"},
		{Name: "Priya Nair", Fallback: "PN"}, {Name: "Tom Berg", Fallback: "TB"},
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		// Max counts the overflow circle, so six people with Max 4 show three and "+3".
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Design team", Max: 4, Size: 40}, people...),
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Reviewers", Layout: fluidui.AvatarGroupRow, Size: 40}, people[:3]...))
}
```

## API

### NewAvatarGroup

```go
func NewAvatarGroup(props AvatarGroupProps, members ...AvatarMember) Element
```

NewAvatarGroup menyusun widget NewAvatar yang dipertahankan dalam baris flex dan menambahkan tombol luapan yang dapat menerima fokus ketika jumlah anggota melebihi Max. Grup ini mengekspos node grup berlabel, setiap avatar yang dirender mengekspos nama anggotanya, dan tombol luapan merupakan tombol yang dapat dioperasikan dengan papan ketik, dengan label aksesibel dan tooltip yang mencantumkan anggota tersembunyi beserta jumlahnya.

ID turunan yang dihasilkan adalah "\<id>::avatar:\<index>" dan "\<id>::overflow".

### AvatarGroupProps

```go
type AvatarGroupProps struct {
	Label      string
	Size       float64
	Max        int
	Layout     AvatarGroupLayout
	Overlap    float64
	Gap        float64
	Align      FlexAlign
	Ring       *color.NRGBA
	OnOverflow func()
}
```

AvatarGroupProps mengonfigurasi grup avatar horizontal. Nilai bawaan Size adalah 32 piksel logis dan nilainya dibatasi ke rentang \[16, 96]. Nilai bawaan Align adalah AlignCenter.

Dalam mode AvatarGroupStack, Overlap adalah bagian dari diameter anggota yang tertutup oleh anggota berikutnya; nilai nol menggunakan 0.25 (delapan piksel pada ukuran bawaan), lalu hasilnya dibatasi ke rentang \[0, 0.9]. AvatarGroupRow menggunakan Gap sebagai gantinya, dengan nilai bawaan empat piksel.

Max adalah jumlah maksimum lingkaran yang dirender, termasuk indikator luapan. Nilai nol merender setiap anggota. Misalnya, delapan anggota dengan Max 4 akan merender tiga avatar dan indikator "+5".

Label mengawali nama aksesibel grup; jumlah anggota ditambahkan secara otomatis. Ring menentukan warna pemisah di belakang anggota yang saling tumpang tindih; nil mengikuti latar belakang tema aktif.

### AvatarMember

```go
type AvatarMember struct {
	Name     string
	Fallback string
	Image    *Bitmap
	Fit      ImageFit
}
```

AvatarMember mewakili satu orang dalam AvatarGroup. Name digunakan untuk semantik aksesibilitas dan tooltip indikator luapan; jika kosong, Fallback digunakan. Image dan Fit diteruskan ke NewAvatar.

### AvatarGroupLayout

```go
type AvatarGroupLayout uint8
```

AvatarGroupLayout menentukan cara anggota ditata.

```go
const (
	// AvatarGroupStack overlaps members from left to right. This is the default.
	AvatarGroupStack AvatarGroupLayout = iota
	// AvatarGroupRow places members side by side with AvatarGroupProps.Gap.
	AvatarGroupRow
)
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatarGroup` dengan salah satu nama di atas.
