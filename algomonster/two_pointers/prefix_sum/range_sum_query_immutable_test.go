package prefixsum

import "testing"

func TestRangeSumQueryImmutable(t *testing.T) {
	testRangeSumQueryImmutable(t, rangeSumQueryImmutable)
}

func testRangeSumQueryImmutable(t *testing.T, fn func([]int, int, int) int) {
	t.Helper()

	tests := []struct {
		name     string
		nums     []int
		left     int
		right    int
		expected int
	}{
		{"documented example", []int{1, 2, 3, 4}, 1, 3, 9},
		{"single element array", []int{5}, 0, 0, 5},
		{"first element only", []int{2, 3, 7, 9}, 0, 0, 2},
		{"last element only", []int{2, 3, 7, 9}, 3, 3, 9},
		{"entire array", []int{2, 3, 7, 9}, 0, 3, 21},
		{"range at start", []int{2, 3, 7, 9}, 0, 1, 5},
		{"range in middle", []int{2, 3, 7, 9}, 1, 2, 10},
		{"negative values", []int{-2, -3, -4, -5}, 1, 2, -7},
		{"mixed signs", []int{-2, 0, 3, -5, 2, -1}, 2, 5, -1},
		{"zero sum", []int{9, -3, 0, 3, 8}, 1, 3, 0},
		{"all zeros", []int{0, 0, 0}, 0, 2, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := fn(tt.nums, tt.left, tt.right)
			if result != tt.expected {
				t.Errorf("input (%v, %d, %d): got %d, want %d",
					tt.nums, tt.left, tt.right, result, tt.expected)
			}
		})
	}

	t.Run("repeated queries on same array", func(t *testing.T) {
		nums := []int{1, 2, 3, 4}
		queries := []struct {
			left     int
			right    int
			expected int
		}{
			{0, 3, 10},
			{1, 2, 5},
			{0, 3, 10},
		}

		for _, query := range queries {
			result := fn(nums, query.left, query.right)
			if result != query.expected {
				t.Errorf("input (%v, %d, %d): got %d, want %d",
					nums, query.left, query.right, result, query.expected)
			}
		}
	})
}
