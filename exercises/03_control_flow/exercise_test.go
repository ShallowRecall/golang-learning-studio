package controlflow

import "testing"

func TestFizzBuzz(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{1, "1"},
		{3, "Fizz"},
		{5, "Buzz"},
		{15, "FizzBuzz"},
		{30, "FizzBuzz"},
		{7, "7"},
	}
	for _, tc := range cases {
		if got := FizzBuzz(tc.n); got != tc.want {
			t.Errorf("FizzBuzz(%d) = %q; 期望 %q", tc.n, got, tc.want)
		}
	}
}
