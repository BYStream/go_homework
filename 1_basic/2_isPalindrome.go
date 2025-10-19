package main

import (
	"fmt"
)

func isPalindrome(x int) bool {
	rev := 0
	for x > rev {
		rev = rev*10 + x%10
		x /= 10
	}
	return x == rev
}

func main() {
	fmt.Println(isPalindrome(1772332771))
}
