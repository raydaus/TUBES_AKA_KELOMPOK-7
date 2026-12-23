# Sorting Rating Film: Merge Sort dengan membandingkan antara Iteratif dan Rekursif

Tugas Besar Analisis Kompleksitas Algoritma, Semester Ganjil 2026/2027.

Program terminal berbasis Go untuk mengurutkan film MovieLens 20M berdasarkan rata-rata rating, sekaligus membandingkan running time Merge Sort iteratif dan rekursif.

## Anggota Kelompok

| Nama | NIM |
|---|---|
| Rasyid Farhan Firdaus | 103052500025 |
| Michael Xavier Parthenios Bakowatun | 103052500094 |

## Fitur

- Mengurutkan film dengan algoritma pilihan dan jumlah data pilihan
- Tabel dan grafik perbandingan running time
- Pengujian kasus terbaik, rata-rata, dan terburuk
- Menyimpan hasil ke CSV dan grafik ke SVG
- Panduan di dalam aplikasi

## Aturan Pengurutan

1. Rata-rata rating, dari tertinggi
2. Jika sama, jumlah rating terbanyak
3. Jika masih sama, movieId terkecil

## Persiapan

1. Pasang [Go](https://go.dev/dl/) versi 1.21 atau lebih baru.
2. Unduh [MovieLens 20M Dataset](https://www.kaggle.com/datasets/grouplens/movielens-20m-dataset) dari Kaggle.
3. Letakkan `movie.csv` dan `rating.csv` di folder yang sama dengan `main.go`.

## Menjalankan Program

```bash
go run main.go
```

Jika dataset ada di folder lain:

```bash
go run main.go path/ke/folder_data
```

Jika terminal menampilkan karakter aneh, matikan warna:

```bash
# Linux / macOS
NO_COLOR=1 go run main.go

# Windows PowerShell
$env:NO_COLOR=1; go run main.go
```

## Menu

| Menu | Fungsi |
|---|---|
| 1 | Coba urutkan film |
| 2 | Bandingkan kecepatan iteratif dan rekursif |
| 3 | Uji susunan data |
| 4 | Simpan semua film terurut ke file |
| 5 | Panduan |
| 0 | Keluar |

## Format Ukuran Input

| Input | Arti |
|---|---|
| Enter | Ukuran otomatis |
| `10,100,1000` | Daftar ukuran, urut naik |
| `100:1000:100` | Dari 100 sampai 1000, naik 100 |

## Kompleksitas Waktu

| Algoritma | Terbaik | Rata-rata | Terburuk |
|---|---|---|---|
| Iteratif (bottom-up) | Θ(n log n) | Θ(n log n) | Θ(n log n) |
| Rekursif (top-down) | Θ(n log n) | Θ(n log n) | Θ(n log n) |
