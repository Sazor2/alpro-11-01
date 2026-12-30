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

func pasanganTerdekat(arr []int) (int, int, int) {
	insertionSort(arr)

	minJarak := arr[1] - arr[0]
	a, b := arr[0], arr[1]

	for i := 1; i < len(arr)-1; i++ {
		jarak := arr[i+1] - arr[i]
		if jarak < minJarak {
			minJarak = jarak
			a, b = arr[i], arr[i+1]
		}
	}

	return a, b, minJarak
}

func main() {
	var n int
	if _, err := fmt.Scan(&n); err != nil || n < 2 {
		return
	}

	titik := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&titik[i])
	}

	a, b, jarak := pasanganTerdekat(titik)
	fmt.Printf("%d %d %d\n", a, b, jarak)
}
