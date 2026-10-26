package main

import "fmt"

func main() {
	var n, m, x, y int

	fmt.Scan(&n, &m, &x, &y)

	donat := 0

	for n >= x && m >= y {
		donat++
		n -= x
		m -= y
	}

	fmt.Println(donat)
}
