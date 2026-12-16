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
