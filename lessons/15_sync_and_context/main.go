// ============================================================================
// 第 15 课：并发安全（sync）与上下文控制（context）
// ============================================================================
// 学习目标：
//   1. 理解并发数据竞争（Data Race）及如何用 `go run -race` 捕获它
//   2. 掌握 sync.Mutex（互斥锁）、sync.RWMutex（读写锁）与 sync.Once（单例初始化）
//   3. 掌握 sync/atomic 原子操作（高并发计数首选）
//   4. 掌握 context.Context（超时控制、主动取消与协程生命周期管理）
//
// 运行方式（强烈建议加上 -race 开启竞态检测！）：
//   go run -race ./lessons/15_sync_and_context
// ============================================================================

package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	fmt.Println("=== 1. sync.Mutex 互斥锁保护共享状态 ===")
	demoMutex()

	fmt.Println("\n=== 2. atomic.Int64 无锁原子计数器 ===")
	demoAtomic()

	fmt.Println("\n=== 3. sync.Once 并发安全的单次初始化 ===")
	demoSyncOnce()

	fmt.Println("\n=== 4. context.WithTimeout 超时与优雅取消 ===")
	demoContextTimeout()
}

type SafeCounter struct {
	mu    sync.Mutex // [最佳实践] 习惯将 Mutex 放在它所保护字段的上方
	count int
}

func (c *SafeCounter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock() // [最佳实践] Lock 后立刻 defer Unlock，防止中间 return/panic 导致死锁
	c.count++
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

func demoMutex() {
	// [对比] 读多写少场景可用 sync.RWMutex（RLock 允许多个读并发，Lock 独占写）。
	counter := &SafeCounter{}
	var wg sync.WaitGroup

	for range 50 {
		wg.Go(func() {
			for range 100 {
				counter.Inc()
			}
		})
	}
	wg.Wait()
	fmt.Println("Mutex 并发累加结果（预期 5000）:", counter.Value())
}

func demoAtomic() {
	// [最佳实践] 对简单的整数计数或标志位，atomic 比 Mutex 更轻量且无锁
	var hits atomic.Int64
	var wg sync.WaitGroup

	for range 50 {
		wg.Go(func() {
			for range 100 {
				hits.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Println("atomic.Int64 累加结果（预期 5000）:", hits.Load())
}

var (
	initOnce sync.Once
	config   string
)

func getConfig() string {
	// [原理] 即使 100 个协程同时调用 getConfig()，initOnce.Do 保证初始化函数严格只执行 1 次，
	// 且其他协程会等待首次初始化完成后再继续，天然并发安全！
	initOnce.Do(func() {
		fmt.Println("  -> 正在加载全局配置（整个生命周期只执行一次）")
		config = "prod-db-cluster"
	})
	return config
}

func demoSyncOnce() {
	var wg sync.WaitGroup
	for i := range 5 {
		wg.Go(func() {
			_ = getConfig()
			_ = i
		})
	}
	wg.Wait()
	fmt.Println("配置内容:", getConfig())
}

func workerWithContext(ctx context.Context, name string) {
	ticker := time.NewTicker(30 * time.Millisecond)
	defer ticker.Stop() // [避坑] Ticker 用完务必 Stop()，否则会造成内存与协程泄漏

	for {
		select {
		case <-ctx.Done():
			// [语法] 当超时到达或父协程调用 cancel() 时，ctx.Done() 通道会被关闭，
			// ctx.Err() 返回具体原因（context.DeadlineExceeded 或 context.Canceled）。
			fmt.Printf("[%s] 收到退出信号，原因: %v\n", name, ctx.Err())
			return
		case <-ticker.C:
			fmt.Printf("[%s] 工作中...\n", name)
		}
	}
}

func demoContextTimeout() {
	// [最佳实践] context 永远作为函数的第一个参数，且命名约定为 ctx；不要把 ctx 放进结构体里！
	// 创建一个 100ms 后自动超时的子 Context
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel() // [重要] 即使超时已触发，也必须 defer cancel() 释放底层定时器资源！

	var wg sync.WaitGroup
	wg.Go(func() {
		workerWithContext(ctx, "WorkerA")
	})
	wg.Wait()
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. 调试并发 Bug 必杀技：go test -race ./... 或 go run -race ...
  2. Mutex 切忌值拷贝（结构体含锁时必须传指针 *SafeCounter），Lock 后立刻 defer Unlock。
  3. context.Context 遵循“首参传递、向下传播、只读取消信号、务必 defer cancel()”。
  4. 下一课：lessons/16_testing_and_stdlib（单元测试、基准测试、JSON 与时间处理）
================================================================================
*/
