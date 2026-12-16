package main

import "fmt"

const NMAX int = 999

type player struct {
	nickname string
	score    int
}

type tabPlayer [NMAX]player

func rataRata(T tabPlayer, n int) float64 {
	if n <= 0 {
		return 0
	}
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].score
	}
	return float64(total) / float64(n)
}

func idxTertinggi(T tabPlayer, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		if T[i].score > T[idxMax].score {
			idxMax = i
		}
	}
	return idxMax
}

func hitungDiAtas(T tabPlayer, n int, batas float64) int {
	count := 0
	for i := 0; i < n; i++ {
		if float64(T[i].score) > batas {
			count++
		}
	}
	return count
}

func main() {
	var T tabPlayer
	var n int

	fmt.Scan(&n)
	if n < 1 {
		return
	}
	if n > NMAX {
		n = NMAX
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nickname, &T[i].score)
	}

	rerata := rataRata(T, n)
	idxBest := idxTertinggi(T, n)
	diAtas := hitungDiAtas(T, n, rerata)

	fmt.Printf("Rata-rata skor: %.2f\n", rerata)
	fmt.Printf("Player terbaik: %s (%d)\n", T[idxBest].nickname, T[idxBest].score)
	fmt.Printf("Jumlah player di atas rata-rata: %d\n", diAtas)
}
