package main

import (
	"cmp"
	"math"
	"slices"
	"testing"
)

func makeList(vals []int) []*ListNode {
	if len(vals) == 0 {
		return nil
	}
	nodes := make([]*ListNode, 0, len(vals))
	for _, val := range vals {
		nodes = append(nodes, &ListNode{Val: val})
	}
	for i := 0; i < len(nodes); i++ {
		if i < len(nodes)-1 {
			nodes[i].Next = nodes[i+1]
		}
	}
	return nodes
}

func makeLinkedList(vals []int) *ListNode {
	nodes := makeList(vals)
	if nodes == nil {
		return nil
	}
	return nodes[0]
}

func makeBinaryTree(vals []interface{}) []*TreeNode {
	if len(vals) == 0 {
		return nil
	}
	tree := make([]*TreeNode, 0, len(vals))
	for _, val := range vals {
		if intVal, ok := val.(int); ok {
			tree = append(tree, &TreeNode{Val: intVal})
		} else {
			tree = append(tree, &TreeNode{Val: math.MinInt})
		}
	}
	for idx, node := range tree {
		if node.Val == math.MinInt {
			continue
		}
		left := idx*2 + 1
		right := idx*2 + 2
		if left < len(tree) && tree[left].Val != math.MinInt {
			node.Left = tree[left]
		}
		if right < len(tree) && tree[right].Val != math.MinInt {
			node.Right = tree[right]
		}
	}
	return tree
}

func isSliceEqualWithoutOrder[T cmp.Ordered](slice1, slice2 []T) bool {
	if len(slice1) != len(slice2) {
		return false
	}
	sorted1 := slices.Clone(slice1)
	sorted2 := slices.Clone(slice2)
	slices.Sort(sorted1)
	slices.Sort(sorted2)
	return slices.Equal(sorted1, sorted2)
}

func isMatrixEqual[T cmp.Ordered](matrix1, matrix2 [][]T) bool {
	if len(matrix1) != len(matrix2) {
		return false
	}
	for i := range matrix1 {
		if !slices.Equal(matrix1[i], matrix2[i]) {
			return false
		}
	}
	return true
}

// isMatrixEqualWithoutOrder ignores row order but preserves element order within each row.
func isMatrixEqualWithoutOrder[T cmp.Ordered](matrix1, matrix2 [][]T) bool {
	if len(matrix1) != len(matrix2) {
		return false
	}
	sorted1 := slices.Clone(matrix1)
	sorted2 := slices.Clone(matrix2)
	compareRows := func(row1, row2 []T) int {
		return slices.Compare(row1, row2)
	}
	slices.SortFunc(sorted1, compareRows)
	slices.SortFunc(sorted2, compareRows)
	for i := range sorted1 {
		if !slices.Equal(sorted1[i], sorted2[i]) {
			return false
		}
	}
	return true
}

// isMatrixEqualDeepWithoutOrder ignores both row order and element order within each row.
func isMatrixEqualDeepWithoutOrder[T cmp.Ordered](matrix1, matrix2 [][]T) bool {
	if len(matrix1) != len(matrix2) {
		return false
	}
	normalize := func(matrix [][]T) [][]T {
		rows := make([][]T, len(matrix))
		for i, row := range matrix {
			sortedRow := slices.Clone(row)
			slices.Sort(sortedRow)
			rows[i] = sortedRow
		}
		slices.SortFunc(rows, func(row1, row2 []T) int {
			return slices.Compare(row1, row2)
		})
		return rows
	}
	normalized1 := normalize(matrix1)
	normalized2 := normalize(matrix2)
	for i := range normalized1 {
		if !slices.Equal(normalized1[i], normalized2[i]) {
			return false
		}
	}
	return true
}

func Test_min(t *testing.T) {
	type args struct {
		x int
		y int
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{
			name: "1",
			args: args{1, 2},
			want: 1,
		},
		{
			name: "2",
			args: args{2, 3},
			want: 2,
		},
		{
			name: "3",
			args: args{0, 0},
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := min(tt.args.x, tt.args.y); got != tt.want {
				t.Errorf("min() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_max(t *testing.T) {
	type args struct {
		x int
		y int
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{
			name: "1",
			args: args{1, 2},
			want: 2,
		},
		{
			name: "2",
			args: args{2, 3},
			want: 3,
		},
		{
			name: "3",
			args: args{0, 0},
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := max(tt.args.x, tt.args.y); got != tt.want {
				t.Errorf("max() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_abs(t *testing.T) {
	type args struct {
		x int
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{
			name: "1",
			args: args{0},
			want: 0,
		},
		{
			name: "2",
			args: args{-1},
			want: 1,
		},
		{
			name: "3",
			args: args{1},
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := abs(tt.args.x); got != tt.want {
				t.Errorf("abs() = %v, want %v", got, tt.want)
			}
		})
	}
}
