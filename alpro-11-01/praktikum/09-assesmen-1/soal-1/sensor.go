package main

import "fmt"

func main() {
	var val, prev int
	var count int
	var maxVal, minVal int
	var sum int

	fmt.Scan(&prev)

	maxVal = prev
	minVal = prev
	sum = prev
	count = 1

	for {
		fmt.Scan(&val)

		if val == prev {
			break
		}

		if val > maxVal {
			maxVal = val
		}
		if val < minVal {
			minVal = val
		}

		count++
		sum += val
		prev = val
	}

	avg := float64(sum) / float64(count)
	fmt.Printf("%d %d %.2f\n", maxVal, minVal, avg)
}
