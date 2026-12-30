package golang

import "testing"

func Test_wordBreak(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s        string
		wordDict []string
		want     bool
	}{
		{
			name:     "Empty string",
			s:        "",
			wordDict: []string{},
			want:     true,
		},
		{
			name:     "Single word match",
			s:        "apple",
			wordDict: []string{"apple"},
			want:     true,
		},
		{
			name:     "Single word no match",
			s:        "banana",
			wordDict: []string{"apple"},
			want:     false,
		},
		{
			name:     "Multiple words match",
			s:        "leetcode",
			wordDict: []string{"leet", "code"},
			want:     true,
		},
		{
			name:     "Multiple words no match",
			s:        "catsandog",
			wordDict: []string{"cats", "dog", "sand", "and", "cat"},
			want:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wordBreak(tt.s, tt.wordDict)
			if got != tt.want {
				t.Errorf("wordBreak() = %v, want %v", got, tt.want)
			}
		})
	}
}
