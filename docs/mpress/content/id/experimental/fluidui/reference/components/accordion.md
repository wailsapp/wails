---
title: "Akordeon"
description: "Akordeon adalah tumpukan judul yang masing-masing dapat dibuka untuk menampilkan kontennya. Buka satu atau beberapa bagian sekaligus, dan bagian yang terbuka dapat ditutup kembali."
slug: "experimental/fluidui/reference/components/accordion"
sourcePath: "experimental/fluidui/reference/components/accordion.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/accordion-dark.webp?theme=dark" alt="Daftar tiga pertanyaan dengan ikon chevron pengungkapan; pertanyaan pertama, tentang pengiriman, terbuka dan menampilkan jawabannya, sedangkan dua lainnya tertutup" width="828" height="298">
<img src="/assets/fluidui/reference/accordion-light.webp?theme=light" alt="Daftar tiga pertanyaan dengan ikon chevron pengungkapan; pertanyaan pertama, tentang pengiriman, terbuka dan menampilkan jawabannya, sedangkan dua lainnya tertutup" width="828" height="298">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func accordionExample() fluidui.Element {
	return fluidui.NewAccordion(fluidui.AccordionProps{
		Collapsible: true,
		Values:      []string{"shipping"},
		Items: []fluidui.AccordionItem{
			{Value: "shipping", Title: "How long does shipping take?", Children: []fluidui.Element{
				fluidui.NewText("Orders leave the warehouse within two working days and arrive in three to five.", fluidui.TextProps{})}},
			{Value: "returns", Title: "Can I return an order?", Children: []fluidui.Element{
				fluidui.NewText("Yes, within 30 days, as long as it is unused.", fluidui.TextProps{})}},
			{Value: "gift", Title: "Do you wrap gifts?", Children: []fluidui.Element{
				fluidui.NewText("We do, for a small fee at checkout.", fluidui.TextProps{})}},
		},
	})
}
```

## API

### NewAccordion

```go
func NewAccordion(props AccordionProps) Element
```

NewAccordion menyusun turunan konten sebenarnya di bawah setiap pemicu. Konten yang ditutup tetap dipertahankan, tetapi tidak menggunakan ruang tata letak.

### AccordionProps

```go
type AccordionProps struct {
	Items                 []AccordionItem
	Values                []string
	Multiple, Collapsible bool
	OnChange              func([]string)
}
```

### AccordionItem

```go
type AccordionItem struct {
	Value, Title, Description string
	Disabled                  bool
	// Icons place Lucide icons beside the title; the disclosure chevron keeps its own slot.
	Icons    IconSlots
	Children []Element
}
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAccordion` dengan salah satu nama di atas.
