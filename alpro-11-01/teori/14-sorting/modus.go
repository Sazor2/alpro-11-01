package main

import "fmt"

func insertionSort(arr []int) {
	for i := 1; i < len(arr); i++ {
		key := arr[i]
		j := i - 1
		for j >= 0 && arr[j] > key {
			arr[j+1] = arr[j]
			j--
		}
		arr[j+1] = key
	}
}

func cariModus(arr []int) int {
	if len(arr) == 0 {
		return 0
	}

	insertionSort(arr)

	modus := arr[0]
	maxFreq := 1

	currVal := arr[0]
	currFreq := 1

	for i := 1; i < len(arr); i++ {
		if arr[i] == currVal {
			currFreq++
		} else {
			if currFreq > maxFreq {
				maxFreq = currFreq
				modus = currVal
			}
			currVal = arr[i]
			currFreq = 1
		}
	}

	if currFreq > maxFreq {
		modus = currVal
	}

	return modus
}

func main() {
	var n int
	if _, err := fmt.Scan(&n); err != nil || n <= 0 {
		return
	}

	data := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i])
	}

	fmt.Println(cariModus(data))
}
