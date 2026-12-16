# <h1 align="center">Tugas Pendahuluan Modul 11 - Array</h1>
<p align="center">Nabil Aqbar Kurniawijaya Putra - 1090926000021</p>

### 1. Array dalam Bahasa Go
Array adalah kumpulan elemen dengan tipe data yang sama. Panjang array ditentukan saat deklarasi dan tidak dapat diubah. Setiap elemen dapat diakses melalui indeks yang dimulai dari `0`. Perulangan dapat digunakan untuk membaca, menampilkan, dan mengolah elemen array.

Untuk menyisipkan atau menghapus elemen pada array, elemen-elemen lain dapat digeser. Saat menyisipkan data, elemen dari posisi tujuan digeser ke kanan. Saat menghapus data, elemen setelah posisi yang dihapus digeser ke kiri. Jumlah elemen yang sedang digunakan perlu diperbarui setelah proses tersebut.

### 2. nama.go

```go
package main

import "fmt"

const NMAX int = 9999

type arrString [NMAX]string

func bacaData(A *arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(A[i])
	}
	fmt.Println(".")
}

func sisipData(A *arrString, n *int, p int, x string) {
	idx := p - 1
	if idx < 0 {
		idx = 0
	}
	if idx > *n {
		idx = *n
	}
	for i := *n; i > idx; i-- {
		A[i] = A[i-1]
	}
	A[idx] = x
	*n++
}

func hapusData(A *arrString, n *int, q int) {
	idx := q - 1
	if idx < 0 || idx >= *n {
		return
	}
	for i := idx; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n--
}

func main() {
	var A arrString
	var n, p, q int
	var x string

	fmt.Scan(&n)
	if n < 1 {
		return
	}
	if n >= NMAX {
		n = NMAX - 1
	}

	bacaData(&A, n)
	fmt.Scan(&p, &x)
	fmt.Scan(&q)

	fmt.Print("Data awal: ")
	cetakData(A, n)

	sisipData(&A, &n, p, x)
	fmt.Print("Setelah penyisipan: ")
	cetakData(A, n)

	hapusData(&A, &n, q)
	fmt.Print("Setelah penghapusan: ")
	cetakData(A, n)
}
```

##### Output
![Screenshot Output TP](tp/nama/output.png)

#### Deskripsi
Program `nama.go` membaca sejumlah nama, posisi penyisipan `p`, nama baru `x`, dan posisi penghapusan `q`. Prosedur `sisipData` menyisipkan nama baru pada posisi yang ditentukan dengan menggeser elemen array ke kanan. Setelah itu, prosedur `hapusData` menghapus elemen pada posisi `q` dengan menggeser elemen berikutnya ke kiri. Posisi yang dimasukkan pengguna dimulai dari `1`, sedangkan program menyesuaikannya menjadi indeks array yang dimulai dari `0`. Program menampilkan isi array sebelum penyisipan, setelah penyisipan, dan setelah penghapusan.

### 3. pelamar.go

```go
package main

import "fmt"

const NMAX int = 100

type applicant struct {
	id, name     string
	testGrade    float64
	testDuration int
}

type applicants [NMAX]applicant

func salinLolos(A applicants, n int, batas float64, B *applicants, m *int) {
	*m = 0
	for i := 0; i < n; i++ {
		if A[i].testGrade >= batas && *m < NMAX {
			B[*m] = A[i]
			*m++
		}
	}
}

func rataDurasi(B applicants, m int) float64 {
	if m <= 0 {
		return 0
	}
	total := 0
	for i := 0; i < m; i++ {
		total += B[i].testDuration
	}
	return float64(total) / float64(m)
}

func main() {
	var A, B applicants
	var n, m int
	var id, name string
	var grade, batas float64
	var durasi int

	n = 0
	for {
		fmt.Scan(&id)
		if id == "END" {
			break
		}
		fmt.Scan(&name, &grade, &durasi)
		if n < NMAX {
			A[n] = applicant{
				id:           id,
				name:         name,
				testGrade:    grade,
				testDuration: durasi,
			}
			n++
		}
	}

	fmt.Scan(&batas)
	salinLolos(A, n, batas, &B, &m)

	fmt.Println("Data awal:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n", A[i].id, A[i].name, A[i].testGrade, A[i].testDuration)
	}

	fmt.Printf("Pelamar lolos (nilai >= %.1f):\n", batas)
	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
	} else {
		for i := 0; i < m; i++ {
			fmt.Printf("%s %s %.1f %d\n", B[i].id, B[i].name, B[i].testGrade, B[i].testDuration)
		}
		fmt.Printf("Jumlah pelamar lolos: %d\n", m)
		fmt.Printf("Rata-rata durasi: %.2f menit\n", rataDurasi(B, m))
	}
}
```

##### Output
![Screenshot Output TP](tp/pelamar/output.png)

#### Deskripsi
Program `pelamar.go` membaca data pelamar berupa ID, nama, nilai tes, dan durasi tes hingga ID `END` dimasukkan. Setelah itu, program membaca batas nilai kelulusan. Prosedur `salinLolos` menyalin pelamar dengan nilai yang sama dengan atau lebih tinggi dari batas ke array `B`. Program menampilkan seluruh data awal dan data pelamar yang lolos, kemudian menampilkan jumlah pelamar lolos serta rata-rata durasi tes mereka. Jika tidak ada pelamar yang lolos, program menampilkan pesan bahwa tidak ada pelamar yang memenuhi batas.

## Kesimpulan
Array di Go digunakan untuk menyimpan kumpulan data bertipe sama dengan panjang tetap. Dengan perulangan dan prosedur, elemen array dapat dibaca, ditampilkan, disisipkan, dihapus, atau disalin berdasarkan kondisi. Pada tugas pendahuluan ini, array digunakan untuk mengatur urutan nama serta memisahkan data pelamar yang memenuhi batas nilai.