package sliding_window

// Given a string original and a string check, find the starting index of all
// substrings in original that are anagrams of check. Return the indices in
// ascending order.

// Parameters
// original: A string
// check: A string
// Result
// A list of integers representing the starting indices of all anagrams of check.
// Examples
// Example 1
// Input: original = "cbaebabacd", check = "abc"

// Output: [0, 6]

// Explanation: original[0:3] = "cba" and original[6:9] = "bac" each contain exactly
// the same letters as "abc" with different ordering.

// Example 2
// Input: original = "abab", check = "ab"

// Output: [0, 1, 2]

// Explanation: Every length-2 window in "abab" ("ab", "ba", "ab") is an anagram of
// "ab".

// Constraints
// 1 <= len(original), len(check) <= 10^5
// Each string consists of only lowercase characters in the standard English
// alphabet.

func findAllAnagrams(original string, check string) []int {
	// WRITE YOUR BRILLIANT CODE HERE

	out := []int{}

	left := 0

	// build a map of each character in the check string.
	// These are the characters we *need* to match
	need := make(map[byte]int)
	for i := range len(check) {
		need[check[i]]++
	}

	// keep track of the matched characters that we've found.
	// These are the ones we *have*
	have := make(map[byte]int)

	needCount := len(check) // the number of unique characters that need to be fully matched (including duplicates)
	matchCount := 0         // the count of unique characters that have been fully matched in the sliding window

	for right := range len(original) {

		// add characters to the 'have' frequency map
		if needed, ok := need[original[right]]; ok {

			// increment matchCount as long as we haven't found
			// the needed number of matches for the current character
			if have[original[right]] < needed {
				matchCount++
			}

			have[original[right]]++
		}

		// Remove items from the left
		if right-left+1 > len(check) {
			if needed, ok := need[original[left]]; ok {
				if have[original[left]] <= needed {
					matchCount--
				}
				have[original[left]]--
			}
			left++
		}

		// check for annagram
		if right-left+1 == len(check) && matchCount == needCount {
			out = append(out, left)
		}

	}

	return out
}
