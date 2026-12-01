package prefixsum

// SUBARRAY SUM EQUALS TARGET

// This problem applies the prefix sum technique from the introduction: instead
// of testing every possible subarray, a running prefix sum turns the search
// into a hash table lookup.

// Given an integer array arr and a target value, return a subarray whose sum
// equals the target. Return the answer as [start, end), where start is
// inclusive and end is exclusive. If there are multiple valid answers, return
// the one with the smaller end value.

// Input: arr = [1, -20, -3, 30, 5, 4], target = 7

// Output: [1, 4]

// The subarray arr[1:4] = [-20, -3, 30] sums to 7.

func subarraySum(arr []int, target int) []int {
	// WRITE YOUR BRILLIANT CODE HERE

	// create the prefix sum array
	prefix := []int{}

	// use a map to store prefix sums
	m := make(map[int]int) // (prefix sum to index map)

	for i := range len(arr) + 1 {
		if i == 0 {
			prefix = append(prefix, 0)
		} else {
			prefix = append(prefix, prefix[i-1]+arr[i-1])
		}

		// populate the prefix map
		m[prefix[i]] = i

		// calculate complement needed to achieve target
		complement := prefix[i] - target

		if _, ok := m[complement]; ok {
			return []int{m[complement], i}
		}
	}

	return []int{}
}
