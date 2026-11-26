package basics

import "testing"

func TestWeekdayIota(t *testing.T) {
	days := []struct {
		name string
		got  int
		want int
	}{
		{"Monday", Monday, 1},
		{"Tuesday", Tuesday, 2},
		{"Wednesday", Wednesday, 3},
		{"Thursday", Thursday, 4},
		{"Friday", Friday, 5},
		{"Saturday", Saturday, 6},
		{"Sunday", Sunday, 7},
	}
	for _, d := range days {
		if d.got != d.want {
			t.Errorf("%s = %d; 期望 %d", d.name, d.got, d.want)
		}
	}
}

func TestSwapInts(t *testing.T) {
	a, b := SwapInts(10, 20)
	if a != 20 || b != 10 {
		t.Errorf("SwapInts(10, 20) = (%d, %d); 期望 (20, 10) —— 请修改 SwapInts 实现", a, b)
	}
}
