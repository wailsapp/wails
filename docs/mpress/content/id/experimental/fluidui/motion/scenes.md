---
title: "Berpindah antarlayar"
description: "Transisi adegan di FluidUI: saat halaman berganti, komponen pada satu halaman melayang menuju padanannya di halaman berikutnya, disarankan secara otomatis dan disesuaikan di Constructor"
slug: "experimental/fluidui/motion/scenes"
sourcePath: "experimental/fluidui/motion/scenes.md"
---

Saat seseorang memilih item lain di bilah sisi, layar berubah. Transisi adegan menjadikan perubahan itu satu gerakan: kartu di halaman beranda membesar menjadi header halaman yang dibukanya, judul berubah di tempat menjadi judul baru, dan apa pun yang hanya ada di salah satu halaman memudar atau bergeser keluar. Tidak ada yang berubah dalam aplikasi Anda selain halaman yang ditampilkan.

@image{src="/assets/guides/motion/scene.gif" alt="Aplikasi dengan bilah sisi: memilih Projects memperbesar kartu proyek Recent menjadi header halaman Projects sambil mengubah judul, dan memilih Home mengecilkannya kembali" expand}

## Menambahkan transisi

Berikan adegan pada `fluidui.Pages`. Komponen yang merepresentasikan hal yang sama pada dua halaman akan melayang dari satu halaman ke halaman lainnya:

<!-- compile: scenes -->
```go
func scenes() fluidui.Element {
	nav := fluidui.NewNav("home")
	stat := func(id, caption, value string) fluidui.Element {
		return fluidui.Card(fluidui.Text(caption).ID(id+"-caption").Muted(), fluidui.Text(value).ID(id+"-value").FontSize(26).Weight(700)).ID(id).Grow(1)
	}
	home := fluidui.FlexColumn(
		fluidui.Text("Good morning").ID("home-title").FontSize(28).Weight(700),
		fluidui.FlexRow(stat("visits", "Visits", "1,204"), stat("signups", "Sign-ups", "87")).ID("home-stats").Gap(12),
		fluidui.Card(fluidui.Text("FluidUI redesign").ID("recent-name").Weight(600)).ID("recent").Width(fluidui.Px(280)).SceneKey("project"),
	).ID("home-body").Gap(16)
	projects := fluidui.FlexColumn(
		fluidui.Text("Projects").ID("projects-title").FontSize(28).Weight(700),
		fluidui.Card(fluidui.Text("FluidUI redesign").ID("open-name").FontSize(24).Weight(700)).ID("open").SceneKey("project"),
	).ID("projects-body").Gap(16)
	return fluidui.FlexRow(
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Items:  []fluidui.SidebarItem{{Value: "home", Text: "Home"}, {Value: "projects", Text: "Projects"}},
			Active: "home",
		}).ID("sidebar").BindValue(nav),
		fluidui.Pages(nav).ID("pages").
			Scene(fluidui.SceneTransition{Effect: fluidui.TransitionSlide, Angle: 90, Timing: fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut}}).
			Page("home", home).
			Page("projects", projects),
	).ID("scene-app").Fill()
}
```

Di sini, kedua kartu berpasangan karena memiliki `SceneKey` yang sama, sedangkan judul berpasangan berdasarkan ID-nya. Setelah nama halaman dihapus dari `home-title` dan `projects-title`, keduanya menjadi `-title`. Statistik hanya ada di halaman beranda, sehingga ikut keluar bersama halaman tersebut dengan bergeser sesuai `Effect`.

## Cara pasangan ditemukan

Pasangan terdiri atas dua komponen, bukan dua potongan teks yang kebetulan berisi tulisan yang sama:

1. `SceneKey` yang sama pada setiap halaman.
2. Jika tidak, komponen berjenis sama dengan ID yang cocok setelah nama setiap halaman dihapus sebagai satu kata: pada halaman `home`, `home-title` cocok dengan `projects-title` pada `projects`, sedangkan `card` tidak cocok dengan apa pun.

Komponen di dalam komponen yang melayang akan ikut bergerak dan tidak menjadi pasangan tersendiri. Komponen yang memuat seluruh isi halamannya, seperti kolom yang membungkus semuanya, dianggap sebagai halaman sehingga komponen di dalamnyalah yang berpasangan. `UI.SuggestSceneLinks` mencantumkan hasil yang ditemukan, sedangkan `UI.SceneLinks` mencantumkannya setelah perubahan Anda diterapkan.

