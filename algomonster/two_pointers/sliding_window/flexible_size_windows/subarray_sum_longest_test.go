package sliding_window

import "testing"

func TestSubarraySumLongest(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		target   int
		expected int
	}{
		{"documented example", []int{1, 6, 3, 1, 2, 4, 5}, 10, 4},
		{"nil slice", nil, 5, 0},
		{"empty slice", []int{}, 5, 0},
		{"single element below target", []int{3}, 5, 1},
		{"single element equal to target", []int{5}, 5, 1},
		{"single element above target", []int{6}, 5, 0},
		{"entire array below target", []int{1, 2, 3}, 7, 3},
		{"entire array equal to target", []int{1, 2, 3}, 6, 3},
		{"longest window at start", []int{1, 1, 1, 9}, 3, 3},
		{"longest window at end", []int{9, 1, 1, 1}, 3, 3},
		{"longest window in middle", []int{9, 1, 1, 1, 9}, 3, 3},
		{"no element fits", []int{4, 5, 6}, 3, 0},
		{"oversized element separates windows", []int{1, 1, 8, 1, 1, 1}, 3, 3},
		{"window requires removing multiple elements", []int{2, 2, 2, 5, 1, 1, 1, 1}, 6, 4},
		{"all zeros with zero target", []int{0, 0, 0, 0}, 0, 4},
		{"zero target with separated zero runs", []int{0, 0, 1, 0, 0, 0}, 0, 3},
		{"zeros extend window length", []int{0, 2, 0, 1, 0}, 3, 5},
		{"maximum length without exact target sum", []int{2, 2, 2}, 5, 2},
	}

	implementations := []struct {
		name string
		fn   func([]int, int) int
	}{
		{"subarraySumLongest", subarraySumLongest},
		{"subarraySumLongestImplemementationTwo", subarraySumLongestImplemementationTwo},
	}

	for _, implementation := range implementations {
		t.Run(implementation.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					result := implementation.fn(tt.nums, tt.target)
					if result != tt.expected {
						t.Errorf("%s(%v, %d) = %d, want %d", implementation.name, tt.nums, tt.target, result, tt.expected)
					}
				})
			}
		})
	}
}
