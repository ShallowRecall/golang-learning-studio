package channelsx

import "testing"

func TestConcurrentSquares(t *testing.T) {
	got := ConcurrentSquares([]int{1, 2, 3, 4})
	want := 1 + 4 + 9 + 16
	if got != want {
		t.Errorf("ConcurrentSquares([1,2,3,4]) = %d; 期望 %d", got, want)
	}
}
