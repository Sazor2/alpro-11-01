package main

import "fmt"

func main() {
	var nilai int
	fmt.Print("Masukkan nilai: ")
	fmt.Scanf("%d", &nilai)

	if nilai >= 85 {
		fmt.Println("Nilai Anda A")
	} else if nilai >= 70 {
		fmt.Println("Nilai Anda B")
	} else if nilai >= 50 {
		fmt.Println("Nilai Anda C")
	} else {
		fmt.Println("Nilai Anda E")
	}
}
