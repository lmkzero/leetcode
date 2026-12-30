package golang

import "testing"

func Test_uniquePaths(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		m    int
		n    int
		want int
	}{
		{name: "Example 1", m: 3, n: 7, want: 28},
		{name: "Example 2", m: 3, n: 2, want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := uniquePaths(tt.m, tt.n)
			if got != tt.want {
				t.Errorf("uniquePaths() = %v, want %v", got, tt.want)
			}
		})
	}
}
