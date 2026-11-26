package mapsx

import (
	"maps"
	"slices"
	"testing"
)

func TestWordCount(t *testing.T) {
	got := WordCount("go rust go python go")
	want := map[string]int{"go": 3, "rust": 1, "python": 1}
	if !maps.Equal(got, want) {
		t.Errorf("WordCount = %v; 期望 %v", got, want)
	}
}

func TestUniqueStrings(t *testing.T) {
	got := UniqueStrings([]string{"a", "b", "a", "c", "b"})
	want := []string{"a", "b", "c"}
	if !slices.Equal(got, want) {
		t.Errorf("UniqueStrings = %v; 期望 %v", got, want)
	}
}
