package main

import "fmt"

func main() {
	var belanja float64
	var bersedia bool

	fmt.Scan(&belanja, &bersedia)

	dapatKartu := bersedia
	dapatDiskon := belanja >= 100000

	totalBayar := belanja
	if dapatDiskon {
		totalBayar -= belanja * 0.10
	}

	dapatCashback := dapatKartu && totalBayar >= 200000
	if dapatCashback {
		totalBayar -= 75000
	}

	fmt.Printf("Kartu? %t\n", dapatKartu)
	fmt.Printf("Diskon? %t\n", dapatDiskon)
	fmt.Printf("Cashback? %t\n", dapatCashback)
	fmt.Printf("Rp. %.0f\n", totalBayar)
}
