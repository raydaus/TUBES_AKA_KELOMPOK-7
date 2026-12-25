# Peringkat Film dengan Merge Sort: Iteratif vs Rekursif

Tugas Besar Analisis Kompleksitas Algoritma, Semester Ganjil 2026/2027, Kelompok 7.
Tema: **Film & Sistem Rekomendasi**

Program terminal berbasis Go untuk menyusun peringkat film MovieLens 20M berdasarkan rata-rata rating, sekaligus membandingkan running time Merge Sort iteratif dan rekursif.

## Anggota Kelompok

| Nama | NIM |
|---|---|
| Rasyid Farhan Firdaus | 103052500025 |
| Michael Xavier Parthenios Bakowatun | 103052500094 |

## Aturan Peringkat

1. Rata-rata rating tertinggi
2. Jika sama, jumlah rating terbanyak
3. Jika masih sama, movieId terkecil

## Algoritma

| Algoritma | Cara kerja | Waktu (semua kasus) | Memori tambahan |
|---|---|---|---|
| Iteratif (bottom-up) | Menggabungkan blok berukuran 1, 2, 4, 8, dst. | Θ(n log n) | Θ(n) |
| Rekursif (top-down) | Membagi dua data, lalu menggabungkan | Θ(n log n) | Θ(n), stack Θ(log n) |

## Hasil Pengujian

| n | Iteratif (µs) | Rekursif (µs) |
|---:|---:|---:|
| 100 | 12,884 | 13,244 |
| 1.000 | 235,802 | 236,826 |
| 10.000 | 4.306,630 | 4.084,693 |
| 26.744 | 11.464,336 | 10.965,882 |

Iteratif lebih cepat pada 9 dari 12 ukuran uji (n ≥ 10), tetapi selisihnya kecil dan tidak konsisten. Hasil bisa berbeda di komputer lain.

## Persiapan

1. Pasang [Go](https://go.dev/dl/) versi 1.21 atau lebih baru.
2. Unduh [MovieLens 20M Dataset](https://www.kaggle.com/datasets/grouplens/movielens-20m-dataset).
3. Letakkan `movie.csv` dan `rating.csv` di folder yang sama dengan `main.go`.

## Menjalankan

```bash
go run main.go
```

Jika dataset ada di folder lain:

```bash
go run main.go path/ke/folder_data
```

## Menu

| Menu | Fungsi |
|---|---|
| 1 | Coba urutkan film |
| 2 | Bandingkan kecepatan (tabel dan grafik) |
| 3 | Uji kasus terbaik, rata-rata, dan terburuk |
| 4 | Simpan film terurut ke CSV |
| 5 | Panduan |
| 0 | Keluar |

Ukuran input bisa diisi otomatis (Enter), berupa daftar `10,100,1000`, atau rentang `100:1000:100`.

## Keterbatasan

- Peringkat belum mempertimbangkan jumlah minimum rating.
- Kasus rata-rata diwakili data asli dalam urutan movieId.
- Kasus terbaik dan terburuk ditentukan dari jumlah perbandingan, bukan waktu.
