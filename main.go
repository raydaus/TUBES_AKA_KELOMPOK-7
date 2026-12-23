// Pemakaian: go run main.go [data_dir]
// Isi NO_COLOR=1 untuk mematikan warna dan pembersihan layar.
package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

type Movie struct {
	ID          int
	Title       string
	RatingSum   float64
	RatingCount int
}

// [ALGORITMA SORTING] Average: Menghitung rata-rata rating sebuah film, dipakai sebagai
// kunci pengurutan.
//
// I.S. : m berisi RatingSum dan RatingCount (> 0)
// F.S. : Mengembalikan rata-rata rating; m tidak berubah
// Parameter:
//   - m : film yang dihitung
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func (m Movie) Average() float64 {
	return m.RatingSum / float64(m.RatingCount)
}

// [ALGORITMA SORTING] comesBefore: Menentukan urutan dua film: rata-rata menurun, lalu
// jumlah rating menurun, lalu movieId menaik.
//
// I.S. : a dan b adalah film dengan minimal satu rating
// F.S. : Mengembalikan true bila a harus berada sebelum b (atau ID sama)
// Parameter:
//   - a : film pertama
//   - b : film pembanding
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func comesBefore(a, b Movie) bool {
	if a.Average() != b.Average() {
		return a.Average() > b.Average()
	}
	if a.RatingCount != b.RatingCount {
		return a.RatingCount > b.RatingCount
	}
	return a.ID <= b.ID
}

// ------------------------------------------------------------ Algoritma

// [ALGORITMA SORTING] merge: Menggabungkan left dan right (keduanya sudah terurut) ke
// dalam dst. Dipakai versi iteratif dan rekursif.
//
// I.S. : left dan right terurut; dst slice tujuan
// F.S. : Mengembalikan dst yang sudah ditambah gabungan terurut left dan right
// Parameter:
//   - dst : slice penampung hasil
//   - left : bagian kiri
//   - right : bagian kanan
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func merge(dst, left, right []Movie) []Movie {
	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if comesBefore(left[i], right[j]) {
			dst = append(dst, left[i])
			i++
		} else {
			dst = append(dst, right[j])
			j++
		}
	}
	dst = append(dst, left[i:]...)
	dst = append(dst, right[j:]...)
	return dst
}

// [ALGORITMA SORTING] mergeSortRecursive: Merge Sort rekursif (top-down). Menyiapkan
// salinan data dan buffer sekali saja, lalu memanggil sortInto, supaya yang dibandingkan
// adalah cara membagi masalah, bukan cara alokasi memori.
//
// I.S. : movies berisi data film dalam urutan sembarang
// F.S. : Mengembalikan salinan yang terurut; movies tidak berubah
// Parameter:
//   - movies : daftar film yang akan diurutkan
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func mergeSortRecursive(movies []Movie) []Movie {
	result := make([]Movie, len(movies))
	copy(result, movies)
	buffer := make([]Movie, len(movies))
	copy(buffer, movies)
	sortInto(buffer, result)
	return result
}

// [ALGORITMA SORTING] sortInto: Bagian rekursif: mengurutkan src ke dalam dst dengan
// membagi dua lalu menggabungkan. Saat dipanggil keduanya berisi data yang sama, dan
// perannya bertukar di setiap tingkat rekursi.
//
// I.S. : src dan dst sama panjang dan berisi data yang sama
// F.S. : dst terurut; isi src boleh berubah
// Parameter:
//   - src : array kerja sumber
//   - dst : array tujuan hasil
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func sortInto(src, dst []Movie) {
	if len(dst) <= 1 {
		return
	}
	middle := len(dst) / 2
	sortInto(dst[:middle], src[:middle])
	sortInto(dst[middle:], src[middle:])
	merge(dst[:0], src[:middle], src[middle:])
}

// [ALGORITMA SORTING] mergeSortIterative: Merge Sort iteratif (bottom-up). Menggabungkan
// blok berukuran 1, 2, 4, 8, dst. tanpa rekursi.
//
// I.S. : movies berisi data film dalam urutan sembarang
// F.S. : Mengembalikan salinan yang terurut; movies tidak berubah
// Parameter:
//   - movies : daftar film yang akan diurutkan
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func mergeSortIterative(movies []Movie) []Movie {
	current := make([]Movie, len(movies))
	copy(current, movies)
	next := make([]Movie, 0, len(movies))

	for width := 1; width < len(current); width *= 2 {
		next = next[:0]
		for start := 0; start < len(current); start += 2 * width {
			middle := min(start+width, len(current))
			end := min(start+2*width, len(current))
			next = merge(next, current[start:middle], current[middle:end])
		}
		current, next = next, current
	}
	return current
}

// ------------------------------------------------------------ Kasus uji

// [KASUS UJI] splitRecursive: Menentukan titik bagi (panjang bagian kiri) versi
// rekursif, yaitu n/2.
//
// I.S. : n >= 2
// F.S. : Mengembalikan panjang bagian kiri, yaitu n/2
// Parameter:
//   - n : jumlah elemen yang dibagi
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func splitRecursive(n int) int { return n / 2 }

// [KASUS UJI] splitIterative: Menentukan titik bagi versi iteratif, yaitu pangkat 2
// terbesar yang lebih kecil dari n.
//
// I.S. : n >= 2
// F.S. : Mengembalikan pangkat 2 terbesar yang lebih kecil dari n
// Parameter:
//   - n : jumlah elemen yang dibagi
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func splitIterative(n int) int {
	width := 1
	for width*2 < n {
		width *= 2
	}
	return width
}

// [KASUS UJI] bestCase: Menyusun data terurut menjadi input kasus terbaik (perbandingan
// paling sedikit).
//
// I.S. : sorted sudah terurut
// F.S. : Mengembalikan susunan baru kasus terbaik; sorted tidak berubah
// Parameter:
//   - sorted : daftar film terurut
//   - split : fungsi penentu titik bagi
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func bestCase(sorted []Movie, split func(int) int) []Movie {
	n := len(sorted)
	if n <= 1 {
		return append([]Movie(nil), sorted...)
	}
	k := split(n)
	if k <= n-k {
		return append(bestCase(sorted[:k], split), bestCase(sorted[k:], split)...)
	}
	return append(bestCase(sorted[n-k:], split), bestCase(sorted[:n-k], split)...)
}

// [KASUS UJI] worstCase: Menyusun input kasus terburuk dengan membagi elemen
// berselang-seling, sehingga tiap penggabungan butuh n-1 perbandingan.
//
// I.S. : sorted sudah terurut
// F.S. : Mengembalikan susunan baru kasus terburuk; sorted tidak berubah
// Parameter:
//   - sorted : daftar film terurut
//   - split : fungsi penentu titik bagi
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func worstCase(sorted []Movie, split func(int) int) []Movie {
	n := len(sorted)
	if n <= 1 {
		return append([]Movie(nil), sorted...)
	}
	k := split(n)
	left, right := make([]Movie, k), make([]Movie, n-k)
	i, j := k, n-k
	toRight := true
	for p := n - 1; p >= 0; p-- {
		if (toRight && j > 0) || i == 0 {
			j--
			right[j] = sorted[p]
		} else {
			i--
			left[i] = sorted[p]
		}
		toRight = !toRight
	}
	return append(worstCase(left, split), worstCase(right, split)...)
}

