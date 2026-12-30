# <h1 align="center">Laporan Praktikum Modul 12 - Pencarian Nilai Ekstrem</h1>
<p align="center">Nabil Aqbar Kurniawijaya Putra - 1090926000021</p>

## Dasar Teori

### A. Searching
Searching atau pencarian adalah proses menemukan data tertentu di dalam kumpulan data. Salah satu cara sederhana adalah pencarian linear, yaitu memeriksa elemen array satu per satu. Pencarian linear dapat digunakan untuk menemukan nilai yang memenuhi kondisi tertentu tanpa harus mengurutkan data terlebih dahulu.

### B. Pencarian Nilai Minimum dan Maksimum
Nilai minimum dan maksimum dapat dicari dengan menyimpan indeks elemen sementara sebagai kandidat. Kandidat biasanya diinisialisasi dari elemen pertama, lalu dibandingkan dengan elemen-elemen berikutnya. Jika ditemukan nilai yang lebih kecil atau lebih besar, indeks kandidat diperbarui. Menyimpan indeks memungkinkan program mengambil kembali data lengkap yang berada pada posisi tersebut.

#### 1. Nilai Minimum dan Maksimum Kedua
Nilai terkecil kedua adalah nilai terkecil yang lebih besar daripada nilai minimum, sedangkan nilai terbesar kedua adalah nilai terbesar yang lebih kecil daripada nilai maksimum. Pencarian dapat dilakukan dengan memeriksa seluruh elemen dan memilih nilai yang memenuhi batas tersebut. Jika semua elemen sama atau tidak ada nilai berbeda yang memenuhi kondisi, nilai kedua tidak tersedia.

#### 2. Pencarian dengan Kondisi Tambahan
Pencarian ekstrem dapat menerapkan kondisi tambahan. Contohnya, pemilihan penonton kursi ganjil dengan nomor terkecil atau penonton kursi genap dengan nomor terbesar. Indeks pencarian dapat dimulai dengan `-1` sebagai penanda belum ada data yang memenuhi syarat. Ketika ditemukan elemen pertama yang memenuhi syarat, indeks tersebut dijadikan kandidat dan dibandingkan dengan elemen berikutnya.

## Guided

### 1. minmax.go

```go
package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Println("Data:")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n int, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min {
			if !*ada || A[i] < *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func keduaTerbesar(A arrInt, n int, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if !*ada || A[i] > *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	printData(A, n)

	minIdx := idxMin(A, n)
	maxIdx := idxMax(A, n)
	minVal := A[minIdx]
	maxVal := A[maxIdx]

	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", minVal, minIdx)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", maxVal, maxIdx)

	var adaKeduaMin, adaKeduaMax bool
	var keduaMin, keduaMax int

	keduaTerkecil(A, n, minVal, &adaKeduaMin, &keduaMin)
	if adaKeduaMin {
		fmt.Printf("Terkecil kedua: %d\n", keduaMin)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	keduaTerbesar(A, n, maxVal, &adaKeduaMax, &keduaMax)
	if adaKeduaMax {
		fmt.Printf("Terbesar kedua: %d\n", keduaMax)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}
```
#### Deskripsi
Program `minmax.go` membaca `n` bilangan bulat ke dalam array `arrInt`. Prosedur `inputData` mengisi array, sedangkan `printData` menampilkan seluruh data. Fungsi `idxMin` dan `idxMax` mencari indeks nilai terkecil dan terbesar; jika terdapat nilai yang sama, indeks pertama tetap dipilih.

Prosedur `keduaTerkecil` mencari nilai terkecil yang lebih besar dari nilai minimum, sedangkan `keduaTerbesar` mencari nilai terbesar yang lebih kecil dari nilai maksimum. Kedua prosedur menggunakan parameter pointer untuk mengirimkan status apakah nilai kedua ditemukan dan nilai hasilnya. Program tidak mengurutkan array. Jika tidak ada nilai kedua, misalnya seluruh elemen sama, program menampilkan `tidak ada`.

## Unguided

### 1. penonton.go

```go
package main

import "fmt"

const NMAX int = 100

type Penonton struct {
	ID         int
	Nama       string
	NomorKursi int
}

type arrPenonton [NMAX]Penonton

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 != 0 && (idx == -1 || T[i].NomorKursi < T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 0 && (idx == -1 || T[i].NomorKursi > T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.NomorKursi)
}

func main() {
	var T arrPenonton
	var n int

	fmt.Scan(&n)
	if n < 1 {
		return
	}
	if n > NMAX {
		n = NMAX
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	iGanjil := idxGanjilMin(T, n)
	iGenap := idxGenapMax(T, n)

	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	if iGanjil != -1 {
		cetakPenonton(T[iGanjil])
	} else {
		fmt.Println("Tidak ada penonton kursi ganjil")
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	if iGenap != -1 {
		cetakPenonton(T[iGenap])
	} else {
		fmt.Println("Tidak ada penonton kursi genap")
	}
}
```



#### Deskripsi
Program `penonton.go` membaca data penonton yang terdiri atas ID, nama, dan nomor kursi. Fungsi `idxGanjilMin` mencari indeks penonton dengan nomor kursi ganjil terkecil, sedangkan `idxGenapMax` mencari indeks penonton dengan nomor kursi genap terbesar. Kedua fungsi menggunakan `-1` sebagai penanda jika belum ditemukan penonton yang memenuhi kondisi. Program menampilkan data penonton terpilih melalui prosedur `cetakPenonton`, atau menampilkan pesan bahwa tidak ada penonton pada sisi tersebut.

## Kesimpulan
Pencarian linear dapat digunakan untuk menemukan nilai minimum, maksimum, nilai kedua, atau elemen yang memenuhi kondisi khusus tanpa mengurutkan array. Dengan menyimpan indeks kandidat dan memperbaruinya selama pemeriksaan, program dapat menampilkan data yang sesuai beserta posisinya. Pada praktikum ini, pencarian diterapkan pada data bilangan dan data penonton konser.

## Referensi
1. The Go Authors. (t.t.). A Tour of Go: Arrays. Diakses pada 8 Desember 2026 melalui https://go.dev/tour/moretypes/6.
2. The Go Authors. (t.t.). The Go Programming Language Specification: Array types. Diakses pada 8 Desember 2026 melalui https://go.dev/ref/spec#Array_types.
3. Laboratorium Praktikum Informatika Universitas Telkom. (2026). Jurnal Modul 13 - Find Min Max - Golang (Revisi). Bandung: Fakultas Informatika Universitas Telkom.