---
title: "Preset, animasi masuk, dan animasi keluar"
description: "Animasi bernama, animasi masuk, animasi keluar, pengarahan penunjuk, dan penekanan di FluidUI"
slug: "experimental/fluidui/motion/enter-and-exit"
sourcePath: "experimental/fluidui/motion/enter-and-exit.md"
---

Semua ini menggunakan `MotionSpec`, yang menentukan cara satu elemen bergerak. Ini mengubah apa yang digambar; tata letak, pengujian hit, dan aksesibilitas tetap berada di posisi widget yang ditentukan oleh tata letak. Setiap contoh di sini adalah fungsi yang mengembalikan elemen, yang dapat Anda tempatkan dalam `content` dari [penyiapan](/experimental/fluidui/motion/#the-windows-ui).

## Preset

Tersedia 97 animasi bernama, yaitu seluruh set 4.1.1 Animate.css. Berikan salah satunya kepada elemen untuk diputar saat elemen masuk:

<!-- compile: preset -->
```go
func preset() fluidui.Element {
	return tile("welcome", "Welcome").WithAnimationPreset("fadeInUp")
}
```

Untuk mengubah pengaturan waktunya, teruskan opsi:

<!-- compile: presettiming -->
```go
func presettiming() fluidui.Element {
	return tile("slow", "Slow").WithAnimationPreset("bounceIn", fluidui.AnimationPresetOptions{Duration: 1.5, Delay: .2})
}
```

Untuk memutarnya pada sesuatu yang sudah tampil di layar, gunakan `UI.Animate`:

<!-- compile: animate -->
```go
func animate() fluidui.Element {
	return fluidui.FlexColumn(
		tile("target", "Press the button"),
		fluidui.Button("Shake").OnClick(func() {
			if spec, ok := fluidui.AnimationPreset("rubberBand"); ok {
				screen.Animate("target", spec)
			}
		}),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/preset.gif" alt="Preset yang diputar pada widget di layar" expand}

`fluidui.AnimationPresetNames()` mencantumkan semuanya untuk digunakan dalam pemilih, dan nama yang bukan preset akan menghasilkan galat dari `AddTree`. Preset yang memudarkan sesuatu hingga hilang akan membiarkannya tetap tidak terlihat, sebagaimana mestinya.

## Masuk

Untuk membuat animasi masuk sendiri, tentukan keadaan awal elemen. Elemen akan dianimasikan menuju posisi yang ditetapkan oleh tata letak, sedangkan properti yang tidak Anda sertakan akan tetap dalam keadaan diam:

<!-- compile: enter -->
```go
func enter() fluidui.Element {
	return tile("card", "Hello").WithMotion(&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.TweenTransition(.35, animations.EaseOut),
	})
}
```

`animations.SpringTransition(animations.SpringGentle())` menggunakan pegas sebagai pengganti tween. `UI.ReplayMotion` memutar ulang animasi masuk.

Daftar masuk satu baris demi satu dengan memberikan penundaan yang sedikit lebih lama pada setiap baris:

<!-- compile: stagger -->
```go
func stagger() fluidui.Element {
	rows := fluidui.FlexColumn().Gap(8)
	for i, name := range []string{"One", "Two", "Three"} {
		rows = rows.WithChildren(fluidui.Text(name).ID("row-"+name).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithX(-16),
			Animate:    animations.NewProps().WithOpacity(1),
			Transition: animations.TweenTransition(.3, animations.EaseOut),
			Delay:      float64(i) * .06,
		}))
	}
	return rows
}
```

## Keluar

Elemen hanya dapat pergi melalui animasi keluarnya jika ada sesuatu yang menunggu animasi tersebut selesai. Ada dua cara untuk melakukannya.

`UI.RemoveAnimated` memutar animasi keluar, lalu menghapus elemen. Elemen langsung berhenti menerima input. Dengan `WithLayoutGroup` pada induknya, elemen yang tersisa bergeser untuk menutup ruang kosong:

<!-- compile: remove -->
```go
func remove() fluidui.Element {
	chip := func(id string) fluidui.Element {
		return tile(id, id).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithY(24),
			Animate:    animations.NewProps().WithOpacity(1),
			Exit:       animations.NewProps().WithOpacity(0).WithScale(.6),
			Transition: animations.TweenTransition(.35, animations.EaseOut),
		})
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(chip("a"), chip("b")).ID("chips").Gap(8).
			WithLayoutGroup(fluidui.Transition{Duration: .25, Easing: fluidui.EaseInOut}),
		fluidui.Button("Remove").OnClick(func() { screen.RemoveAnimated("b") }),
		fluidui.Button("Add").OnClick(func() { screen.AddChildTree("chips", chip("c")) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/exit.gif" alt="Sebuah chip keluar dan chip lainnya merapat" expand}

`BindVisible` melakukan hal yang sama berdasarkan properti dan mempertahankan elemen agar dapat kembali melalui animasi masuknya. Jika Anda berubah pikiran saat animasi sedang berjalan, arahnya dibalik dari posisi saat itu. Biasanya inilah perilaku yang Anda inginkan karena suatu tindakan dapat menetapkan properti dari mana saja:

<!-- compile: visible -->
```go
func visible() fluidui.Element {
	shown := fluidui.NewProperty(true)
	spec := (&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithX(-60),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.SpringTransition(animations.SpringGentle()),
	}).ExitPreset("fadeOutDown", fluidui.AnimationPresetOptions{Duration: .4})
	return fluidui.FlexColumn(
		tile("panel", "Now you see me").WithMotion(spec).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/visible.gif" alt="Sebuah ubin keluar menggunakan preset dan kembali menggunakan pegas" expand}

`Exit` adalah sekumpulan properti yang menjadi tujuan animasi, sedangkan `ExitPreset` menentukan nama preset untuk animasi keluar. Animasi keluar menggunakan `Transition` tanpa penundaan atau pengulangannya, kecuali jika Anda menetapkan `ExitTransition`. Elemen tanpa gerakan langsung disembunyikan.

Setelah hilang, elemen tidak lagi memakan ruang sehingga tata letak berubah ketika animasi keluar berakhir. Jika lompatan itu akan terlihat, pasang `WithLayoutGroup` pada induknya atau gunakan [transisi komponen](/experimental/fluidui/motion/transitions/), yang mempertahankan tempatnya.

## Arahkan penunjuk dan tekan

Saat berlaku, `WhileHover`, `WhileTap`, `WhileFocus`, dan `WhileDrag` ditumpangkan di atas `Animate`, dan interupsi dimulai dari keadaan yang sedang tampil di layar. Semuanya berfungsi pada elemen apa pun, termasuk kontainer biasa. Mengarahkan penunjuk ke kontrol di dalam kartu juga dianggap sebagai mengarahkan penunjuk ke kartu:

<!-- compile: hover -->
```go
func hover() fluidui.Element {
	return tile("press", "Hover or press").WithMotion(&fluidui.MotionSpec{
		Animate:    animations.NewProps().WithScale(1),
		WhileHover: animations.NewProps().WithScale(1.08),
		WhileTap:   animations.NewProps().WithScale(.94),
		Transition: animations.TweenTransition(.14, animations.EaseOut),
	})
}
```

`WhileInView` berlaku saat widget digulir hingga terlihat, sedangkan `InViewThreshold` menentukan seberapa banyak bagian widget yang harus terlihat agar dianggap memenuhi kondisi tersebut.

## Varian bernama

Varian adalah sekumpulan properti bernama. Ikat salah satunya ke properti, lalu elemen akan dianimasikan menuju varian tersebut dari posisi mana pun saat itu:

<!-- compile: variants -->
```go
func variants() fluidui.Element {
	mood := fluidui.NewProperty("")
	return fluidui.FlexColumn(
		tile("mood", "Mood").WithMotion(&fluidui.MotionSpec{
			Animate: animations.NewProps(),
			Variants: animations.Variants{
				"lifted": animations.NewProps().WithY(-8).WithScale(1.04),
				"faded":  animations.NewProps().WithOpacity(.4),
			},
			Transition: animations.TweenTransition(.25, animations.EaseOut),
		}).BindMotionVariant(mood),
		fluidui.Button("Lift").OnClick(func() { mood.Set("lifted") }),
		fluidui.Button("Fade").OnClick(func() { mood.Set("faded") }),
		fluidui.Button("Reset").OnClick(func() { mood.Set("") }),
	).Gap(8)
}
```

`UI.StaggerMotionVariants` mengubah beberapa varian sekaligus, satu demi satu.

## Menyeret

`Drag` mengikuti penunjuk, sedangkan `SnapBack` mengembalikannya ketika dilepas. Offset tetap berada dalam batas `Constraints`, dan `Elastic` memungkinkannya meregang melewati batas tersebut:

<!-- compile: drag -->
```go
func drag() fluidui.Element {
	return tile("handle", "Drag me").WithMotion(&fluidui.MotionSpec{
		Animate:   animations.NewProps(),
		WhileDrag: animations.NewProps().WithScale(1.04),
		Drag: &fluidui.DragMotion{
			SnapBack: true, Elastic: .3,
			Constraints: &fluidui.DragConstraints{Left: -80, Right: 80, Top: -30, Bottom: 30},
			Transition:  animations.SpringTransition(animations.SpringGentle()),
		},
	})
}
```

## Linimasa

Untuk mengatur sendiri koreografi beberapa hal, `animations.Timeline` menempatkan tween pada waktu dan label tertentu, dengan operasi putar, jeda, lompat ke posisi, dan balik arah. Ini bekerja pada nilai dan memanggil fungsi callback Anda, sehingga dapat mengendalikan apa pun. Majukan linimasanya dari `OnFrame`:

<!-- compile: timeline -->
```go
func timeline() fluidui.Element {
	var x float64
	line := animations.NewTimeline()
	line.FromTo(0, func(p animations.Props) { x = p.Resolved().X },
		animations.NewProps().WithX(0), animations.NewProps().WithX(200),
		animations.TweenVars{Duration: 1.5, Ease: animations.CubicOut})
	line.Play()
	last := 0.0
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X + x, Y: b.Y, W: 40, H: 40}, 8, r.Theme.Primary)
	}).WithHeight(fluidui.Px(40)).OnFrame(func(seconds float64) bool {
		step := min(seconds-last, .05) // (it does not run while hidden, so this can be a long time)
		last = seconds
		return line.Advance(step)
	})
}
```

## Kontrol dan tata letak

Kontrol sudah bergerak secara bawaan. `MotionTheme` milik skin, yang diaktifkan oleh jendela, mencakup pengarahan penunjuk dan penekanan, pemilihan pada tab dan sakelar, popup, serta tata letak. `UI.Motion` menggantikannya, dan `fluidui.DefaultMotion()` adalah titik awal. `WithLayoutGroup` menganimasikan perubahan tata letak di seluruh subpohon, sedangkan `WithPresence` mengatur waktu pembukaan dan penutupan satu overlay.

Skin mengubah tampilan dan kecepatan semua ini, bukan cara Anda menggunakannya.

Berikutnya: [Transisi dan shader](/experimental/fluidui/motion/transitions/).
