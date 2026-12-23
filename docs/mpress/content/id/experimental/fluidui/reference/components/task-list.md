---
title: "Daftar tugas"
description: "Daftar tugas menampilkan rencana agen sebagai langkah-langkah berurutan, yang masing-masing berstatus selesai, sedang berjalan, atau menunggu. Daftar ini dapat diciutkan, dan langkah yang sedang berjalan berkilau selama agen bekerja."
slug: "experimental/fluidui/reference/components/task-list"
sourcePath: "experimental/fluidui/reference/components/task-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/task-list-dark.webp?theme=dark" alt="Daftar berisi empat langkah: langkah pertama dicentang, langkah kedua ditandai sedang berjalan, dan dua langkah menunggu" width="795" height="214">
<img src="/assets/fluidui/reference/task-list-light.webp?theme=light" alt="Daftar berisi empat langkah: langkah pertama dicentang, langkah kedua ditandai sedang berjalan, dan dua langkah menunggu" width="795" height="214">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam hierarki jendela yang menerima nilai tersebut.

```go
func taskListExample() fluidui.Element {
	return fluidui.NewTaskList(fluidui.TaskListProps{
		Open:   true,
		Active: true,
		Tasks: []fluidui.Task{
			{Title: "Read the config loader", Status: fluidui.TaskCompleted},
			{Title: "Apply defaults before decoding", Status: fluidui.TaskRunning},
			{Title: "Add a test for an empty path"},
			{Title: "Run go test ./pkg/config/..."},
		},
	}).ID("plan")
}
```

## API

### NewTaskList

```go
func NewTaskList(props TaskListProps) Element
```

NewTaskList adalah baris untuk rencana agen. Saat tertutup, komponen ini tampil sebagai satu baris: ikon daftar, "Tugas", jumlah yang selesai dari jumlah keseluruhan, langkah yang sedang dikerjakan atau langkah berikutnya yang harus dikerjakan, yang dipotong agar muat, serta chevron. Setelah semua langkah selesai, komponen ini menyatakannya. Pointer, Enter, dan Space membukanya untuk menampilkan setiap langkah beserta statusnya: tanda centang untuk langkah yang selesai, titik berlingkar dan judul berkilau untuk langkah yang sedang berjalan, serta lingkaran kosong untuk langkah yang masih harus dikerjakan. SetTasks mengganti rencana saat agen merevisinya. BindOpen membuka dan menutupnya. Gunakan Into untuk mengakses \*TaskList miliknya:

	var plan *fluidui.TaskList
	fluidui.NewTaskList(fluidui.TaskListProps{Tasks: []fluidui.Task{
		{Title: "Read the config loader", Status: fluidui.TaskCompleted},
		{Title: "Apply defaults first", Status: fluidui.TaskRunning},
		{Title: "Add a test for an empty path"},
	}}).Into(&plan)
	// when the agent updates its plan
	err := plan.SetTasks(tasks)

### TaskListProps

```go
type TaskListProps struct {
	Tasks []Task
	// Active shimmers the running step, while the agent is at work on it. A
	// list from an earlier turn, or one the agent has stopped, is still.
	Active       bool
	Open         bool
	OnOpenChange func(bool)
}
```

TaskListProps mengonfigurasi TaskList. Tasks berisi langkah-langkah rencana secara berurutan. Open membuat daftar terbuka sejak awal. OnOpenChange dipanggil saat pengguna membuka atau menutupnya.

### Task

```go
type Task struct {
	Title  string
	Status TaskStatus
}
```

Task adalah satu langkah dalam rencana agen: apa tugasnya dan sejauh mana progresnya.

### TaskStatus

```go
type TaskStatus string
```

TaskStatus menunjukkan progres satu langkah dalam rencana agen.

```go
const (
	TaskPending   TaskStatus = "pending"
	TaskRunning   TaskStatus = "running"
	TaskCompleted TaskStatus = "completed"
)
```

Status kosong berarti TaskPending: tugas menunggu hingga agen memulainya.

### TaskList

```go
type TaskList struct {
	// contains filtered or unexported fields
}
```

TaskList adalah rencana atau daftar tugas agen dalam linimasanya, seperti TodoWrite milik Claude atau update\_plan milik Codex: satu baris progres yang dapat dibuka untuk menampilkan setiap langkah.

#### Metode

```go
func (c *TaskList) Active() bool
```

Active melaporkan apakah langkah yang sedang berjalan berkilau.

```go
func (c *TaskList) Open() bool
```

Open melaporkan apakah daftar menampilkan setiap langkah.

```go
func (c *TaskList) Root() *Widget
```

Root mengembalikan widget daftar yang dapat diciutkan.

```go
func (c *TaskList) SetActive(active bool)
```

SetActive memulai atau menghentikan efek kilau pada langkah yang sedang berjalan: hentikan efek tersebut saat giliran agen berakhir agar daftar dari masa lalu tetap diam dan tidak meminta frame apa pun.

```go
func (c *TaskList) SetOpen(open bool)
```

SetOpen membuka atau menutup daftar seperti yang dilakukan pengguna, sehingga OnOpenChange dipanggil.

```go
func (c *TaskList) SetTasks(tasks []Task) error
```

SetTasks mengganti langkah-langkah rencana saat agen merevisinya atau melanjutkan ke langkah berikutnya. Metode ini melaporkan langkah yang statusnya tidak dikenal, lalu membiarkan daftar tetap seperti semula.

```go
func (c *TaskList) Tasks() []Task
```

Tasks mengembalikan salinan langkah-langkah rencana. Langkah yang tidak diberi status dilaporkan sebagai TaskPending.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTaskList` dengan salah satu nama di atas.
