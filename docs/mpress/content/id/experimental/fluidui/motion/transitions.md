---
title: "Transisi dan shader"
description: "Efek fade, wipe, iris, dissolve, ripple, dan shader GPU khusus pada komponen FluidUI apa pun"
slug: "experimental/fluidui/motion/transitions"
sourcePath: "experimental/fluidui/motion/transitions.md"
---

Transisi komponen bekerja pada piksel di seluruh subtree. Tidak seperti `MotionSpec`, komponen tetap menempati posisinya dalam tata letak saat disembunyikan sehingga elemen di sekitarnya tidak bergerak; widget, teks yang diketik di dalamnya, dan seluruh riwayat urungnya juga tetap dipertahankan. Komponen menjadi tidak aktif saat bersembunyi sehingga tidak menerima input dan dikeluarkan dari pohon aksesibilitas.

## Menambahkan transisi

Tetapkan transisi pada elemen, lalu ikat nilai yang mengatur penampilannya:

<!-- compile: transition -->
```go
func transition() fluidui.Element {
	shown := fluidui.NewProperty(true)
	return fluidui.FlexColumn(
		tile("details", "Details").WithComponentTransition(fluidui.ComponentTransitionSpec{
			Effect: fluidui.TransitionIris,
			Timing: fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut},
		}).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/iris.gif" alt="Efek iris menutup sebuah ubin" expand}

## Efek

| Efek | Fungsinya | Nilai |
| --- | --- | --- |
| `TransitionFade` | Memudar | |
| `TransitionSlide` | Memudar dan bergeser | `Distance` dalam piksel, `Angle` dalam derajat |
| `TransitionScale` | Memudar dan mengubah skala | `Scale`, ukuran awal |
| `TransitionBlur` | Memudar dan mengabur | `Blur`, hingga 64 piksel |
| `TransitionWipe` | Tepi lurus melintasinya | `Angle`, `Softness` |
| `TransitionIris` | Lingkaran menutup ke arah tengah | `Softness` |
| `TransitionDissolve` | Terurai menjadi piksel | `Distance` (kekuatannya, 20 jika nol), `Softness` |
| `TransitionPixelate` | Blok membesar | `Distance` (kekuatannya, 20 jika nol), `Softness` |
| `TransitionRipple` | Riak merambat ke luar | `Distance` (kekuatannya, 20 jika nol), `Softness` |
| `TransitionNone` | Seketika | |
| `TransitionCustom` | Shader Anda | Lihat di bawah |

@image{src="/assets/guides/motion/effects.gif" alt="Efek dissolve, pixelate, dan ripple" expand}

Nilai nol menggunakan nilai bawaan yang wajar. `Timing` dapat berupa tween atau `Spring`, dan interupsi akan membalikkan transisi dari progres saat itu.

`UI.ConfigureComponentTransition` mengubah efek pada komponen yang aktif. `UI.SetComponentVisible` adalah metode yang dipanggil oleh `BindVisible`, `UI.ReplayComponentTransition` memutar ulang efek masuk, dan `UI.ClearComponentTransition` menghapusnya.

## Menulis shader Anda sendiri

Efek khusus adalah fungsi dalam Kage, bahasa shading Ebitengine, yang dikompilasi menjadi Metal, HLSL, atau GLSL sesuai platform. Fungsi ini dijalankan pada GPU untuk setiap piksel:

<!-- compile: shader -->
```go
const wave = `func Transition(uv vec2, progress float, params vec4, color vec4) vec4 {
	edge := uv.x + sin(uv.y*12.0)*params.x
	return color * (1.0 - smoothstep(progress-0.08, progress+0.08, edge))
}`

func shader() fluidui.Element {
	shown := fluidui.NewProperty(true)
	return fluidui.FlexColumn(
		tile("waved", "Wave").WithComponentTransition(fluidui.ComponentTransitionSpec{
			Effect: fluidui.TransitionCustom,
			Timing: fluidui.Transition{Duration: .7, Easing: fluidui.EaseInOut},
			Shader: &fluidui.TransitionShader{Name: "Wave", Source: wave, Parameters: [4]float32{.06}},
		}).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/shader.gif" alt="Shader khusus memberikan efek wipe pada sebuah ubin" expand}

`uv` bergerak dari 0 ke 1 melintasi komponen, sedangkan `progress` bergerak dari 0 saat tersembunyi ke 1 saat ditampilkan. `color` adalah warna komponen yang telah dipraperkalikan pada titik tersebut, dan nilai yang Anda kembalikan juga harus dipraperkalikan. `params` menyimpan empat `Parameters`, yang dapat berubah tanpa mengompilasi apa pun.

Shader dikompilasi saat pertama kali digunakan, yang dapat memerlukan waktu sesaat, sehingga pemutaran pertama shader yang panjang dapat melewatkan beberapa frame. Setelah jendela mulai menggambar, `ConfigureComponentTransition` langsung mengompilasinya dan mengembalikan galat kompilasi tanpa mengubah efek yang sedang aktif, jadi panggil fungsi tersebut dari sebuah tombol jika Anda lebih suka mengetahui galat lebih awal. Shader yang ditetapkan saat jendela masih dibuka akan diperiksa pada frame pertamanya, dan widget yang shader-nya gagal akan kembali menggunakan efek fade. Ukuran sumber dibatasi hingga 64 KiB, dan maksimal 32 shader terkompilasi disimpan pada satu waktu.

Shader hanya memindahkan piksel dan tidak melakukan hal lain. Klik diterima di lokasi yang ditentukan oleh tata letak. `wails3 shot` menggambar dengan gerakan yang dikurangi, sehingga komponen ditampilkan pada akhir transisinya.

Shader hanya tersedia dari Go. File tampilan dapat menyebutkan efek bawaan, tetapi tidak menyediakan bentuk untuk shader. Lihat [Gerakan dalam tampilan](/experimental/fluidui/motion/views/).

Berikutnya: [Morfing antarstatus](/experimental/fluidui/motion/morphing/).
