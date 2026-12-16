package main

import "fmt"

func add(a, b int) int {
	return a + b
}

func eating() {
	fmt.Println("Saya lapar")
	fmt.Println("Saya ambil piring")
	fmt.Println("Saya ambil nasi")
	fmt.Println("Saya makan")
}

func hitungFF(x, y int) int {
	var hasil int
	hasil = 2*x + y - 5
	return hasil
}

func hitungF(x, y int) {
	var hasil int
	hasil = 2*x + y - 5
	fmt.Println(hasil)
}

func main() {
	fmt.Println(add(2, 3))
	eating()
	fmt.Println(hitungFF(2, 3))
	x := 2
	y := 3
	hitungF(2, 3)
	hitungF(x, y)
	hitungF(x, 3)
}
