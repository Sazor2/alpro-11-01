package main

import "fmt"

type geoCircle struct {
	area          float64
	circumference float64
}

type circle struct {
	radius   float64
	color    string
	property geoCircle
}

func isiData(lingkaran *circle) {
	fmt.Scan(&lingkaran.radius, &lingkaran.color)
}

func hitung(lingkaran *circle) {
	const pi = 3.14
	lingkaran.property.area = pi * lingkaran.radius * lingkaran.radius
	lingkaran.property.circumference = 2 * pi * lingkaran.radius
}

func main() {
	var lingkaran circle
	isiData(&lingkaran)
	hitung(&lingkaran)
	fmt.Printf("%g %g\n", lingkaran.property.area, lingkaran.property.circumference)
}
