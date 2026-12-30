# <h1 align="center">Tugas Pendahuluan Modul 12 - Pencarian Nilai Ekstrem</h1>
<p align="center">Nabil Aqbar Kurniawijaya Putra - 1090926000021</p>

### 1. Pencarian Nilai Minimum dan Maksimum pada Array
Pencarian minimum dan maksimum pada array dilakukan dengan membandingkan elemen-elemen tanpa perlu mengurutkan data. Nilai sementara dapat diinisialisasi dari elemen pertama, lalu diperbarui ketika ditemukan elemen yang lebih kecil atau lebih besar. Jika pemilihan memiliki aturan tambahan, seperti memilih nilai dengan durasi tertentu ketika nilai utama sama, aturan tersebut dapat dimasukkan ke dalam kondisi perbandingan.

Untuk mendapatkan digit puluhan dari bilangan bulat positif, bilangan dibagi 10 terlebih dahulu agar digit satuannya terbuang, kemudian hasilnya diambil modulo 10. Dengan demikian, rumus digit puluhan adalah `(x / 10) % 10`.

### 2. digitpuluhan.go

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		pI := puluhan(A[i])
		pMax := puluhan(A[idxMax])
		if pI > pMax || (pI == pMax && A[i] > A[idxMax]) {
			idxMax = i
		}
	}
	return idxMax
}

func idxPuluhanMin(A arrInt, n int) int {
	idxMin := 0
	for i := 1; i < n; i++ {
		pI := puluhan(A[i])
		pMin := puluhan(A[idxMin])
		if pI < pMin || (pI == pMin && A[i] < A[idxMin]) {
			idxMin = i
		}
	}
	return idxMin
}

func main() {
	var A arrInt
	var n int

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

	iMax := idxPuluhanMax(A, n)
	iMin := idxPuluhanMin(A, n)

	fmt.Printf("Digit puluhan terbesar: %d\n", A[iMax])
	fmt.Printf("Digit puluhan terkecil: %d\n", A[iMin])
}
```

##### Output
![Screenshot Output TP](nilai-minimum/tp/digitpuluhan/output.png)

#### Deskripsi
Program `digitpuluhan.go` membaca sejumlah bilangan bulat positif ke dalam array `arrInt`. Fungsi `puluhan` mengambil digit puluhan setiap bilangan. Fungsi `idxPuluhanMax` mencari indeks bilangan dengan digit puluhan terbesar; jika digit puluhannya sama, program memilih bilangan yang nilainya lebih besar. Fungsi `idxPuluhanMin` mencari digit puluhan terkecil dan, jika terjadi nilai digit puluhan yang sama, memilih bilangan yang nilainya lebih kecil. Program menampilkan kedua bilangan terpilih tanpa mengurutkan array.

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

func idxTerbaik(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[idx].nilai || (T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func idxTerendah(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[idx].nilai || (T[i].nilai == T[idx].nilai && T[i].durasi > T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func diAtasRata(T TabPeserta, n int) int {
	if n <= 0 {
		return 0
	}
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	rata := float64(total) / float64(n)

	count := 0
	for i := 0; i < n; i++ {
		if float64(T[i].nilai) > rata {
			count++
		}
	}
	return count
}

func main() {
	var T TabPeserta
	var n int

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

	best := idxTerbaik(T, n)
	worst := idxTerendah(T, n)
	atasRata := diAtasRata(T, n)

	fmt.Println("Peserta terbaik:")
	fmt.Printf("%s %s %d %d\n", T[best].id, T[best].nama, T[best].nilai, T[best].durasi)
	fmt.Println("Peserta dengan nilai terendah:")
	fmt.Printf("%s %s %d %d\n", T[worst].id, T[worst].nama, T[worst].nilai, T[worst].durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:")
	fmt.Println(atasRata)
}
```

##### Output
![Screenshot Output TP](nilai-minimum/tp/lomba/output.png)

#### Deskripsi
Program `lomba.go` membaca data peserta berupa ID, nama, nilai, dan durasi tes ke dalam array `TabPeserta`. Fungsi `idxTerbaik` mencari peserta dengan nilai tertinggi dan memilih durasi yang lebih singkat jika ada nilai yang sama. Fungsi `idxTerendah` mencari peserta dengan nilai terendah dan memilih durasi yang lebih lama jika nilainya sama. Fungsi `diAtasRata` menghitung rata-rata nilai seluruh peserta, lalu menghitung banyak peserta yang nilainya lebih tinggi dari rata-rata. Data diproses langsung tanpa mengurutkan array.

## Kesimpulan
Pencarian nilai minimum dan maksimum dapat dilakukan dengan memeriksa elemen array satu per satu, tanpa mengubah urutan data. Aturan pemecah nilai yang sama dapat diterapkan melalui kondisi tambahan. Pada tugas pendahuluan ini, pencarian digunakan untuk memilih bilangan berdasarkan digit puluhan serta menentukan peserta terbaik, peserta dengan nilai terendah, dan jumlah peserta yang nilainya di atas rata-rata.