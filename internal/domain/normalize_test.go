package domain

import "testing"

func TestNormalizeQuery(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "basic",
			in:   "Hello   World",
			want: "hello world",
		},
		{
			name: "trim",
			in:   "  spaced  ",
			want: "spaced",
		},
		{
			name: "tabs-newlines",
			in:   "a\tb\nc",
			want: "a b c",
		},
		{
			name: "empty",
			in:   "",
			want: "",
		},
		{
			name: "whitespace-only",
			in:   "   ",
			want: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizeQuery(tc.in); got != tc.want {
				t.Fatalf("NormalizeQuery(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
