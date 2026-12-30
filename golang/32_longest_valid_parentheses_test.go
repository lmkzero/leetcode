package golang

import "testing"

func Test_longestValidParentheses(t *testing.T) {
	type args struct {
		s string
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{
			name: "1",
			args: args{s: "(()"},
			want: 2,
		},
		{
			name: "2",
			args: args{s: ")()())"},
			want: 4,
		},
		{
			name: "3",
			args: args{s: ""},
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := longestValidParentheses(tt.args.s); got != tt.want {
				t.Errorf("longestValidParentheses() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_longestValidParenthesesDP(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s    string
		want int
	}{
		{
			name: "1",
			s:    "(()",
			want: 2,
		},
		{
			name: "2",
			s:    ")()())",
			want: 4,
		},
		{
			name: "3",
			s:    "",
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := longestValidParenthesesDP(tt.s)
			if got != tt.want {
				t.Errorf("longestValidParenthesesDP() = %v, want %v", got, tt.want)
			}
		})
	}
}