Views dan Constructor memberi nama node `card_1` dan `heading_2`, yang tidak menunjukkan halaman tempat node tersebut berada, sehingga view menyarankan pasangannya sendiri. Lihat [Di Views dan Constructor](#di-views-dan-constructor).

## Cara pasangan bergerak

Kedua bagian pasangan digambar di atas halaman dalam bingkai yang bergerak dari posisi bagian pertama ke posisi bagian lainnya. Masing-masing menggambar dirinya sendiri saat bingkai bergerak: tampilan lama komponen memudar hingga hilang pada pertengahan, lalu tampilan barunya muncul tepat setelahnya, sedangkan judul bertransisi menjadi judul baru sepanjang adegan. Halaman yang ditinggalkan tetap di tempatnya, berada di luar tata letak dan tidak menerima input, hingga adegan berakhir; halaman yang masuk langsung aktif dan menerima klik selagi tiba.

`Fit` menentukan cara setiap bagian mengisi bingkai yang bergerak:

| Penyesuaian | Fungsinya |
| --- | --- |
| `SceneFitAuto` | Teks mempertahankan ukurannya dan bergerak; bentuk yang hampir tidak berubah akan direntangkan; hal lain diskalakan mengikuti lebar bingkai |
| `SceneFitStretch` | Mengisi bingkai secara tepat |
| `SceneFitWidth` | Diskalakan mengikuti lebar bingkai dengan bentuk tetap dipertahankan |
| `SceneFitPosition` | Mempertahankan ukurannya dan hanya bergerak |

`Fade` menentukan cara kedua bagian bertukar tempat. Dengan `SceneFadeThrough`, bagian lama telah hilang pada pertengahan dan bagian baru muncul tepat setelahnya, sehingga konten lama kartu tidak pernah tampil di atas konten barunya. `SceneFadeAcross` menyilangkan keduanya secara merata sepanjang adegan, sehingga satu bagian berubah menjadi bagian lainnya selama bergerak. `SceneFadeAuto`, yang merupakan nilai default, memudarkan komponen melalui peralihan dan menyilangkan pasangan teks.

## Menyesuaikan transisi

Setiap saran dapat diubah. `Links` menonaktifkan atau menambahkan pasangan, atau memberinya penyesuaian, efek pudar, penundaan, maupun pengaturan waktu tersendiri. `Parts` memberi komponen animasi masuk tersendiri beserta penundaannya, sehingga beberapa komponen dapat masuk secara berurutan:

<!-- compile: tuned -->
```go
func tuned() fluidui.Element {
	nav := fluidui.NewNav("list")
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Button("List").ID("show-list").OnClick(func() { nav.Set("list") }),
			fluidui.Button("Detail").ID("show-detail").OnClick(func() { nav.Set("detail") }),
		).ID("tuned-switch").Gap(8),
		fluidui.Pages(nav).ID("tuned").
			Scene(fluidui.SceneTransition{
				Effect: fluidui.TransitionFade,
				Links: []fluidui.SceneLink{
					{From: "list-title", To: "detail-title", Off: true},
					{From: "row-photo", To: "hero", Fit: fluidui.SceneFitStretch, Fade: fluidui.SceneFadeThrough},
				},
				Parts: []fluidui.ScenePart{
					{ID: "detail-text", Effect: fluidui.TransitionSlide, Delay: .1},
					{ID: "detail-actions", Effect: fluidui.TransitionSlide, Delay: .2},
				},
			}).
			Page("list", fluidui.FlexColumn(
				fluidui.Text("Photos").ID("list-title").FontSize(24),
				fluidui.Card(fluidui.Text("Harbour at dawn").ID("row-caption")).ID("row-photo").Size(160, 90),
			).ID("list-body").Gap(12)).
			Page("detail", fluidui.FlexColumn(
				fluidui.Text("Harbour at dawn").ID("detail-title").FontSize(24),
				fluidui.Card(fluidui.Text("Harbour at dawn").ID("hero-caption")).ID("hero").Height(fluidui.Px(240)),
				fluidui.Text("Taken on the first morning.").ID("detail-text"),
				fluidui.Button("Share").ID("detail-actions"),
			).ID("detail-body").Gap(12)),
	).ID("tuned-app").Gap(12)
}
```

Tautan dapat menyebutkan pasangannya dalam urutan mana pun dan berlaku untuk kedua arah. Bagian pada halaman yang ditinggalkan memutar animasi masuknya secara terbalik. `SceneBetween(a, b, scene)` memberi dua halaman tertentu adegan tersendiri sebagai pengganti adegan milik `Scene`.

`Angle` adalah arah asal masuknya halaman baru; 0 berarti dari kanan dan 90 berarti dari bawah. Kembali ke halaman sebelumnya membalik arah tersebut, sehingga item yang lebih bawah pada bilah sisi masuk dari bawah dan item yang lebih atas masuk dari atas.

## Saat adegan diputar

Pilih halaman lain sebelum adegan berakhir, dan adegan berikutnya dimulai dari tampilan yang sedang ada di layar. Jika langsung kembali, gerakannya akan dibalik dan tidak ada yang meloncat. Saat pengurangan gerakan diaktifkan, halaman langsung berganti. Ketika adegan berakhir, tidak ada proses yang tetap berjalan dan jendela memasuki mode tidur.

`UI.ShowScene` melakukan hal yang sama seperti `Pages` untuk setiap kontainer yang anak-anaknya merupakan halaman, sedangkan `UI.SeekScene` menahan adegan pada suatu momen, seperti yang dilakukan bilah geser Constructor.

## Di Views dan Constructor

View memiliki hal yang sama dalam bentuk node `pages`, dengan binding `value` yang menyebut halaman berdasarkan ID atau namanya, serta `motion.scene` yang berisi adegan ini. Pasangan disarankan berdasarkan file: pertama `sceneKey` yang sama, kemudian komponen proyek yang sama, lalu komponen katalog yang sama pada posisi yang sama di antara komponen sejenisnya pada setiap halaman, seperti heading pertama atau kartu kedua di setiap halaman. File hanya menyimpan hal-hal yang mengubah saran tersebut. Lihat [Gerakan di Views](/experimental/fluidui/motion/views/#pages-and-scenes).

Di Constructor, pilih node halaman lalu buka **Motion**. Bagian **Scene** menampilkan pasangan yang disarankan di antara dua halaman, sedangkan **Play** dan **Back** menjalankan adegan di kanvas. Bilah geser menahan adegan pada suatu momen. Setiap pasangan memiliki tombol aktif/nonaktif, penyesuaian, efek pudar, dan penundaan; pasangan dapat ditambahkan dari satu komponen pada setiap halaman; dan komponen mana pun dapat diberi animasi masuk tersendiri. Pilih komponen pada halaman; tab Motion-nya akan menunjukkan komponen tujuan terbangnya dan menerima kunci adegan.

Berikutnya: [Gerakan teks, partikel, dan kaca](/experimental/fluidui/motion/text-and-effects/).
