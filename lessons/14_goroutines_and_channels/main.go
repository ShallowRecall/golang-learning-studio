// ============================================================================
// 第 14 课：并发基石 —— Goroutine 与 Channel
// ============================================================================
// 学习目标：
//   1. 理解 Goroutine（轻量级运行时协程，当前实现通常以 ~2KB 起始栈）与 sync.WaitGroup 同步等待
//   2. 掌握无缓冲 Channel（同步通信）与有缓冲 Channel（解耦队列）的区别
//   3. 掌握 close(ch) 与 for range ch 消费通道的正确姿势（谁发送谁关闭）
//   4. 掌握 select 多路复用（处理多个通道与超时控制）
//
// 运行方式：
//   go run ./lessons/14_goroutines_and_channels
// ============================================================================

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("=== 1. 启动 Goroutine 与 sync.WaitGroup ===")
	demoGoroutineAndWaitGroup()

	fmt.Println("\n=== 2. 无缓冲 vs 有缓冲 Channel ===")
	demoChannels()

	fmt.Println("\n=== 3. 生产者-消费者模式：close 与 range ===")
	demoCloseAndRange()

	fmt.Println("\n=== 4. select 多路复用与超时控制 ===")
	demoSelectTimeout()
}

func demoGoroutineAndWaitGroup() {
	// [原理] Go 并发哲学：“不要通过共享内存来通信，而要通过通信来共享内存。”
	// [语法] sync.WaitGroup 用于等待一组 Goroutine 全部执行完毕。
	var wg sync.WaitGroup

	for id := 1; id <= 3; id++ {
		// [语法] Go 1.25+ 推荐使用 wg.Go(...) 自动管理 Add(1) 和 Done()，更安全不易漏掉 Done！
		// （传统等价写法：wg.Add(1); go func() { defer wg.Done(); ... }()）
		wg.Go(func() {
			time.Sleep(time.Duration(id*20) * time.Millisecond)
			fmt.Printf("Worker #%d 完成任务\n", id)
		})
	}

	wg.Wait() // 阻塞直到所有启动的协程结束
	fmt.Println("所有 Worker 均已退出")
}

func demoChannels() {
	// 1. 无缓冲通道 make(chan T)：发送和接收必须同时就绪（同步握手），否则阻塞！
	unbuf := make(chan string)
	go func() {
		unbuf <- "来自无缓冲通道的同步消息" // 发送，若无人接收会阻塞在这里
	}()
	msg := <-unbuf // 接收
	fmt.Println("收到:", msg)

	// 2. 有缓冲通道 make(chan T, cap)：缓冲区未满前发送不阻塞
	buf := make(chan int, 2)
	buf <- 10
	buf <- 20
	// buf <- 30 // [避坑] 若在同协程继续发送第 3 个，缓冲区已满且无人接收，会直接死锁（deadlock）！
	fmt.Printf("有缓冲通道依次取出: %d, %d\n", <-buf, <-buf)
}

func demoCloseAndRange() {
	jobs := make(chan int, 3)

	// 生产者协程（单向发送通道 chan<- int，在签名层限制权限更安全）
	go func(out chan<- int) {
		defer close(out) // [最佳实践] 永远由“发送方”关闭 channel，切勿由接收方关闭！
		for i := 1; i <= 4; i++ {
			out <- i * 10
		}
	}(jobs)

	// [语法] for v := range ch 会持续读取直到 channel 被关闭且缓冲区读空，自动退出循环
	for val := range jobs {
		fmt.Println("消费者处理数据:", val)
	}

	// [原理] 从“已关闭且空”的 channel 读取不会阻塞，而是立即返回 (零值, ok=false)；
	// 向已关闭的 channel 发送数据会触发 panic！
	v, ok := <-jobs
	fmt.Printf("读取已关闭通道: v=%d, ok=%v\n", v, ok)
}

func demoSelectTimeout() {
	ch := make(chan string, 1)

	go func() {
		time.Sleep(150 * time.Millisecond)
		ch <- "慢查询结果"
	}()

	// [语法] select 会同时监听多个 channel 操作，哪个先就绪就执行哪个；
	// 如果多个同时就绪，随机选一个执行（防止饥饿）。
	select {
	case res := <-ch:
		fmt.Println("按时收到结果:", res)
	case <-time.After(80 * time.Millisecond):
		fmt.Println("触发超时保护：超过 80ms 未响应，放弃等待")
	}
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. go fn() 启动协程；主协程 main() 一旦退出，所有子协程会被直接终止（用 WaitGroup 等待）。
  2. 无缓冲 chan 强同步，有缓冲 chan 做队列；只读写未初始化的 nil channel 会永久阻塞。
  3. Channel 关闭原则：由发送方 close()，不要重复 close，不要向已关闭通道发送。
  4. 常用 select + time.After(...)（或下课学的 context.WithTimeout）做超时控制。
  5. 下一课：lessons/15_sync_and_context（并发安全锁、竞态检测与 Context 控制树）
================================================================================
*/
