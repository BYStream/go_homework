// 题目 ：使用原子操作（ sync/atomic 包）实现一个无锁的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
// 考察点 ：原子操作、并发数据安全。

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func Counter(init int64) int64 {
	var wg sync.WaitGroup
	res := init

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				//fmt.Println("Tread", i, "output:", res)
				atomic.AddInt64(&res, 1)
			}
		}()
	}

	wg.Wait()
	return res
}

func main() {
	//init := 0

	fmt.Println("End counting, final result:", Counter(0))
}
