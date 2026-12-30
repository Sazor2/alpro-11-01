package main

import "fmt"

func konversi(km, m, cm int) int {
	return km*100000 + m*100 + cm
}

func main() {
	var km, m, cm int
	if _, err := fmt.Scan(&km, &m, &cm); err != nil {
		return
	}

	hasil := konversi(km, m, cm)
	fmt.Printf("Hasil konversi = %d cm\n", hasil)
}