// [KASUS UJI] countComparisons: Menghitung jumlah perbandingan elemen, terpisah dari
// pengukuran waktu.
//
// I.S. : movies berisi data film sembarang
// F.S. : Mengembalikan hasil terurut dan jumlah perbandingan
// Parameter:
//   - movies : daftar film yang diuji
//   - split : fungsi penentu titik bagi
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func countComparisons(movies []Movie, split func(int) int) ([]Movie, int) {
	if len(movies) <= 1 {
		return movies, 0
	}
	k := split(len(movies))
	left, leftCount := countComparisons(movies[:k], split)
	right, rightCount := countComparisons(movies[k:], split)
	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if comesBefore(left[i], right[j]) {
			i++
		} else {
			j++
		}
	}
	merged := merge(make([]Movie, 0, len(movies)), left, right)
	return merged, leftCount + rightCount + i + j
}

// ------------------------------------------------------------ Data

// [DATA / FILE] loadTitles: Membaca movie.csv menjadi peta movieId ke judul.
//
// I.S. : File CSV judul belum dibaca
// F.S. : Mengembalikan peta ID ke judul, atau error
// Parameter:
//   - path : lokasi movie.csv
//
// Library: os (Open); encoding/csv (NewReader); io (EOF); fmt (Errorf); strconv (Atoi)
func loadTitles(path string) (map[int]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.LazyQuotes = true // beberapa judul memakai tanda kutip tidak standar

	if _, err := reader.Read(); err != nil { // lewati header
		return nil, err
	}

	titles := make(map[int]string)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		if len(record) < 2 {
			return nil, fmt.Errorf("%s: butuh minimal 2 kolom (movieId,title)", path)
		}
		id, err := strconv.Atoi(record[0])
		if err != nil {
			return nil, err
		}
		titles[id] = record[1]
	}
	return titles, nil
}

// [DATA / FILE] loadRatings: Membaca rating.csv, lalu menjumlahkan rating dan jumlah
// rating tiap film.
//
// I.S. : File CSV rating belum dibaca
// F.S. : Mengembalikan statistik per film dan total rating, atau error
// Parameter:
//   - path : lokasi rating.csv
//
// Library: os (Open); encoding/csv (NewReader); io (EOF); fmt (Errorf); strconv (Atoi,
// ParseFloat)
func loadRatings(path string) (map[int]*Movie, int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.ReuseRecord = true

	if _, err := reader.Read(); err != nil { // lewati header
		return nil, 0, err
	}

	movies := make(map[int]*Movie)
	totalRatings := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, 0, err
		}

		if len(record) < 3 {
			return nil, 0, fmt.Errorf("%s: butuh minimal 3 kolom (userId,movieId,rating)", path)
		}
		movieID, err := strconv.Atoi(record[1])
		if err != nil {
			return nil, 0, err
		}
		rating, err := strconv.ParseFloat(record[2], 64)
		if err != nil {
			return nil, 0, err
		}

		movie := movies[movieID]
		if movie == nil {
			movie = &Movie{ID: movieID}
			movies[movieID] = movie
		}
		movie.RatingSum += rating
		movie.RatingCount++
		totalRatings++
	}
	return movies, totalRatings, nil
}

// [DATA / FILE] loadMovies: Menggabungkan judul dan rating menjadi daftar film yang
// punya rating, urut movieId menaik.
//
// I.S. : Data belum dimuat
// F.S. : Mengembalikan daftar film dan total rating, atau error
// Parameter:
//   - dataDir : folder berisi movie.csv dan rating.csv
//
// Library: fmt (Errorf)
func loadMovies(dataDir string) ([]Movie, int, error) {
	titles, err := loadTitles(dataDir + "/movie.csv")
	if err != nil {
		return nil, 0, err
	}
	stats, totalRatings, err := loadRatings(dataDir + "/rating.csv")
	if err != nil {
		return nil, 0, err
	}

	if len(stats) == 0 {
		return nil, 0, fmt.Errorf("rating.csv tidak berisi data rating")
	}

	maxID := 0
	for id := range stats {
		if id > maxID {
			maxID = id
		}
	}

	movies := make([]Movie, 0, len(stats))
	for id := 0; id <= maxID; id++ {
		movie, found := stats[id]
		if !found {
			continue
		}
		movie.Title = titles[id]
		if movie.Title == "" {
			movie.Title = "(tanpa judul)"
		}
		movies = append(movies, *movie)
	}
	return movies, totalRatings, nil
}

// [DATA / FILE] saveCSV: Menyimpan daftar film yang sudah terurut ke file CSV.
//
// I.S. : movies sudah terurut
// F.S. : File CSV tertulis, atau mengembalikan error
// Parameter:
//   - path : nama file hasil
//   - movies : daftar film yang disimpan
//
// Library: os (Create); encoding/csv (NewWriter); strconv (Itoa); fmt (Sprintf)
func saveCSV(path string, movies []Movie) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	writer.Write([]string{"peringkat", "movieId", "title", "avg_rating", "jumlah_rating"})
	for i, movie := range movies {
		writer.Write([]string{
			strconv.Itoa(i + 1),
			strconv.Itoa(movie.ID),
			movie.Title,
			fmt.Sprintf("%.4f", movie.Average()),
			strconv.Itoa(movie.RatingCount),
		})
	}
	writer.Flush()
	return writer.Error()
}

// ------------------------------------------------------------ Pengukuran

type Result struct {
	N           int
	RecursiveUS float64 // rata-rata waktu per eksekusi, dalam mikrodetik
	IterativeUS float64
}

// [PENGUKURAN] measure: Mengukur rata-rata waktu eksekusi (mikrodetik), diambil dari
// kelompok tercepat di antara 5 kelompok agar tahan noise.
//
// I.S. : input tidak kosong
// F.S. : Mengembalikan waktu per eksekusi dalam mikrodetik
// Parameter:
//   - sortFunc : fungsi sorting yang diukur
//   - input : data yang diurutkan
//
// Library: math (MaxFloat64); time (Now, Since)
func measure(sortFunc func([]Movie) []Movie, input []Movie) float64 {
	const batches = 5
	repeats := min(max(300000/len(input), 1), 5000)
	sortFunc(input) // pemanasan

	best := math.MaxFloat64
	for b := 0; b < batches; b++ {
		start := time.Now()
		for i := 0; i < repeats; i++ {
			sortFunc(input)
		}
		average := float64(time.Since(start).Nanoseconds()) / float64(repeats) / 1000
		best = min(best, average)
	}
	return best
}

// [PENGUKURAN] isSorted: Memeriksa apakah hasil pengurutan sudah benar.
//
// I.S. : movies berisi data film sembarang
// F.S. : Mengembalikan true bila terurut sesuai aturan
// Parameter:
//   - movies : daftar film yang diperiksa
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func isSorted(movies []Movie) bool {
	for i := 1; i < len(movies); i++ {
		if !comesBefore(movies[i-1], movies[i]) {
			return false
		}
	}
	return true
}

// [PENGUKURAN] sameOrder: Memeriksa apakah dua daftar film memiliki urutan yang sama.
//
// I.S. : a dan b berisi daftar film
// F.S. : Mengembalikan true bila panjang dan urutan ID sama
// Parameter:
//   - a : daftar pertama
//   - b : daftar kedua
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func sameOrder(a, b []Movie) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID {
			return false
		}
	}
	return true
}

