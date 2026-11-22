package sliding_window

import "testing"

func TestSubarraySumFixed(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		k        int
		expected int
	}{
		{"documented example", []int{1, 2, 3, 7, 4, 1}, 3, 14},
		{"single element", []int{5}, 1, 5},
		{"window size one", []int{2, 9, 3, 1}, 1, 9},
		{"window spans entire array", []int{1, 2, 3, 4}, 4, 10},
		{"best window at start", []int{8, 7, 1, 0}, 2, 15},
		{"best window at end", []int{0, 1, 7, 8}, 2, 15},
		{"best window in middle", []int{1, 6, 7, 1, 0}, 2, 13},
		{"equal elements", []int{3, 3, 3, 3}, 2, 6},
		{"all zeros", []int{0, 0, 0, 0}, 2, 0},
		{"zeros inside best window", []int{0, 5, 0, 4, 0}, 3, 9},
		{"tied maximum windows", []int{2, 3, 2, 3}, 2, 5},
		{"separated peaks cannot be combined", []int{9, 0, 0, 9}, 2, 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := subarraySumFixed(tt.nums, tt.k)
			if result != tt.expected {
				t.Errorf("subarraySumFixed(%v, %d) = %d, want %d", tt.nums, tt.k, result, tt.expected)
			}
		})
	}
}
