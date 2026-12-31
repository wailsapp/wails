---
title: "Morfing antarstatus"
description: "Ubah ukuran, warna, dan bentuk komponen FluidUI, pindahkan kontrol antarinduk, dan ubah kontrol menjadi kontrol lain"
slug: "experimental/fluidui/motion/morphing"
sourcePath: "experimental/fluidui/motion/morphing.md"
---

Morf mengubah komponen itu sendiri. Tata letak, radius, warna, batas, bayangan, dan opasitas semuanya berubah bersamaan, elemen di sekitarnya ikut menyesuaikan, dan komponen tetap aktif sepanjang proses: kolom tetap mempertahankan teks dan karetnya, sedangkan tombol tetap berfungsi saat bergerak. Jika proses terinterupsi, proses berikutnya dimulai dari tampilan yang sedang terlihat di layar.

## Status morf

Beri nama pada setiap tampilan komponen, lalu ikat status yang ditampilkannya. Status menentukan apa yang berbeda dari komponen yang Anda buat, sehingga `nil` adalah tampilan tersebut:

<!-- compile: states -->
```go
func states() fluidui.Element {
	look := fluidui.NewProperty("small")
	return fluidui.FlexColumn(
		tile("morphing", "Morph me").WithMorphStates(fluidui.MorphStates{
			Initial: "small",
			Timing:  fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut},
			States: map[string]func(*fluidui.ComponentMorph){
				"small": nil,
				"large": func(m *fluidui.ComponentMorph) {
					part := m.Part("morphing")
					part.Flex.Width, part.Flex.Height = fluidui.Px(400), fluidui.Px(150)
					part.Surface.Radius = 48
					part.Surface.Shadows = fluidui.Elevation(3)
				},
			},
		}).BindMorphState(look),
		fluidui.Button("Large").ID("grow").OnClick(func() { look.Set("large") }),
		fluidui.Button("Small").ID("shrink").OnClick(func() { look.Set("small") }),
	).ID("states-page").Gap(12)
}
```

@image{src="/assets/guides/motion/morph.gif" alt="Ubin yang bermorf menjadi lebih besar dengan radius dan warna berbeda" expand}

`Part` mengembalikan entri widget dalam tangkapan, baik untuk akar maupun elemen apa pun di dalamnya. `Flex` bernilai nil pada widget tanpa gaya flex, sedangkan `Surface` bernilai nil pada widget tanpa permukaan. Jadi, berikan `WithSurface` kepada widget jika suatu status mengubah warnanya. `UI.MorphToState` melakukan hal yang sama dari kode, sedangkan `OnChange` menerima setiap perubahan.

## Morf satu kali

Untuk perubahan yang Anda tentukan saat itu juga, tangkap komponennya, edit salinannya, lalu morfkan komponen ke salinan tersebut. Tangkapan menyimpan salinan, sehingga tidak ada yang bergerak sampai Anda memintanya:

<!-- compile: once -->
```go
func once() fluidui.Element {
	return fluidui.FlexColumn(
		tile("resize", "Wider"),
		fluidui.Button("Widen").ID("wider").OnClick(func() {
			target, err := screen.CaptureComponentMorph("resize")
			if err != nil {
				return
			}
			target.Part("resize").Flex.Width = fluidui.Px(360)
			screen.MorphComponent("resize", target, fluidui.Transition{Duration: .4, Easing: fluidui.EaseInOut})
		}),
	).ID("once-page").Gap(12)
}
```

`UI.ValidateComponentMorph` memeriksa tangkapan tersimpan tanpa mengubah apa pun, misalnya tangkapan yang Anda muat dari file.

## Elemen bersama

Atur `Parent` milik suatu bagian untuk memindahkan kontrol ke kontainer lain. Kontrol tersebut tetap merupakan kontrol yang sama, lengkap dengan nilai, fokus, callback, dan riwayatnya, serta melayang di atas panel lain selama berpindah. Tidak ada yang disalin, sehingga Anda dapat mengetik di kolom saat kolom tersebut bergerak. Akar yang Anda tangkap harus memuat kedua kontainer:

<!-- compile: shared -->
```go
func shared() fluidui.Element {
	panel := func(id string, children ...fluidui.Element) fluidui.Element {
		return fluidui.FlexColumn(children...).ID(id).Width(fluidui.Px(240)).Height(fluidui.Px(120)).Padding(12).Gap(8)
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			panel("left", fluidui.Input().ID("traveller").Placeholder("Type, then move me")),
			panel("right", fluidui.Text("Inspector").ID("right-title").Muted()),
		).ID("shared-root").Gap(12),
		fluidui.Button("Move across").ID("move").OnClick(func() {
			target, err := screen.CaptureComponentMorph("shared-root")
			if err != nil {
				return
			}
			target.Part("traveller").Parent = "right"
			screen.MorphComponent("shared-root", target, fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut})
		}),
	).ID("shared-page").Gap(12)
}
```

@image{src="/assets/guides/motion/shared.gif" alt="Kolom yang melayang dari satu panel ke panel lain" expand}

## Morf struktural

`MorphStructure` mengubah kontrol yang tersedia. Berikan pohon yang akan menjadi hasil akhirnya, lalu tentukan kontrol mana yang berubah menjadi kontrol mana. `Transfer` menentukan apa yang terjadi pada nilainya, karena hanya Anda yang mengetahui apakah nilai dua slider harus dirata-ratakan atau dijumlahkan:

<!-- compile: structural -->
```go
func structural() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.FlexColumn(
			fluidui.Slider().ID("channel-left").Position(20).Fluid(),
			fluidui.Slider().ID("channel-right").Position(80).Fluid(),
		).ID("channels").Gap(12).Width(fluidui.Px(360)),
		fluidui.Button("Combine").ID("combine").OnClick(func() {
			link := fluidui.MorphLink{
				From: []string{"channel-left", "channel-right"}, To: []string{"master"},
				Transfer: func(from, to []fluidui.MorphValue) error {
					to[0].Value = (from[0].Value + from[1].Value) / 2
					return nil
				},
			}
			screen.MorphStructure("channels", fluidui.StructuralMorph{
				Tree:  fluidui.FlexColumn(fluidui.Slider().ID("master").Fluid()).ID("channels").Width(fluidui.Px(360)),
				Links: []fluidui.MorphLink{link},
			}, fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut})
		}),
	).ID("structural-page").Gap(12)
}
```

@image{src="/assets/guides/motion/structural.gif" alt="Dua slider yang digabungkan menjadi satu" expand}

Seluruh perubahan diperiksa sebelum apa pun bergerak, dan kegagalan akan mempertahankan kondisi aslinya. `Retain` menjaga komponen tetap aktif selama perubahan. Letakkan placeholder dengan ID komponen tersebut di pohon baru. `UI.RegisterStructuralStates` dan `UI.MorphStructuralState` juga memberi nama untuk elemen-elemen ini, sebagaimana `MorphStates` melakukannya untuk tampilan.

## Mana yang sebaiknya saya gunakan?

| Yang Anda ubah | Gunakan |
| --- | --- |
| Tampilan komponen, di antara tampilan yang telah Anda tentukan | `WithMorphStates` |
| Tampilannya, yang ditentukan saat itu juga | `CaptureComponentMorph` dan `MorphComponent` |
| Lokasi kontrol | `Part(id).Parent` |
| Kontrol yang tersedia | `MorphStructure` |

Jika gerakan dikurangi, setiap perubahan ini langsung menuju kondisi akhirnya.

Berikutnya: [Berpindah antarlayar](/experimental/fluidui/motion/scenes/).
