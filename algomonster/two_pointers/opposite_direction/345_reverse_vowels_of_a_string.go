package opposite_direction

// 345. Reverse Vowels of a String

// Problem Description
// You are given a string s. Your task is to reverse only the vowels in the
// string while keeping all other characters in their original positions.

// The vowels are the letters 'a', 'e', 'i', 'o', and 'u'. These vowels can
// appear in both lowercase and uppercase forms ('A', 'E', 'I', 'O', 'U'),
// and they may appear multiple times throughout the string.

// To clarify what "reversing only the vowels" means:

// First, identify all positions in the string where vowels appear
// Then, reverse the order of just those vowels
// Keep all consonants and other characters in their original positions
// For example:

// If the input is "hello", the vowels are 'e' at position 1 and 'o' at
// position 4
// After reversing only the vowels, we get "holle" (the 'o' and 'e' have
// swapped positions)
// The consonants 'h', 'l', 'l' remain in their original positions
// The function should return the modified string with only the vowels reversed.

func reverseVowelsOfAString(s string) string {
	// WRITE YOUR BRILLIANT CODE HERE

	// Two pointers, opposite directions.
	// When both pointers are simultaneously pointing
	// at vowels, swap.

	vowelMap := map[byte]struct{}{
		'a': {}, 'e': {}, 'i': {}, 'o': {}, 'u': {},
		'A': {}, 'E': {}, 'I': {}, 'O': {}, 'U': {},
	}

	l, r := 0, len(s)-1

	// Convert string to byte array as strings in Go are immutable :(
	chars := []byte(s)

	for l < r {

		// left-pointer is not pointing at a vowel
		if !inVowelMap(chars[l], vowelMap) {
			l++
		} else if !inVowelMap(chars[r], vowelMap) {
			r--
		} else if inVowelMap(chars[l], vowelMap) && inVowelMap(chars[r], vowelMap) {
			chars[l], chars[r] = chars[r], chars[l]
			l++
			r--
		}
	}

	return string(chars)
}

func inVowelMap(character byte, vowelMap map[byte]struct{}) bool {
	if _, ok := vowelMap[character]; ok {
		return true
	}

	return false
}
