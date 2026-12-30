package main

import "fmt"

type Larik [128]int

func isiArray(arr *Larik, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&arr[i])
	}
}

func reverseArray(arr *Larik, n int) {
	for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
		arr[i], arr[j] = arr[j], arr[i]
	}
}

func isZigzag(arr Larik, n int) bool {
	if n <= 1 {
		return true
	}
	if n == 2 {
		return arr[0] != arr[1]
	}

	var prevDiff int
	for i := 1; i < n; i++ {
		diff := arr[i] - arr[i-1]
		if diff == 0 {
			return false
		}
		if i > 1 && ((diff > 0 && prevDiff > 0) || (diff < 0 && prevDiff < 0)) {
			return false
		}
		prevDiff = diff
	}
	return true
}

func main() {
	var n int
	if _, err := fmt.Scan(&n); err != nil {
		return
	}
	if n < 0 {
		n = 0
	}
	if n > 128 {
		n = 128
	}

	var arr Larik
	isiArray(&arr, n)

	fmt.Println("Zigzag sebelum reverse:", isZigzag(arr, n))

	reverseArray(&arr, n)
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(arr[i])
	}
	fmt.Println()

	fmt.Println("Zigzag sesudah reverse:", isZigzag(arr, n))
}
