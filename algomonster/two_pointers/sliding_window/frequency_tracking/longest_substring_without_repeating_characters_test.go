package sliding_window

import "testing"

func TestLongestSubstringWithoutRepeatingCharacters(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"documented example with repeated groups", "abccabcabcc", 3},
		{"documented example with repeated letters", "aaaabaaa", 2},
		{"empty string", "", 0},
		{"single character", "a", 1},
		{"all identical characters", "aaaaa", 1},
		{"all unique characters", "abcdef", 6},
		{"longest window at start", "abcdeeee", 5},
		{"longest window at end", "aaaabcde", 5},
		{"longest window in middle", "aabcdeff", 6},
		{"repeated alternating characters", "abababab", 2},
		{"substring must be contiguous", "pwwkew", 3},
		{"duplicate requires removing multiple characters", "dvdf", 3},
		{"duplicate before current window", "abba", 2},
		{"window grows after multiple duplicates", "tmmzuxt", 5},
		{"case sensitive characters", "aAbBcC", 6},
		{"spaces count as characters", "a b c", 3},
		{"repeated spaces", "   ", 1},
		{"digits and punctuation", "1!2@1!3#", 6},
	}

	implementations := []struct {
		name string
		fn   func(string) int
	}{
		{"longestSubstringWithoutRepeatingCharacters", longestSubstringWithoutRepeatingCharacters},
		{"longestSubStringWithoutRepeatingCharactersAlgoMonterImplementation", longestSubStringWithoutRepeatingCharactersAlgoMonterImplementation},
	}

	for _, implementation := range implementations {
		t.Run(implementation.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					result := implementation.fn(tt.input)
					if result != tt.expected {
						t.Errorf("%s(%q) = %d, want %d", implementation.name, tt.input, result, tt.expected)
					}
				})
			}
		})
	}
}
