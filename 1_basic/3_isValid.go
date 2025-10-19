package main

import (
	"fmt"
	"strings"
)

func isValid(s string) bool {
	for i := 0; i <= len(s)*3/2; i++ {
		s = strings.Replace(s, "()", "", -1)
		s = strings.Replace(s, "[]", "", -1)
		s = strings.Replace(s, "{}", "", -1)
		//fmt.Println(s)
	}
	return len(s) == 0
}

func main() {
	fmt.Println(isValid("()[({{{{{[]}}}}})]{}"))
}
