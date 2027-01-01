package main

import "fmt"

const NMAX = 1000

type barang struct {
	nama  string
	harga int
}

type tabBarang [NMAX]barang

func inputBarang(A *tabBarang, n int) {
	var i int
	for i = 0; i < n; i++ {
		fmt.Scan(&A[i].nama, &A[i].harga)
	}
}

func selectionSort(A *tabBarang, n int) {
	var i, j, idxMin int
	var temp barang

	for i = 0; i < n-1; i++ {
		idxMin = i
		for j = i + 1; j < n; j++ {
			if len(A[j].nama) < len(A[idxMin].nama) {
				idxMin = j
			} else if len(A[j].nama) == len(A[idxMin].nama) && A[j].nama < A[idxMin].nama {
				idxMin = j
			}
		}
		temp = A[i]
		A[i] = A[idxMin]
		A[idxMin] = temp
	}
}

func tampilBarang(A tabBarang, n int) {
	var i int
	fmt.Println("Data setelah diurutkan:")
	for i = 0; i < n; i++ {
		fmt.Println(A[i].nama, A[i].harga)
	}
}

func main() {
	var A tabBarang
	var n int

	fmt.Scan(&n)
	inputBarang(&A, n)
	selectionSort(&A, n)
	tampilBarang(A, n)
}
