package util

import "testing"

func TestVersionGreater(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"1.0.4", "1.0.3", true},
		{"1.0.10", "1.0.9", true},
		{"1.1.0", "1.0.99", true},
		{"1.0.3", "1.0.4", false},
		{"1.0.3", "1.0.3", false},
		{"v1.0.5", "1.0.4", true},
		{"1.0", "1.0.3", false},
		{"2.0", "1.9.9", true},
		{"", "1.0.0", false},
		{"1.0.5-beta", "1.0.4", true},
	}
	for _, c := range cases {
		if got := VersionGreater(c.a, c.b); got != c.want {
			t.Errorf("VersionGreater(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
