package main

import (
	"fmt"
)

func singleNumber(nums []int) int {
	//var m1 map[int]bool
	m1 := make(map[int]bool)
	for i := range nums {
		if _, exist := m1[nums[i]]; exist {
			m1[nums[i]] = false
		} else {
			m1[nums[i]] = true
		}
	}
	//fmt.Println(m1)
	res := 0
	for k, v := range m1 {
		if v {
			return k
		}
	}
	return res
}

func main() {
	nums := []int{4, 1, 2, 1, 2}
	fmt.Println(singleNumber(nums))
}
