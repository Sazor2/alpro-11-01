package main

import "fmt"

func main() {
	var keuntunganLalu, keuntunganIni float64

	fmt.Scan(&keuntunganLalu, &keuntunganIni)

	if keuntunganIni > keuntunganLalu {
		selisih := keuntunganIni - keuntunganLalu
		fmt.Printf("Peningkatan sebesar %.0f\n", selisih)
	} else if keuntunganIni < keuntunganLalu {
		selisih := keuntunganLalu - keuntunganIni
		fmt.Printf("Penurunan sebesar %.0f\n", selisih)
	} else {
		fmt.Println("Tetap")
	}
}
