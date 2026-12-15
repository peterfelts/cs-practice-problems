package advanced

// Minimum Window Substring
// Given two strings, original and check, return the shortest substring of original
// that contains every character in check, including duplicates. If multiple valid
// substrings have the same length, return the lexicographically smallest one.

// Parameters
// original: The source string.
// check: The required characters.

// Result
// The minimum valid window in original.

// Examples

// Example 1
// Input: original = "cdbaebaecd", check = "abc"

// Output: baec

// Explanation: Both cdba and baec are valid windows of length 4. We return baec
// because it is lexicographically smaller.

// Constraints
// 1 <= len(check), len(original) <= 10^5
// original and check contain only uppercase and lowercase English letters.
// Characters are case-sensitive.

func getMinimumWindow(original string, check string) string {
	// WRITE YOUR BRILLIANT CODE HERE

	// two pointers: L and R
	// Maintain two maps:
	//    have: characters that have been found
	//    need: characters in `check` (including duplicates)
	//
	// Each step along the way:
	// 1. Add the character on the right to the `have` map if it is in `need`.
	// 2. Once `have` has at least the count of each character in `need`:
	//    2.1 loop:
	// 		  -- increment L if:
	//            -- the character at L is not in `need`
	//            -- the character at L is in `have` but has a count > than
	//               the count for that character in `need`
	//    2.1.1 record the substring as a candidate
	//    2.1.2 if the candidate is shorter than the current candidate (being tracked),
	//          save the new candidate as the current candidate.
	//          if the length of the new candidate is the same as the current candidate,
	//          determine which is lexicongraphically smaller and save that one as the
	//          current candidate.

	candidate := ""

	// keep track if the window has not only all the characters needed, but the
	// correct count of these characters, including duplicates
	satisfiedCount := 0

	// build the `need` map
	need := make(map[rune]int)
	for _, c := range check {
		need[c]++
	}

	have := make(map[rune]int)
	L := 0

	for R, c := range original {

		// add the current character to the `have` map if it is in `check`
		// flag if we have
		if countNeeded, ok := need[c]; ok {
			have[c]++

			// determine if this character has been satisfied.
			if have[c] == countNeeded {
				satisfiedCount++
			}
		}

		// Once `satisfiedCont` == len(need)
		if satisfiedCount == len(need) {

			// break out from the loop if we no longer satisfy the
			// invariant

			// increment `L` if we have more than we need, or if L is
			// not pointing at a needed character
			neededCount, needed := need[rune(original[L])]
			haveCount := have[rune(original[L])]
			for haveCount > need[rune(original[L])] || !needed {

				// increment `L` if it is not in `need`
				if !needed {
					L++
				}

				if haveCount > need[rune(original[L])] {
					have[rune(original[L])]--
					L++
				}

				// update
				neededCount, needed = need[rune(original[L])]
				haveCount = have[rune(original[L])]

				if haveCount < neededCount {
					satisfiedCount--
				}

			}

			// calculate the candidate, even if we don't need to increment L
			candidate = updateCandidate(L, R, original, candidate)
		}
	}

	return candidate
}

func updateCandidate(L, R int, original, candidate string) string {
	substring := original[L : R+1]
	if len(substring) < len(candidate) || len(candidate) == 0 {
		return substring
	}

	// lexicographically smallest
	if len(substring) == len(candidate) {

		for i := range substring {
			if substring[i] == candidate[i] {
				continue
			}

			// substring is lexicographically smaller
			if substring[i] < candidate[i] {
				return substring
			} else {
				return candidate
			}
		}
	}

	return candidate
}

// AlgoMonster's implementation
func getMinimumWindowReference(original string, check string) string {

	// The reference implementation wasn't that much different from my implementation.
	// For sure, the AlgoMonster implementation (Phython) had fewer lines of code,
	// but the algorithm looked more-or-less the same.

	// One difference I saw, and learned something from, was that you can perform
	// lexicographical string comparisons in Go directly.

	return ""
}
