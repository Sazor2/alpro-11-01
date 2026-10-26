package main

import "fmt"

func main() {
	var poin int
	total := 0

	// Membaca masukan poin pertama
	fmt.Scan(&poin)

	// Perulangan membaca dan menjumlahkan poin selama masukan belum bernilai 0
	for poin != 0 {
		total += poin
		fmt.Scan(&poin)
	}

	// Menampilkan total poin akhir
	fmt.Println(total)
}
