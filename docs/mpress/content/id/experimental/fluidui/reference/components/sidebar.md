---
title: "Bilah Samping"
description: "Bilah samping adalah navigasi utama aplikasi: daftar tujuan dengan header dan footer opsional. Bilah ini dapat diciutkan menjadi ikon, dan pada jendela yang sempit akan berpindah ke panel lembar."
slug: "experimental/fluidui/reference/components/sidebar"
sourcePath: "experimental/fluidui/reference/components/sidebar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sidebar-dark.webp?theme=dark" alt="Bilah samping tinggi berjudul Acme yang mencantumkan Kotak Masuk, Proyek, Kalender, dan Pengaturan, dengan Kotak Masuk aktif dan footer bertuliskan Masuk sebagai Alex, di samping baris teks yang meminta pengguna memilih tujuan" width="587" height="475">
<img src="/assets/fluidui/reference/sidebar-light.webp?theme=light" alt="Bilah samping tinggi berjudul Acme yang mencantumkan Kotak Masuk, Proyek, Kalender, dan Pengaturan, dengan Kotak Masuk aktif dan footer bertuliskan Masuk sebagai Alex, di samping baris teks yang meminta pengguna memilih tujuan" width="587" height="475">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun struktur pohon jendela menerima nilai tersebut.

```go
func sidebarExample() fluidui.Element {
	status := fluidui.NewText("Pick a destination", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16},
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Flex: &fluidui.FlexStyle{Height: fluidui.Px(300)},
			Header: []fluidui.Element{fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(12)},
				fluidui.NewTypography("Acme", fluidui.TypographyProps{Style: fluidui.Heading4}))},
			Items: []fluidui.SidebarItem{
				{Value: "inbox", Text: "Inbox"},
				{Value: "projects", Text: "Projects"},
				{Value: "calendar", Text: "Calendar"},
				{Value: "settings", Text: "Settings"},
			},
			Footer: []fluidui.Element{fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(12)},
				fluidui.NewText("Signed in as Alex", fluidui.TextProps{Size: 12}))},
			Active: "inbox",
			// Below this window width the sidebar collapses; the default is 768.
			Breakpoint: 320,
			OnNavigate: func(value string) { status.Widget.Text = "Go to " + value },
		}),
		status)
}
```

## API

### NewSidebar

```go
func NewSidebar(options SidebarOptions) Element
```

NewSidebar adalah navigasi yang dapat diciutkan dan berubah menjadi panel lembar pada jendela sempit. Options.ID digantikan oleh id. Gunakan Into untuk mengakses \*Sidebar miliknya.

### SidebarOptions

```go
type SidebarOptions struct {
	ID, Parent                        string
	Bounds                            Rect
	Flex                              *FlexStyle
	Items                             []SidebarItem
	Header, Footer                    []Element
	Active                            string
	Collapsed                         bool
	Width, CollapsedWidth, Breakpoint float64
	OnChange                          func(SidebarState)
	OnNavigate                        func(string)
}
```

SidebarOptions menyusun satu struktur pohon navigasi dengan slot header/footer opsional. Pada area pandang yang sempit, struktur pohon yang sama dan tetap dipertahankan akan berpindah ke Sheet modal; nilai input dan tujuan yang dipilih tetap dipertahankan setelah perpindahan. Width secara default bernilai 256, CollapsedWidth bernilai 56, dan Breakpoint bernilai 768 piksel logis.

### SidebarItem

```go
type SidebarItem struct {
	Value, Text, Icon string
	Disabled          bool
}
```

SidebarItem adalah tujuan navigasi. Icon adalah label glif singkat opsional yang digunakan saat bilah diciutkan; jika tidak ditentukan, huruf pertama Text akan digunakan.

### SidebarState

```go
type SidebarState struct {
	Active                  string
	Collapsed, Mobile, Open bool
}
```

### UI.AddSidebar

```go
func (ui *UI) AddSidebar(options SidebarOptions) (*Sidebar, error)
```

### Sidebar

```go
type Sidebar struct {
	// contains filtered or unexported fields
}
```

#### Metode

```go
func (s *Sidebar) Open() error
```

Open memperluas rel desktop; pada perangkat seluler, metode ini membuka Sheet modal dan memindahkan fokus ke kontrol yang sudah ada di dalamnya.

```go
func (s *Sidebar) Root() *Widget
```

```go
func (s *Sidebar) SetActive(value string) error
```

SetActive mengubah pilihan tanpa memanggil fungsi callback tindakan navigasi.

```go
func (s *Sidebar) SetCollapsed(collapsed bool) error
```

```go
func (s *Sidebar) State() SidebarState
```

```go
func (s *Sidebar) Toggle() error
```

Toggle menciutkan rel desktop atau membuka/menutup Sheet selulernya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSidebar` dengan salah satu nama di atas.
