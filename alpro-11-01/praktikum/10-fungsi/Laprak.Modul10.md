# <h1 align="center">Laporan Praktikum Modul 10 - Fungsi</h1>
<p align="center">Nabil Aqbar Kurniawijaya Putra - 1090926000021</p>

## Dasar Teori

### A. Fungsi
Fungsi adalah kumpulan instruksi yang diberi nama dan dapat dipanggil untuk menjalankan suatu tugas. Fungsi membantu program menjadi lebih terstruktur karena proses tertentu dapat dipisahkan ke dalam bagian yang lebih kecil dan digunakan kembali. Dalam bahasa Go, fungsi dideklarasikan menggunakan kata kunci `func`.

#### 1. Deklarasi dan Pemanggilan Fungsi
Deklarasi fungsi terdiri atas nama fungsi, parameter (jika ada), tipe nilai yang dikembalikan (jika ada), dan isi fungsi. Fungsi dipanggil dengan menuliskan namanya beserta argumen yang sesuai. Contoh:
```go
package main

import "fmt"

func jumlah(a, b int) int {
	return a + b
}

func main() {
	hasil := jumlah(3, 5)
	fmt.Println(hasil)
}
```
Pada contoh tersebut, `a` dan `b` merupakan parameter bertipe `int`, sedangkan `3` dan `5` adalah argumen yang diberikan saat fungsi dipanggil. Fungsi `jumlah` mengembalikan hasil penjumlahan berupa bilangan bulat, lalu hasilnya ditampilkan oleh `main`.

#### 2. Parameter dan Nilai Kembali
Parameter digunakan untuk menerima data yang dibutuhkan fungsi. Fungsi dapat mengembalikan nilai dengan menuliskan tipe nilai kembali setelah daftar parameter dan menggunakan `return` untuk mengirimkan hasilnya. Apabila tidak ada nilai yang perlu dikembalikan, tipe nilai kembali tidak perlu dituliskan.

Fungsi juga dapat menerima beberapa parameter dan memiliki lebih dari satu nilai kembali. Nilai kembali kemudian dapat disimpan ke dalam variabel atau langsung digunakan oleh pemanggil.

### B. Fungsi pada Pengolahan Data
Fungsi dapat digunakan untuk mengolah data yang tersimpan di dalam array dan struct. Sebagai contoh, fungsi dapat menghitung rata-rata nilai, menentukan indeks data terbesar, menghitung banyak data yang memenuhi kondisi, atau mengubah suatu nilai menjadi kategori tertentu.

Pemisahan proses tersebut membuat setiap fungsi memiliki tugas yang lebih jelas. Fungsi yang menerima array dan jumlah elemen dapat membatasi pengolahan hanya pada data yang terisi, sementara fungsi lain dapat memanfaatkan hasilnya untuk menampilkan informasi yang dibutuhkan.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. player.go

```go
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
```
#### Deskripsi
Program `player.go` digunakan untuk mengolah data pemain yang terdiri atas nickname dan skor. Data disimpan dalam array bertipe `tabPlayer`, dengan jumlah maksimum elemen sebanyak `NMAX`. Program membaca jumlah pemain dan data setiap pemain, lalu menggunakan beberapa fungsi untuk menghitung rata-rata skor, mencari indeks pemain dengan skor tertinggi, dan menghitung jumlah pemain yang skornya berada di atas rata-rata.

Fungsi `rataRata` mengembalikan rata-rata skor dalam tipe `float64`, `idxTertinggi` mengembalikan indeks pemain dengan skor tertinggi, sedangkan `hitungDiAtas` mengembalikan jumlah pemain yang melampaui batas rata-rata. Hasil pengolahan kemudian ditampilkan dengan rata-rata dua angka di belakang koma.

<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. gempa.go