// [PENGUKURAN] runBenchmark: Memvalidasi dan mengukur kedua algoritma untuk setiap
// ukuran input.
//
// I.S. : Setiap ukuran di sizes antara 1 dan jumlah film
// F.S. : Mengembalikan hasil pengukuran per ukuran, atau error
// Parameter:
//   - movies : seluruh data film
//   - sizes : daftar ukuran input
//   - onProgress : fungsi pelapor kemajuan
//
// Library: fmt (Errorf)
func runBenchmark(movies []Movie, sizes []int, onProgress func(done, total, n int)) ([]Result, error) {
	results := make([]Result, 0, len(sizes))
	for i, n := range sizes {
		input := movies[:n]

		recursiveOutput := mergeSortRecursive(input)
		iterativeOutput := mergeSortIterative(input)
		if !isSorted(recursiveOutput) || !sameOrder(recursiveOutput, iterativeOutput) {
			return nil, fmt.Errorf("hasil sorting tidak valid pada n = %d", n)
		}

		onProgress(i+1, len(sizes), n)
		results = append(results, Result{
			N:           n,
			RecursiveUS: measure(mergeSortRecursive, input),
			IterativeUS: measure(mergeSortIterative, input),
		})
	}
	return results, nil
}

// [DATA / FILE] saveResultsCSV: Menyimpan tabel running time ke file CSV.
//
// I.S. : results berisi hasil pengukuran
// F.S. : File CSV tertulis, atau mengembalikan error
// Parameter:
//   - path : nama file hasil
//   - results : data running time
//
// Library: os (Create); encoding/csv (NewWriter); strconv (Itoa); fmt (Sprintf)
func saveResultsCSV(path string, results []Result) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	writer.Write([]string{"n", "rekursif_us", "iteratif_us"})
	for _, r := range results {
		writer.Write([]string{
			strconv.Itoa(r.N),
			fmt.Sprintf("%.3f", r.RecursiveUS),
			fmt.Sprintf("%.3f", r.IterativeUS),
		})
	}
	writer.Flush()
	return writer.Error()
}

// Series menyimpan data satu garis pada grafik.
type Series struct {
	Name   string
	Color  string
	Dashed bool
	Values []float64 // mikrodetik, sejajar dengan sizes
}

