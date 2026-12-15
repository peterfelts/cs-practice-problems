package leetcode

// 12/13/2026
// Studing two-pointers with a focus on understanding invariants

// https://leetcode.com/problems/sort-colors/

// You are given an array nums with n objects colored red, white, or blue, sort them in-place so that
// objects of the same color are adjacent, with the colors in the order red, white, and blue.
// We will use the integers 0, 1, and 2 to represent the color red, white, and blue, respectively.

// You must solve this problem without using the library's sort function.

// Example 1:

// Input: nums = [2,0,2,1,1,0]
// Output: [0,0,1,1,2,2]

// Explanation:
// The array has two 0s, two 1s, and two 2s. Sorting them in-place places all 0s first, then all 1s,
// then all 2s.

// Example 2:

// Input: nums = [2,0,1]
// Output: [0,1,2]

// Explanation:
// The array has one each of 0, 1, and 2, arranged in-place in the order 0, 1, 2.

// Constraints:

// n == nums.length
// 1 <= n <= 300
// nums[i] is either 0, 1, or 2.

func sortColors(nums []int) {
	// three pointers
	// low: starting at index zero
	// mid: starting at index zer
	// high: starting at len(nums)-1

	// if mid == 0, swap with low, then increment low and mid
	// if mid == 1, leave it and increment mid
	// if mid == 2, swap with high, decrement high

	// invariant:
	// 1: everything to the left of the low pointer have value 0: a[0 .. low-1]
	// 2: everything from low to mid (exclusive) are ones a[low ... mid-1]
	// 3: everything from mid to high (inclusive) are unknown [mid ... high]
	// 4: everything after high to the end are 2s [high+1 .. len(nums)-1]

	low, mid, high := 0, 0, len(nums)-1

	for mid <= high {
		if nums[mid] == 0 {
			nums[low], nums[mid] = nums[mid], nums[low]
			low++
			mid++
		} else if nums[mid] == 1 {
			mid++
		} else {
			nums[mid], nums[high] = nums[high], nums[mid]
			high--
		}
	}
}
