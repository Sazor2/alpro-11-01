package main

import "fmt"

func main() {
	var tipe string
	countM := 0
	countK := 0
	countT := 0

	for {
		if _, err := fmt.Scan(&tipe); err != nil {
			break
		}

		if tipe == "M" {
			countM++
		} else if tipe == "K" {
			countK++
		} else if tipe == "T" {
			countT++
		} else {
			break
		}
	}
	fmt.Printf("tipe  M = %d\n", countM)
	fmt.Printf("tipe  K = %d\n", countK)
	fmt.Printf("tipe  T = %d\n", countT)
}
