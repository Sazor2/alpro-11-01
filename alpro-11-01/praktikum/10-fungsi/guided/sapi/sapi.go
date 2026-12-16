package main

import "fmt"

const NMAX int = 10000

type Arr [NMAX]int

func bacaData(T *Arr, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
}

func geserkanan(T *Arr, n int) {
	if n <= 1 {
		return
	}
	temp := T[n-1]
	for i := n - 1; i > 0; i-- {
		T[i] = T[i-1]
	}
	T[0] = temp
}

func cetak(T Arr, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(T[i])
	}
	fmt.Println()
}

func main() {
	var T Arr
	var n, k int

	fmt.Scan(&n, &k)
	if n < 1 {
		return
	}
	if n > NMAX {
		n = NMAX
	}

	bacaData(&T, n)

	geser := k % n
	for i := 0; i < geser; i++ {
		geserkanan(&T, n)
	}

	cetak(T, n)
}
