package sliding_window

// 159. Longest Substring with At Most Two Distinct Characters

// Problem Description
// You are given a string s. Your task is to find the length of the longest
// substring that contains at most two distinct characters.

// A substring is a contiguous sequence of characters within the string.
// For example, in the string "eceba", some substrings include "e", "ec",
// "ece", "eceb", and "eceba".

// The constraint is that the substring can have at most 2 different
// characters. This means the substring can contain:

// Only 1 distinct character (like "aaa" or "bbb")
// Exactly 2 distinct characters (like "aabbb" or "ececec")
// For example:

// If s = "eceba", the longest valid substring is "ece" which has length 3
// (contains only characters 'e' and 'c').

// If s = "ccaabbb", the longest valid substring is "aabbb" which has length 5
// (contains only characters 'a' and 'b').

// The solution uses a sliding window approach with two pointers. It maintains
// a counter to track the frequency of characters in the current window.
// When the window contains more than 2 distinct characters, it shrinks from
// the left by moving the left pointer j forward and decreasing character
// counts. The maximum window size encountered during this process is the
// answer.

func longestSubstringWithAtMostTwoDistinctCharacters(s string) int {
	// WRITE YOUR BRILLIANT CODE HERE

	// flexible-size sliding window template:
	// left and right pointer
	// use a map to keep track of characters.
	// as the right pointer moves to the right,
	// add characters to the map and increment
	// their value.
	// When the length of the map reaches three,
	// move the left pointer to the right, decrementing
	// the value for each acharacter until zero, at
	// which point that key will be deleted.
	// When the length of the map returns to two,
	// continue incrementing the right pointer.
	//
	// invariant: the window will be restored such that
	// there will be at most two characters (including
	// duplicates between the left and right pointers)

	m := make(map[byte]int)
	left := 0
	candidate := 0

	for right := range len(s) {

		m[s[right]]++

		// slide the left pointer to the right by
		// decrementing characters, then removing when
		// a characters count reaches zero
		for len(m) > 2 {
			m[s[left]]--

			if m[s[left]] == 0 {
				delete(m, s[left])
			}
			left++
		}

		candidate = max(candidate, right-left+1)
	}

	return candidate
}
