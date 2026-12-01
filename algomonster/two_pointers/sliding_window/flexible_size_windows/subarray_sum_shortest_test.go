package sliding_window

import "testing"

func TestSubarraySumShortest(t *testing.T) {
	testSubarraySumShortest(t, subarraySumShortest)
}

func TestSubarraySumShortestAlgoMonsterImplementation(t *testing.T) {
	testSubarraySumShortest(t, subarraySumShortestAlgoMonsterImplementation)
}

func testSubarraySumShortest(t *testing.T, fn func([]int, int) int) {
	t.Helper()

	tests := []struct {
		name     string
		nums     []int
		target   int
		expected int
	}{
		{"documented example", []int{1, 4, 1, 7, 3, 0, 2, 5}, 10, 2},
		{"single element equal to target", []int{5}, 5, 1},
		{"single element above target", []int{6}, 5, 1},
		{"entire array required", []int{1, 2, 3}, 6, 3},
		{"shortest window at start", []int{5, 5, 1, 1, 1}, 10, 2},
		{"shortest window at end", []int{1, 1, 1, 5, 5}, 10, 2},
		{"shortest window in middle", []int{1, 5, 5, 1}, 10, 2},
		{"minimum length without exact target sum", []int{2, 2, 2}, 5, 3},
		{"window requires removing multiple elements", []int{1, 1, 1, 1, 8}, 8, 1},
		{"leading zeros can be removed", []int{0, 0, 5, 0}, 5, 1},
		{"zeros inside required window", []int{3, 0, 0, 4}, 7, 4},
		{"separated peaks cannot be combined", []int{5, 1, 1, 5}, 10, 4},
		{"Algo Monster failed test", []int{6, 6, 6, 6, 6, 6, 6}, 19, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := fn(tt.nums, tt.target)
			if result != tt.expected {
				t.Errorf("input (%v, %d): got %d, want %d", tt.nums, tt.target, result, tt.expected)
			}
		})
	}
}
