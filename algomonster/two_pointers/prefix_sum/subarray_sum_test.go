package prefixsum

import (
	"slices"
	"testing"
)

func TestSubarraySum(t *testing.T) {
	testSubarraySum(t, subarraySum)
}

func testSubarraySum(t *testing.T, fn func([]int, int) []int) {
	t.Helper()

	tests := []struct {
		name     string
		arr      []int
		target   int
		expected []int
	}{
		{"documented example", []int{1, -20, -3, 30, 5, 4}, 7, []int{1, 4}},
		{"single element", []int{5}, 5, []int{0, 1}},
		{"subarray at start", []int{2, 3, 9}, 5, []int{0, 2}},
		{"subarray at end", []int{9, 2, 3}, 5, []int{1, 3}},
		{"subarray in middle", []int{9, 2, 3, 8}, 5, []int{1, 3}},
		{"entire array required", []int{1, 2, 4}, 7, []int{0, 3}},
		{"negative target", []int{-2, -3, -4}, -7, []int{1, 3}},
		{"negative prefix before answer", []int{-10, 2, 3}, 5, []int{1, 3}},
		{"earliest end beats shorter later answer", []int{3, 4, 7}, 7, []int{0, 2}},
		{"earliest of repeated matches", []int{2, 3, 2, 3}, 5, []int{0, 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := fn(tt.arr, tt.target)
			if !slices.Equal(result, tt.expected) {
				t.Errorf("input (%v, %d): got %v, want %v", tt.arr, tt.target, result, tt.expected)
			}
		})
	}
}
