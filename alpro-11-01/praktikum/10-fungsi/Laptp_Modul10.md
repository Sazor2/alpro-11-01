# <h1 align="center">Tugas Pendahuluan Modul 10 - Fungsi</h1>
<p align="center">Nabil Aqbar Kurniawijaya Putra - 1090926000021</p>

### 1. Fungsi dalam Bahasa Go
Fungsi adalah kumpulan instruksi yang diberi nama untuk menjalankan tugas tertentu. Fungsi membantu program menjadi lebih terstruktur karena setiap proses dapat dipisahkan dan dipanggil kembali saat diperlukan. Dalam bahasa Go, fungsi dideklarasikan menggunakan kata kunci `func`.

Fungsi dapat menerima masukan melalui parameter dan mengembalikan hasil melalui nilai kembali. Contoh berikut menunjukkan fungsi yang menerima dua bilangan dan mengembalikan hasil penjumlahannya:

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

Pada contoh tersebut, `a` dan `b` merupakan parameter bertipe `int`. Nilai `3` dan `5` adalah argumen yang diberikan saat fungsi dipanggil, sedangkan hasil penjumlahannya dikembalikan menggunakan `return`.

### 2. raport.go

```go
package main

import "fmt"

const NMAX int = 999

type rapot struct {
	matkul string
	nilai  int
}

type tabRapot [NMAX]rapot

func nilaiHuruf(x int) string {
	if x > 80 {
		return "A"
	} else if x > 70 {
		return "AB"
	} else if x > 65 {
		return "B"
	} else if x > 60 {
		return "BC"
	} else if x > 50 {
		return "C"
	} else if x > 40 {
		return "D"
	} else {
		return "E"
	}
}

func rataRata(T tabRapot, n int) float64 {
	if n <= 0 {
		return 0
	}
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	return float64(total) / float64(n)
}

func main() {
	var T tabRapot
	var n int

	fmt.Scan(&n)
	if n > NMAX {
		n = NMAX
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].matkul, &T[i].nilai)
	}

	for i := 0; i < n; i++ {
		huruf := nilaiHuruf(T[i].nilai)
		fmt.Printf("%s %d %s\n", T[i].matkul, T[i].nilai, huruf)
	}

	fmt.Printf("Rata-rata nilai: %.2f\n", rataRata(T, n))
}
```

##### Output
<!-- Path relatif dari laptp_Modul10.md ke folder tp/[nama_soal]/output.png -->
![Screenshot Output TP](tp/raport/output.png)

#### Deskripsi
Program `raport.go` menerima jumlah mata kuliah, kemudian membaca nama mata kuliah dan nilainya. Data disimpan dalam array bertipe `tabRapot`, yang setiap elemennya menyimpan nama mata kuliah dan nilai. Fungsi `nilaiHuruf` mengubah nilai angka menjadi nilai huruf: A, AB, B, BC, C, D, atau E. Fungsi `rataRata` menghitung rata-rata nilai seluruh mata kuliah. Program kemudian menampilkan nama mata kuliah, nilai angka, nilai huruf, dan rata-ratanya.

### 3. inputnilai.go

```go
package main

import "fmt"

const NMAX int = 100

type student struct {
	nim, name string
	grade     float64
}

type students [NMAX]student

func cariNIM(T students, n int, nim string) int {
	for i := 0; i < n; i++ {
		if T[i].nim == nim {
			return i
		}
	}
	return -1
}

func rataRata(T students, n int) float64 {
	if n <= 0 {
		return 0
	}
	var total float64
	for i := 0; i < n; i++ {
		total += T[i].grade
	}
	return total / float64(n)
}

func main() {
	var T students
	var n int = 0
	var nim, name string
	var grade float64

	for {
		fmt.Scan(&nim)
		if nim == "STOP" {
			break
		}
		fmt.Scan(&name, &grade)

		if cariNIM(T, n, nim) == -1 && n < NMAX {
			T[n] = student{
				nim:   nim,
				name:  name,
				grade: grade,
			}
			n++
		}
	}

	for i := 0; i < n; i++ {
		fmt.Println(T[i].nim, T[i].name, T[i].grade)
	}

	fmt.Printf("Rata-rata nilai: %.2f\n", rataRata(T, n))
}
```

##### Output
![Screenshot Output TP](tp/inputnilai/output.png)

#### Deskripsi
Program `inputnilai.go` membaca NIM, nama, dan nilai mahasiswa secara berulang hingga pengguna memasukkan `STOP` sebagai NIM. Data mahasiswa disimpan dalam array `students` dengan kapasitas maksimum `NMAX`. Fungsi `cariNIM` mencari NIM yang sudah tersimpan dan mengembalikan indeksnya, atau `-1` jika NIM belum ditemukan. Data dengan NIM yang sudah pernah dimasukkan tidak ditambahkan kembali. Setelah input selesai, program menampilkan data mahasiswa yang tersimpan dan menghitung rata-rata nilainya menggunakan fungsi `rataRata`.

## Kesimpulan
Fungsi dalam bahasa Go dapat menerima data melalui parameter dan mengembalikan hasil untuk digunakan oleh bagian program lain. Pada tugas pendahuluan ini, fungsi digunakan untuk mengubah nilai angka menjadi nilai huruf, mencari data mahasiswa berdasarkan NIM, dan menghitung rata-rata. Penggunaan fungsi tersebut membantu memisahkan proses pengolahan data sehingga program lebih terstruktur dan mudah dipahami.