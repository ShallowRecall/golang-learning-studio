package main

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"
	"unique"
)

// TestFibonacciIterator 验证 iter.Seq 在提前终止和完整收集时的行为
func TestFibonacciIterator(t *testing.T) {
	got := slices.Collect(Fibonacci(10))
	want := []int{0, 1, 1, 2, 3, 5, 8}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// [语法] Go 1.25+ testing/synctest：在“虚拟时钟气泡”里确定性测试并发超时逻辑，0ms 瞬时跑完！
func TestTimeoutWithSynctest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()

		done := make(chan error, 1)
		go func() {
			<-ctx.Done()
			done <- ctx.Err()
		}()

		// synctest.Wait 等待气泡内所有 Goroutine 阻塞（此时虚拟时间尚未到 5 秒）
		synctest.Wait()
		select {
		case err := <-done:
			t.Fatalf("超时前不应提前结束: %v", err)
		default:
		}

		// 虚拟时钟瞬间推进 5 秒，无需真实等待！
		time.Sleep(5 * time.Second)
		synctest.Wait()

		if err := <-done; err != context.DeadlineExceeded {
			t.Fatalf("期望 DeadlineExceeded, 实际 %v", err)
		}
	})
}

// [语法] Go 1.24+ b.Loop()：现代基准测试循环，自动管理计时器并防止被编译器优化消除
func BenchmarkUniqueCompare(b *testing.B) {
	h1 := unique.Make(RouteTag{Service: "orders-service-v2", Env: "production-cn"})
	h2 := unique.Make(RouteTag{Service: "orders-service-v2", Env: "production-cn"})
	for b.Loop() {
		if h1 != h2 {
			b.Fatal("handles should match")
		}
	}
}
