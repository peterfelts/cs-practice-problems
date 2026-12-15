package opposite_direction

// 680. Valid Palindrome II

// Problem Description
// You are given a string s. Your task is to determine if this string can
// become a palindrome by deleting at most one character from it.

// A palindrome is a string that reads the same forwards and backwards.
// For example, "racecar" and "noon" are palindromes.

// The key constraint is that you can delete either:

// Zero characters (the string is already a palindrome), or
// Exactly one character from any position in the string
// You need to return true if the string can be made into a palindrome under
// these conditions, and false otherwise.

// Examples:

// If s = "aba", return true (already a palindrome, no deletion needed)
// If s = "abca", return true (delete 'c' to get "aba" which is a palindrome)
// If s = "abc", return false (no single deletion can make it a palindrome)
// The solution uses a two-pointer technique. Starting from both ends of the
// string, we compare characters. When we find a mismatch, we have two options:
// skip the left character or skip the right character. We check if either
// option results in a palindrome for the remaining substring. If we never
// find a mismatch, the string is already a palindrome.

func validPalindromeIi(s string) bool {
	// WRITE YOUR BRILLIANT CODE HERE

	// two pointers, left and right
	// opposite-direction approach
	// at each iteration, if we find a mismatch, check if the substring
	// to the right of the left pointer and to the left of the right pointer
	// could be a palindrome

	left, right := 0, len(s)-1

	for left < right {

		// remember how Go's slicing rules work (the right index is exclusive)
		if s[left] != s[right] && !isPalindrome(s[left+1:right+1]) && !isPalindrome(s[left:right]) {
			return false
		}

		left++
		right--
	}

	return true
}
