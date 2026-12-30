package golang

import "testing"

func Test_largestRectangleArea(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		heights []int
		want    int
	}{
		{name: "Example 1", heights: []int{2, 1, 5, 6, 2, 3}, want: 10},
		{name: "Example 2", heights: []int{2, 4}, want: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := largestRectangleArea(tt.heights)
			if got != tt.want {
				t.Errorf("largestRectangleArea() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_largestRectangleAreaNew(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		heights []int
		want    int
	}{
		{name: "Example 1", heights: []int{2, 1, 5, 6, 2, 3}, want: 10},
		{name: "Example 2", heights: []int{2, 4}, want: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := largestRectangleAreaNew(tt.heights)
			if got != tt.want {
				t.Errorf("largestRectangleAreaNew() = %v, want %v", got, tt.want)
			}
		})
	}
}
