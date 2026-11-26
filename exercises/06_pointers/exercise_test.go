package pointersx

import "testing"

func TestSwapPtrAndSafeAdd(t *testing.T) {
	x, y := 3, 8
	SwapPtr(&x, &y)
	if x != 8 || y != 3 {
		t.Errorf("SwapPtr 后 x=%d, y=%d; 期望 x=8, y=3", x, y)
	}
	SwapPtr(nil, &x) // 必须安全不 panic

	SafeAdd(&x, 10)
	if x != 18 {
		t.Errorf("SafeAdd 后 x=%d; 期望 18", x)
	}
	SafeAdd(nil, 10) // 必须安全不 panic
}
