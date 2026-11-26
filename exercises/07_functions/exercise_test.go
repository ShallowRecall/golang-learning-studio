package functionsx

import (
	"slices"
	"testing"
)

func TestMakeAccumulator(t *testing.T) {
	acc := MakeAccumulator(10)
	if v1 := acc(5); v1 != 15 {
		t.Errorf("第1次 acc(5) = %d; 期望 15", v1)
	}
	if v2 := acc(3); v2 != 18 {
		t.Errorf("第2次 acc(3) = %d; 期望 18", v2)
	}
}

func TestFilterInts(t *testing.T) {
	got := FilterInts([]int{5, 12, 7, 20, 15}, func(n int) bool { return n > 10 && n%2 == 0 })
	want := []int{12, 20}
	if !slices.Equal(got, want) {
		t.Errorf("FilterInts = %v; 期望 %v", got, want)
	}
}
