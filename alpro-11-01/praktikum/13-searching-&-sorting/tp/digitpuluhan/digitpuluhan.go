package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func lebihKecilPuluhan(a, b int) bool {
	pa, pb := puluhan(a), puluhan(b)
	if pa != pb {
		return pa < pb
	}
	return a < b
}

func insertionSortPuluhan(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		j := i
		temp := A[j]
		for j > 0 && lebihKecilPuluhan(temp, A[j-1]) {
			A[j] = A[j-1]
			j--
		}
		A[j] = temp
	}
}

func cariPuluhan(A arrInt, n, d int) {
	first := true
	for i := 0; i < n; i++ {
		p := puluhan(A[i])
		if p == d {
			if !first {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			first = false
		} else if p > d {
			break
		}
	}
	if first {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var A arrInt
	var n, d int

	fmt.Scan(&n)
	if n < 1 {
		return
	}
	if n > 100 {
		n = 100
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&d)

	insertionSortPuluhan(&A, n)

	fmt.Print("Data setelah sorting: ")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()

	fmt.Printf("Bilangan dengan digit puluhan %d: ", d)
	cariPuluhan(A, n, d)
}
