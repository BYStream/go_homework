package main

import (
	"fmt"
)

func plusOne(digits []int) []int {
	n := len(digits)

	for i := n - 1; i >= 0; i-- {
		digits[i]++
		digits[i] %= 10
		if digits[i] != 0 {
			return digits
		}
	}

	newDigits := make([]int, n+1)
	newDigits[0] = 1
	return newDigits
}

func main() {
	ints := []int{4, 3, 2, 9}
	fmt.Println(plusOne(ints))
}
