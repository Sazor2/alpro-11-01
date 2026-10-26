package main

import "fmt"

func main() {
	var p int
	fmt.Scan(&p)

	kapasitasDewasa := 5
	kapasitasKecil := 2
	maksDewasa := 3
	maksKecil := 5

	pakaiDewasa := p / kapasitasDewasa
	sisa := p % kapasitasDewasa

	if pakaiDewasa > maksDewasa {
		pakaiDewasa = maksDewasa
		sisa = p - (maksDewasa * kapasitasDewasa)
	}

	pakaiKecil := sisa / kapasitasKecil
	if sisa%kapasitasKecil != 0 {
		pakaiKecil++
	}

	if pakaiKecil > maksKecil {
		pakaiKecil = maksKecil
	}

	totalKapasitas := (pakaiDewasa * kapasitasDewasa) + (pakaiKecil * kapasitasKecil)
	tidakBerangkat := 0
	if p > totalKapasitas {
		tidakBerangkat = p - totalKapasitas
	}

	if pakaiDewasa > 0 && pakaiKecil > 0 {
		if tidakBerangkat > 0 {
			fmt.Printf("Dewasa %d, kecil %d, dan %d tak berangkat\n", pakaiDewasa, pakaiKecil, tidakBerangkat)
		} else {
			fmt.Printf("Dewasa %d, kecil %d\n", pakaiDewasa, pakaiKecil)
		}
	} else if pakaiDewasa > 0 {
		if tidakBerangkat > 0 {
			fmt.Printf("Dewasa %d, dan %d tak berangkat\n", pakaiDewasa, tidakBerangkat)
		} else {
			fmt.Printf("Dewasa %d\n", pakaiDewasa)
		}
	} else if pakaiKecil > 0 {
		if tidakBerangkat > 0 {
			fmt.Printf("Kecil %d, dan %d tak berangkat\n", pakaiKecil, tidakBerangkat)
		} else {
			fmt.Printf("Kecil %d\n", pakaiKecil)
		}
	} else {
		fmt.Printf("%d tak berangkat\n", tidakBerangkat)
	}
}
