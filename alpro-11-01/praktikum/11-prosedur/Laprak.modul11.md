# <h1 align="center">Laporan Praktikum Modul 11 - Array</h1>
<p align="center">Nabil Aqbar Kurniawijaya Putra - 1090926000021</p>

## Dasar Teori

### A. Array
Array adalah kumpulan elemen bertipe sama yang disimpan dalam satu variabel. Dalam bahasa Go, panjang array ditentukan saat deklarasi dan tidak dapat diubah. Setiap elemen array diakses menggunakan indeks yang dimulai dari `0`.

#### 1. Deklarasi dan Pengaksesan Array
Array dapat dideklarasikan dengan menuliskan jumlah elemen dan tipe datanya. Contoh berikut membuat array yang dapat menyimpan lima bilangan bulat:
```go
var angka [5]int
angka[0] = 10
angka[1] = 20
```
Elemen array dapat dibaca atau diubah dengan menggunakan indeks. Panjang array merupakan bagian dari tipenya, sehingga `[5]int` dan `[6]int` adalah tipe array yang berbeda.

#### 2. Iterasi Array
Perulangan dapat digunakan untuk mengakses seluruh elemen array. Jika jumlah data yang digunakan disimpan pada variabel `n`, perulangan biasanya berjalan dari indeks `0` sampai `n-1`. Cara ini digunakan untuk membaca data, menampilkan isi array, menghitung total atau rata-rata, dan mencari nilai tertentu.

### B. Pengolahan Data Array
Array dapat diolah dengan mengunjungi elemen-elemennya secara berurutan. Beberapa operasi yang umum dilakukan antara lain mencari nilai terbesar dan terkecil, menghitung rata-rata, membalik urutan elemen, serta menghapus data yang tidak memenuhi kondisi. Penghapusan elemen pada array berukuran tetap dapat dilakukan dengan menggeser elemen setelahnya ke posisi sebelumnya, kemudian memperbarui jumlah elemen yang masih digunakan.

## Guided

### 1. curah.go

```go
package main

import "fmt"

const NMAX int = 9999

type arrReal [NMAX]float64

func bacaData(A *arrReal, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A arrReal, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("%.1f", A[i])
	}
	fmt.Println(".")
}

func cariMaksMin(A arrReal, n int, iMaks, iMin *int) {
	*iMaks = 0
	*iMin = 0
	for i := 1; i < n; i++ {
		if A[i] > A[*iMaks] {
			*iMaks = i
		}
		if A[i] < A[*iMin] {
			*iMin = i
		}
	}
}

func rataRata(A arrReal, n int) float64 {
	if n <= 0 {
		return 0
	}
	var total float64
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return total / float64(n)
}

func balikData(A *arrReal, n int) {
	for i := 0; i < n/2; i++ {
		A[i], A[n-1-i] = A[n-1-i], A[i]
	}
}

func main() {
	var A arrReal
	var n int

	fmt.Scan(&n)
	if n < 1 {
		return
	}
	if n > NMAX {
		n = NMAX
	}

	bacaData(&A, n)

	fmt.Print("Data awal: ")
	cetakData(A, n)

	var iMaks, iMin int
	cariMaksMin(A, n, &iMaks, &iMin)

	fmt.Printf("Tertinggi: %.1f (data ke-%d)\n", A[iMaks], iMaks+1)
	fmt.Printf("Terendah: %.1f (data ke-%d)\n", A[iMin], iMin+1)
	fmt.Printf("Rata-rata: %.2f\n", rataRata(A, n))

	balikData(&A, n)
	fmt.Print("Data setelah dibalik: ")
	cetakData(A, n)
}
```
#### Deskripsi
Program `curah.go` membaca sejumlah data bertipe `float64` ke dalam array `arrReal`. Prosedur `bacaData` mengisi array, sedangkan `cetakData` menampilkan seluruh elemen dengan satu angka di belakang koma. Fungsi `cariMaksMin` mencari indeks data terbesar dan terkecil, dan `rataRata` menghitung nilai rata-rata. Setelah hasil tersebut ditampilkan, prosedur `balikData` membalik urutan data di dalam array, lalu program menampilkan kembali isi array.

