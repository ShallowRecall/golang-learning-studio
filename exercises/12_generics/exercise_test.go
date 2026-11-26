package genericsx

import (
	"slices"
	"testing"
)

func TestUnique(t *testing.T) {
	gotInts := Unique([]int{3, 1, 2, 1, 3, 4})
	wantInts := []int{3, 1, 2, 4}
	if !slices.Equal(gotInts, wantInts) {
		t.Errorf("Unique(ints) = %v; 期望 %v", gotInts, wantInts)
	}

	gotStrs := Unique([]string{"go", "js", "go", "py"})
	wantStrs := []string{"go", "js", "py"}
	if !slices.Equal(gotStrs, wantStrs) {
		t.Errorf("Unique(strings) = %v; 期望 %v", gotStrs, wantStrs)
	}
}
