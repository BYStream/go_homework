package main

import (
	"fmt"
)

func removeDuplicates(nums []int) (int, []int) {
	if len(nums) == 0 {
		return 0, nums
	}

	slow := 1
	arr := []int{nums[0]}
	for fast := 1; fast < len(nums); fast++ {
		if nums[fast] != nums[fast-1] {
			nums[slow] = nums[fast]
			arr = append(arr, nums[fast])
			slow++
		}
	}

	return slow, arr
}
func main() {
	ints := []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}
	num, arr := removeDuplicates(ints)
	fmt.Println(num, ", nums =", arr)
}
