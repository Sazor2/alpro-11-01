package main

import "fmt"

func main() {
	var n int
	if _, err := fmt.Scan(&n); err != nil {
		return
	}

	var min int
	for i := 0; i < n; i++ {
		var lebar int
		fmt.Scan(&lebar)
		if i == 0 || lebar < min {
			min = lebar
		}
	}
	fmt.Println(min)
}
