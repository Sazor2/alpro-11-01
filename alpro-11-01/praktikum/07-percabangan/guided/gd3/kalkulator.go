package main

import "fmt"

func main() {
	var a, b int
	var op string
	fmt.Scanln(&a, &op, &b)

	switch op {
	case "+":
		fmt.Println(a + b)
	case "-":
		fmt.Println(a - b)
	case "*":
		fmt.Println(a * b)
	case "/":
		if b == 0 {
			fmt.Println("Error: Pembagian dengan nol tidak diperbolehkan")
		} else {
			fmt.Printf("%.2f\n", float64(a)/float64(b))
		}
	case "%":
		if b == 0 {
			fmt.Println("Error: Modulus dengan nol tidak diperbolehkan")
		} else {
			fmt.Println(a % b)
		}
	default:
		fmt.Println("Error: Operator tidak valid")
	}
}
