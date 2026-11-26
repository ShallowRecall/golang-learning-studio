package slicesx

import (
	"slices"
	"testing"
)

func TestFilterEvens(t *testing.T) {
	in := []int{1, 2, 3, 4, 5, 6}
	got := FilterEvens(in)
	want := []int{2, 4, 6}
	if !slices.Equal(got, want) {
		t.Errorf("FilterEvens(%v) = %v; 期望 %v", in, got, want)
	}
}

func TestSafeSubAppend(t *testing.T) {
	base := []int{1, 2, 3, 4, 5}
	got := SafeSubAppend(base, 1, 3, 999)
	wantSub := []int{2, 3, 999}
	wantBase := []int{1, 2, 3, 4, 5}

	if !slices.Equal(got, wantSub) {
		t.Errorf("SafeSubAppend 返回 %v; 期望 %v", got, wantSub)
	}
	if !slices.Equal(base, wantBase) {
		t.Errorf("原切片 base 被意外污染为 %v; 期望保持 %v", base, wantBase)
	}
}
