package main

import "fmt"

const maxPembalap = 100

type Pembalap struct {
	Nama     string
	WaktuLap float64
	TopSpeed int
	PitStop  int
	Poin     int
}

type tabPembalap [maxPembalap]Pembalap

func analisisPembalap(arr tabPembalap, n int, topMax, topMin *string, tercepat *Pembalap) {
	*topMax = arr[0].Nama
	*topMin = arr[0].Nama
	*tercepat = arr[0]

	maxSpeed := arr[0].TopSpeed
	minSpeed := arr[0].TopSpeed

	for i := 1; i < n; i++ {
		if arr[i].TopSpeed > maxSpeed {
			maxSpeed = arr[i].TopSpeed
			*topMax = arr[i].Nama
		}
		if arr[i].TopSpeed < minSpeed {
			minSpeed = arr[i].TopSpeed
			*topMin = arr[i].Nama
		}
		if arr[i].WaktuLap < tercepat.WaktuLap {
			*tercepat = arr[i]
		}
	}
}

func main() {
	var n int
	if _, err := fmt.Scan(&n); err != nil {
		return
	}

	if n <= 0 {
		fmt.Println("Data kosong")
		return
	}

	if n > maxPembalap {
		n = maxPembalap
	}

	var arr tabPembalap
	for i := 0; i < n; i++ {
		fmt.Scan(&arr[i].Nama, &arr[i].WaktuLap, &arr[i].TopSpeed, &arr[i].PitStop, &arr[i].Poin)
	}

	var topMax, topMin string
	var tercepat Pembalap
	analisisPembalap(arr, n, &topMax, &topMin, &tercepat)

	fmt.Println(topMax)
	fmt.Println(topMin)
	fmt.Printf("%s %.2f %d %d %d\n", tercepat.Nama, tercepat.WaktuLap, tercepat.TopSpeed, tercepat.PitStop, tercepat.Poin)
}
