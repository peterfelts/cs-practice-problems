package opposite_direction

import "testing"

func TestReverseVowelsOfAString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"documented example", "hello", "holle"},
		{"repeated vowels", "leetcode", "leotcede"},
		{"mixed case example", "IceCreAm", "AceCreIm"},
		{"empty string", "", ""},
		{"single vowel", "a", "a"},
		{"single consonant", "b", "b"},
		{"no vowels including y", "rhythms", "rhythms"},
		{"one vowel among consonants", "strengths", "strengths"},
		{"all lowercase vowels", "aeiou", "uoiea"},
		{"all uppercase vowels", "AEIOU", "UOIEA"},
		{"case travels with each vowel", "aE", "Ea"},
		{"identical vowels", "banana", "banana"},
		{"vowels at both ends", "abce", "ebca"},
		{"vowels only in the middle", "baced", "becad"},
		{"odd vowel count", "bacedif", "bicedaf"},
		{"punctuation stays in place", "a-b,E!i?O.u", "u-b,O!i?E.a"},
		{"digits and whitespace stay in place", "a1 e\tI\n2o", "o1 I\te\n2a"},
		{"only nonletters", "123 !?\t\n", "123 !?\t\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := reverseVowelsOfAString(tt.input)
			if result != tt.expected {
				t.Errorf("reverseVowelsOfAString(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}
