package sliding_window

// Least Consecutive Cards to Match

// A bunch of cards is laid out in front of you in a line, where the value of each
// card ranges from 0 to 10^6. A pair of cards is matching if they have the same
// number value.

// Given a list of integers cards, your goal is to match a pair of cards, but you
// can only pick up cards in a consecutive manner. What's the minimum number of
// cards that you need to pick up to make a pair? If there are no matching pairs,
// return -1.

// For example, given cards = [3, 4, 2, 3, 4, 7], then picking up [3, 4, 2, 3] makes
// a pair of 3s and picking up [4, 2, 3, 4] matches two 4s. We need 4 consecutive
// cards to match a pair of 3s and 4 consecutive cards to match 4s, so you need to
// pick up at least 4 cards to make a match.

// what about [3, 4, 2, 3, 4, 7, 4]

// My original idea (not using two pointers)
// iterate over array.
// use a map with keys being integer values and values being
// the location where the integer was found.
// when we get a map miss, insert the key and store the index
// when we get a map hit, calculate the distance and store that.
// Also, update the key to the new index so that we can account
// for additional, possibly shorter, distances.
// whenever we get a map hit, update the shared shortest-distance
// variable, if the distance is lower than the previous shortest
// distance.

// Two-pointer implementation
// two pointers: left and right
// iterate right, keeping a count (map) of integers that have been seen.
// when we get a duplicate, record the distance if it is the smallest,
// then increment left until the pair is gone.

func leastConsecutiveCardsToMatch(cards []int) int {
	// WRITE YOUR BRILLIANT CODE HERE

	if len(cards) < 2 || cards == nil {
		return -1
	}

	left := 0
	shortest := -1

	// int -> index map
	m := make(map[int]int)

	for right := range len(cards) {

		if _, ok := m[cards[right]]; !ok {
			// cache miss, add it to the map
			m[cards[right]] = 1
		} else {

			m[cards[right]]++
			for {

				distance := right - left + 1
				if shortest == -1 || distance < shortest {
					shortest = distance
				}

				// increment left and update the
				// map such that it points to the new card
				// that was just found
				if m[cards[left]] < 2 {
					delete(m, cards[left])
				} else {
					m[cards[left]] = 1
					left++
					break
				}

				left++
			}

		}
	}

	return shortest
}

// Algo Monster implementation
func leastConsecutiveCardsToMatchImplementationTwo(cards []int) int {

	m := make(map[int]int)
	left := 0
	shortest := len(cards) + 1

	for right := range len(cards) {
		m[cards[right]] += 1
		for m[cards[right]] == 2 {
			shortest = min(shortest, right-left+1)
			m[cards[left]]--
			left++
		}
	}

	if shortest < len(cards)+1 {
		return shortest
	}

	return -1
}
