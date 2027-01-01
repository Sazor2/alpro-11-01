package main

import "fmt"

const NMAX int = 100

type Peserta struct {
	id, nama string
	nilai    int
	durasi   int
}

type TabPeserta [NMAX]Peserta

func lebihBaik(a, b Peserta) bool {
	if a.nilai != b.nilai {
		return a.nilai > b.nilai
	}
	return a.durasi < b.durasi
}

func selectionSortPeserta(T *TabPeserta, n int) {
	for i := 1; i <= n-1; i++ {
		idxBest := i - 1
		for j := i; j < n; j++ {
			if lebihBaik(T[j], T[idxBest]) {
				idxBest = j
			}
		}
		T[i-1], T[idxBest] = T[idxBest], T[i-1]
	}
}

func cariID(T TabPeserta, n int, id string) int {
	for i := 0; i < n; i++ {
		if T[i].id == id {
			return i
		}
	}
	return -1
}

func main() {
	var T TabPeserta
	var n int
	var targetID string

	fmt.Scan(&n)
	if n < 1 {
		return
	}
	if n > NMAX {
		n = NMAX
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}
	fmt.Scan(&targetID)

	selectionSortPeserta(&T, n)

	fmt.Println("Data setelah diurutkan:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
	}

	idx := cariID(T, n, targetID)
	if idx != -1 {
		fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n", T[idx].id, T[idx].nama, idx+1)
	} else {
		fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", targetID)
	}
}
