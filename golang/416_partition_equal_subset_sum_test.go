package golang

import "testing"

func Test_canPartition(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nums []int
		want bool
	}{
		{name: "Test Case 1", nums: []int{1, 5, 11, 5}, want: true},
		{name: "Test Case 2", nums: []int{1, 2, 3, 5}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := canPartition(tt.nums)
			if got != tt.want {
				t.Errorf("canPartition() = %v, want %v", got, tt.want)
			}
		})
	}
}
