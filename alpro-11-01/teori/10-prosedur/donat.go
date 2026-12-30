package main

import "fmt"

func kemasDonat(total int, p12, p6, p1 *int) {
	*p12 = total / 12
	sisa := total % 12
	*p6 = sisa / 6
	*p1 = sisa % 6
}

func main() {
	var total int
	if _, err := fmt.Scan(&total); err != nil {
		return
	}

	var p12, p6, p1 int
	kemasDonat(total, &p12, &p6, &p1)

	fmt.Printf("%d paket isi 12\n", p12)
	fmt.Printf("%d paket isi 6\n", p6)
	fmt.Printf("%d satuan\n", p1)
}