## Unguided

### 1. perpustakaan.go

```go
package main

import "fmt"

const NMAX int = 100

type book struct {
	code, title string
	borrowed    int
	pages       int
}

type books [NMAX]book

func bacaData(T *books, n *int) {
	var code, title string
	var borrowed, pages int
	*n = 0

	for {
		fmt.Scan(&code)
		if code == "SELESAI" {
			break
		}
		fmt.Scan(&title, &borrowed, &pages)
		if *n < NMAX {
			T[*n] = book{
				code:     code,
				title:    title,
				borrowed: borrowed,
				pages:    pages,
			}
			*n++
		}
	}
}

func cetakData(T books, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", T[i].code, T[i].title, T[i].borrowed, T[i].pages)
	}
}

func hapusBuku(T *books, n *int, x int) {
	i := 0
	for i < *n {
		if T[i].borrowed < x {
			for j := i; j < *n-1; j++ {
				T[j] = T[j+1]
			}
			*n--
		} else {
			i++
		}
	}
}

func totalPinjam(T books, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].borrowed
	}
	return total
}

func idxFavorit(T books, n int) int {
	idxFav := 0
	for i := 1; i < n; i++ {
		if T[i].borrowed > T[idxFav].borrowed {
			idxFav = i
		} else if T[i].borrowed == T[idxFav].borrowed && T[i].pages < T[idxFav].pages {
			idxFav = i
		}
	}
	return idxFav
}

func main() {
	var T books
	var n, x int

	bacaData(&T, &n)
	fmt.Scan(&x)

	fmt.Println("Data awal:")
	cetakData(T, n)

	hapusBuku(&T, &n, x)
	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)
	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
		return
	}

	cetakData(T, n)
	fmt.Printf("Total peminjaman: %d\n", totalPinjam(T, n))

	fav := idxFavorit(T, n)
	fmt.Println("Buku paling sering dipinjam:")
	fmt.Printf("%s %s %d %d\n", T[fav].code, T[fav].title, T[fav].borrowed, T[fav].pages)
}
```

##### Output
![Screenshot Output Unguided](unguided/perpustakaan/output.png)

#### Deskripsi
Program `perpustakaan.go` membaca data buku berupa kode, judul, jumlah peminjaman, dan jumlah halaman. Pembacaan data berakhir saat kode `SELESAI` dimasukkan, dan array dapat menampung hingga `NMAX` buku. Program kemudian membaca batas peminjaman `x` dan menampilkan data awal. Prosedur `hapusBuku` menghapus buku yang jumlah peminjamannya kurang dari `x` dengan menggeser elemen array, sehingga buku yang tersisa memiliki jumlah peminjaman minimal `x`.

Setelah penghapusan, program menampilkan data buku yang tersisa, total peminjaman, dan buku paling sering dipinjam. Jika beberapa buku memiliki jumlah peminjaman tertinggi yang sama, fungsi `idxFavorit` memilih buku dengan jumlah halaman lebih sedikit. Jika tidak ada buku yang tersisa, program menampilkan pesan dan berhenti.

## Kesimpulan
Array dalam bahasa Go menyimpan sejumlah elemen dengan tipe yang sama dan ukuran tetap. Elemen-elemennya dapat diproses menggunakan perulangan untuk mencari nilai, menghitung rata-rata, membalik urutan, dan menghapus data dengan cara menggeser elemen. Pada praktikum ini, array digunakan untuk mengolah data curah dan data buku perpustakaan.

## Referensi
1. The Go Authors. (t.t.). A Tour of Go: Arrays. Diakses pada 8 Desember 2026 melalui https://go.dev/tour/moretypes/6.
2. The Go Authors. (t.t.). The Go Programming Language Specification: Array types. Diakses pada 8 Desember 2026 melalui https://go.dev/ref/spec#Array_types.
3. Laboratorium Praktikum Informatika Universitas Telkom. (2026). Modul 12 - Algoritma & Pemrograman (Go): Array. Bandung: Fakultas Informatika Universitas Telkom.