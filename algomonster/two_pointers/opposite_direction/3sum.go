package opposite_direction

import "sort"

// 3Sum (Medium)
// Given an integer array nums, return all unique triplets
// [nums[i], nums[j], nums[k]] such that i != j != k and
// nums[i] + nums[j] + nums[k] == 0. The solution set must not contain
// duplicate triplets.

// Example
// Input: nums = [-1,0,1,2,-1,-4]
// Output: [[-1,-1,2],[-1,0,1]]
// Explanation: The unique triplets that sum to zero are [-1, -1, 2]
// and [-1, 0, 1].

func tripletsWithSum0(nums []int) [][]int {
	// WRITE YOUR BRILLIANT CODE HERE

	// use three pointers: x, left and right
	// Sort the input
	// Walk the input array from left to right
	// At each X, use the two-pointer, opposite-direction
	// approach to find a Left+Right that = -X. Once
	// found, you've got your set.
	// One thing to note: to avoid duplicates in the output
	// set, skip over duplicate left and right values at
	// the end of each loop. Also do this for X after all
	// possible combinations of left and right have been
	// explored.

	var out [][]int

	sort.Ints(nums)

	for x := 0; x < len(nums); x++ {

		left, right := x+1, len(nums)-1

		for left < right {

			total := nums[x] + nums[left] + nums[right]

			// found a set of three values that sums to zero
			if total == 0 {

				out = append(out, []int{nums[x], nums[left], nums[right]})

				// once we've found a set that sums to zero, shrink the window
				// and start over
				left, right = left+1, right-1

				// if the total is > 0, we use the approach from two-sum
				// to shrink the possible values of nums[left]+nums[right]
			} else if total > 0 {
				right--
			} else {
				left++
			}

			// Skip over duplicates. We do this by skipping over
			// right/left values that have already been seen.
			for right-1 >= 0 && nums[right] == nums[right-1] {
				right--
			}
			for left+1 < len(nums) && nums[left] == nums[left+1] {
				left++
			}
		}

		// skip over duplicates
		for x+1 < len(nums) && nums[x] == nums[x+1] {
			x++
		}
	}

	return out
}
