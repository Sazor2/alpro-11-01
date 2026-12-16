# <h1 align="center">Laporan Praktikum Modul 11 - Prosedur</h1>
<p align="center">Nabil Aqbar Kurniawijaya Putra - 1090926000021</p>

## Dasar Teori

### A. Prosedur dalam Bahasa Go
Prosedur adalah bagian program yang menjalankan suatu tugas tanpa mengembalikan nilai. Dalam bahasa Go tidak terdapat kata kunci `procedure` khusus; prosedur dibuat menggunakan `func` tanpa tipe nilai kembali. Prosedur dapat dipanggil dari fungsi lain, seperti `main`, untuk menjalankan instruksi yang menjadi tugasnya.

#### 1. Parameter Prosedur
Parameter digunakan untuk memberikan data kepada prosedur. Go meneruskan argumen berdasarkan nilai, sehingga perubahan pada parameter biasa tidak mengubah variabel asal. Jika prosedur perlu mengubah data yang diberikan, alamat data dapat dikirimkan menggunakan pointer.

### B. Pointer sebagai Parameter
Pointer menyimpan alamat memori suatu nilai. Operator `&` digunakan untuk mengambil alamat variabel, sedangkan operator `*` digunakan untuk mengakses nilai yang ditunjuk oleh pointer. Dengan menerima pointer, prosedur dapat membaca atau mengubah data pada variabel asal tanpa mengembalikan nilai.

Contoh prosedur yang menukar nilai dua variabel:
```go
package main

import "fmt"

func tukar(a, b *int) {
	temp := *a
	*a = *b
	*b = temp
}

func main() {
	x, y := 3, 5
	tukar(&x, &y)
	fmt.Println(x, y)
}
```
Pada contoh tersebut, `&x` dan `&y` mengirimkan alamat variabel ke prosedur `tukar`. Prosedur kemudian mengubah nilai yang ditunjuk oleh `a` dan `b`, sehingga nilai `x` dan `y` di dalam `main` ikut berubah.

### C. Penggunaan Prosedur pada Array
Prosedur dapat digunakan untuk mengolah array, misalnya membaca elemen, menggeser urutan data, mencetak isi array, mencari suatu nilai, atau mengubah elemen tertentu. Array yang dikirim sebagai pointer dapat diubah langsung oleh prosedur, sedangkan parameter lain dapat dipakai untuk menentukan jumlah elemen yang perlu diproses.

## Guided

### 1. sapi.go

```go
package main

import "fmt"

const NMAX int = 10000

type Arr [NMAX]int

func bacaData(T *Arr, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
}

func geserkanan(T *Arr, n int) {
	if n <= 1 {
		return
	}
	temp := T[n-1]
	for i := n - 1; i > 0; i-- {
		T[i] = T[i-1]
	}
	T[0] = temp
}

func cetak(T Arr, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(T[i])
	}
	fmt.Println()
}

func main() {
	var T Arr
	var n, k int

	fmt.Scan(&n, &k)
	if n < 1 {
		return
	}
	if n > NMAX {
		n = NMAX
	}

	bacaData(&T, n)

	geser := k % n
	for i := 0; i < geser; i++ {
		geserkanan(&T, n)
	}

	cetak(T, n)
}
```
#### Deskripsi
Program `sapi.go` membaca jumlah elemen `n`, jumlah pergeseran `k`, dan isi array. Prosedur `bacaData` mengisi array melalui pointer, `geserkanan` menggeser elemen terakhir ke posisi pertama, dan `cetak` menampilkan isi array. Prosedur `geserkanan` dipanggil sebanyak `k % n` kali sehingga array bergeser ke kanan sesuai jumlah pergeseran yang diperlukan. Kapasitas array dibatasi oleh konstanta `NMAX`.

## Unguided

### 1. nim.go

```go
package main

import "fmt"

const NMAX int = 2002

type tabNIM [NMAX]int

func cariNIM(T tabNIM, n, x int, idx *int) {
	*idx = -1
	for i := 0; i < n; i++ {
		if T[i] == x {
			*idx = i
			break
		}
	}
}

func ubahNIM(T *tabNIM, idx, baru int) {
	T[idx] = baru
}

func cetak(T tabNIM, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i])
	}
}

func main() {
	var T tabNIM
	var n, target, baru int

	fmt.Scan(&n)
	if n > NMAX {
		n = NMAX
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}

	fmt.Scan(&target)

	var idx int
	cariNIM(T, n, target, &idx)

	if idx != -1 {
		fmt.Scan(&baru)
		ubahNIM(&T, idx, baru)
		fmt.Printf("Mahasiswa dengan NIM %d terdaftar pada posisi ke-%d\n", target, idx+1)
		fmt.Println("Daftar NIM setelah terjadi perubahan data:")
		cetak(T, n)
	} else {
		fmt.Println("NIM tidak ditemukan dalam sistem")
	}
}
```

##### Output
![Screenshot Output Unguided](unguided/nim/output.png)

#### Deskripsi
Program `nim.go` membaca sejumlah NIM ke dalam array, lalu mencari NIM target yang dimasukkan pengguna. Prosedur `cariNIM` menggunakan parameter pointer `idx` untuk mengirimkan indeks hasil pencarian kembali ke `main`; nilai `-1` menandakan NIM tidak ditemukan. Jika NIM ditemukan, program membaca NIM pengganti dan memanggil prosedur `ubahNIM` untuk memperbarui elemen array melalui pointer. Prosedur `cetak` kemudian menampilkan seluruh NIM setelah perubahan. Jika target tidak ditemukan, program menampilkan pesan bahwa NIM tidak terdaftar.

## Kesimpulan
Prosedur di Go dibuat menggunakan fungsi tanpa nilai kembali dan dapat digunakan untuk memisahkan tugas-tugas program. Parameter pointer memungkinkan prosedur mengubah data yang berada di luar prosedur, seperti array dan variabel indeks. Pada praktikum ini, prosedur digunakan untuk membaca, menggeser, mencari, mengubah, dan mencetak data array.

## Referensi
1. The Go Authors. (t.t.). A Tour of Go: Pointers. Diakses pada 8 Desember 2026 melalui https://go.dev/tour/moretypes/1.
2. The Go Authors. (t.t.). The Go Programming Language Specification: Function declarations. Diakses pada 8 Desember 2026 melalui https://go.dev/ref/spec#Function_declarations.
3. Laboratorium Praktikum Informatika Universitas Telkom. (2026). Modul 11 - Algoritma & Pemrograman 2(Go): Prosedur. Bandung: Fakultas Informatika Universitas Telkom.