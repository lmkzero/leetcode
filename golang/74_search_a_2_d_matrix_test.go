package golang

import "testing"

func Test_searchMatrix74(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		matrix [][]int
		target int
		want   bool
	}{
		{
			name:   "1",
			matrix: [][]int{{1, 3, 5, 7}, {10, 11, 16, 20}, {23, 30, 34, 60}},
			target: 3,
			want:   true,
		},
		{
			name:   "2",
			matrix: [][]int{{1, 3, 5, 7}, {10, 11, 16, 20}, {23, 30, 34, 60}},
			target: 13,
			want:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := searchMatrix74(tt.matrix, tt.target)
			if got != tt.want {
				t.Errorf("searchMatrix74() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_searchMatrix74New(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		matrix [][]int
		target int
		want   bool
	}{
		{
			name:   "1",
			matrix: [][]int{{1, 3, 5, 7}, {10, 11, 16, 20}, {23, 30, 34, 60}},
			target: 3,
			want:   true,
		},
		{
			name:   "2",
			matrix: [][]int{{1, 3, 5, 7}, {10, 11, 16, 20}, {23, 30, 34, 60}},
			target: 13,
			want:   false,
		}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := searchMatrix74New(tt.matrix, tt.target)
			if got != tt.want {
				t.Errorf("searchMatrix74New() = %v, want %v", got, tt.want)
			}
		})
	}
}
