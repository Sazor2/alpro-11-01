package main

import "fmt"

func kuadran(x, y int) string {
	if x == 0 && y == 0 {
		return "Titik Asal"
	} else if x == 0 {
		return "Sumbu Y"
	} else if y == 0 {
		return "Sumbu X"
	} else if x > 0 && y > 0 {
		return "Kuadran I"
	} else if x < 0 && y > 0 {
		return "Kuadran II"
	} else if x < 0 && y < 0 {
		return "Kuadran III"
	}
	return "Kuadran IV"
}

func main() {
	var x, y int
	if _, err := fmt.Scan(&x, &y); err != nil {
		return
	}

	fmt.Println(kuadran(x, y))
}
