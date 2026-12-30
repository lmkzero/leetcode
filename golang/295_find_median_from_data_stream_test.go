package golang

import (
	"reflect"
	"testing"
)

func TestNewMedianFinder(t *testing.T) {
	tests := []struct {
		name string
		want MedianFinder
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewMedianFinder(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewMedianFinder() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMedianFinder_AddNum(t *testing.T) {
	type args struct {
		num int
	}
	tests := []struct {
		name string
		this *MedianFinder
		args args
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			this := &MedianFinder{}
			this.AddNum(tt.args.num)
		})
	}
}

func TestMedianFinder_FindMedian(t *testing.T) {
	tests := []struct {
		name string
		this *MedianFinder
		want float64
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			this := &MedianFinder{}
			if got := this.FindMedian(); got != tt.want {
				t.Errorf("MedianFinder.FindMedian() = %v, want %v", got, tt.want)
			}
		})
	}
}
