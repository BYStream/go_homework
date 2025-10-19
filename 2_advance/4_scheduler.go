// 题目 ：设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。
// 考察点 ：协程原理、并发任务调度。
package main

import (
	"fmt"
	"math/rand"
	"time"
)

type Task func(name string) string

type TaskResult struct {
	Name     string
	Duration time.Duration
	Result   string
}

func Scheduler(tasks map[string]Task) []TaskResult {
	resultCh := make(chan TaskResult, len(tasks))

	for name, task := range tasks {
		go func(taskName string, taskFunc Task, ch chan<- TaskResult) {
			start := time.Now()
			result := taskFunc(taskName)
			duration := time.Since(start)
			ch <- TaskResult{
				Name:     taskName,
				Duration: duration,
				Result:   result,
			}
		}(name, task, resultCh)
	}

	results := make([]TaskResult, 0, len(tasks))

	for range tasks {
		results = append(results, <-resultCh)
	}

	return results
}

func main() {

	tasks := map[string]Task{
		"Task 1": func(name string) string {
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			return name + " Executed Sucessfully"
		},
		"Task 2": func(name string) string {
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			return name + " Executed Sucessfully"
		},
		"Task 3": func(name string) string {
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			return name + " Executed Sucessfully"
		},
	}

	startTime := time.Now()
	results := Scheduler(tasks)
	totalDuration := time.Since(startTime)

	for _, res := range results {
		fmt.Printf("%s：Duration %v，Result：%s\n", res.Name, res.Duration, res.Result)
	}
	fmt.Printf("Total Duration：%v\n", totalDuration)

}
