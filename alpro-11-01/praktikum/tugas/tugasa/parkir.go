package main

import "fmt"

func main() {
	var h1, m1, h2, m2 int
	fmt.Scan(&h1, &m1, &h2, &m2)

	if h1 < 7 {
		h1 += 12
	}
	if h2 < 7 || (h2 < h1 && h2 != 12) {
		h2 += 12
	}
	if h2 == 12 && h1 != 12 && h2 < h1 {
		h2 += 12
	}

	totalMenit1 := h1*60 + m1
	totalMenit2 := h2*60 + m2

	selisihMenit := totalMenit2 - totalMenit1

	jam := selisihMenit / 60
	menit := selisihMenit % 60

	fmt.Println(jam, "jam", menit, "menit")
}
