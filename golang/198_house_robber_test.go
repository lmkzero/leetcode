package golang

import "testing"

func Test_rob(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nums []int
		want int
	}{
		{
			name: "1",
			nums: []int{},
			want: 0,
		},
		{
			name: "2",
			nums: []int{1, 2, 3, 1},
			want: 4,
		},
		{
			name: "3",
			nums: []int{2, 7, 9, 3, 1},
			want: 12,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rob(tt.nums)
			if got != tt.want {
				t.Errorf("rob() = %v, want %v", got, tt.want)
			}
		})
	}
}
