package main

import "fmt"

const NMAX int = 9999

type arrReal [NMAX]float64

func bacaData(A *arrReal, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A arrReal, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("%.1f", A[i])
	}
	fmt.Println(".")
}

func cariMaksMin(A arrReal, n int, iMaks, iMin *int) {
	*iMaks = 0
	*iMin = 0
	for i := 1; i < n; i++ {
		if A[i] > A[*iMaks] {
			*iMaks = i
		}
		if A[i] < A[*iMin] {
			*iMin = i
		}
	}
}

func rataRata(A arrReal, n int) float64 {
	if n <= 0 {
		return 0
	}
	var total float64
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return total / float64(n)
}

func balikData(A *arrReal, n int) {
	for i := 0; i < n/2; i++ {
		A[i], A[n-1-i] = A[n-1-i], A[i]
	}
}

func main() {
	var A arrReal
	var n int

	fmt.Scan(&n)
	if n < 1 {
		return
	}
	if n > NMAX {
		n = NMAX
	}

	bacaData(&A, n)

	fmt.Print("Data awal: ")
	cetakData(A, n)

	var iMaks, iMin int
	cariMaksMin(A, n, &iMaks, &iMin)

	fmt.Printf("Tertinggi: %.1f (data ke-%d)\n", A[iMaks], iMaks+1)
	fmt.Printf("Terendah: %.1f (data ke-%d)\n", A[iMin], iMin+1)
	fmt.Printf("Rata-rata: %.2f\n", rataRata(A, n))

	balikData(&A, n)
	fmt.Print("Data setelah dibalik: ")
	cetakData(A, n)
}
