---
title: "Pemaketan Windows"
description: "Kemas aplikasi Wails Anda untuk didistribusikan di Windows"
slug: "guides/build/windows"
sourcePath: "guides/build/windows.md"
---

## Penginstal NSIS

Format pemaketan default membuat penginstal NSIS:

```bash
wails3 package GOOS=windows
```

Perintah ini menjalankan `wails3 task windows:package`, yang:

1. Mem-build aplikasi
2. Membuat bootstrapper WebView2
3. Membuat penginstal NSIS

Keluaran: `bin/<AppName>-<arch>-installer.exe`. Skrip sumber NSIS tetap berada di `build/windows/nsis/`.

### Paket MSIX

Untuk distribusi melalui Microsoft Store atau penerapan Windows modern:

```bash
wails3 package GOOS=windows FORMAT=msix
```

Keluaran: `bin/<AppName>-<arch>.msix`

@note{type="note"}
MSIX memerlukan `makeappx.exe` (Windows SDK) atau alat MSIX mandiri. Taskfile Windows menyediakan tugas instalasi sebagai `wails3 task install:msix:tools`.

@end

## Opsi Penginstal

Proyek Wake mengatur opsi penginstal di `wails.yaml`, atau pada tahap Deploy di Constructor:

```yaml
packages:
  nsis:
    install_scope: user        # machine or user
    language: Welsh            # one of NSIS's language files
    license: build/eula.txt    # a .txt or .rtf that has to be accepted
    install_directory: Acme\Notes # under Program Files, or the user's Programs folder
    shortcuts: start_menu      # both, start_menu, desktop or none
    compression: lzma          # zlib, bzip2 or lzma
    webview2: skip             # install or skip
```

## Nilai Default untuk Setiap Proyek

Nilai yang tidak ditentukan oleh proyek berasal dari `~/.config/wails/defaults.yaml`, sedangkan nilai yang ditetapkan oleh proyek akan digunakan, termasuk nilai kosong. Bagian `targets` dalam file tersebut memiliki satu blok untuk setiap format, serta `linux` untuk pengaturan yang digunakan bersama oleh semua paket Linux:

```yaml
targets:
  nsis:
    install_scope: user
    language: Welsh
  dmg:
    window_width: 640
  linux:
    maintainer: Ada <ada@example.com>
```

`wails3 build --plan --json` menunjukkan asal setiap nilai: `origins` milik suatu operasi mencantumkan file default untuk nilai yang diambil darinya. Jalur dalam file default harus berupa jalur lengkap. Rahasia tidak disimpan di sini. Kata sandi penandatanganan tetap disimpan di keychain atau variabel lingkungan.

## Menyesuaikan Penginstal

Konfigurasi NSIS berada di `build/windows/nsis/project.nsi`. Edit file ini untuk menyesuaikan:

- Antarmuka pengguna dan pencitraan merek penginstal
- Direktori instalasi
- Pintasan menu Start dan desktop
- Asosiasi file
- Perjanjian lisensi

Metadata aplikasi berasal dari `build/windows/info.json`:

```json
{
  "fixed": {
    "file_version": "1.0.0"
  },
  "info": {
    "0409": {
      "ProductVersion": "1.0.0",
      "CompanyName": "My Company",
      "FileDescription": "My Application",
      "ProductName": "MyApp"
    }
  }
}
```

## Penandatanganan Kode

Tandatangani file executable dan penginstal Anda untuk menghindari peringatan SmartScreen:

```bash
# Using the wrapper (auto-detects platform)
wails3 sign GOOS=windows

# Or using tasks directly
wails3 task windows:sign
wails3 task windows:sign:installer
```

Konfigurasikan penandatanganan di `build/windows/Taskfile.yml`:

```yaml
vars:
  SIGN_CERTIFICATE: "path/to/certificate.pfx"
  # Or use thumbprint for certificates in Windows store
  SIGN_THUMBPRINT: "certificate-thumbprint"
  TIMESTAMP_SERVER: "http://timestamp.digicert.com"
```

Simpan kata sandi sertifikat Anda dengan aman:

```bash
wails3 signing
```

Lihat [Menandatangani Aplikasi](/guides/build/signing/) untuk detail selengkapnya.

## Mem-build untuk ARM

```bash
wails3 build GOOS=windows GOARCH=arm64
wails3 package GOOS=windows GOARCH=arm64
```

## Pemecahan Masalah

### makensis tidak ditemukan

Instal NSIS:

```bash
# Windows
winget install NSIS.NSIS

# Or download from https://nsis.sourceforge.io/
```

### Peringatan SmartScreen

File executable Anda belum ditandatangani. Lihat [Penandatanganan Kode](#penandatanganan-kode) di atas.

### WebView2 tidak ditemukan

Penginstal menyertakan bootstrapper WebView2 yang mengunduh runtime jika diperlukan. Jika Anda memerlukan instalasi offline, unduh Evergreen Standalone Installer dari Microsoft.
