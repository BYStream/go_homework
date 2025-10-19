// 题目 ：实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。
// 考察点 ：通道的缓冲机制。
package main

import (
	"fmt"
	"sync"
)

func ChannelSend(ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= 100; i++ {
		ch <- i
		fmt.Printf("Sended: %d\n", i)
	}
	close(ch)
}

func ChannelRecieve(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := range ch {
		fmt.Printf("Recieved: %d\n", i)
	}
}

func main() {
	numChan := make(chan int, 4)

	var wg sync.WaitGroup
	wg.Add(2)

	go ChannelSend(numChan, &wg)
	go ChannelRecieve(numChan, &wg)

	wg.Wait()
	fmt.Println("End printing")
}
