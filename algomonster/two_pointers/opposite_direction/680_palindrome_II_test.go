package opposite_direction

import "testing"

func TestValidPalindromeIi(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"documented palindrome", "aba", true},
		{"documented single deletion", "abca", true},
		{"documented non-palindrome", "abc", false},
		{"single character", "a", true},
		{"two matching characters", "aa", true},
		{"two different characters", "ab", true},
		{"even-length palindrome", "abba", true},
		{"repeated characters", "aaaaa", true},
		{"delete first character only", "abccb", true},
		{"delete last character only", "bccba", true},
		{"delete left interior character only", "abecba", true},
		{"delete right interior character only", "abceba", true},
		{"requires more than one deletion", "abcda", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validPalindromeIi(tt.input)
			if result != tt.expected {
				t.Errorf("validPalindromeIi(%q) = %t, want %t", tt.input, result, tt.expected)
			}
		})
	}
}
