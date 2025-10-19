// 题目 ：编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从1到10的整数，并将这些整数发送到通道中，另一个协程从通道中接收这些整数并打印出来。
// 考察点 ：通道的基本使用、协程间通信。
package main

import (
	"fmt"
)

func ChannelSend(ch chan<- int) {
	for i := 1; i <= 10; i++ {
		ch <- i
		fmt.Printf("Sended: %d\n", i)
	}
	close(ch)
}

func ChannelRecieve(ch <-chan int) {
	for i := range ch {
		fmt.Printf("Recieved: %d\n", i)
	}
}

func main() {
	numChan := make(chan int)

	go ChannelSend(numChan)
	go ChannelRecieve(numChan)

	var waitChan chan struct{} = make(chan struct{})
	go func() {
		ChannelRecieve(numChan)
		waitChan <- struct{}{}
	}()
	<-waitChan

	fmt.Println("End printing")
}
