// 题目 ：实现一个函数，接收一个整数切片的指针，将切片中的每个元素乘以2。
// 考察点 ：指针运算、切片操作。
package main

import (
	"fmt"
)

func timesTwo(sli *[]int) {
	for i := 0; i < len(*sli); i++ {
		(*sli)[i] = (*sli)[i] * 2
	}
}

func main() {
	num_input := []int{10, 20, 30, 40}
	timesTwo(&num_input)
	fmt.Println(num_input)
}
