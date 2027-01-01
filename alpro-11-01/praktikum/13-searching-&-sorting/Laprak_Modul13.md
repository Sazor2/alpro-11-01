# <h1 align="center">Laporan Praktikum Modul 13 - Searching & Sorting</h1>
<p align="center">Nabil Aqbar Kurniawijaya Putra - 1090926000021</p>

## Dasar Teori

### A. Searching
Searching atau pencarian adalah proses menemukan keberadaan atau posisi suatu data di dalam kumpulan data. Pencarian sekuensial memeriksa elemen satu per satu dari awal sampai data ditemukan atau seluruh elemen selesai diperiksa. Metode ini dapat digunakan pada data yang belum terurut.

#### 1. Binary Search
Binary search atau pencarian biner mencari data pada array yang sudah terurut berdasarkan kunci pencarian. Algoritma membandingkan nilai yang dicari dengan elemen tengah. Jika nilainya lebih kecil atau lebih besar, pencarian dilanjutkan pada separuh rentang yang sesuai. Proses berulang hingga data ditemukan atau rentang pencarian habis. Karena setiap langkah mengurangi rentang menjadi sekitar setengahnya, pencarian biner lebih efisien daripada pemeriksaan satu per satu untuk data berukuran besar. Urutan data harus sesuai dengan kunci pencarian yang digunakan.

### B. Sorting
Sorting atau pengurutan adalah proses menyusun data menurut urutan tertentu, seperti menaik (ascending) atau menurun (descending). Data yang terurut dapat membantu pencarian biner dan memudahkan penyajian informasi.

#### 1. Insertion Sort
Insertion sort mengurutkan data dengan mengambil elemen berikutnya, lalu menggeser elemen yang sudah diperiksa sampai ditemukan posisi yang tepat untuk menyisipkan elemen tersebut. Proses ini dilanjutkan hingga seluruh elemen terurut. Algoritma ini juga dapat digunakan untuk mengurutkan data berdasarkan beberapa kunci, dengan menyusun aturan perbandingan sesuai prioritas kunci.

#### 2. Selection Sort
Selection sort mengurutkan data dengan memilih elemen yang seharusnya menempati posisi berikutnya dari bagian yang belum terurut, kemudian menukarnya dengan elemen pada posisi tersebut. Proses pemilihan dan pertukaran diulang sampai data tersusun. Untuk data bertipe struct, perbandingan dilakukan menggunakan field yang menjadi dasar pengurutan, dan seluruh struct dipindahkan bersama-sama.

## Guided

### 1. urutcari.go

```go
package main

import "fmt"

const MAX int = 9999

type arrInt [MAX]int

func main() {
	var data arrInt
	var n, q, cari, indeks, langkah int

	fmt.Scan(&n)
	inputData(&data, n)

	insertionSortAsc(&data, n)
	printData(data, n)

	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&cari)
		indeks = binarySearch(data, n, cari, &langkah)

		if indeks != -1 {
			fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", cari, indeks, langkah)
		} else {
			fmt.Printf("%d tidak ditemukan (%d langkah)\n", cari, langkah)
		}
	}
}

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Print("Data terurut:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()
}

func insertionSortAsc(A *arrInt, n int) {
	var pass, i, temp int

	for pass = 1; pass < n; pass++ {
		temp = A[pass]
		i = pass

		for i > 0 && A[i-1] > temp {
			A[i] = A[i-1]
			i--
		}

		A[i] = temp
	}
}

func binarySearch(A arrInt, n, x int, langkah *int) int {
	var kiri, kanan, tengah, ketemu int

	kiri = 0
	kanan = n - 1
	ketemu = -1
	*langkah = 0

	for kiri <= kanan && ketemu == -1 {
		*langkah++
		tengah = (kiri + kanan) / 2

		if A[tengah] == x {
			ketemu = tengah
		} else if A[tengah] < x {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	return ketemu
}
```
#### Deskripsi
Program `urutcari.go` membaca sejumlah bilangan, mengurutkannya secara menaik dengan prosedur `insertionSortAsc`, lalu menampilkan data yang sudah terurut. Program kemudian membaca jumlah pencarian dan nilai yang dicari. Fungsi `binarySearch` mencari setiap nilai pada array terurut dan mengembalikan indeksnya atau `-1` jika tidak ditemukan. Jumlah langkah pencarian juga dihitung dan ditampilkan bersama hasilnya.

## Unguided

### 1. penonton.go

```go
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

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].ID, &data[i].Nama, &data[i].NomorKursi)
	}

	selectionSortKursi(&data, n)

	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", data[i].NomorKursi, data[i].Nama, data[i].ID)
	}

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
		temp = T[idxMin]
		T[idxMin] = T[i-1]
		T[i-1] = temp
	}
}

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
```

##### Output
![Screenshot Output Unguided](unguided/penonton/output.png)

#### Deskripsi
Program `penonton.go` membaca data penonton berupa ID, nama, dan nomor kursi. Prosedur `selectionSortKursi` mengurutkan data penonton berdasarkan nomor kursi secara menaik dengan selection sort, sambil memindahkan seluruh data struct agar identitas penonton tetap sesuai dengan nomor kursinya. Program kemudian menerima beberapa nomor kursi untuk dicari. Fungsi `cariKursi` menggunakan binary search pada data yang sudah terurut, lalu program menampilkan nama penonton jika kursi ditempati atau pesan bahwa kursi kosong jika tidak ditemukan.

## Kesimpulan
Searching digunakan untuk menemukan data, sedangkan sorting digunakan untuk menyusun data berdasarkan urutan atau kunci tertentu. Pencarian biner memerlukan data yang terurut berdasarkan kunci pencariannya. Pada praktikum ini, insertion sort digunakan untuk mengurutkan bilangan sebelum pencarian biner, sedangkan selection sort mengurutkan data penonton berdasarkan nomor kursi sebelum program mencari kursi yang ditanyakan.

## Referensi
1. Fakultas Informatika, Universitas Telkom. (t.t.). Algoritma Pemrograman: Bab 7 Pencarian dan Pengurutan, hlm. 81–100.
2. The Go Authors. (t.t.). The Go Programming Language Specification: Array types. https://go.dev/ref/spec#Array_types.
3. Laboratorium Praktikum Informatika Universitas Telkom. (2026). Jurnal Praktikum Modul 13 - Searching & Sorting (Go). Bandung: Fakultas Informatika Universitas Telkom.