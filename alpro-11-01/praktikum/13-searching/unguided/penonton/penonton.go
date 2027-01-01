package main

import "fmt"

const NMAX int = 100

type Penonton struct {
	ID, NomorKursi int
	Nama           string
}

type arrPenonton [NMAX]Penonton

func main() {
	var data arrPenonton
	var n, q, cari, idx int

	// 1. Membaca banyaknya penonton (N) dan mengisi data penonton
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].ID, &data[i].Nama, &data[i].NomorKursi)
	}

	// 2. Mengurutkan data penonton berdasarkan NomorKursi (ascending) dengan Selection Sort
	selectionSortKursi(&data, n)

	// 3. Menampilkan daftar penonton yang sudah terurut
	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", data[i].NomorKursi, data[i].Nama, data[i].ID)
	}

	// 4. Membaca banyaknya pertanyaan (Q) dan mencari tiap nomor kursi dengan Binary Search
	fmt.Scan(&q)
	fmt.Println("=== HASIL PENCARIAN ===")
	for i := 0; i < q; i++ {
		fmt.Scan(&cari)
		idx = cariKursi(data, n, cari)

		if idx != -1 {
			fmt.Printf("Kursi %d ditempati %s\n", cari, data[idx].Nama)
		} else {
			fmt.Printf("Kursi %d kosong\n", cari)
		}
	}
}

// Procedure Selection Sort ascending berdasarkan NomorKursi
// Parameter T menggunakan pointer (*arrPenonton) karena bersifat in/out
func selectionSortKursi(T *arrPenonton, n int) {
	var i, j, idxMin int
	var temp Penonton

	for i = 1; i <= n-1; i++ {
		idxMin = i - 1
		for j = i; j < n; j++ {
			if T[idxMin].NomorKursi > T[j].NomorKursi {
				idxMin = j
			}
		}
		// Tukar (swap) seluruh struct Penonton
		temp = T[idxMin]
		T[idxMin] = T[i-1]
		T[i-1] = temp
	}
}

// Function Binary Search berdasarkan NomorKursi pada array terurut menaik
// Mengembalikan indeks jika ditemukan, atau -1 jika kursi kosong
func cariKursi(T arrPenonton, n, k int) int {
	var kiri, kanan, tengah, ketemu int

	kiri = 0
	kanan = n - 1
	ketemu = -1

	for kiri <= kanan && ketemu == -1 {
		tengah = (kiri + kanan) / 2
		if T[tengah].NomorKursi == k {
			ketemu = tengah
		} else if T[tengah].NomorKursi < k {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	return ketemu
}
