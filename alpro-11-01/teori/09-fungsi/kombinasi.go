package main

import "fmt"

func faktorial(n int) int {
	hasil := 1
	for i := 2; i <= n; i++ {
		hasil *= i
	}
	return hasil
}

func kombinasi(x, y int) int {
	n, r := x, y
	if y > x {
		n, r = y, x
	}
	return faktorial(n) / (faktorial(r) * faktorial(n-r))
}

func main() {
	var x, y int
	if _, err := fmt.Scan(&x, &y); err != nil {
		return
	}

	fmt.Printf("%d %d %d\n", faktorial(x), faktorial(y), kombinasi(x, y))
}
