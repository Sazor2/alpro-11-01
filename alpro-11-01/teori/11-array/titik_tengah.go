package main

import "fmt"

type titik struct {
	x, y float64
}

func tengah(P1, P2 titik) titik {
	return titik{
		x: (P1.x + P2.x) / 2,
		y: (P1.y + P2.y) / 2,
	}
}

func main() {
	var P1, P2 titik
	if _, err := fmt.Scan(&P1.x, &P1.y, &P2.x, &P2.y); err != nil {
		return
	}

	hasil := tengah(P1, P2)
	fmt.Printf("%g %g\n", hasil.x, hasil.y)
}
