// 题目 ：编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
// 考察点 ： sync.Mutex 的使用、并发数据安全。
package main

import (
	"fmt"
	"sync"
)

func Counter(init int) int {
	var mu sync.Mutex
	var wg sync.WaitGroup
	res := init
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				mu.Lock()
				//fmt.Println("Tread", i, "output:", res)
				res++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	return res
}

func main() {
	init := 0

	fmt.Println("End counting, final result:", Counter(init))
}
