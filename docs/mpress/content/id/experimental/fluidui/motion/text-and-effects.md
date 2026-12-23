---
title: "Gerakan teks, partikel, dan kaca"
description: "Gerakan teks per huruf, wipe, filter, bidang partikel GPU, dan kaca cair di FluidUI"
slug: "experimental/fluidui/motion/text-and-effects"
sourcePath: "experimental/fluidui/motion/text-and-effects.md"
---

Efek ini dijalankan di GPU. `wails3 shot` menggambar dengan gerakan yang dikurangi, sehingga teks animasi ditampilkan sebagai teks biasa, sedangkan kaca tetap digambar. Kaca menjadi permukaan buram saat `GlassOptions.ReducedTransparency` ditetapkan, atau ketika perender tidak dapat menggambar latar belakang.

## Teks

`TextMotion` menggerakkan huruf-huruf pada teks milik widget satu per satu, atau menggerakkan kata maupun barisnya. GPU menggerakkan glif yang di-cache, sehingga teks tetap tajam, emoji gabungan dan tanda kombinasi tetap menyatu, serta biayanya tidak lebih besar daripada teks biasa:

<!-- compile: text -->
```go
func text() fluidui.Element {
	return fluidui.Text("Motion, natively.").FontSize(40).Weight(700).WithMotion(&fluidui.MotionSpec{
		Animate: animations.NewProps(),
		Text: &fluidui.TextMotion{
			Split:      animations.SplitGraphemes,
			From:       animations.NewProps().WithOpacity(0).WithY(30).WithRotate(-8),
			To:         animations.NewProps(),
			Transition: animations.TweenTransition(.5, animations.EaseOut),
			Stagger:    .04,
		},
	})
}
```

@image{src="/assets/guides/motion/text.gif" alt="Teks muncul satu huruf demi satu huruf" expand}

`animations.SplitWords` dan `animations.SplitLines` menggerakkan bagian yang lebih besar, `Reverse` memulai dari akhir, dan `UI.ReplayMotion` memutarnya kembali.

## Wipe dan filter

`MotionSpec` dapat menampilkan elemen melalui efek wipe serta menganimasikan keburaman, kecerahan, saturasi, kontras, skala abu-abu, dan sepia. Efek ini diterapkan pada widget beserta semua turunannya:

<!-- compile: wipe -->
```go
func wipe() fluidui.Element {
	reveal := func(progress float64) animations.Props {
		return animations.NewProps().WithWipe(animations.Wipe{Shape: animations.WipeCircle, OriginX: .5, OriginY: .5, Progress: progress})
	}
	return fluidui.FlexRow(
		tile("wiped", "Wipe").WithMotion(&fluidui.MotionSpec{
			Initial: reveal(0), Animate: reveal(1),
			Transition: animations.TweenTransition(.7, animations.EaseInOut),
		}),
		tile("filtered", "Filter").WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithBlur(10).WithSaturation(0),
			Animate:    animations.NewProps().WithBlur(0).WithSaturation(1),
			Transition: animations.TweenTransition(.9, animations.EaseOut),
		}),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/wipe.gif" alt="Wipe berbentuk lingkaran dan filter yang dianimasikan" expand}

`WipeRect` menggerakkan tepi lurus sepanjang `Angle`, `WipeCircle` membesar dari titik asal, dan `WipeClock` menyapu secara melingkar.

## Partikel

`Renderer.MotionField` menggambar bidang partikel: `helix`, `orbit`, `wave`, atau `wails`, yaitu logo sebagai bendera yang berkibar tertiup angin. Gambar bidang tersebut dalam elemen khusus, lalu gunakan `OnFrame` untuk menjalankan pewaktu, yang berhenti saat pengurangan gerakan diaktifkan dan ketika elemen disembunyikan:

<!-- compile: particles -->
```go
func particles() fluidui.Element {
	var now float64
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.MotionField(b, fluidui.MotionField{Shape: "helix", Count: 1800, Time: now, Trails: true, Grid: true})
	}).WithHeight(fluidui.Px(320)).OnFrame(func(seconds float64) bool {
		now = seconds
		return true
	})
}
```

@image{src="/assets/guides/motion/particles.gif" alt="Heliks partikel yang berputar dengan jejak" expand}

`Time` berulang setiap 20 detik. `Spread` dan `Twist` membentuk bidang, `Rotation` dan `Tilt` menggerakkan kamera, sedangkan `Count` dapat diatur hingga 4,096, atau 16,384 untuk `wails`.

## Kaca cair

`WithGlass` mengubah container apa pun menjadi panel yang membiaskan apa yang digambar di belakangnya. Elemen turunannya tetap tajam di atasnya:

<!-- compile: glass -->
```go
func glass() fluidui.Element {
	var now float64
	return fluidui.FlexRow(
		fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.MotionField(b, fluidui.MotionField{Shape: "wave", Count: 1200, Time: now, Grid: true})
		}).WithFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Top: fluidui.Px(0), Right: fluidui.Px(0), Bottom: fluidui.Px(0)}).
			OnFrame(func(seconds float64) bool {
				now = seconds
				return true
			}),
		fluidui.FlexColumn(fluidui.Text("Liquid glass").FontSize(20).Weight(700)).
			Width(fluidui.Px(260)).Height(fluidui.Px(120)).Padding(18).WithGlass(fluidui.GlassOptions{Radius: 22}),
	).Height(fluidui.Px(320)).Padding(32)
}
```

@image{src="/assets/guides/motion/glass.webp" alt="Panel kaca di atas bidang yang bergerak" expand}

`fluidui.GlassClear` adalah varian yang lebih jernih, sedangkan `Thickness`, `BevelRadius`, `Saturation`, dan `Tint` mengubah materialnya. `ReducedTransparency` menggambar permukaan buram; renderer tanpa dukungan backdrop juga melakukan hal yang sama.

Berikutnya: [Gerakan dalam tampilan](/experimental/fluidui/motion/views/).
