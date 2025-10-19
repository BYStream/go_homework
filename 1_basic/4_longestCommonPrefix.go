package main

import (
	"fmt"
	"math"
)

func longestCommonPrefix(strs []string) string {
	//空输入处理
	if len(strs) == 0 {
		return "empty strings"
	}

	// 找出最短字符串长度
	minLen := math.MaxInt32
	for _, s := range strs {
		if len(s) < minLen {
			minLen = len(s)
		}
	}
	//fmt.Println(minLen)
	// 逐个字符比较
	for i := 0; i < minLen; i++ {
		char := strs[0][i]
		for j := 1; j < len(strs); j++ {
			if strs[j][i] != char {
				return strs[0][:i]
			}
		}
	}

	return strs[0][:minLen]
}

func main() {
	str := []string{"frlower", "frlow", "frlight"}
	fmt.Println(longestCommonPrefix(str))
}
