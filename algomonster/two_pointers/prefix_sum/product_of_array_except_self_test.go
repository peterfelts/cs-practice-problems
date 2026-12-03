package prefixsum

import (
	"slices"
	"testing"
)

func TestProductOfArrayExceptSelf(t *testing.T) {
	testProductOfArrayExceptSelf(t, productOfArrayExceptSelf)
}

func TestProductOfArrayExceptSelfReferenceImplementation(t *testing.T) {
	testProductOfArrayExceptSelf(t, productOfArrayExceptSelfReferenceImplementation)
}

func testProductOfArrayExceptSelf(t *testing.T, fn func([]int) []int) {
	t.Helper()

	tests := []struct {
		name     string
		nums     []int
		expected []int
	}{
		{"documented example", []int{1, 2, 3, 4}, []int{24, 12, 8, 6}},
		{"two elements", []int{3, 5}, []int{5, 3}},
		{"all ones", []int{1, 1, 1}, []int{1, 1, 1}},
		{"single zero", []int{1, 2, 0, 4}, []int{0, 0, 8, 0}},
		{"multiple zeros", []int{0, 2, 0, 4}, []int{0, 0, 0, 0}},
		{"zero at start", []int{0, 2, 3}, []int{6, 0, 0}},
		{"zero at end", []int{2, 3, 0}, []int{0, 0, 6}},
		{"negative values", []int{-1, 2, -3, 4}, []int{-24, 12, -8, 6}},
		{"mixed signs with zero", []int{-1, 1, 0, -3, 3}, []int{0, 0, 9, 0, 0}},
		{"repeated values", []int{2, 2, 2, 2}, []int{8, 8, 8, 8}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := slices.Clone(tt.nums)
			result := fn(input)
			if !slices.Equal(result, tt.expected) {
				t.Errorf("input %v: got %v, want %v", tt.nums, result, tt.expected)
			}
			if !slices.Equal(input, tt.nums) {
				t.Errorf("input was modified: got %v, want %v", input, tt.nums)
			}
		})
	}
}
