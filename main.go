// go run main.go [data_dir] [output_file.csv]
package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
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

// average decending, jumlah rating decending, dan movieId menaik.
func comesBefore(a, b Movie) bool {
	if a.Average() != b.Average() {
		return a.Average() > b.Average()
	}
	if a.RatingCount != b.RatingCount {
		return a.RatingCount > b.RatingCount
	}
	return a.ID <= b.ID
}

func mergeSort(movies []Movie) []Movie {
	if len(movies) <= 1 {
		return movies
	}

	middle := len(movies) / 2
	left := mergeSort(movies[:middle])
	right := mergeSort(movies[middle:])
	return merge(left, right)
}

func merge(left, right []Movie) []Movie {
	result := make([]Movie, 0, len(left)+len(right))
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		if comesBefore(left[i], right[j]) {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	return result
}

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

func verifySorted(movies []Movie, expectedTotal int) error {
	total := 0
	for i, movie := range movies {
		total += movie.RatingCount
		if i > 0 && !comesBefore(movies[i-1], movie) {
			return fmt.Errorf("urutan salah di indeks %d (movieId %d)", i, movie.ID)
		}
	}
	if total != expectedTotal {
		return fmt.Errorf("total rating %d tidak sama dengan %d baris yang dibaca", total, expectedTotal)
	}
	return nil
}

func checkError(message string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", message, err)
		os.Exit(1)
	}
}

func printMovie(rank int, m Movie) {
	fmt.Printf("%6d  %7d  %-62.62s  %.4f  %6d\n", rank, m.ID, m.Title, m.Average(), m.RatingCount)
}

func main() {
	dataDir := "."
	outputPath := "film_sorted_by_avg_rating_go.csv"
	if len(os.Args) > 1 {
		dataDir = os.Args[1]
	}
	if len(os.Args) > 2 {
		outputPath = os.Args[2]
	}

	titles, err := loadTitles(dataDir + "/movie.csv")
	checkError("gagal membaca movie.csv", err)
	movieStats, totalRatings, err := loadRatings(dataDir + "/rating.csv")
	checkError("gagal membaca rating.csv", err)
	fmt.Printf("Film di movie.csv       : %d\n", len(titles))
	fmt.Printf("Film yang punya rating  : %d\n", len(movieStats))
	fmt.Printf("Total rating dibaca     : %d\n", totalRatings)

	movies := make([]Movie, 0, len(movieStats))
	for id, movie := range movieStats {
		title, found := titles[id]
		if !found {
			title = "(tanpa judul)"
		}
		movie.Title = title
		movies = append(movies, *movie)
	}

	movies = mergeSort(movies)
	checkError("verifikasi urutan gagal", verifySorted(movies, totalRatings))
	fmt.Println("Verifikasi urutan       : OK")

	checkError("gagal menulis "+outputPath, saveCSV(outputPath, movies))
	fmt.Println("Tersimpan:", outputPath)

	fmt.Println("\nTop 15:")
	for i := 0; i < 15 && i < len(movies); i++ {
		printMovie(i+1, movies[i])
	}
	fmt.Println("\nBottom 5:")
	for i := len(movies) - 5; i < len(movies); i++ {
		if i >= 0 {
			printMovie(i+1, movies[i])
		}
	}
}