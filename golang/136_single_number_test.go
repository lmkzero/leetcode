package golang

import "testing"

func Test_singleNumber(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nums []int
		want int
	}{
		{
			name: "1",
			nums: []int{2, 2, 1},
			want: 1,
		},
		{
			name: "2",
			nums: []int{4, 1, 2, 1, 2},
			want: 4,
		},
		{
			name: "3",
			nums: []int{1},
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := singleNumber(tt.nums)
			if got != tt.want {
				t.Errorf("singleNumber() = %v, want %v", got, tt.want)
			}
		})
	}
}
