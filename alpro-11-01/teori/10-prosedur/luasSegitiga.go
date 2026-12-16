package main

import (
	"fmt"
)

func hitungLuasSegitiga(alas *int, tinggi *int, luas *float64) {
	*luas = (float64(*alas) * float64(*tinggi)) * 1.0 / 2.0
}

func main() {
	var n, i, a, t int
	var hasil float64

	fmt.Scanln(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&a, &t)
		hitungLuasSegitiga(&a, &t, &hasil)
		fmt.Println(hasil)
	}
}
