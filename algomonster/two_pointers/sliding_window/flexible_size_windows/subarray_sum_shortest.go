package sliding_window

// Flexible Size Sliding Window
// Let's continue on finding the sum of subarrays. This time given a positive
// integer array nums, we want to find the length of the shortest subarray such
// that the subarray sum is at least target. Recall the same example with input
// nums = [1, 4, 1, 7, 3, 0, 2, 5] and target = 10, then the smallest window with
// the sum >= 10 is [7, 3] with length 2. So the output is 2.

// We'll assume for this problem that it's guaranteed target will not exceed the
// sum of all elements in nums.

func subarraySumShortest(nums []int, target int) int {
	// WRITE YOUR BRILLIANT CODE HERE

	// two pointers, sliding window template

	shortest := len(nums) + 1
	runningSum := 0
	left := 0

	for right := range nums {

		runningSum += nums[right]

		// leading zeros can break the standard
		// sliding-window template as the left pointer
		// will not move (and because we're counting length (R-L+1)).
		if nums[left] == 0 {
			left++
		}
		// If we simply move the left pointer to the right
		// and only check runningSum > target as our loop
		// condition, we can skip cases where a set of integers
		// will satisfy the 'at least target' condition.
		for runningSum-nums[left] >= target {
			runningSum -= nums[left]
			left++
		}

		if runningSum >= target {
			shortest = min(shortest, right-left+1)
		}
	}

	return shortest
}

func subarraySumShortestAlgoMonsterImplementation(nums []int, target int) int {
	shortest := len(nums) + 1
	window_sum := 0
	left := 0

	for right := range nums {
		window_sum += nums[right]
		for window_sum >= target {
			shortest = min(shortest, right-left+1)
			window_sum -= nums[left]
			left++
		}
	}
	if shortest > len(nums) {
		return 0
	}

	return shortest
}
