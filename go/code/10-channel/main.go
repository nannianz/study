package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// 用 WaitGroup 重写练习 1 的 10 协程等待（对比 sleep 土办法）
	// var wg sync.WaitGroup
	// for i := 0; i < 10; i++ {
	// 	wg.Add(1)
	// 	go func(id int) {
	// 		defer wg.Done()
	// 		time.Sleep(time.Duration(id*100) * time.Millisecond)
	// 		fmt.Printf("协程 %d 完成 \n", id)
	// 	}(i)
	// }
	// wg.Wait()
	// fmt.Println("所有协程完成")
	// 协程 %d 完成
	//  0
	// 协程 %d 完成
	//  1
	// 协程 %d 完成
	//  2
	// 协程 %d 完成
	//  3
	// 协程 %d 完成
	//  4
	// 协程 %d 完成
	//  5
	// 协程 %d 完成
	//  6
	// 协程 %d 完成
	//  7
	// 协程 %d 完成
	//  8
	// 协程 %d 完成
	//  9
	// 所有协程完成

	//竞态实验：1000 个协程不加锁 counter++，跑 -race 看 DATA RACE + 结果小于 1000；加 Mutex 修复
	var (
		counter int
		// mu      sync.Mutex
	)
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// mu.Lock()
			counter++
			// mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println("counter:", counter)
	//counter: 1000 不注释
	//counter: 994 注释两个mu

	// select 超时：channel 慢发送 + time.After(1s) 分支，观察超时兜底；改快后再看正常分支
	ch := make(chan string)
	go func() {
		// time.Sleep(2 * time.Second)
		time.Sleep(500)
		ch <- "结果来了"
	}()
	select {
	case v := <-ch:
		fmt.Println("收到", v)
	case <-time.After(1 * time.Second):
		fmt.Println("超时")
	}
	//超时
	//500ms 收到 结果来了

	//闭包坑：go func(){打印 i}() 不传参直接捕获，多跑几次看输出（Go 1.27 已修复为类 let 行为，但 back 老代码防御式传参随处可见）
	// for i := 0; i < 5; i++ {
	// 	go func() {
	// 		fmt.Println(i)
	// 		//4
	// 		// 2
	// 		// 0
	// 		// 1
	// 		// 3
	// 	}()
	// }
	// time.Sleep(time.Second)

	for i := 0; i < 5; i++ {
		go func(i int) {
			fmt.Println(i)
			// 			4
			// 0
			// 1
			// 2
			// 3
		}(i)
	}
	time.Sleep(time.Second)

	//思考题：为什么 counter++ 不是原子的？（提示：读-改-写三步）
	// 因为 counter++ 是三步操作，读-改-写，中间有其他协程在读取 counter，导致结果错误
}
