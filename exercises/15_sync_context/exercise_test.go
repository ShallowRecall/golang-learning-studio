package syncctx

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestSafeMapAndWaitOrCancel(t *testing.T) {
	sm := NewSafeMap()
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			sm.Set("k", i)
			_, _ = sm.Get("k")
		})
	}
	wg.Wait()
	if _, ok := sm.Get("k"); !ok {
		t.Errorf("SafeMap 未写入成功")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	neverReady := make(chan string)
	_, err := WaitOrCancel(ctx, neverReady)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("WaitOrCancel 超时时应返回 context.DeadlineExceeded, 实际: %v", err)
	}
}
