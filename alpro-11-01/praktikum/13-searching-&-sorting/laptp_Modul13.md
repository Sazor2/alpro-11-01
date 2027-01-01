# <h1 align="center">Tugas Pendahuluan Modul 13 - Searching & Sorting</h1>
<p align="center">Nabil Aqbar Kurniawijaya Putra - 1090926000021</p>

### 1. Pengurutan dan Pencarian Data
Pengurutan (sorting) adalah proses menyusun data berdasarkan urutan tertentu, misalnya dari nilai terkecil ke terbesar. Pencarian (searching) adalah proses menemukan data tertentu di dalam kumpulan data. Pengurutan dapat membantu pencarian, terutama binary search, yang membutuhkan data terurut sesuai kunci pencarian.

Insertion sort mengurutkan data dengan mengambil satu elemen, lalu menggeser elemen lain untuk menempatkannya di posisi yang sesuai. Data dapat dibandingkan berdasarkan lebih dari satu kunci. Pada soal ini, bilangan diurutkan menurut digit puluhan secara menaik, lalu menurut nilai bilangannya jika digit puluhannya sama.

### 2. digitpuluhan.go

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func lebihKecilPuluhan(a, b int) bool {
	pa, pb := puluhan(a), puluhan(b)
	if pa != pb {
		return pa < pb
	}
	return a < b
}

func insertionSortPuluhan(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		j := i
		temp := A[j]
		for j > 0 && lebihKecilPuluhan(temp, A[j-1]) {
			A[j] = A[j-1]
			j--
		}
		A[j] = temp
	}
}

func cariPuluhan(A arrInt, n, d int) {
	first := true
	for i := 0; i < n; i++ {
		p := puluhan(A[i])
		if p == d {
			if !first {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			first = false
		} else if p > d {
			break
		}
	}
	if first {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var A arrInt
	var n, d int

	fmt.Scan(&n)
	if n < 1 {
		return
	}
	if n > 100 {
		n = 100
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&d)

	insertionSortPuluhan(&A, n)

	fmt.Print("Data setelah sorting: ")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()

	fmt.Printf("Bilangan dengan digit puluhan %d: ", d)
	cariPuluhan(A, n, d)
}
```

##### Output
![Screenshot Output TP](tp/digitpuluhan/output.png)

#### Deskripsi
Program `digitpuluhan.go` membaca sejumlah bilangan bulat dan digit puluhan yang ingin dicari. Fungsi `puluhan` mengambil digit kedua dari kanan dengan operasi pembagian dan modulo. Fungsi `lebihKecilPuluhan` membandingkan dua bilangan berdasarkan digit puluhannya, kemudian berdasarkan nilai bilangan jika digit puluhannya sama. Prosedur `insertionSortPuluhan` mengurutkan array menggunakan insertion sort. Setelah itu, prosedur `cariPuluhan` menampilkan semua bilangan dengan digit puluhan yang dicari, atau menampilkan `tidak ada` jika tidak ditemukan.

### 3. lomba.go

```go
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
```

##### Output
![Screenshot Output TP](tp/lomba/output.png)

#### Deskripsi
Program `lomba.go` membaca data peserta berupa ID, nama, nilai, dan durasi tes, kemudian menerima ID peserta yang akan dicari. Fungsi `lebihBaik` membandingkan peserta berdasarkan nilai tertinggi dan, jika nilainya sama, durasi yang lebih singkat. Prosedur `selectionSortPeserta` mengurutkan peserta berdasarkan aturan tersebut menggunakan selection sort. Setelah menampilkan urutan peserta, fungsi `cariID` mencari ID secara sekuensial dan mengembalikan indeksnya. Program menampilkan peringkat peserta jika ditemukan atau pesan bahwa ID tidak ditemukan.

## Kesimpulan
Pengurutan dan pencarian dapat digunakan bersama untuk mengolah data secara teratur dan menemukan data tertentu. Insertion sort menyisipkan elemen pada posisi yang sesuai, sedangkan selection sort memilih elemen terbaik dari bagian data yang belum terurut. Pada tugas ini, kedua metode pengurutan digunakan untuk mengatur bilangan berdasarkan digit puluhan dan peserta berdasarkan hasil lomba, lalu pencarian digunakan untuk menemukan bilangan atau peserta yang diminta.