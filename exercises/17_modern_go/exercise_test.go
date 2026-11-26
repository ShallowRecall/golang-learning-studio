package moderngo

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFilterSeqAndBreak(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8}
	evens := slices.Collect(FilterSeq(nums, func(n int) bool { return n%2 == 0 }))
	want := []int{2, 4, 6, 8}
	if !slices.Equal(evens, want) {
		t.Fatalf("FilterSeq got %v, want %v", evens, want)
	}

	// 验证遇到 break 时会提前停止，不触发后续元素的 pred 检查
	calls := 0
	for v := range FilterSeq([]int{10, 20, 30, 40}, func(n int) bool {
		calls++
		return true
	}) {
		if v == 20 {
			break
		}
	}
	if calls != 2 {
		t.Fatalf("遇到 break 应当提前终止迭代，期望 pred 调用 2 次，实际 %d 次", calls)
	}
}

func TestSafeReadUnderRoot(t *testing.T) {
	base := t.TempDir()
	pub := filepath.Join(base, "pub")
	if err := os.MkdirAll(pub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "secret.txt"), []byte("NO"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pub, "ok.txt"), []byte("YES"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := SafeReadUnderRoot(pub, "ok.txt")
	if err != nil || got != "YES" {
		t.Fatalf("SafeReadUnderRoot(ok.txt) got (%q, %v), want (\"YES\", nil)", got, err)
	}

	if _, err := SafeReadUnderRoot(pub, "../secret.txt"); err == nil {
		t.Fatalf("预期路径穿越 ../secret.txt 必须返回 error，但实际成功了")
	}
}
