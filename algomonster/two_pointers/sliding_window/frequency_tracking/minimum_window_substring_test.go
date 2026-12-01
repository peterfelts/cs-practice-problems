package sliding_window

import "testing"

func TestGetMinimumWindow(t *testing.T) {

	// TODO: haven't completed this problem yet.
	t.Skip()

	tests := []struct {
		name     string
		original string
		check    string
		expected string
	}{
		{"documented lexicographic tie", "cdbaebaecd", "abc", "baec"},
		{"single character match", "a", "a", "a"},
		{"single character mismatch", "a", "b", ""},
		{"check longer than original", "ab", "abc", ""},
		{"missing required character", "aabb", "abc", ""},
		{"entire string required", "cba", "abc", "cba"},
		{"minimum window at start", "abcxx", "abc", "abc"},
		{"minimum window at end", "xxabc", "abc", "abc"},
		{"minimum window in middle", "xxabcxx", "abc", "abc"},
		{"window includes intervening characters", "axbyc", "abc", "axbyc"},
		{"surplus characters are removed", "aaabc", "abc", "abc"},
		{"duplicate counts required", "aaab", "aab", "aab"},
		{"insufficient duplicate count", "abb", "aab", ""},
		{"shorter window beats lexicographic order", "abxcxxcba", "abc", "cba"},
		{"later window wins lexicographic tie", "baxxab", "ab", "ab"},
		{"case sensitive mismatch", "abc", "A", ""},
		{"mixed case lexicographic tie", "aAxxAa", "Aa", "Aa"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getMinimumWindow(tt.original, tt.check)
			if result != tt.expected {
				t.Errorf("getMinimumWindow(%q, %q) = %q, want %q", tt.original, tt.check, result, tt.expected)
			}
		})
	}
}
