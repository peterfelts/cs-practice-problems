package sliding_window

// Longest Substring without Repeating Characters
// Find the length of the longest substring of a given string without repeating characters.

// Input: abccabcabcc

// Output: 3

// Explanation: The longest substrings are abc and cab, both of length 3.

// Use the "Sample 1: abccabcabcc" preset in the visualizer below to replay this case.

// Input: aaaabaaa

// Output: 2

// Explanation: ab is the longest substring, with a length of 2.

// Use the "Sample 2: aaaabaaa" preset in the visualizer below to replay this case.

func longestSubstringWithoutRepeatingCharacters(s string) int {

	// frequency-map, two-pointer, sliding window problem

	// build a frequency map.
	// scan from left to right.
	// when a duplicate is detected,
	// move left to the right until
	// left is pointing to the character
	// to the right of the first instance
	// of the duplicate that we hit

	// frequency map
	m := make(map[byte]int)
	left := 0
	longest := 0

	for right := range s {

		// add character to frequency map if it
		// isn't already in there
		if _, ok := m[s[right]]; !ok {
			m[s[right]]++
		} else {

			// Move left until it's pointing
			// to the character to the right of the
			// first duplicate we've found
			for left < right {
				if s[left] == s[right] {
					m[s[right]] = 1
					left++
					break
				} else {
					delete(m, s[left])
				}
				left++
			}
		}

		// otherwise, we've found the end of a substring
		longest = max(longest, right-left+1)
	}

	return longest

}

func longestSubStringWithoutRepeatingCharactersAlgoMonterImplementation(s string) int {
	m := make(map[byte]int)
	left := 0
	longest := 0

	for right := range s {

		// Once we find a duplicate character, remove
		// characters from left until that duplicate is gone
		for {
			if _, ok := m[s[right]]; ok {
				delete(m, s[left])
				left++
			} else {
				break
			}
		}
		m[s[right]]++

		// otherwise, we've found the end of a substring
		longest = max(longest, right-left+1)
	}

	return longest
}
