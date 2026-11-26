package syncctx

import (
	"context"
	"sync"
)

// [练习 15] 并发安全计数器 + Context 取消响应
// 要求：
//  1. 为 SafeMap 实现并发安全的 Set / Get（使用 sync.RWMutex）
//  2. 实现 WaitOrCancel(ctx context.Context, ch <-chan string) (string, error)：
//     使用 select 同时监听 ch 和 ctx.Done()；若 ctx 先取消，返回 "", ctx.Err()
type SafeMap struct {
	mu   sync.RWMutex
	data map[string]int
}

func NewSafeMap() *SafeMap {
	return &SafeMap{data: make(map[string]int)}
}

func (m *SafeMap) Set(k string, v int) {
	// TODO: 加写锁 m.mu.Lock() 并 defer m.mu.Unlock()
}

func (m *SafeMap) Get(k string) (int, bool) {
	// TODO: 加读锁 m.mu.RLock() 并 defer m.mu.RUnlock()
	return 0, false
}

func WaitOrCancel(ctx context.Context, ch <-chan string) (string, error) {
	// TODO: 使用 select 监听 <-ch 与 <-ctx.Done()
	return "", nil
}
