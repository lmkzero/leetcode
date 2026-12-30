package golang

import (
	"slices"
	"testing"
)

func Test_sortArray(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nums []int
		want []int
	}{
		{
			name: "1",
			nums: []int{5, 2, 3, 1},
			want: []int{1, 2, 3, 5},
		},
		{
			name: "2",
			nums: []int{5, 1, 1, 2, 0, 0},
			want: []int{0, 0, 1, 1, 2, 5},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sortArray(tt.nums)
			if !slices.Equal(got, tt.want) {
				t.Errorf("sortArray() = %v, want %v", got, tt.want)
			}
		})
	}
}
