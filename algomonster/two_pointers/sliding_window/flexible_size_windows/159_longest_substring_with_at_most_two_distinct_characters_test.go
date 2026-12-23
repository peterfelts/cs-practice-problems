package sliding_window

import "testing"

func TestLongestSubstringWithAtMostTwoDistinctCharacters(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"documented eceba example", "eceba", 3},
		{"documented ccaabbb example", "ccaabbb", 5},
		{"empty string", "", 0},
		{"single character", "a", 1},
		{"one distinct character", "aaaaa", 5},
		{"two different characters", "ab", 2},
		{"alternating two characters", "abababab", 8},
		{"all distinct characters", "abcdef", 2},
		{"longest window at start", "aaaabbcd", 6},
		{"longest window at end", "dcaaaabb", 6},
		{"longest window in middle", "caaaabbd", 6},
		{"shrinking removes multiple repeated characters", "aaabcc", 4},
		{"removed character returns later", "abaccc", 4},
		{"equal length competing windows", "aabbcc", 4},
		{"case is significant", "aAaA", 4},
		{"spaces count as characters", "a a a", 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := longestSubstringWithAtMostTwoDistinctCharacters(tt.input)
			if result != tt.expected {
				t.Errorf("longestSubstringWithAtMostTwoDistinctCharacters(%q) = %d, want %d",
					tt.input, result, tt.expected)
			}
		})
	}
}
