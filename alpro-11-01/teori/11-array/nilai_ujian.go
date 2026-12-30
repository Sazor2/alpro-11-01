package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type tabNilai [100]int

func inputData(scanner *bufio.Scanner, t *tabNilai, n *int) {
	*n = 0
	if !scanner.Scan() {
		return
	}
	line := scanner.Text()
	if idx := strings.Index(line, ":"); idx != -1 {
		line = line[idx+1:]
	}
	for _, tok := range strings.Fields(line) {
		val, err := strconv.Atoi(tok)
		if err != nil {
			continue
		}
		if val < 0 {
			break
		}
		if *n < 100 {
			t[*n] = val
			*n++
		}
	}
}

func tertinggi(t tabNilai, n int) int {
	if n <= 0 {
		return 0
	}
	maxVal := t[0]
	for i := 1; i < n; i++ {
		if t[i] > maxVal {
			maxVal = t[i]
		}
	}
	return maxVal
}

func main() {
	var kelasA, kelasB tabNilai
	var nA, nB int

	scanner := bufio.NewScanner(os.Stdin)
	inputData(scanner, &kelasA, &nA)
	inputData(scanner, &kelasB, &nB)

	fmt.Println(tertinggi(kelasA, nA))
	fmt.Println(tertinggi(kelasB, nB))
}
