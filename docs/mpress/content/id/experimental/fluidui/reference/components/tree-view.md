---
title: "Tampilan pohon"
description: "Tampilan pohon menampilkan hierarki, misalnya folder berisi berkas. Cabang dapat dibuka dan ditutup dengan panah atau papan ketik, dan setiap baris dapat memuat ikon, detail sekunder, serta lencana."
slug: "experimental/fluidui/reference/components/tree-view"
sourcePath: "experimental/fluidui/reference/components/tree-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tree-view-dark.webp?theme=dark" alt="Pohon proyek Go dengan folder cmd dan internal terbuka, ikon berkas, ukuran berkas setelah setiap nama, dan berkas server dipilih" width="808" height="389">
<img src="/assets/fluidui/reference/tree-view-light.webp?theme=light" alt="Pohon proyek Go dengan folder cmd dan internal terbuka, ikon berkas, ukuran berkas setelah setiap nama, dan berkas server dipilih" width="808" height="389">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerimanya.

```go
func treeViewExample() fluidui.Element {
	status := fluidui.NewText("Choose a file", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewTreeView(fluidui.TreeViewOptions{
			Nodes: []fluidui.TreeNode{
				{ID: "cmd", Text: "cmd", Branch: true, Icon: lucide.Folder},
				{ID: "main", Parent: "cmd", Text: "main.go", Icon: lucide.File, Detail: "1.2 kB"},
				{ID: "internal", Text: "internal", Branch: true, Icon: lucide.Folder},
				{ID: "server", Parent: "internal", Text: "server.go", Icon: lucide.File, Detail: "4.8 kB"},
				{ID: "server-test", Parent: "internal", Text: "server_test.go", Icon: lucide.File, Detail: "2.1 kB"},
				{ID: "mod", Text: "go.mod", Icon: lucide.File, Detail: "312 B"},
				{ID: "readme", Text: "README.md", Icon: lucide.File, Detail: "1.8 kB"},
			},
			Expanded: []string{"cmd", "internal"},
			Selected: "server",
			Guides:   true,
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(220)},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}),
		status)
}
```

## API

### NewTreeView

```go
func NewTreeView(options TreeViewOptions) Element
```

NewTreeView adalah pohon yang dapat diperluas. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*TreeView miliknya.

### TreeViewOptions

```go
type TreeViewOptions struct {
	ID, Parent     string
	Bounds         Rect
	Flex           *FlexStyle
	Nodes          []TreeNode
	Selected       string
	Expanded       []string
	RowHeight      float64 // Defaults to 30 logical pixels, following text scale.
	FixedRowHeight bool    // keep an intentional fixed row height
	Indent         float64 // Each level's indent. Defaults to 18.
	TextSize       float64 // Defaults to 14.
	Guides         bool    // Draws lines connecting parents to their children.
	// ManualPress leaves selecting a pressed row to the owner, who has Widget.OnPointer
	// on Root, RowAt and SetMarked for selections of several rows or dragging them. The
	// disclosure arrows and the keyboard work as before.
	ManualPress bool
	RowTooltip  func(id string) string // what hovering a row says
	OnSelect    func(string)
	OnActivate  func(string)
	OnExpand    func(TreeExpansion)
}
```

### TreeNode

```go
type TreeNode struct {
	ID, Parent, Text string
	Branch, Disabled bool
	Icon             lucide.Icon   // shown before the text
	Detail           string        // quieter text after it, cut first when a row is short
	Badges           []lucide.Icon // at the row's end, for what state a node is in
	Muted            bool          // drawn quietly, without being disabled
}
```

TreeNode menggunakan ID stabil dan ID induk, bukan pointer. Simpul-simpul dengan induk yang sama mempertahankan urutan masukan. Branch memungkinkan simpul kosong diperluas sebelum anak-anaknya dimuat. Simpul yang dinonaktifkan tetap terlihat, tetapi tidak dapat dipilih atau diperluas oleh pengguna.

### TreeExpansion

```go
type TreeExpansion struct {
	ID       string
	Expanded bool
}
```

### UI.AddTreeView

```go
func (ui *UI) AddTreeView(options TreeViewOptions) (*TreeView, error)
```

### TreeView

```go
type TreeView struct {
	// contains filtered or unexported fields
}
```

TreeView adalah pohon pilihan tunggal dengan satu titik perhentian tab papan ketik. TreeView hanya merender baris dalam area pandang, terlepas dari jumlah simpul. Semua metode harus dijalankan pada goroutine UI. Muat simpul anak di tempat lain, lalu publikasikan dengan SetNodes.

#### Metode

```go
func (t *TreeView) Root() *Widget
```

```go
func (t *TreeView) RowAt(x, y float64) (string, bool)
```

RowAt menemukan baris di bawah suatu titik dalam koordinat UI.

```go
func (t *TreeView) RowBounds(id string) (Rect, bool)
```

RowBounds menunjukkan lokasi suatu baris dalam koordinat UI, baik baris tersebut telah digulir hingga terlihat maupun belum. Nilainya false untuk baris di dalam cabang tertutup.

```go
func (t *TreeView) Select(id string) error
```

Select menampilkan simpul dan memilihnya tanpa memanggil OnSelect. Nilai kosong menghapus pilihan. Simpul leluhur terbuka tanpa pemberitahuan; OnExpand hanya melaporkan tindakan pengguna.

```go
func (t *TreeView) SetDrop(drop TreeDrop)
```

SetDrop menunjukkan lokasi tujuan operasi seret. Nilai nol tidak menampilkan apa pun.

```go
func (t *TreeView) SetExpanded(id string, expanded bool) error
```

SetExpanded mengubah cabang tanpa memanggil OnExpand. Menciutkan cabang mempertahankan pilihan sekaligus memindahkan fokus papan ketik yang tersembunyi ke leluhur terdekat yang terlihat.

```go
func (t *TreeView) SetMarked(ids []string)
```

SetMarked juga menggambar baris-baris ini sebagai baris terpilih untuk pilihan jamak. Pohon tidak memilihnya: Selected tetap merupakan satu-satunya simpul yang menjadi titik awal perpindahan melalui papan ketik.

```go
func (t *TreeView) SetNodes(input []TreeNode) error
```

SetNodes mengganti seluruh hutan secara atomik, sambil mempertahankan pilihan dan status perluasan berdasarkan ID jika memungkinkan. Masukan yang tidak valid tidak mengubah pohon saat ini. Metode ini tidak memanggil callback tindakan. Masukan disalin.

```go
func (t *TreeView) SetTree(input []TreeNode, expanded []string) error
```

SetTree mengganti simpul dan menentukan cabang yang terbuka dalam satu langkah, tanpa memanggil OnExpand. Cabang yang tidak tercantum dalam expanded akan ditutup.

```go
func (t *TreeView) State() TreeViewState
```


Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTreeView` dengan salah satu nama di atas.
