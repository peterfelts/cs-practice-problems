package prefixsum

// Product of Array Except Self
// Given an integer array nums, return an array answer such that answer[i] is
// equal to the product of all the elements of nums except nums[i].

// Input: [1, 2, 3, 4].

// Output: [24, 12, 8, 6].

func productOfArrayExceptSelf(nums []int) []int {
	// WRITE YOUR BRILLIANT CODE HERE

	out := []int{}
	numZeros := 0

	// walk the `nums` array and calculate a total product:
	// [1, 2, 3, 4] -> 24
	// then populate the output array with each value being:
	// total_product / nums[i]
	// how do we handle zeros? -> if any zero exists in the input,
	// all products would be zero as well
	product := 1
	for _, num := range nums {

		// prevent a zero from making the overall product zero
		if num == 0 {
			num = 1
			numZeros++
		}
		product *= num
	}

	for _, num := range nums {

		// if there is more than one zero, all products are zero
		if numZeros > 1 {
			out = append(out, 0)

			// if there is only one zero, the only non-zero value
			// will be the product corresponding to the zero and all
			// others will be zero
		} else if numZeros == 1 {
			if num == 0 {
				out = append(out, product)
			} else {
				out = append(out, 0)
			}
		} else {
			out = append(out, product/num)
		}

	}

	return out
}

// My implementation, after reading the Algo Monster explanation
func productOfArrayExceptSelfReferenceImplementation(nums []int) []int {
	// WRITE YOUR BRILLIANT CODE HERE

	// use two product arrays:
	// 1) a prefix product array
	// 2) a suffix product array (the product of all values to the right)

	// The output is simply the product of the two at each index
	prefix := []int{}
	postfix := make([]int, len(nums))

	for i := range len(nums) + 1 {

		// prefix
		if i == 0 {
			prefix = append(prefix, 1)
		} else {
			prefix = append(prefix, prefix[i-1]*nums[i-1])
		}

	}

	// postfix
	post := 0
	postfix[len(nums)-1] = 1
	for j := len(nums) - 2; j >= 0; j-- {
		post = nums[j+1] * postfix[j+1]
		postfix[j] = post
	}

	// create output array
	out := make([]int, len(nums))
	for k := range len(nums) {
		out[k] = prefix[k] * postfix[k]
	}

	return out
}
