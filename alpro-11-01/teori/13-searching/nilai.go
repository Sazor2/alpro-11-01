package main

import "fmt"

const maxMonster = 100

type Monster struct {
	Nama    string
	HP      int
	Attack  int
	Defense int
	Speed   int
}

type tabMonster [maxMonster]Monster

func ekstremHP(arr tabMonster, n int, hpMax, hpMin *string) {
	*hpMax = arr[0].Nama
	*hpMin = arr[0].Nama

	maxVal := arr[0].HP
	minVal := arr[0].HP

	for i := 1; i < n; i++ {
		if arr[i].HP > maxVal {
			maxVal = arr[i].HP
			*hpMax = arr[i].Nama
		}
		if arr[i].HP < minVal {
			minVal = arr[i].HP
			*hpMin = arr[i].Nama
		}
	}
}

func cariMonster(arr tabMonster, n int, target string) (Monster, bool) {
	for i := 0; i < n; i++ {
		if arr[i].Nama == target {
			return arr[i], true
		}
	}
	return Monster{}, false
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

	if n > maxMonster {
		n = maxMonster
	}

	var arr tabMonster
	for i := 0; i < n; i++ {
		fmt.Scan(&arr[i].Nama, &arr[i].HP, &arr[i].Attack, &arr[i].Defense, &arr[i].Speed)
	}

	var target string
	fmt.Scan(&target)

	var hpMax, hpMin string
	ekstremHP(arr, n, &hpMax, &hpMin)

	fmt.Println(hpMax)
	fmt.Println(hpMin)

	if m, found := cariMonster(arr, n, target); found {
		fmt.Printf("%s %d %d %d\n", m.Nama, m.HP, m.Attack, m.Defense)
	} else {
		fmt.Println("Monster tidak ditemukan")
	}
}
