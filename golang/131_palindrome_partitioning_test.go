package golang

import "testing"

func Test_palindromePartition(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s    string
		want [][]string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := palindromePartition(tt.s)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("palindromePartition() = %v, want %v", got, tt.want)
			}
		})
	}
}
