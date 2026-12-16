# <h1 align="center">Tugas Pendahuluan Modul 11 - Prosedur</h1>
<p align="center">Nabil Aqbar Kurniawijaya Putra - 1090926000021</p>

### 1. Prosedur dan Pointer dalam Bahasa Go
Prosedur adalah bagian program yang menjalankan suatu tugas tanpa mengembalikan nilai. Dalam bahasa Go tidak terdapat kata kunci `procedure` khusus; prosedur dibuat menggunakan `func` tanpa tipe nilai kembali. Prosedur dapat menerima data melalui parameter dan dipanggil dari fungsi lain, seperti `main`.

Go meneruskan argumen berdasarkan nilai. Agar prosedur dapat mengubah variabel asal, alamat variabel dapat dikirimkan menggunakan pointer. Operator `&` digunakan untuk mengambil alamat variabel, sedangkan operator `*` digunakan untuk mengakses nilai yang ditunjuk pointer. Contoh:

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

Parameter `a` dan `b` menerima alamat `x` dan `y`. Karena prosedur mengubah nilai yang ditunjuk oleh pointer, nilai variabel asal juga berubah.

### 2. sekolah.go

```go
package main

import "fmt"

const NMAX int = 1001

type tabMurid [NMAX]string

func cariMurid(T tabMurid, n int, nama string, posisi *int, ketemu *bool) {
	*ketemu = false
	*posisi = -1
	for i := 0; i < n; i++ {
		if T[i] == nama {
			*ketemu = true
			*posisi = i + 1
			break
		}
	}
}

func hitungHuruf(T tabMurid, n int, h byte, jumlah *int) {
	*jumlah = 0
	for i := 0; i < n; i++ {
		if len(T[i]) > 0 && T[i][0] == h {
			*jumlah++
		}
	}
}

func main() {
	var T tabMurid
	var n int
	var target string

	fmt.Scan(&n)
	if n > NMAX {
		n = NMAX
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
	fmt.Scan(&target)

	var pos int
	var found bool
	cariMurid(T, n, target, &pos, &found)

	if found {
		fmt.Printf("Murid terdaftar dan berada di urutan absen ke-%d\n", pos)
	} else {
		fmt.Println("Murid tidak terdaftar")
	}

	var jml int
	var hurufAwal byte
	if len(target) > 0 {
		hurufAwal = target[0]
		hitungHuruf(T, n, hurufAwal, &jml)
	}

	fmt.Printf("Jumlah murid dengan huruf awal %c: %d\n", hurufAwal, jml)
}
```

##### Output
![Screenshot Output TP](tp/sekolah/output.png)

#### Deskripsi
Program `sekolah.go` membaca daftar nama murid dan satu nama yang akan dicari. Prosedur `cariMurid` memeriksa apakah nama tersebut terdaftar dan mengirimkan status serta posisi absen melalui parameter pointer. Posisi yang ditampilkan dimulai dari 1. Prosedur `hitungHuruf` menghitung jumlah nama yang diawali huruf pertama dari nama target, lalu mengirimkan hasilnya melalui parameter pointer `jumlah`.

### 3. output.go (Penduduk)

```go
package main

import "fmt"

const NMAX int = 1000

type penduduk struct {
	nama  string
	tahun int
	kota  string
}

type tabPenduduk [NMAX]penduduk

func cariTahun(T tabPenduduk, n, th int, idx *int) {
	*idx = -1
	for i := 0; i < n; i++ {
		if T[i].tahun == th {
			*idx = i
			break
		}
	}
}

func tertuaTermuda(T tabPenduduk, n int, tua, muda *penduduk) {
	*tua = T[0]
	*muda = T[0]
	for i := 1; i < n; i++ {
		if T[i].tahun < tua.tahun {
			*tua = T[i]
		}
		if T[i].tahun > muda.tahun {
			*muda = T[i]
		}
	}
}

func main() {
	var T tabPenduduk
	var n, thCari int

	fmt.Scan(&n)
	if n < 1 {
		return
	}
	if n > NMAX {
		n = NMAX
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].tahun, &T[i].kota)
	}
	fmt.Scan(&thCari)

	var idx int
	cariTahun(T, n, thCari, &idx)

	if idx != -1 {
		fmt.Printf("%s %d %s ditemukan di index ke-%d\n", T[idx].nama, T[idx].tahun, T[idx].kota, idx)
	} else {
		fmt.Println("Data tidak ditemukan")
	}

	var tua, muda penduduk
	tertuaTermuda(T, n, &tua, &muda)

	fmt.Printf("Penduduk tertua: %s (%d)\n", tua.nama, tua.tahun)
	fmt.Printf("Penduduk termuda: %s (%d)\n", muda.nama, muda.tahun)
}
```

##### Output
![Screenshot Output TP](tp/penduduk/image.png)

#### Deskripsi
Program `output.go` membaca data penduduk berupa nama, tahun lahir, dan kota, kemudian mencari penduduk berdasarkan tahun lahir yang dimasukkan. Prosedur `cariTahun` mengirimkan indeks data yang ditemukan melalui parameter pointer `idx`; jika tidak ditemukan, nilainya tetap `-1`. Prosedur `tertuaTermuda` menerima pointer ke dua variabel bertipe `penduduk`, lalu mengisi data penduduk tertua dan termuda berdasarkan tahun lahir. Program menampilkan data yang cocok dengan tahun pencarian, serta nama dan tahun lahir penduduk tertua dan termuda.

## Kesimpulan
Prosedur di Go dibuat menggunakan fungsi tanpa nilai kembali. Pointer dapat digunakan sebagai parameter agar prosedur dapat mengubah data atau mengirimkan hasil melalui variabel yang diberikan. Pada tugas pendahuluan ini, prosedur dengan pointer digunakan untuk mencari data murid dan penduduk, menghitung jumlah nama berdasarkan huruf awal, serta menentukan penduduk tertua dan termuda.