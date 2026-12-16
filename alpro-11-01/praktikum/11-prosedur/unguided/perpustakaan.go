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
