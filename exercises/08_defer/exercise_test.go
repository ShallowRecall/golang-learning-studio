package deferx

import "testing"

func TestSafeExecute(t *testing.T) {
	if err := SafeExecute(func() {}); err != nil {
		t.Errorf("正常函数不应报错: %v", err)
	}
	err := SafeExecute(func() { panic("boom") })
	if err == nil {
		t.Errorf("触发 panic 时应 recover 并返回非 nil error")
	}
}

func TestDoubleByDefer(t *testing.T) {
	if got := DoubleByDefer(7); got != 14 {
		t.Errorf("DoubleByDefer(7) = %d; 期望 14", got)
	}
}
