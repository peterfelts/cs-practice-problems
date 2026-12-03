package prefixsum

// Range Sum Query - Immutable

// Given an integer array nums, calculate the sum of elements between indices
// left and right (inclusive). You need to answer multiple queries efficiently.
// You are required to preprocess the array so that each query can be answered
// in constant time.

// Example: Input: nums = [1, 2, 3, 4], sumRange(1, 3). Output: 9.

// Your function should return 9 because the sum of elements from index 1 to 3
// is 2 + 3 + 4 = 9.

// NOTE: If a problem hands you a left index l and an inclusive right index r,
// translate it to prefix[r + 1] - prefix[l].

func rangeSumQueryImmutable(nums []int, left int, right int) int {
	// WRITE YOUR BRILLIANT CODE HERE

	// create a prefix-sum array
	prefix := []int{}
	for i := range len(nums) + 1 {
		if i == 0 {
			prefix = append(prefix, 0)
		} else {
			prefix = append(prefix, prefix[i-1]+nums[i-1])
		}
	}

	// calculate the sum and return it

	return prefix[right+1] - prefix[left]
}
