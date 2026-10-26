package main

import "fmt"

func main() {
	var x int

	fmt.Scan(&x)

	isCantik := true
	digitBerikutnya := x % 10
	x = x / 10

	for x > 0 {
		digitSekarang := x % 10
		if digitSekarang > digitBerikutnya {
			isCantik = false
		}
		digitBerikutnya = digitSekarang
		x = x / 10
	}

	fmt.Println(isCantik)
}
