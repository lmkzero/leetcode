package golang

import (
	"slices"
	"testing"
)

func Test_sortColors(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nums []int
		want []int
	}{
		{
			name: "Test Case 1",
			nums: []int{2, 0, 2, 1, 1, 0},
			want: []int{0, 0, 1, 1, 2, 2},
		},
		{
			name: "Test Case 2",
			nums: []int{2, 0, 1},
			want: []int{0, 1, 2},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sortColors(tt.nums)
			if !slices.Equal(tt.nums, tt.want) {
				t.Errorf("sortColors() = %v, want %v", tt.nums, tt.want)
			}
		})
	}
}
