package main

import "fmt"

const NMAX = 90

type tabFibonacci [NMAX]int

func buatFibonacci(A *tabFibonacci, n int) {
	if n <= 0 {
		return
	}
	A[0] = 0
	if n > 1 {
		A[1] = 1
	}
	for i := 2; i < n; i++ {
		A[i] = A[i-1] + A[i-2]
	}
}

func binarySearch(A tabFibonacci, n int, x int) bool {
	kiri := 0
	kanan := n - 1

	for kiri <= kanan {
		tengah := kiri + (kanan-kiri)/2
		if A[tengah] == x {
			return true
		} else if A[tengah] < x {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return false
}

func main() {
	var n, x int
	if _, err := fmt.Scan(&n, &x); err != nil {
		return
	}

	var A tabFibonacci
	buatFibonacci(&A, n)

	fmt.Print("Deret Fibonacci:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()

	if binarySearch(A, n, x) {
		fmt.Printf("Angka %d ditemukan\n", x)
	} else {
		fmt.Printf("Angka %d tidak ditemukan\n", x)
	}
}
