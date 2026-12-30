package main

import (
	"fmt"
	"math"
)

type Mahasiswa struct {
	Nama       string
	UTS        float64
	UAS        float64
	Tugas      float64
	NilaiAkhir float64
}

func hitungNilaiAkhir(uts, uas, tugas float64) float64 {
	nilai := 0.3*uts + 0.4*uas + 0.3*tugas
	return math.Round(nilai*10) / 10
}

func urutkanPeringkat(data []Mahasiswa) {
	for i := 1; i < len(data); i++ {
		key := data[i]
		j := i - 1
		for j >= 0 && (data[j].NilaiAkhir < key.NilaiAkhir ||
			(data[j].NilaiAkhir == key.NilaiAkhir && data[j].Nama > key.Nama)) {
			data[j+1] = data[j]
			j--
		}
		data[j+1] = key
	}
}

func main() {
	var n int
	if _, err := fmt.Scan(&n); err != nil || n <= 0 {
		return
	}
	if n > 100 {
		n = 100
	}

	data := make([]Mahasiswa, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].Nama, &data[i].UTS, &data[i].UAS, &data[i].Tugas)
		data[i].NilaiAkhir = hitungNilaiAkhir(data[i].UTS, data[i].UAS, data[i].Tugas)
	}

	urutkanPeringkat(data)

	for i := 0; i < n; i++ {
		fmt.Printf("%s %g\n", data[i].Nama, data[i].NilaiAkhir)
	}
}
