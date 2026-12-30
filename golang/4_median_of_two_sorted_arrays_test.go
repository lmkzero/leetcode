package golang

import "testing"

func Test_findMedianSortedArrays(t *testing.T) {
	type args struct {
		nums1 []int
		nums2 []int
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{
			name: "1",
			args: args{
				nums1: []int{1, 3},
				nums2: []int{2},
			},
			want: 2.00000,
		},
		{
			name: "2",
			args: args{
				nums1: []int{1, 2},
				nums2: []int{3, 4},
			},
			want: 2.50000,
		},
		{
			name: "3",
			args: args{
				nums1: []int{1},
				nums2: []int{},
			},
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := findMedianSortedArrays(tt.args.nums1, tt.args.nums2); got != tt.want {
				t.Errorf("findMedianSortedArrays() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_findMedianSortedArraysNew(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nums1 []int
		nums2 []int
		want  float64
	}{
		{
			name:  "1",
			nums1: []int{1, 3},
			nums2: []int{2},
			want:  2.00000,
		},
		{
			name:  "2",
			nums1: []int{1, 2},
			nums2: []int{3, 4},
			want:  2.50000,
		},
		{
			name:  "3",
			nums1: []int{1},
			nums2: []int{},
			want:  1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findMedianSortedArraysNew(tt.nums1, tt.nums2)
			if tt.want != got {
				t.Errorf("findMedianSortedArraysNew() = %v, want %v", got, tt.want)
			}
		})
	}
}
