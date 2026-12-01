package sliding_window

// Flexible Size Sliding Window - Longest

// Recall finding the largest size k subarray sum of an integer array in Largest
// Subarray Sum. What if we don't need the largest sum among all subarrays of fixed
// size k, but instead, we want to find the length of the longest subarray with sum
// smaller than or equal to a target?

// Given an array of non-negative integers nums = [1, 6, 3, 1, 2, 4, 5] and
// target = 10, the longest subarray that does not exceed 10 is [3, 1, 2, 4], so the
// output is 4.

func subarraySumLongest(nums []int, target int) int {

	// sliding window:
	// two pointers: left and right.
	// On each iteration, increment right and add to the running sum.
	// then determine if the sum is below target.
	// if so, update the length of the subarray and store
	// it if larger than the running total.
	// if not, increment left and reduce the sum.

	left, right := 0, 0
	runningTarget := 0
	longestLength := 0

	// input checks
	if len(nums) == 0 {
		return 0
	}

	if len(nums) < 2 {
		if nums != nil && nums[0] <= target {
			return 1
		}
		return 0
	}

	for right < len(nums) {

		// if we're below or equal to the target, increment right
		if runningTarget <= target {
			runningTarget += nums[right]
			right++

			// if we're above the target, increment right
		} else {
			runningTarget -= nums[left]
			left++
		}

		// update the longestLength
		runningLength := right - left
		if runningTarget <= target && runningLength > longestLength {
			longestLength = runningLength
		}

	}

	return longestLength
}

// This is the implementation provided by Algo Monster
func subarraySumLongestImplemementationTwo(nums []int, target int) int {

	sum := 0
	length := 0
	left := 0

	for right := range nums {
		sum += nums[right]
		for sum > target {
			sum -= nums[left]
			left++
		}
		length = max(length, right-left+1)
	}

	return length

}
