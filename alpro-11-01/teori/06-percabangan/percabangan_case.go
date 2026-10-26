package main

import "fmt"

func main() {
	lamp_status := "Merah"

	if lamp_status == "Merah" {
		fmt.Println("Lampu merah, berhenti!")
	} else if lamp_status == "Kuning" {
		fmt.Println("Lampu kuning, bersiap!")
	} else if lamp_status == "Hijau" {
		fmt.Println("Lampu hijau, jalan!")
	} else {
		fmt.Println("Lampu tidak dikenal!")
	}
}
