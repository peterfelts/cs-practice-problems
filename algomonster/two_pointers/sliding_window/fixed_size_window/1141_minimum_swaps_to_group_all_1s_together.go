package sliding_window

// 1151. Minimum Swaps to Group All 1's Together

// Problem Description
// You are given a binary array data that contains only 0s and 1s. Your task
// is to find the minimum number of swaps needed to group all the 1s together
// in the array. The 1s can be grouped at any position in the array - they
// don't have to be at the beginning or end.

// A swap means exchanging the positions of two elements in the array.
// For example, if you have [1, 0, 1, 0, 1], you could swap elements to get
// [1, 1, 1, 0, 0] or [0, 1, 1, 1, 0] or any other configuration where all
// 1s are consecutive.

// The key insight is that if there are k ones in the array, then after
// grouping them together, they will occupy exactly k consecutive positions.
// The solution uses a sliding window of size k to find the window that
// already contains the maximum number of 1s. The positions with 0s in this
// optimal window are the ones that need to be swapped out with 1s from
// outside the window.

// For example:

// Input: [1, 0, 1, 0, 1] has three 1s
// One possible grouping: [0, 1, 1, 1, 0] requires 1 swap
// The sliding window of size 3 finds that zero-based positions [0, 1, 2]
// already contain two 1s, so only 1 swap is needed.

func minSwaps(data []int) int {
	// WRITE YOUR BRILLIANT CODE HERE

	// count how many 1s there are
	countOfOnes := 0

	for i := range len(data) {
		countOfOnes += data[i]
	}

	// special case
	if countOfOnes == 1 {
		return 0
	}

	// use a fixed-size window to count the
	// number of ones. Find the window with the
	// greatest number of ones. The minimum number
	// of swaps will be the widnow length - 1s in
	// the window

	left := 0
	onesInWindow := 0
	minSwaps := len(data)
	for right := range data {

		// count 1s entering the window
		onesInWindow += data[right]

		// account for ones that leave the window
		if right > countOfOnes-1 {
			onesInWindow -= data[left]
			left++
		}

		// only calculate the min swaps once we're looking at
		// the fixed window
		if right >= countOfOnes-1 {
			minSwaps = min(minSwaps, countOfOnes-onesInWindow)
		}

	}

	return minSwaps
}