// [DATA / FILE] saveSVG: Menggambar grafik garis running time dan menyimpannya sebagai
// file SVG.
//
// I.S. : sizes tidak kosong dan naik; tiap series sepanjang sizes
// F.S. : File grafik SVG tertulis, atau mengembalikan error
// Parameter:
//   - path : nama file SVG
//   - title : judul grafik
//   - sizes : nilai sumbu X
//   - series : data tiap garis
//
// Library: strings (Builder, Join); fmt (Fprintf, Sprintf); os (WriteFile)
func saveSVG(path, title string, sizes []int, series []Series) error {
	const width, height = 820, 480
	const left, right, top, bottom = 90, 30, 60, 70
	plotWidth := float64(width - left - right)
	plotHeight := float64(height - top - bottom)

	maxN := float64(sizes[len(sizes)-1])
	maxTime := 0.0
	for _, s := range series {
		for _, v := range s.Values {
			maxTime = max(maxTime, v)
		}
	}
	if maxTime == 0 {
		maxTime = 1
	}

	x := func(n int) float64 { return left + float64(n)/maxN*plotWidth }
	y := func(t float64) float64 { return top + plotHeight - t/maxTime*plotHeight }

	var svg strings.Builder
	svg.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" font-family="Arial, sans-serif" font-size="13">`+"\n", width, height, width, height)
	fmt.Fprintf(&svg, `<rect width="%d" height="%d" fill="white"/>`+"\n", width, height)
	fmt.Fprintf(&svg, `<text x="%d" y="32" text-anchor="middle" font-size="17" font-weight="bold">%s</text>`+"\n", width/2, title)

	for i := 0; i <= 5; i++ {
		t := maxTime * float64(i) / 5
		n := int(maxN) * i / 5
		fmt.Fprintf(&svg, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#dddddd"/>`+"\n", left, y(t), width-right, y(t))
		fmt.Fprintf(&svg, `<text x="%d" y="%.1f" text-anchor="end">%.1f</text>`+"\n", left-8, y(t)+4, t)
		if i == 0 || n != int(maxN)*(i-1)/5 { // hindari label ganda saat n kecil
			fmt.Fprintf(&svg, `<text x="%.1f" y="%d" text-anchor="middle">%d</text>`+"\n", x(n), height-bottom+20, n)
		}
	}
	fmt.Fprintf(&svg, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="black"/>`+"\n", left, top, left, height-bottom)
	fmt.Fprintf(&svg, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="black"/>`+"\n", left, height-bottom, width-right, height-bottom)
	fmt.Fprintf(&svg, `<text x="%.1f" y="%d" text-anchor="middle">Ukuran input (n)</text>`+"\n", left+plotWidth/2, height-18)
	fmt.Fprintf(&svg, `<text transform="rotate(-90)" x="%.1f" y="24" text-anchor="middle">Waktu rata-rata (µs)</text>`+"\n", -(top + plotHeight/2))

	for i, s := range series {
		dash := ""
		if s.Dashed {
			dash = ` stroke-dasharray="7 5"`
		}
		points := make([]string, 0, len(sizes))
		for j, n := range sizes {
			points = append(points, fmt.Sprintf("%.1f,%.1f", x(n), y(s.Values[j])))
		}
		fmt.Fprintf(&svg, `<polyline fill="none" stroke="%s" stroke-width="2"%s points="%s"/>`+"\n", s.Color, dash, strings.Join(points, " "))
		for j, n := range sizes {
			fmt.Fprintf(&svg, `<circle cx="%.1f" cy="%.1f" r="3" fill="%s"/>`+"\n", x(n), y(s.Values[j]), s.Color)
		}

		legendY := top + 10 + i*20
		fmt.Fprintf(&svg, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="3"%s/>`+"\n", left+16, legendY, left+46, legendY, s.Color, dash)
		fmt.Fprintf(&svg, `<text x="%d" y="%d">%s</text>`+"\n", left+54, legendY+4, s.Name)
	}
	svg.WriteString("</svg>\n")

	return os.WriteFile(path, []byte(svg.String()), 0o644)
}

// ------------------------------------------------------------ Tampilan

const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	dim    = "\033[2m"
	red    = "\033[31m"
	green  = "\033[32m"
	cyan   = "\033[36m"
	orange = "\033[38;5;209m" // warna rekursif
	blue   = "\033[38;5;39m"  // warna iteratif
)

const (
	indent   = "  "
	boxWidth = 66
)

var (
	isTerminal bool // keluaran ke terminal, bukan ke file atau pipa
	useColor   bool // warna dan pembersihan layar
)

// [TAMPILAN] setupTerminal: Mendeteksi apakah output ke terminal dan apakah warna
// dipakai.
//
// I.S. : isTerminal dan useColor belum ditentukan
// F.S. : isTerminal dan useColor terisi
// Parameter: tidak ada
//
// Library: os (Stdout, ModeCharDevice, Getenv)
func setupTerminal() {
	info, err := os.Stdout.Stat()
	isTerminal = err == nil && info.Mode()&os.ModeCharDevice != 0
	useColor = (isTerminal && os.Getenv("NO_COLOR") == "") || os.Getenv("FORCE_COLOR") != ""
}

// [TAMPILAN] paint: Memberi warna ANSI pada teks.
//
// I.S. : text belum diberi warna
// F.S. : Mengembalikan teks berwarna, atau apa adanya bila warna mati
// Parameter:
//   - color : kode warna ANSI
//   - text : teks yang diwarnai
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func paint(color, text string) string {
	if !useColor {
		return text
	}
	return color + text + reset
}

// [TAMPILAN] clearScreen: Membersihkan layar terminal.
//
// I.S. : Layar berisi tampilan sebelumnya
// F.S. : Layar kosong bila terminal mendukung
// Parameter: tidak ada
//
// Library: fmt (Print)
func clearScreen() {
	if useColor && isTerminal {
		fmt.Print("\033[H\033[2J")
	}
}

// [TAMPILAN] visibleWidth: Menghitung lebar teks tanpa kode warna ANSI.
//
// I.S. : text boleh mengandung kode warna
// F.S. : Mengembalikan jumlah karakter yang terlihat
// Parameter:
//   - text : teks yang dihitung
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func visibleWidth(text string) int {
	width := 0
	inEscape := false
	for _, r := range text {
		switch {
		case r == '\033':
			inEscape = true
		case inEscape:
			if r == 'm' {
				inEscape = false
			}
		default:
			width++
		}
	}
	return width
}

// [TAMPILAN] padRight: Menambah spasi di kanan teks sampai lebar tertentu.
//
// I.S. : text belum diratakan
// F.S. : Mengembalikan teks dengan spasi di kanan
// Parameter:
//   - text : teks asal
//   - width : lebar yang diinginkan
//
// Library: strings (Repeat)
func padRight(text string, width int) string {
	return text + strings.Repeat(" ", max(0, width-visibleWidth(text)))
}

// [TAMPILAN] padLeft: Menambah spasi di kiri teks sampai lebar tertentu.
//
// I.S. : text belum diratakan
// F.S. : Mengembalikan teks dengan spasi di kiri
// Parameter:
//   - text : teks asal
//   - width : lebar yang diinginkan
//
// Library: strings (Repeat)
func padLeft(text string, width int) string {
	return strings.Repeat(" ", max(0, width-visibleWidth(text))) + text
}

// [TAMPILAN] centered: Menempatkan teks di tengah.
//
// I.S. : text belum diratakan
// F.S. : Mengembalikan teks yang berada di tengah
// Parameter:
//   - text : teks asal
//   - width : lebar area
//
// Library: strings (Repeat)
func centered(text string, width int) string {
	space := max(0, width-visibleWidth(text))
	return strings.Repeat(" ", space/2) + text + strings.Repeat(" ", space-space/2)
}

// [TAMPILAN] truncate: Memotong teks yang terlalu panjang dan menambahkan tanda elipsis.
//
// I.S. : width >= 1
// F.S. : Mengembalikan teks dengan panjang maksimal width
// Parameter:
//   - text : teks asal
//   - width : batas panjang
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func truncate(text string, width int) string {
	runes := []rune(text)
	if len(runes) <= width {
		return text
	}
	return string(runes[:width-1]) + "…"
}

// [TAMPILAN] formatNumber: Memformat angka dengan titik sebagai pemisah ribuan.
//
// I.S. : n bilangan bulat tidak negatif
// F.S. : Mengembalikan teks angka berpemisah ribuan
// Parameter:
//   - n : angka yang diformat
//
// Library: strconv (Itoa)
func formatNumber(n int) string {
	text := strconv.Itoa(n)
	var result []byte
	for i := range text {
		if i > 0 && (len(text)-i)%3 == 0 {
			result = append(result, '.')
		}
		result = append(result, text[i])
	}
	return string(result)
}

// [TAMPILAN] formatMicro: Memformat nilai waktu dalam mikrodetik.
//
// I.S. : value adalah waktu dalam mikrodetik
// F.S. : Mengembalikan teks angka 2 atau 3 desimal
// Parameter:
//   - value : waktu yang diformat
//
// Library: fmt (Sprintf)
func formatMicro(value float64) string {
	if value < 1 {
		return fmt.Sprintf("%.3f", value)
	}
	return fmt.Sprintf("%.2f", value)
}

// [TAMPILAN] printBanner: Menampilkan judul aplikasi dan ringkasan dataset.
//
// I.S. : Data sudah dimuat
// F.S. : Judul dan ringkasan data tampil
// Parameter:
//   - movieCount : jumlah film
//   - ratingCount : jumlah rating
//
// Library: fmt (Println, Printf); strings (Repeat)
func printBanner(movieCount, ratingCount int) {
	inner := boxWidth - 2
	fmt.Println(indent + "╔" + strings.Repeat("═", inner) + "╗")
	fmt.Println(indent + "║" + centered(paint(bold+cyan, "SORTING RATING FILM"), inner) + "║")
	fmt.Println(indent + "║" + centered("Merge Sort  ·  Iteratif vs Rekursif", inner) + "║")
	fmt.Println(indent + "╚" + strings.Repeat("═", inner) + "╝")

	separator := paint(dim, "│")
	fmt.Printf("%s%s MovieLens 20M  %s  %s film  %s  %s rating\n",
		indent, paint(dim, "Dataset"), separator, formatNumber(movieCount), separator, formatNumber(ratingCount))
}

// [TAMPILAN] printBox: Menampilkan teks di dalam kotak berjudul.
//
// I.S. : lines muat dalam lebar kotak
// F.S. : Kotak berjudul tampil di layar
// Parameter:
//   - title : judul kotak
//   - lines : baris isi kotak
//
// Library: fmt (Println); strings (Repeat)
func printBox(title string, lines []string) {
	fill := boxWidth - 5 - visibleWidth(title)
	fmt.Println(indent + "┌─ " + paint(bold, title) + " " + strings.Repeat("─", fill) + "┐")
	for _, line := range lines {
		fmt.Println(indent + "│ " + padRight(line, boxWidth-4) + " │")
	}
	fmt.Println(indent + "└" + strings.Repeat("─", boxWidth-2) + "┘")
}

// [TAMPILAN] printError: Menampilkan pesan kesalahan.
//
// I.S. : Pesan belum tampil
// F.S. : Pesan kesalahan tampil
// Parameter:
//   - text : isi pesan
//
// Library: fmt (Println)
func printError(text string) { fmt.Println(indent + paint(red, "✗ "+text)) }

// [TAMPILAN] printSuccess: Menampilkan pesan berhasil.
//
// I.S. : Pesan belum tampil
// F.S. : Pesan berhasil tampil
// Parameter:
//   - text : isi pesan
//
// Library: fmt (Println)
func printSuccess(text string) { fmt.Println(indent + paint(green, "✓ "+text)) }

// [TAMPILAN] printInfo: Menampilkan pesan informasi.
//
// I.S. : Pesan belum tampil
// F.S. : Pesan informasi tampil
// Parameter:
//   - text : isi pesan
//
// Library: fmt (Println)
func printInfo(text string) { fmt.Println(indent + paint(dim, text)) }

// [TAMPILAN] inputLabel: Membuat label untuk baris input.
//
// I.S. : Label belum dibuat
// F.S. : Mengembalikan label input
// Parameter:
//   - text : isi pertanyaan
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func inputLabel(text string) string {
	return indent + paint(cyan, "›") + " " + text + ": "
}

type column struct {
	header     string
	alignRight bool
}

// [TAMPILAN] renderTable: Menggambar tabel dengan garis pembatas.
//
// I.S. : Setiap baris punya sel sebanyak jumlah kolom
// F.S. : Tabel tampil di layar
// Parameter:
//   - columns : judul dan perataan kolom
//   - rows : isi tabel
//
// Library: strings (Repeat, Join); fmt (Println)
func renderTable(columns []column, rows [][]string) {
	widths := make([]int, len(columns))
	headers := make([]string, len(columns))
	for i, c := range columns {
		widths[i] = visibleWidth(c.header)
		headers[i] = c.header
	}
	for _, row := range rows {
		for i, cell := range row {
			widths[i] = max(widths[i], visibleWidth(cell))
		}
	}

	border := func(left, middle, right string) string {
		parts := make([]string, len(widths))
		for i, w := range widths {
			parts[i] = strings.Repeat("─", w+2)
		}
		return indent + left + strings.Join(parts, middle) + right
	}
	line := func(cells []string, isHeader bool) string {
		parts := make([]string, len(widths))
		for i, w := range widths {
			text := cells[i]
			if isHeader {
				text = paint(bold, text)
			}
			if columns[i].alignRight {
				text = padLeft(text, w)
			} else {
				text = padRight(text, w)
			}
			parts[i] = " " + text + " "
		}
		return indent + "│" + strings.Join(parts, "│") + "│"
	}

	fmt.Println(border("┌", "┬", "┐"))
	fmt.Println(line(headers, true))
	fmt.Println(border("├", "┼", "┤"))
	for _, row := range rows {
		fmt.Println(line(row, false))
	}
	fmt.Println(border("└", "┴", "┘"))
}

// [TAMPILAN] printTopMovies: Menampilkan tabel film teratas.
//
// I.S. : movies sudah terurut
// F.S. : Tabel film teratas tampil
// Parameter:
//   - movies : daftar film
//   - count : jumlah maksimal yang ditampilkan
//
// Library: strconv (Itoa); fmt (Sprintf)
func printTopMovies(movies []Movie, count int) {
	rows := make([][]string, 0, count)
	for i := 0; i < count && i < len(movies); i++ {
		m := movies[i]
		rows = append(rows, []string{
			strconv.Itoa(i + 1),
			strconv.Itoa(m.ID),
			truncate(m.Title, 38),
			fmt.Sprintf("%.4f", m.Average()),
			strconv.Itoa(m.RatingCount),
		})
	}
	renderTable([]column{
		{"#", true}, {"movieId", true}, {"Judul", false}, {"Rata-rata", true}, {"Rating", true},
	}, rows)
}

// [TAMPILAN] perNLogN: Menghitung waktu dibagi n log n (dalam ns) untuk melihat pola Θ(n
// log n).
//
// I.S. : us adalah waktu terukur
// F.S. : Mengembalikan teks ns/(n lg n), atau "-" bila n < 2
// Parameter:
//   - us : waktu dalam mikrodetik
//   - n : ukuran input
//
// Library: fmt (Sprintf); math (Log2)
func perNLogN(us float64, n int) string {
	if n < 2 {
		return "-"
	}
	return fmt.Sprintf("%.2f", us*1000/(float64(n)*math.Log2(float64(n))))
}

// [TAMPILAN] fasterLabel: Membuat label algoritma mana yang lebih cepat dan berapa kali
// lipat.
//
// I.S. : r berisi satu hasil pengukuran
// F.S. : Mengembalikan label pemenang, atau "-" bila tidak bisa dibandingkan
// Parameter:
//   - r : hasil untuk satu ukuran
//
// Library: fmt (Sprintf)
func fasterLabel(r Result) string {
	if r.N < 2 || r.RecursiveUS <= 0 || r.IterativeUS <= 0 {
		return "-"
	}
	if r.RecursiveUS >= r.IterativeUS {
		return paint(blue, fmt.Sprintf("Iteratif %.2f×", r.RecursiveUS/r.IterativeUS))
	}
	return paint(orange, fmt.Sprintf("Rekursif %.2f×", r.IterativeUS/r.RecursiveUS))
}

// [TAMPILAN] printResultsTable: Menampilkan tabel perbandingan running time iteratif dan
// rekursif.
//
// I.S. : results berisi hasil pengukuran
// F.S. : Tabel perbandingan tampil
// Parameter:
//   - results : data running time
//
// Library: strconv (Itoa)
func printResultsTable(results []Result) {
	rows := make([][]string, 0, len(results))
	for _, r := range results {
		rows = append(rows, []string{
			strconv.Itoa(r.N),
			paint(orange, formatMicro(r.RecursiveUS)),
			paint(blue, formatMicro(r.IterativeUS)),
			fasterLabel(r),
			perNLogN(r.RecursiveUS, r.N),
			perNLogN(r.IterativeUS, r.N),
		})
	}
	renderTable([]column{
		{"n", true}, {"Rekursif (µs)", true}, {"Iteratif (µs)", true},
		{"Lebih cepat", false}, {"R: ns/(n·lg n)", true}, {"I: ns/(n·lg n)", true},
	}, rows)
	printInfo("lg = log2. Bila ns/(n·lg n) kira-kira konstan, waktu tumbuh sebagai Θ(n log n).")
}

// [TAMPILAN] printSummary: Menampilkan ringkasan hasil perbandingan.
//
// I.S. : results berisi hasil pengukuran
// F.S. : Ringkasan tampil bila ada ukuran n >= 2
// Parameter:
//   - results : data running time
//
// Library: fmt (Printf)
func printSummary(results []Result) {
	counted, iterativeFaster := 0, 0
	ratioSum := 0.0
	for _, r := range results {
		if r.N < 2 || r.IterativeUS <= 0 {
			continue
		}
		counted++
		ratio := r.RecursiveUS / r.IterativeUS
		ratioSum += ratio
		if ratio > 1 {
			iterativeFaster++
		}
	}
	if counted == 0 {
		return
	}
	fmt.Printf("%s%s Iteratif lebih cepat pada %d dari %d ukuran (n ≥ 2), rasio R/I rata-rata %.2f×\n",
		indent, paint(bold, "Ringkasan:"), iterativeFaster, counted, ratioSum/float64(counted))
}

// [MENU] menuGuide: Menu 5: menjelaskan cara pakai dan istilah untuk pengguna baru.
//
// I.S. : Pengguna memilih menu 5
// F.S. : Panduan tampil; mengembalikan true
// Parameter: tidak ada
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func menuGuide() bool {
	screen("Panduan")
	printBox("CARA PAKAI", []string{
		"1. Pilih menu 2, lalu tekan Enter untuk ukuran otomatis.",
		"2. Baca tabel: angka waktu yang lebih kecil = lebih cepat.",
		"3. Pilih menu 3 untuk menguji susunan data lain.",
	})
	printBox("ISTILAH", []string{
		"n          : jumlah film yang diurutkan",
		"us / µs    : mikrodetik (sepersejuta detik)",
		"Iteratif   : mengurutkan dengan perulangan",
		"Rekursif   : fungsi memanggil dirinya sendiri",
		"n·lg n     : pola pertumbuhan waktu Merge Sort",
		"Terbaik    : susunan dengan perbandingan paling sedikit",
		"Terburuk   : susunan dengan perbandingan paling banyak",
	})
	return true
}

// [TAMPILAN] bar: Membuat satu batang grafik dari karakter blok.
//
// I.S. : value antara 0 dan maxValue
// F.S. : Mengembalikan teks batang grafik
// Parameter:
//   - value : nilai batang
//   - maxValue : nilai terbesar
//   - width : panjang maksimal batang
//
// Library: math (Round); strings (Repeat)
func bar(value, maxValue float64, width int) string {
	if maxValue <= 0 {
		return ""
	}
	eighths := int(math.Round(value / maxValue * float64(width) * 8))
	if value > 0 && eighths == 0 {
		eighths = 1
	}
	partial := []string{"", "▏", "▎", "▍", "▌", "▋", "▊", "▉"}
	return strings.Repeat("█", eighths/8) + partial[eighths%8]
}

// [TAMPILAN] printBarChart: Menampilkan grafik batang running time di terminal.
//
// I.S. : results tidak kosong
// F.S. : Grafik batang tampil (maksimal 12 ukuran)
// Parameter:
//   - results : data running time
//
// Library: fmt (Println, Sprintf, Printf)
func printBarChart(results []Result) {
	maxUS := 0.0
	for _, r := range results {
		maxUS = max(maxUS, r.RecursiveUS, r.IterativeUS)
	}

	const barWidth = 44
	fmt.Println()
	fmt.Println(indent + paint(bold, "Grafik running time") + paint(dim, "  (skala sama untuk semua ukuran)"))
	fmt.Println(indent + paint(orange, "█ Rekursif") + "   " + paint(blue, "█ Iteratif"))
	shown := results
	if len(results) > 12 {
		shown = make([]Result, 0, 12)
		for i := 0; i < 12; i++ {
			shown = append(shown, results[i*(len(results)-1)/11])
		}
		fmt.Println(indent + paint(dim, fmt.Sprintf("Menampilkan 12 dari %d ukuran; lengkapnya di tabel dan SVG.", len(results))))
	}
	for _, r := range shown {
		fmt.Println()
		fmt.Println(indent + paint(bold, fmt.Sprintf("n = %d", r.N)))
		fmt.Printf("%s  %s %s %s µs\n", indent, paint(orange, "R"),
			paint(orange, padRight(bar(r.RecursiveUS, maxUS, barWidth), barWidth)), formatMicro(r.RecursiveUS))
		fmt.Printf("%s  %s %s %s µs\n", indent, paint(blue, "I"),
			paint(blue, padRight(bar(r.IterativeUS, maxUS, barWidth), barWidth)), formatMicro(r.IterativeUS))
	}
	fmt.Println()
}

// [TAMPILAN] showProgress: Menampilkan progress bar saat pengukuran.
//
// I.S. : Pengukuran sedang berjalan
// F.S. : Baris progres diperbarui
// Parameter:
//   - done : ukuran ke berapa
//   - total : banyak ukuran
//   - n : ukuran saat ini
//
// Library: fmt (Sprintf, Print, Println); strings (Repeat)
func showProgress(done, total, n int) {
	const width = 24
	filled := done * width / total
	line := fmt.Sprintf("%sMengukur  %s%s  %d/%d  n = %d", indent,
		paint(cyan, strings.Repeat("█", filled)), strings.Repeat("░", width-filled), done, total, n)
	if isTerminal {
		fmt.Print("\r" + padRight(line, 72))
	} else {
		fmt.Println(line)
	}
}

// [TAMPILAN] clearProgress: Menghapus baris progress bar.
//
// I.S. : Baris progres mungkin masih tampil
// F.S. : Baris progres terhapus di terminal
// Parameter: tidak ada
//
// Library: fmt (Print); strings (Repeat)
func clearProgress() {
	if isTerminal {
		fmt.Print("\r" + strings.Repeat(" ", 72) + "\r")
	}
}

// ------------------------------------------------------------ Menu

type Algorithm struct {
	Name  string
	Color string
	Sort  func([]Movie) []Movie
}

// [MENU] Label: Mengembalikan nama algoritma yang sudah diberi warna.
//
// I.S. : a berisi nama dan warna algoritma
// F.S. : Mengembalikan nama berwarna
// Parameter:
//   - a : algoritma yang dipilih
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func (a Algorithm) Label() string {
	return paint(a.Color, a.Name)
}

// [MENU] prompt: Menampilkan pertanyaan dan membaca satu baris input pengguna.
//
// I.S. : Menunggu input pengguna
// F.S. : Mengembalikan teks input dan true, atau false bila input habis
// Parameter:
//   - text : pertanyaan yang ditampilkan
//
// Library: fmt (Print); os (Stdin); strings (TrimSpace)
func prompt(text string) (string, bool) {
	fmt.Print(text)

	var line []byte
	oneByte := make([]byte, 1)
	for {
		n, err := os.Stdin.Read(oneByte)
		if n == 1 && oneByte[0] == '\n' {
			break
		}
		if n == 1 {
			line = append(line, oneByte[0])
		}
		if err != nil {
			if len(line) == 0 {
				return "", false
			}
			break
		}
	}
	return strings.TrimSpace(string(line)), true
}

// [MENU] pause: Menunggu pengguna menekan Enter sebelum kembali ke menu.
//
// I.S. : Hasil sedang tampil
// F.S. : Pengguna sudah menekan Enter
// Parameter: tidak ada
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func pause() {
	prompt(indent + paint(dim, "Tekan Enter untuk kembali ke menu..."))
}

// [MENU] askAlgorithm: Meminta pengguna memilih iteratif atau rekursif.
//
// I.S. : Algoritma belum dipilih
// F.S. : Mengembalikan algoritma dan true, atau false bila kembali
// Parameter: tidak ada
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func askAlgorithm() (Algorithm, bool) {
	printBox("LANGKAH: PILIH CARA MENGURUTKAN", []string{
		paint(bold+blue, "[1]") + "  Iteratif  " + paint(dim, "memakai perulangan"),
		paint(bold+orange, "[2]") + "  Rekursif  " + paint(dim, "fungsi memanggil dirinya sendiri"),
		paint(bold+cyan, "[0]") + "  Kembali ke menu",
		paint(dim, "Keduanya Merge Sort, jadi urutan hasilnya sama."),
	})
	for {
		choice, ok := prompt(inputLabel("Ketik 1, 2, atau 0"))
		if !ok {
			return Algorithm{}, false
		}
		switch choice {
		case "0":
			return Algorithm{}, false
		case "1":
			return Algorithm{Name: "Iteratif (bottom-up)", Color: blue, Sort: mergeSortIterative}, true
		case "2":
			return Algorithm{Name: "Rekursif (top-down)", Color: orange, Sort: mergeSortRecursive}, true
		}
		printError("Pilihan tidak valid, ketik 1, 2, atau 0.")
	}
}

// [MENU] askSize: Meminta satu ukuran input n yang valid.
//
// I.S. : maxN >= 1
// F.S. : Mengembalikan n valid dan true, atau false bila kembali
// Parameter:
//   - maxN : jumlah film tersedia
//
// Library: fmt (Println, Sprintf); strconv (Atoi)
func askSize(maxN int) (int, bool) {
	fmt.Println()
	def := min(1000, maxN)
	printInfo(fmt.Sprintf("Berapa film yang mau diurutkan? Boleh 1 sampai %d.", maxN))
	printInfo(fmt.Sprintf("Tekan Enter saja untuk %d film, atau ketik 0 untuk kembali.", def))
	for {
		text, ok := prompt(inputLabel("Jumlah film"))
		if !ok || text == "0" {
			return 0, false
		}
		if text == "" {
			return def, true
		}
		n, err := strconv.Atoi(text)
		if err == nil && n >= 1 && n <= maxN {
			return n, true
		}
		printError(fmt.Sprintf("Ketik angka bulat 1 sampai %d, tanpa titik.", maxN))
	}
}

// [MENU] parseSizes: Mengubah teks daftar ("1,10,20") atau rentang awal:akhir:langkah
// ("100:1000:100") menjadi daftar ukuran.
//
// I.S. : text diketik pengguna
// F.S. : Mengembalikan daftar ukuran naik, atau error
// Parameter:
//   - text : daftar atau rentang ukuran
//   - maxN : batas ukuran
//
// Library: fmt (Errorf); strings (Split, TrimSpace); strconv (Atoi)
func parseSizes(text string, maxN int) ([]int, error) {
	var sizes []int
	add := func(n int) error {
		if n < 1 || n > maxN {
			return fmt.Errorf("ukuran %d di luar rentang 1-%d", n, maxN)
		}
		if len(sizes) > 0 && n <= sizes[len(sizes)-1] {
			return fmt.Errorf("ukuran harus berurutan naik (%d muncul setelah %d)", n, sizes[len(sizes)-1])
		}
		if len(sizes) >= 200 {
			return fmt.Errorf("maksimal 200 ukuran sekali jalan")
		}
		sizes = append(sizes, n)
		return nil
	}

	for _, part := range strings.Split(text, ",") {
		part = strings.TrimSpace(part)
		fields := strings.Split(part, ":")
		values := make([]int, len(fields))
		for i, field := range fields {
			n, err := strconv.Atoi(strings.TrimSpace(field))
			if err != nil {
				return nil, fmt.Errorf("%q bukan angka atau rentang", part)
			}
			values[i] = n
		}
		switch len(values) {
		case 1:
			if err := add(values[0]); err != nil {
				return nil, err
			}
		case 3:
			start, end, step := values[0], values[1], values[2]
			if step < 1 || start < 1 || end < start || end > maxN {
				return nil, fmt.Errorf("rentang %q tidak valid (awal:akhir:langkah, maks %d)", part, maxN)
			}
			for n := start; n <= end; n += step {
				if err := add(n); err != nil {
					return nil, err
				}
				if step > end-n {
					break
				}
			}
		default:
			return nil, fmt.Errorf("format %q salah, pakai awal:akhir:langkah", part)
		}
	}
	return sizes, nil
}

// [MENU] defaultSizes: Menyediakan daftar ukuran input bawaan.
//
// I.S. : maxN >= 1
// F.S. : Mengembalikan daftar ukuran bawaan sampai maxN
// Parameter:
//   - maxN : jumlah film tersedia
//
// Library: - (tanpa library, hanya fitur bawaan Go)
func defaultSizes(maxN int) []int {
	var sizes []int
	for _, n := range []int{1, 10, 20, 50, 100, 200, 500, 1000, 2000, 5000, 10000, 20000} {
		if n <= maxN {
			sizes = append(sizes, n)
		}
	}
	if sizes[len(sizes)-1] != maxN {
		sizes = append(sizes, maxN)
	}
	return sizes
}

// [MENU] menuSortOnce: Menu 1: menjalankan sorting dengan algoritma dan n pilihan
// pengguna. Mengembalikan false bila pengguna memilih kembali.
//
// I.S. : Data film sudah dimuat
// F.S. : Hasil tampil (true), atau kembali ke menu (false)
// Parameter:
//   - movies : seluruh data film
//
// Library: fmt (Println, Sprintf)
func menuSortOnce(movies []Movie) bool {
	screen("Coba urutkan film")
	algorithm, ok := askAlgorithm()
	if !ok {
		return false
	}
	n, ok := askSize(len(movies))
	if !ok {
		return false
	}

	input := movies[:n]
	sorted := algorithm.Sort(input)
	averageUS := measure(algorithm.Sort, input)

	fmt.Println()
	printBox("HASIL SORTING", []string{
		padRight("Algoritma", 17) + algorithm.Label(),
		padRight("Ukuran input", 17) + fmt.Sprintf("%d film", n),
		padRight("Waktu rata-rata", 17) + paint(bold, formatMicro(averageUS)+" µs") + paint(dim, "  (terbaik dari 5 kelompok)"),
	})
	fmt.Println()
	printInfo(fmt.Sprintf("%d film teratas setelah diurutkan:", min(10, len(sorted))))
	printTopMovies(sorted, 10)
	return true
}

// [MENU] askSizes: Meminta beberapa ukuran input, diulang sampai valid.
//
// I.S. : maxN >= 1
// F.S. : Mengembalikan daftar ukuran dan true, atau false bila kembali
// Parameter:
//   - maxN : jumlah film tersedia
//
// Library: fmt (Sprintf)
func askSizes(maxN int) ([]int, bool) {
	defaults := defaultSizes(maxN)
	printBox("LANGKAH: PILIH JUMLAH FILM YANG DIUJI", []string{
		paint(bold, "Paling mudah: langsung tekan Enter."),
		paint(dim, fmt.Sprintf("Diuji %d ukuran, dari 1 sampai %d film.", len(defaults), maxN)),
		"",
		"Atau tentukan sendiri:",
		"  10,100,1000     " + paint(dim, "tiga ukuran, dari kecil ke besar"),
		"  100:1000:100    " + paint(dim, "dari 100 sampai 1000, naik 100"),
		"  0               " + paint(dim, "kembali ke menu"),
	})
	for {
		text, ok := prompt(inputLabel("Ukuran (Enter = otomatis)"))
		switch {
		case !ok || text == "0":
			return nil, false
		case text == "":
			return defaults, true
		}
		sizes, err := parseSizes(text, maxN)
		if err == nil {
			return sizes, true
		}
		printError("Input tidak valid: " + err.Error())
	}
}

// [MENU] menuBenchmark: Menu 2: membandingkan iteratif dan rekursif, menampilkan tabel
// dan grafik, lalu menyimpan CSV dan SVG.
//
// I.S. : Data film sudah dimuat
// F.S. : Perbandingan tampil dan file tersimpan, atau pesan gagal; false bila kembali
// Parameter:
//   - movies : seluruh data film
//
// Library: fmt (Println)
func menuBenchmark(movies []Movie) bool {
	screen("Bandingkan kecepatan")
	sizes, ok := askSizes(len(movies))
	if !ok {
		return false
	}

	fmt.Println()
	results, err := runBenchmark(movies, sizes, showProgress)
	clearProgress()
	if err != nil {
		printError("Gagal: " + err.Error())
		return true
	}

	printResultsTable(results)
	fmt.Println()
	printSummary(results)
	printBarChart(results)

	if err := saveResultsCSV("running_time_results.csv", results); err != nil {
		printError("Gagal menyimpan CSV: " + err.Error())
		return true
	}
	recursive := Series{Name: "Rekursif (top-down)", Color: "#d1432b"}
	iterative := Series{Name: "Iteratif (bottom-up)", Color: "#1f6fb5"}
	for _, r := range results {
		recursive.Values = append(recursive.Values, r.RecursiveUS)
		iterative.Values = append(iterative.Values, r.IterativeUS)
	}
	err = saveSVG("running_time_chart.svg", "Running Time Merge Sort: Iteratif vs Rekursif", sizes, []Series{recursive, iterative})
	if err != nil {
		printError("Gagal menyimpan grafik: " + err.Error())
		return true
	}
	printSuccess("Tersimpan: running_time_results.csv dan running_time_chart.svg")
	return true
}

// [MENU] menuCases: Menu 3: menguji kasus terbaik, rata-rata, dan terburuk, lalu
// menyimpan CSV dan SVG.
//
// I.S. : Data film sudah dimuat
// F.S. : Hasil tiga kasus tampil dan tersimpan, atau pesan gagal; false bila kembali
// Parameter:
//   - movies : seluruh data film
//
// Library: fmt (Println, Sprintf); strconv (Itoa)
func menuCases(movies []Movie) bool {
	screen("Uji susunan data")
	printInfo("Terbaik/terburuk = data disusun ulang agar perbandingan minimum/maksimum.")
	printInfo("Rata-rata = data apa adanya (urut movieId), bukan rata-rata semua susunan.")
	fmt.Println()
	sizes, ok := askSizes(len(movies))
	if !ok {
		return false
	}

	algorithms := []struct {
		name, color string
		dashed      bool
		sort        func([]Movie) []Movie
		split       func(int) int
	}{
		{"Iteratif", "", false, mergeSortIterative, splitIterative},
		{"Rekursif", "", true, mergeSortRecursive, splitRecursive},
	}
	cases := []struct{ name, color string }{
		{"Terbaik", "#2e8b57"}, {"Rata-rata", "#1f6fb5"}, {"Terburuk", "#d1432b"},
	}
	series := make([]Series, 0, len(algorithms)*len(cases))
	for _, a := range algorithms {
		for _, c := range cases {
			series = append(series, Series{Name: a.name + " - " + c.name, Color: c.color, Dashed: a.dashed})
		}
	}

	var rows [][]string
	var records [][]string
	fmt.Println()
	for i, n := range sizes {
		showProgress(i+1, len(sizes), n)
		sorted := mergeSortIterative(movies[:n])
		for c, testCase := range cases {
			row := []string{strconv.Itoa(n), testCase.name}
			record := []string{strconv.Itoa(n), testCase.name}
			var counts []string
			for a, algorithm := range algorithms {
				input := movies[:n]
				switch c {
				case 0:
					input = bestCase(sorted, algorithm.split)
				case 2:
					input = worstCase(sorted, algorithm.split)
				}
				if !sameOrder(algorithm.sort(input), sorted) {
					clearProgress()
					printError(fmt.Sprintf("Hasil sorting tidak valid pada n = %d", n))
					return true
				}
				us := measure(algorithm.sort, input)
				_, comparisons := countComparisons(input, algorithm.split)
				series[a*len(cases)+c].Values = append(series[a*len(cases)+c].Values, us)
				row = append(row, formatMicro(us))
				counts = append(counts, strconv.Itoa(comparisons))
				record = append(record, fmt.Sprintf("%.3f", us))
			}
			rows = append(rows, append(row, counts...))
			records = append(records, append(record, counts...))
		}
	}
	clearProgress()

	renderTable([]column{
		{"n", true}, {"Kasus", false}, {"Iter (µs)", true}, {"Rek (µs)", true},
		{"Banding I", true}, {"Banding R", true},
	}, rows)
	printInfo("Banding = jumlah perbandingan elemen (I = iteratif, R = rekursif).")

	header := []string{"n", "kasus", "iteratif_us", "rekursif_us", "perbandingan_iteratif", "perbandingan_rekursif"}
	if err := writeCSV("case_results.csv", append([][]string{header}, records...)); err != nil {
		printError("Gagal menyimpan CSV: " + err.Error())
		return true
	}
	if err := saveSVG("case_chart.svg", "Merge Sort: Kasus Terbaik, Rata-rata, Terburuk", sizes, series); err != nil {
		printError("Gagal menyimpan grafik: " + err.Error())
		return true
	}
	printSuccess("Tersimpan: case_results.csv dan case_chart.svg")
	return true
}

// [DATA / FILE] writeCSV: Menulis baris-baris data ke file CSV.
//
// I.S. : records berisi baris data
// F.S. : File CSV tertulis, atau mengembalikan error
// Parameter:
//   - path : nama file hasil
//   - records : baris dan kolom data
//
// Library: os (Create); encoding/csv (NewWriter)
func writeCSV(path string, records [][]string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return csv.NewWriter(file).WriteAll(records)
}

// [MENU] menuSaveCSV: Menu 4: mengurutkan seluruh film dan menyimpannya ke CSV.
//
// I.S. : Data film sudah dimuat
// F.S. : File terurut tersimpan atau pesan gagal; false bila kembali
// Parameter:
//   - movies : seluruh data film
//
// Library: time (Now, Since); fmt (Println, Sprintf)
func menuSaveCSV(movies []Movie) bool {
	screen("Simpan ke file")
	algorithm, ok := askAlgorithm()
	if !ok {
		return false
	}

	start := time.Now()
	sorted := algorithm.Sort(movies)
	elapsed := time.Since(start)
	if !isSorted(sorted) {
		printError("Verifikasi urutan gagal.")
		return true
	}

	const path = "film_sorted_by_avg_rating_go.csv"
	if err := saveCSV(path, sorted); err != nil {
		printError("Gagal menyimpan: " + err.Error())
		return true
	}

	fmt.Println()
	printBox("HASIL", []string{
		padRight("Algoritma", 17) + algorithm.Label(),
		padRight("Jumlah film", 17) + fmt.Sprintf("%d", len(sorted)),
		padRight("Waktu sorting", 17) + fmt.Sprintf("%.2f ms", float64(elapsed.Nanoseconds())/1e6),
		padRight("File hasil", 17) + path,
	})
	fmt.Println()
	printSuccess("Verifikasi urutan lolos, file CSV tersimpan.")
	return true
}

// [MENU] screen: Membersihkan layar dan menampilkan judul halaman.
//
// I.S. : Layar berisi tampilan sebelumnya
// F.S. : Layar berganti dengan judul halaman baru
// Parameter:
//   - title : judul halaman
//
// Library: fmt (Println); strings (Repeat)
func screen(title string) {
	clearScreen()
	fmt.Println()
	fmt.Println(indent + paint(dim, "Menu utama › ") + paint(bold+cyan, title))
	fmt.Println(indent + paint(dim, strings.Repeat("─", boxWidth)))
	fmt.Println()
}

// [MENU] printMenu: Menampilkan daftar menu utama.
//
// I.S. : Menu belum tampil
// F.S. : Daftar menu utama tampil
// Parameter: tidak ada
//
// Library: fmt (Println)
func printMenu() {
	item := func(key, title string) string { return paint(bold+cyan, "["+key+"]") + "  " + paint(bold, title) }
	note := func(text string) string { return "     " + paint(dim, text) }
	fmt.Println()
	printBox("MENU UTAMA - ketik angka lalu tekan Enter", []string{
		item("1", "Coba urutkan film"),
		note("Pilih algoritma, lalu lihat 10 film teratas"),
		item("2", "Bandingkan kecepatan  (mulai dari sini)"),
		note("Iteratif vs rekursif: tabel dan grafik waktu"),
		item("3", "Uji susunan data"),
		note("Kecepatan saat data paling mudah dan paling sulit"),
		item("4", "Simpan semua film terurut ke file"),
		note("Hasilnya file CSV, bisa dibuka di Excel"),
		item("5", "Panduan"),
		note("Penjelasan istilah dan cara pakai"),
		item("0", "Keluar"),
	})
}

// [MENU] main: Titik awal program: memuat data lalu menjalankan perulangan menu utama.
//
// I.S. : Program baru dijalankan, data belum dimuat
// F.S. : Program selesai saat pengguna keluar, atau berhenti bila data gagal dimuat
// Parameter: tidak ada
//
// Library: os (Args, Exit); fmt (Println)
func main() {
	dataDir := "."
	if len(os.Args) > 1 {
		dataDir = os.Args[1]
	}
	setupTerminal()

	clearScreen()
	fmt.Println()
	printInfo("Memuat data (movie.csv dan rating.csv), mohon tunggu...")
	movies, totalRatings, err := loadMovies(dataDir)
	if err != nil {
		printError("Gagal memuat data: " + err.Error())
		printInfo("Taruh movie.csv dan rating.csv di folder ini, atau jalankan: go run main.go <folder_data>")
		os.Exit(1)
	}

	message := ""
	for {
		clearScreen()
		fmt.Println()
		printBanner(len(movies), totalRatings)
		printMenu()
		if message != "" {
			printError(message)
			message = ""
		}

		choice, ok := prompt(inputLabel("Pilih menu [0-5]"))
		if !ok {
			return
		}
		shown := false
		switch choice {
		case "1":
			shown = menuSortOnce(movies)
		case "2":
			shown = menuBenchmark(movies)
		case "3":
			shown = menuCases(movies)
		case "4":
			shown = menuSaveCSV(movies)
		case "5":
			shown = menuGuide()
		case "0":
			fmt.Println()
			printSuccess("Terima kasih, sampai jumpa!")
			return
		default:
			message = "Menu tidak valid, ketik angka 0 sampai 5."
		}
		if shown {
			fmt.Println()
			pause()
		}
	}
}
