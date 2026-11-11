package main

import "fmt"

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func isValid(n int) bool {
	s := fmt.Sprintf("%d", n)
	sumDigits := 0
	for i := 0; i < len(s); i++ {
		sumDigits += int(s[i] - '0')
		if i > 0 && s[i] < s[i-1] {
			return false
		}
	}
	return isPrime(sumDigits)
}

func main() {
	var l, r int
	if _, err := fmt.Scan(&l, &r); err != nil {
		return
	}

	count := 0
	for i := l; i <= r; i++ {
		if isValid(i) {
			count++
		}
	}
	fmt.Println(count)
}
