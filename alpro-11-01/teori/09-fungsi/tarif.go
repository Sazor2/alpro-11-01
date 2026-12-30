package main

import "fmt"

func tarifParkir(jam int) int {
	if jam <= 0 {
		return 0
	}
	if jam <= 2 {
		return 5000
	}
	return 5000 + (jam-2)*3000
}

func main() {
	var jam int
	if _, err := fmt.Scan(&jam); err != nil {
		return
	}

	fmt.Println(tarifParkir(jam))
}
