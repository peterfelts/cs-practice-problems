package sliding_window

import (
	"slices"
	"testing"
)

func TestFindAllAnagrams(t *testing.T) {
	tests := []struct {
		name     string
		original string
		check    string
		expected []int
	}{
		{"documented separated matches", "cbaebabacd", "abc", []int{0, 6}},
		{"documented overlapping matches", "abab", "ab", []int{0, 1, 2}},
		{"single character match", "a", "a", []int{0}},
		{"single character mismatch", "a", "b", []int{}},
		{"single character repeated matches", "banana", "a", []int{1, 3, 5}},
		{"check longer than original", "ab", "abc", []int{}},
		{"entire string is an anagram", "cba", "abc", []int{0}},
		{"same length but not an anagram", "abc", "abd", []int{}},
		{"match only at start", "abcxx", "abc", []int{0}},
		{"match only at end", "xxbca", "abc", []int{2}},
		{"match only in middle", "xxbacxx", "abc", []int{2}},
		{"separated matches in ascending order", "abxxba", "ab", []int{0, 4}},
		{"repeated letters in overlapping windows", "aaaa", "aa", []int{0, 1, 2}},
		{"repeated letter counts must match", "aaab", "aab", []int{1}},
		{"same letters with different counts", "abb", "aab", []int{}},
		{"no matching letters", "abcde", "zz", []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := findAllAnagrams(tt.original, tt.check)
			if !slices.Equal(result, tt.expected) {
				t.Errorf("findAllAnagrams(%q, %q) = %v, want %v", tt.original, tt.check, result, tt.expected)
			}
		})
	}
}
