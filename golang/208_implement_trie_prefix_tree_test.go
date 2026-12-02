package main_test

import (
	"testing"

	main "github.com/lmkzero/LeetCode/golang"
)

func TestTrie_Insert(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		word string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := main.TrieConstructor()
			tr.Insert(tt.word)
		})
	}
}
