package main

import "fmt"

func mengurutkanMenurun(a, b *int) {
	if *a < *b {
		*a, *b = *b, *a
	}
}

func main() {
	var x, y int
	for {
		if _, err := fmt.Scan(&x, &y); err != nil {
			break
		}
		if x == y {
			break
		}
		mengurutkanMenurun(&x, &y)
		fmt.Printf("%d %d\n", x, y)
	}
}
