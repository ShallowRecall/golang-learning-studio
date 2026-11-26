package stringsx

import "testing"

func TestReverseString(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Go语言", "言语oG"},
		{"hello", "olleh"},
		{"A中B文", "文B中A"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := ReverseString(tc.in); got != tc.want {
			t.Errorf("ReverseString(%q) = %q; 期望 %q", tc.in, got, tc.want)
		}
	}
}
