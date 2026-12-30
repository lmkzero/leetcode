package golang

import "testing"

func Test_orangesRotting(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		grid [][]int
		want int
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := orangesRotting(tt.grid)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("orangesRotting() = %v, want %v", got, tt.want)
			}
		})
	}
}
