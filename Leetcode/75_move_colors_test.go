package leetcode

import (
	"slices"
	"testing"
)

func TestSortColors(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected []int
	}{
		{"example 1", []int{2, 0, 2, 1, 1, 0}, []int{0, 0, 1, 1, 2, 2}},
		{"example 2", []int{2, 0, 1}, []int{0, 1, 2}},
		{"single zero", []int{0}, []int{0}},
		{"single one", []int{1}, []int{1}},
		{"single two", []int{2}, []int{2}},
		{"all zeros", []int{0, 0, 0}, []int{0, 0, 0}},
		{"all ones", []int{1, 1, 1}, []int{1, 1, 1}},
		{"all twos", []int{2, 2, 2}, []int{2, 2, 2}},
		{"already sorted", []int{0, 0, 1, 1, 2, 2}, []int{0, 0, 1, 1, 2, 2}},
		{"reverse sorted", []int{2, 2, 1, 1, 0, 0}, []int{0, 0, 1, 1, 2, 2}},
		{"two reversed colors", []int{2, 0}, []int{0, 2}},
		{"no zeros", []int{2, 1, 2, 1}, []int{1, 1, 2, 2}},
		{"no ones", []int{2, 0, 2, 0}, []int{0, 0, 2, 2}},
		{"no twos", []int{1, 0, 1, 0}, []int{0, 0, 1, 1}},
		{"zero after a one", []int{1, 0, 2}, []int{0, 1, 2}},
		{"zero swapped from high after a one", []int{1, 2, 0}, []int{0, 1, 2}},
		{"two swapped from high must be rechecked", []int{2, 0, 1, 2}, []int{0, 1, 2, 2}},
		{"unequal color counts", []int{1, 2, 1, 0, 1, 2, 1}, []int{0, 1, 1, 1, 1, 2, 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sortColors(tt.nums)
			if !slices.Equal(tt.nums, tt.expected) {
				t.Errorf("sortColors() modified nums to %v, want %v", tt.nums, tt.expected)
			}
		})
	}

	t.Run("maximum length", func(t *testing.T) {
		nums := make([]int, 300)
		expected := make([]int, 300)
		for i := range nums {
			nums[i] = 2 - i%3
			expected[i] = i / 100
		}

		sortColors(nums)
		if !slices.Equal(nums, expected) {
			t.Errorf("sortColors() modified nums to %v, want %v", nums, expected)
		}
	})
}
