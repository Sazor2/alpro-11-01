package main

import "fmt"

func konversiBerat(kg float64, gram, ons, pon *float64) {
	*gram = kg * 1000
	*ons = *gram / 100
	*pon = *gram / 500
}

func main() {
	var kg float64
	if _, err := fmt.Scan(&kg); err != nil {
		return
	}

	var gram, ons, pon float64
	konversiBerat(kg, &gram, &ons, &pon)

	fmt.Printf("%gg %g ons %g pon\n", gram, ons, pon)
}
