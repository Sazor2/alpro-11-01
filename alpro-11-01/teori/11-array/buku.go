package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const maxBuku = 500

type buku struct {
	kode     string
	judul    string
	penerbit string
	tahun    int
}

type tabBuku [maxBuku]buku

func tambahBuku(T *tabBuku, N *int, reader *bufio.Reader) {
	if *N >= maxBuku {
		fmt.Println("data penuh")
		return
	}

	line, err := reader.ReadString('\n')
	if err != nil && len(strings.TrimSpace(line)) == 0 {
		return
	}
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) < 4 {
		return
	}

	tahun, err := strconv.Atoi(fields[len(fields)-1])
	if err != nil {
		return
	}
	penerbit := fields[len(fields)-2]
	kode := fields[0]
	judul := strings.Join(fields[1:len(fields)-2], " ")

	T[*N] = buku{
		kode:     kode,
		judul:    judul,
		penerbit: penerbit,
		tahun:    tahun,
	}
	*N++
}

func cetak(T tabBuku, N int, X string) {
	for i := 0; i < N; i++ {
		if T[i].penerbit == X {
			fmt.Printf("Kode: %s, Judul: %s, Penerbit: %s, Tahun: %d\n",
				T[i].kode, T[i].judul, T[i].penerbit, T[i].tahun)
		}
	}
}

func main() {
	var T tabBuku
	var N int

	reader := bufio.NewReader(os.Stdin)
	for i := 0; i < 10; i++ {
		tambahBuku(&T, &N, reader)
	}

	targetLine, err := reader.ReadString('\n')
	if err != nil && len(strings.TrimSpace(targetLine)) == 0 {
		return
	}
	target := strings.TrimSpace(targetLine)
	if target == "" {
		target = "Gramedia"
	}

	cetak(T, N, target)
}
