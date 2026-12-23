---
title: "Kalender"
description: "Kalender menampilkan satu bulan dan memungkinkan pengguna memilih satu hari, beberapa hari, atau suatu rentang. NewCalendarControls menambahkan daftar tarik-turun bulan dan tahun."
slug: "experimental/fluidui/reference/components/calendar"
sourcePath: "experimental/fluidui/reference/components/calendar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/calendar-dark.webp?theme=dark" alt="Kalender untuk Oktober 2026 dengan daftar tarik-turun bulan dan tahun serta hari 12 hingga 16 yang disorot sebagai rentang, di atas baris Pilih rentang" width="415" height="581">
<img src="/assets/fluidui/reference/calendar-light.webp?theme=light" alt="Kalender untuk Oktober 2026 dengan daftar tarik-turun bulan dan tahun serta hari 12 hingga 16 yang disorot sebagai rentang, di atas baris Pilih rentang" width="415" height="581">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func calendarExample() fluidui.Element {
	status := fluidui.NewText("Pick a range", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewCalendarControls(fluidui.CalendarControlsProps{
			StartYear: 2025,
			EndYear:   2030,
			CalendarProps: fluidui.CalendarProps{
				Options: fluidui.CalendarOptions{
					Mode:       fluidui.CalendarRange,
					FixedWeeks: true,
					Month:      time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
					Selected: []time.Time{
						time.Date(2026, time.October, 12, 0, 0, 0, 0, time.UTC),
						time.Date(2026, time.October, 16, 0, 0, 0, 0, time.UTC),
					},
				},
				OnChange: func(chosen fluidui.CalendarSelection) {
					status.Widget.Text = fmt.Sprintf("%d days selected", len(chosen.Dates))
				},
			},
		}).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(280), NoShrink: true}),
		status)
}
```

## API

### NewCalendar

```go
func NewCalendar(props CalendarProps) Element
```

### CalendarProps

```go
type CalendarProps struct {
	Options       CalendarOptions
	Disabled      bool
	OnChange      func(CalendarSelection)
	OnMonthChange func(time.Time)
}
```

### CalendarOptions

```go
type CalendarOptions struct {
	// WeekStartsOnExplicit preserves Sunday when a UI locale is installed.
	WeekStartsOnExplicit bool

	Month, Today                    time.Time
	Mode                            CalendarSelectionMode
	Selected                        []time.Time
	MinDate, MaxDate                time.Time
	DisabledDate                    func(time.Time) bool
	Formatters                      CalendarFormatters
	WeekStartsOn                    time.Weekday
	HideOutsideDays, FixedWeeks     bool
	Required, ExcludeDisabled       bool
	ShowWeekNumbers, HideNavigation bool
	// CellSize defaults to 32 logical pixels. ISOWeek uses Monday and the
	// first week containing January 4; otherwise FirstWeekContainsDate
	// defaults to 1 and WeekStartsOn determines the week boundary.
	CellSize              float64
	ISOWeek               bool
	FirstWeekContainsDate int
	// Formatters takes precedence over these callbacks retained from the
	// published Windows API. Prefer Formatters in new code.
	FormatMonth   func(time.Time) string
	FormatWeekday func(time.Weekday) string
	FormatDay     func(time.Time) string
	WeekNumber    func(time.Time) string
	// PaintDay replaces the day label within the cell's clip, after the
	// themed selection/focus background. It must not mutate the UI.
	PaintDay func(*Renderer, Rect, CalendarDayState)
	// ResetOnSelect starts a pending range on its first click and after each
	// complete range, matching react-day-picker's resetOnSelect option.
	ResetOnSelect bool

}
```

CalendarOptions mengonfigurasi kalender satu bulan. Tanggal menggunakan tahun, bulan, dan hari sipil (zona waktu dan waktu dalam sehari pada masukan tidak memengaruhi perbandingan). Tanggal yang dikembalikan adalah tengah malam UTC. Month secara default menggunakan tanggal pertama yang dipilih, kemudian Today; Today secara default menggunakan hari lokal saat ini ketika widget ditambahkan. Selected berisi paling banyak satu tanggal dalam mode tunggal, sejumlah tanggal dalam mode multipilihan, atau tanggal awal dan tanggal akhir opsional dalam mode rentang. Klik pertama pada suatu rentang memilih rentang lengkap satu hari; klik berikutnya menyesuaikan titik akhirnya. Hari di luar bulan ditampilkan secara default. FixedWeeks menyediakan enam baris agar tinggi tidak berubah dari bulan ke bulan. Ukuran alaminya memiliki lebar 248px, dengan sel hari berbentuk persegi berukuran 32px. Tab mengunjungi bulan sebelumnya, bulan berikutnya, lalu hari aktif, dengan melewati tombol panah yang tidak tersedia dan kisi yang seluruhnya dinonaktifkan. UI.Focus(calendarID) menargetkan kisi tanggal; tombol yang dihasilkan menggunakan calendarID+"::previous" dan calendarID+"::next".

### NewCalendarControls

```go
func NewCalendarControls(props CalendarControlsProps) Element
```

### CalendarControlsProps

```go
type CalendarControlsProps struct {
	CalendarProps
	StartYear, EndYear int
	MonthNames         []string
}
```

CalendarControlsProps mengganti keterangan kalender yang dipertahankan dengan pemilih bulan/tahun. ID kalender anak adalah id+"::calendar" untuk operasi kalender UI. Rentang tahun inklusif secara default mencakup 100 tahun sebelum dan sesudah Today. Rentang tersebut diiriskan dengan MinDate/MaxDate. MonthNames disalin saat konstruksi.

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection adalah nilai peristiwa Change pada kalender. Dates adalah salinan pilihan yang telah diurutkan. Dalam mode rentang, From dan To juga mengekspos titik akhir; To bernilai nol saat pengguna sedang memilih akhir rentang.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCalendar` dengan salah satu nama di atas.