```go
package main

import "fmt"

const NMAX int = 999

type gempa struct {
	nama      string
	tahun     int
	magnitudo float64
}

type tabGempa [NMAX]gempa

func kategori(m float64) string {
	if m < 4.0 {
		return "Minor"
	} else if m < 6.0 {
		return "Sedang"
	} else if m < 7.0 {
		return "Kuat"
	} else {
		return "Besar"
	}
}

func rataMagnitudo(T tabGempa, n int) float64 {
	if n <= 0 {
		return 0
	}
	var total float64
	for i := 0; i < n; i++ {
		total += T[i].magnitudo
	}
	return total / float64(n)
}

func idxTerkuat(T tabGempa, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		if T[i].magnitudo > T[idxMax].magnitudo {
			idxMax = i
		}
	}
	return idxMax
}

func hitungKategori(T tabGempa, n int, k string) int {
	count := 0
	for i := 0; i < n; i++ {
		if kategori(T[i].magnitudo) == k {
			count++
		}
	}
	return count
}

func main() {
	var T tabGempa
	var n int

	fmt.Scan(&n)
	if n < 1 {
		return
	}
	if n > NMAX {
		n = NMAX
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].tahun, &T[i].magnitudo)
	}

	for i := 0; i < n; i++ {
		kat := kategori(T[i].magnitudo)
		fmt.Printf("%s %d %.1f %s\n", T[i].nama, T[i].tahun, T[i].magnitudo, kat)
	}

	rerata := rataMagnitudo(T, n)
	idxStrong := idxTerkuat(T, n)
	jmlBesar := hitungKategori(T, n, "Besar")

	fmt.Printf("Rata-rata magnitudo: %.2f\n", rerata)
	fmt.Printf("Gempa terkuat: %s %d %.1f\n", T[idxStrong].nama, T[idxStrong].tahun, T[idxStrong].magnitudo)
	fmt.Printf("Jumlah gempa kategori Besar: %d\n", jmlBesar)
}
```

##### Output
<!-- Path relatif dari laprak_Modul10.md ke folder unguided/[nama_soal]/output.png -->
![Screenshot Output Unguided](unguided/gempa/output.png)

#### Deskripsi
Program `gempa.go` digunakan untuk mengolah data gempa yang terdiri atas nama, tahun, dan magnitudo. Data disimpan dalam array bertipe `tabGempa`. Fungsi `kategori` mengubah magnitudo menjadi kategori `Minor`, `Sedang`, `Kuat`, atau `Besar`. Fungsi `rataMagnitudo` menghitung rata-rata magnitudo, `idxTerkuat` mencari indeks gempa dengan magnitudo tertinggi, dan `hitungKategori` menghitung banyak data yang termasuk kategori tertentu.

Setelah membaca data, program menampilkan setiap gempa beserta kategorinya, rata-rata magnitudo, data gempa terkuat, dan jumlah gempa kategori `Besar`. Jumlah data dibatasi hingga kapasitas maksimum array, yaitu `NMAX`.

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
Fungsi dalam bahasa Go dapat digunakan untuk memisahkan proses program menjadi tugas-tugas yang lebih kecil dan terstruktur. Parameter memungkinkan fungsi menerima data, sedangkan nilai kembali memungkinkan fungsi mengirimkan hasil pengolahan kepada pemanggil. Pada praktikum ini, fungsi diterapkan untuk mengolah data pemain dan gempa, seperti menghitung rata-rata, mencari nilai tertinggi, mengelompokkan data ke dalam kategori, dan menghitung jumlah data yang memenuhi kondisi.

## Referensi
1. The Go Authors. (t.t.). A Tour of Go: Functions. Diakses pada 7 Desember 2026 melalui https://go.dev/tour/basics/4.
2. The Go Authors. (t.t.). The Go Programming Language Specification: Function declarations. Diakses pada 7 Desember 2026 melalui https://go.dev/ref/spec#Function_declarations.
3. Laboratorium Praktikum Informatika Universitas Telkom. (2026). Modul 10 - Algoritma & Pemrograman 2 (Go): Fungsi. Bandung: Fakultas Informatika Universitas Telkom.
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->