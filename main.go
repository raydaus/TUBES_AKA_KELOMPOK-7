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

func (m Movie) Average() float64 {
	return m.RatingSum / float64(m.RatingCount)
}

// Urutan: rata-rata menurun, jumlah rating menurun, lalu movieId menaik.
func comesBefore(a, b Movie) bool {
	if a.Average() != b.Average() {
		return a.Average() > b.Average()
	}
	if a.RatingCount != b.RatingCount {
		return a.RatingCount > b.RatingCount
	}
	return a.ID <= b.ID
}

// Algoritma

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

// Buffer dialokasikan sekali agar perbandingan dengan versi iteratif adil.
func mergeSortRecursive(movies []Movie) []Movie {
	result := make([]Movie, len(movies))
	copy(result, movies)
	buffer := make([]Movie, len(movies))
	copy(buffer, movies)
	sortInto(buffer, result)
	return result
}

// Peran src dan dst bertukar di tiap tingkat rekursi.
func sortInto(src, dst []Movie) {
	if len(dst) <= 1 {
		return
	}
	middle := len(dst) / 2
	sortInto(dst[:middle], src[:middle])
	sortInto(dst[middle:], src[middle:])
	merge(dst[:0], src[:middle], src[middle:])
}

// Bottom-up: menggabungkan blok berukuran 1, 2, 4, dst.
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

// Kasus uji

func splitRecursive(n int) int { return n / 2 }

// Pangkat 2 terbesar yang lebih kecil dari n.
func splitIterative(n int) int {
	width := 1
	for width*2 < n {
		width *= 2
	}
	return width
}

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

// Bagi elemen berselang-seling agar tiap merge butuh n-1 perbandingan.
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

// Data

func loadTitles(path string) (map[int]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.LazyQuotes = true // sebagian judul memakai tanda kutip tidak standar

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

// Pengukuran

type Result struct {
	N           int
	RecursiveUS float64
	IterativeUS float64
}

// Ambil rata-rata tercepat (µs) dari 5 batch untuk menekan noise.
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

func isSorted(movies []Movie) bool {
	for i := 1; i < len(movies); i++ {
		if !comesBefore(movies[i-1], movies[i]) {
			return false
		}
	}
	return true
}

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

type Series struct {
	Name   string
	Color  string
	Dashed bool
	Values []float64
}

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

// Tampilan

const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	dim    = "\033[2m"
	red    = "\033[31m"
	green  = "\033[32m"
	cyan   = "\033[36m"
	orange = "\033[38;5;209m" // rekursif
	blue   = "\033[38;5;39m"  // iteratif
)

const (
	indent   = "  "
	boxWidth = 66
)

var (
	isTerminal bool
	useColor   bool
)

func setupTerminal() {
	info, err := os.Stdout.Stat()
	isTerminal = err == nil && info.Mode()&os.ModeCharDevice != 0
	useColor = (isTerminal && os.Getenv("NO_COLOR") == "") || os.Getenv("FORCE_COLOR") != ""
}

func paint(color, text string) string {
	if !useColor {
		return text
	}
	return color + text + reset
}

func clearScreen() {
	if useColor && isTerminal {
		fmt.Print("\033[H\033[2J")
	}
}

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

func padRight(text string, width int) string {
	return text + strings.Repeat(" ", max(0, width-visibleWidth(text)))
}

func padLeft(text string, width int) string {
	return strings.Repeat(" ", max(0, width-visibleWidth(text))) + text
}

func centered(text string, width int) string {
	space := max(0, width-visibleWidth(text))
	return strings.Repeat(" ", space/2) + text + strings.Repeat(" ", space-space/2)
}

func truncate(text string, width int) string {
	runes := []rune(text)
	if len(runes) <= width {
		return text
	}
	return string(runes[:width-1]) + "…"
}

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

func formatMicro(value float64) string {
	if value < 1 {
		return fmt.Sprintf("%.3f", value)
	}
	return fmt.Sprintf("%.2f", value)
}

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

func printBox(title string, lines []string) {
	fill := boxWidth - 5 - visibleWidth(title)
	fmt.Println(indent + "┌─ " + paint(bold, title) + " " + strings.Repeat("─", fill) + "┐")
	for _, line := range lines {
		fmt.Println(indent + "│ " + padRight(line, boxWidth-4) + " │")
	}
	fmt.Println(indent + "└" + strings.Repeat("─", boxWidth-2) + "┘")
}

func printError(text string)   { fmt.Println(indent + paint(red, "✗ "+text)) }
func printSuccess(text string) { fmt.Println(indent + paint(green, "✓ "+text)) }
func printInfo(text string)    { fmt.Println(indent + paint(dim, text)) }

func inputLabel(text string) string {
	return indent + paint(cyan, "›") + " " + text + ": "
}

type column struct {
	header     string
	alignRight bool
}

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

func perNLogN(us float64, n int) string {
	if n < 2 {
		return "-"
	}
	return fmt.Sprintf("%.2f", us*1000/(float64(n)*math.Log2(float64(n))))
}

func fasterLabel(r Result) string {
	if r.N < 2 || r.RecursiveUS <= 0 || r.IterativeUS <= 0 {
		return "-"
	}
	if r.RecursiveUS >= r.IterativeUS {
		return paint(blue, fmt.Sprintf("Iteratif %.2f×", r.RecursiveUS/r.IterativeUS))
	}
	return paint(orange, fmt.Sprintf("Rekursif %.2f×", r.IterativeUS/r.RecursiveUS))
}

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

func clearProgress() {
	if isTerminal {
		fmt.Print("\r" + strings.Repeat(" ", 72) + "\r")
	}
}

// Menu

type Algorithm struct {
	Name  string
	Color string
	Sort  func([]Movie) []Movie
}

func (a Algorithm) Label() string {
	return paint(a.Color, a.Name)
}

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

func pause() {
	prompt(indent + paint(dim, "Tekan Enter untuk kembali ke menu..."))
}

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

func writeCSV(path string, records [][]string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return csv.NewWriter(file).WriteAll(records)
}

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

func screen(title string) {
	clearScreen()
	fmt.Println()
	fmt.Println(indent + paint(dim, "Menu utama › ") + paint(bold+cyan, title))
	fmt.Println(indent + paint(dim, strings.Repeat("─", boxWidth)))
	fmt.Println()
}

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