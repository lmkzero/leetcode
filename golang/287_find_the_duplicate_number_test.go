package golang

import "testing"

func Test_findDuplicate(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nums []int
		want int
	}{
		{
			name: "Test Case 1",
			nums: []int{1, 3, 4, 2, 2},
			want: 2,
		},
		{
			name: "Test Case 2",
			nums: []int{3, 1, 3, 4, 2},
			want: 3,
		},
		{
			name: "Test Case 3",
			nums: []int{3, 3, 3, 3, 3},
			want: 3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findDuplicate(tt.nums)
			if got != tt.want {
				t.Errorf("findDuplicate() = %v, want %v", got, tt.want)
			}
		})
	}
}
