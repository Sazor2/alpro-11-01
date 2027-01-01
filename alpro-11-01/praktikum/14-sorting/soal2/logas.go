package main

import "fmt"

const NMAX = 50

type pengajuan struct {
	idAdjuan   int
	organisasi string
	kapasitas  int
	status     string
}

type tabPengajuan [NMAX]pengajuan

func sortByID(T *tabPengajuan, n int) {
	var i, j, idxMin int
	var temp pengajuan

	for i = 0; i < n-1; i++ {
		idxMin = i
		for j = i + 1; j < n; j++ {
			if T[j].idAdjuan < T[idxMin].idAdjuan {
				idxMin = j
			}
		}
		temp = T[i]
		T[i] = T[idxMin]
		T[idxMin] = temp
	}
}

func cetakDaftar(T tabPengajuan, n int) {
	var i int
	fmt.Println("Daftar Pengajuan")
	for i = 0; i < n; i++ {
		fmt.Printf("%d %s %d orang - %s\n", T[i].idAdjuan, T[i].organisasi, T[i].kapasitas, T[i].status)
	}
}

func binarySearchID(T tabPengajuan, n, idCari int) int {
	var kiri, kanan, tengah int
	kiri = 0
	kanan = n - 1

	for kiri <= kanan {
		tengah = (kiri + kanan) / 2
		if T[tengah].idAdjuan == idCari {
			return tengah
		} else if T[tengah].idAdjuan < idCari {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func prosesQuery(T tabPengajuan, n, q int) {
	var i, idCari, idx int
	fmt.Println("Hasil Pencarian")
	for i = 0; i < q; i++ {
		fmt.Scan(&idCari)
		idx = binarySearchID(T, n, idCari)
		if idx != -1 {
			fmt.Printf("%d %s: Kap.%d - %s\n", T[idx].idAdjuan, T[idx].organisasi, T[idx].kapasitas, T[idx].status)
		} else {
			fmt.Printf("%d: ID pengajuan tidak ditemukan\n", idCari)
		}
	}
}

func main() {
	var T tabPengajuan
	var n, q int

	fmt.Scan(&n, &q)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].idAdjuan, &T[i].organisasi, &T[i].kapasitas, &T[i].status)
	}
	sortByID(&T, n)
	cetakDaftar(T, n)
	prosesQuery(T, n, q)
}
