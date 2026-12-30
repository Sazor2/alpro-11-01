package main

import "fmt"

func deretKuadrat(n int) int {
	total := 0
	for i := 1; i <= n; i++ {
		total += i * i
	}
	return total
}

func main() {
	var n int
	if _, err := fmt.Scan(&n); err != nil {
		return
	}

	fmt.Println(deretKuadrat(n))
}
