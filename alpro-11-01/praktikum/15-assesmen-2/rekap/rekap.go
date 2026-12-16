package main

import "fmt"

const NMAX = 100

type nilaiMhs struct {
	nim   int
	nilai int
	grade string
}

type tabNilai [NMAX]nilaiMhs

func tentukanGrade(nilai int) string {
	if nilai >= 80 {
		return "A"
	} else if nilai >= 70 {
		return "B"
	} else if nilai >= 60 {
		return "C"
	} else if nilai >= 50 {
		return "D"
	}
	return "E"
}

func inputData(T *tabNilai, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nim, &T[i].nilai)
		T[i].grade = tentukanGrade(T[i].nilai)
	}
}

func selectionSortNilaiAsc(T *tabNilai, n int) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if T[j].nilai < T[idxMin].nilai || (T[j].nilai == T[idxMin].nilai && T[j].nim < T[idxMin].nim) {
				idxMin = j
			}
		}
		T[i], T[idxMin] = T[idxMin], T[i]
	}
}

func cetakRekap(T tabNilai, n int) {
	fmt.Println("Rekap Nilai UTS")
	for i := 0; i < n; i++ {
		fmt.Printf("%d %d (%s)\n", T[i].nim, T[i].nilai, T[i].grade)
	}
}

func sequentialSearchNIM(T tabNilai, n int, nimCari int) int {
	for i := 0; i < n; i++ {
		if T[i].nim == nimCari {
			return i
		}
	}
	return -1
}

func prosesQuery(T tabNilai, n int, q int) {
	fmt.Println("Hasil Pencarian")
	var nimCari int
	for i := 0; i < q; i++ {
		fmt.Scan(&nimCari)
		idx := sequentialSearchNIM(T, n, nimCari)
		if idx != -1 {
			fmt.Printf("NIM %d: Nilai %d Grade %s\n", nimCari, T[idx].nilai, T[idx].grade)
		} else {
			fmt.Printf("NIM %d: Tidak ditemukan\n", nimCari)
		}
	}
}

func main() {
	var n, q int
	if _, err := fmt.Scan(&n, &q); err != nil {
		return
	}

	var T tabNilai
	inputData(&T, n)
	selectionSortNilaiAsc(&T, n)
	cetakRekap(T, n)
	prosesQuery(T, n, q)
}
