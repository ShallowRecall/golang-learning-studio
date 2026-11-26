package capstone

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestBatchExecuteOrderAndConcurrency(t *testing.T) {
	jobs := []string{"a", "b", "c", "d", "e", "f"}
	var active atomic.Int32
	var maxSeen atomic.Int32

	got, err := BatchExecute(t.Context(), 2, jobs, func(ctx context.Context, job string) (string, error) {
		cur := active.Add(1)
		for {
			prev := maxSeen.Load()
			if cur <= prev || maxSeen.CompareAndSwap(prev, cur) {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
		active.Add(-1)
		return "done:" + job, nil
	})
	if err != nil {
		t.Fatalf("BatchExecute 意外报错: %v", err)
	}

	want := []string{"done:a", "done:b", "done:c", "done:d", "done:e", "done:f"}
	if !slices.Equal(got, want) {
		t.Fatalf("顺序不匹配 got %v, want %v", got, want)
	}
	if maxSeen.Load() > 2 {
		t.Fatalf("并发数超过 workers=2 限制，实际峰值=%d", maxSeen.Load())
	}
}

func TestBatchExecuteCancelAndError(t *testing.T) {
	boom := errors.New("boom")
	_, err := BatchExecute(t.Context(), 3, []string{"ok", "fail", "slow"}, func(ctx context.Context, job string) (string, error) {
		if job == "fail" {
			return "", boom
		}
		if job == "slow" {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(2 * time.Second):
				return "too-late", nil
			}
		}
		return job, nil
	})
	if !errors.Is(err, boom) {
		t.Fatalf("期望返回 boom 错误, 实际 %v", err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Millisecond)
	defer cancel()
	_, err = BatchExecute(ctx, 2, []string{"x", "y"}, func(ctx context.Context, job string) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("期望超时错误 DeadlineExceeded, 实际 %v", err)
	}
}
