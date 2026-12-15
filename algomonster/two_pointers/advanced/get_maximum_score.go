package advanced

// Teleporter Arrays

// You are given two sorted arrays of distinct integers, arr1, and arr2. Your goal
// is to start from the beginning of one array, and arrive at the end of one array
// (it could be the same array or not).

// For each step, you can either move forward a step on an array, or move to a
// square in the other array where the number is the same as the number in your
// current square ("teleportation"). Your total score is defined as the sum of all
// unique numbers that you have been on.

// Find the maximum score that you can get given the above rules. Since the result
// might be very large and cause overflow, return the maximum score modded by
// 10^9 + 7.

// Parameters
// arr1: A list of ordered, distinct integers.
// arr2: Another list of ordered, distinct integers.
// Result
// The maximum score possible, modded by 10^9 + 7.
// Examples
// Example 1
// Input:
//    arr1 = [2, 4, 5, 8, 10]
//    arr2 = [4, 6, 8, 9]

// Output: 30

// Constraints
// 1 <= len(arr1), len(arr2) <= 50000
// 1 <= arr1[i], arr2[i] <= 10^7
// arr1[i] < arr1[j] for all i < j. Same goes for arr2.

func maximumScore(arr1 []int, arr2 []int) int {
	// WRITE YOUR BRILLIANT CODE HERE

	// maintain two pointers and two sums
	// one pointer for each array
	// one sum for each array

	// Think of this as two pointers that are adding up sums
	// as they move from left to right. We'll always start with
	// the pointer that is pointing at the lower value.
	// When we reach equivalent values (teleportation), we'll add
	// the larger of sum1 and sum2, plus the value we're
	// teleporting on.

	// only one pointer will be moving at a time (except when we teleport).
	// We move the pointer that is currently at the lower value, compared to
	// the other.

	// In other words: add up segment sums for whichever pointer is currently
	// pointing at a lower value. When they meet (teleport), add the larger
	// sum to the running score.

	// after reaching the end of either array, the other array may still have
	// items in it that haven't been processed, so process those.

	L1, L2 := 0, 0
	sum1, sum2 := 0, 0
	maxScore := 0

	for {

		// L1 is pointing to a smaller value than what L2 is pointing at
		if arr1[L1] < arr2[L2] {
			sum1 += arr1[L1]
			L1++

			// if L2 is pointing to a value smaller than what L1 is pointing at
		} else if arr1[L1] > arr2[L2] {
			sum2 += arr2[L2]
			L2++

			// teleport
		} else if arr1[L1] == arr2[L2] {

			// teleport
			maxScore += max(sum1, sum2) + arr1[L1]
			sum1 = 0
			sum2 = 0
			L1++
			L2++
		}

		// Either pointer has reached the end.
		if L1 == len(arr1) || L2 == len(arr2) {
			break
		}
	}

	// We break out of the first loop after we reach the end of either array.
	// At this point, it's possible that the other array still has items.

	// we'll walk the remaining items in each array and then add the larger
	// segment sum
	for L1 < len(arr1) {
		sum1 += arr1[L1]
		L1++
	}
	for L2 < len(arr2) {
		sum2 += arr2[L2]
		L2++
	}

	// add whichever segment is larger
	maxScore += max(sum1, sum2)

	// address the modulo requirement
	maxScore %= 1_000_000_007

	return maxScore
}
