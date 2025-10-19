package main

import (
	"fmt"
)

func twoSum(nums []int, target int) []int {
	arr := []int{}
	for i := 0; i < len(nums); i++ {
		for j := 1; j < len(nums)-1; j++ {
			if (nums[i] + nums[j]) == target {
				arr = append(arr, nums[i])
				arr = append(arr, nums[j])
			}
		}
	}
	return arr
}

func main() {
	ints := []int{3, 2, 4}
	tar := 6
	fmt.Println(twoSum(ints, tar))
}
