package main

import (
	"fmt"
	"time"
)

// 起 10 个协程并发打印各自编号 + 主协程 sleep 1 秒观察（体会「不等就跑丢」+ 顺序乱）
func worker(id int) {
	fmt.Printf("worker %d\n", id)
}

// 无缓冲 channel：主协程发、子协程收，打印顺序证明「发送阻塞到有人收」
func produce(ch chan<- string) {
	for i := 1; i <= 3; i++ {
		ch <- fmt.Sprintf("produce %d", i)
	}
	close(ch)
}
func main() {
	for i := 1; i <= 10; i++ {
		go worker(i)
	}
	time.Sleep(time.Second)
	// 	worker 1
	// worker 3
	// worker 4
	// worker 5
	// worker 6
	// worker 7
	// worker 8
	// worker 9
	// worker 2
	// worker 10

	ch := make(chan string)
	fmt.Println("ch:", ch)
	go produce(ch)
	for task := range ch {
		fmt.Println("收到:", task)
	}
	fmt.Println("channel 已关闭")

	ch2 := make(chan int, 3)
	ch2 <- 1
	ch2 <- 2
	ch2 <- 3
	// ch2 <- 4  //"带缓冲 3 塞第 4 个阻塞
	// 	atal error: all goroutines are asleep - deadlock!

	// goroutine 1 [chan send]:
	// main.main()
	// 	f:/MY/study/go/code/09-goroutine/main.go:48 +0x23a
	// exit status 2

	ch3 := make(chan string, 2)
	ch3 <- "hello"
	ch3 <- "world"
	close(ch3)
	v1, ok1 := <-ch3
	fmt.Println("v1:", v1, "ok1:", ok1)
	v2, ok2 := <-ch3
	fmt.Println("v2:", v2, "ok2:", ok2)
	v3, ok3 := <-ch3
	fmt.Println("v3:", v3, "ok3:", ok3)
	// v1: hello ok1: true
	// v2: world ok2: true
	// v3:  ok3: false
	// ch3 <- "go" //panic: send on closed channel
	// 	panic: send on closed channel

	// goroutine 1 [running]:
	// main.main()
	// 	f:/MY/study/go/code/09-goroutine/main.go:69 +0x556
	// exit status 2
}
