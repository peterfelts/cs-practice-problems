package opposite_direction

import (
	"slices"
	"testing"
)

func TestTripletsWithSum0(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected [][]int
	}{
		{"documented example", []int{-1, 0, 1, 2, -1, -4}, [][]int{{-1, -1, 2}, {-1, 0, 1}}},
		{"nil slice", nil, nil},
		{"empty slice", []int{}, nil},
		{"single zero", []int{0}, nil},
		{"two zeros cannot reuse an index", []int{0, 0}, nil},
		{"exactly one triplet", []int{3, -1, -2}, [][]int{{-2, -1, 3}}},
		{"three zeros", []int{0, 0, 0}, [][]int{{0, 0, 0}}},
		{"repeated zeros produce one triplet", []int{0, 0, 0, 0, 0}, [][]int{{0, 0, 0}}},
		{"all positive", []int{1, 2, 3, 4}, nil},
		{"all negative", []int{-4, -3, -2, -1}, nil},
		{"mixed signs without a solution", []int{-5, -2, 1, 3}, nil},
		{"duplicate values produce one triplet", []int{-2, -2, 0, 0, 2, 2}, [][]int{{-2, 0, 2}}},
		{"two negatives and one positive", []int{-2, -2, 4}, [][]int{{-2, -2, 4}}},
		{"one negative and two positives", []int{-4, 2, 2}, [][]int{{-4, 2, 2}}},
		{"multiple triplets sharing values", []int{3, 2, 1, 0, -1, -2, -3}, [][]int{
			{-3, 0, 3}, {-3, 1, 2}, {-2, -1, 3}, {-2, 0, 2}, {-1, 0, 1},
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tripletsWithSum0(tt.nums)
			for _, triplet := range result {
				if len(triplet) != 3 {
					t.Fatalf("tripletsWithSum0(%v) returned a non-triplet: %v", tt.nums, triplet)
				}
				slices.Sort(triplet)
			}
			slices.SortFunc(result, func(a, b []int) int {
				return slices.Compare(a, b)
			})
			if !slices.EqualFunc(result, tt.expected, func(a, b []int) bool {
				return slices.Equal(a, b)
			}) {
				t.Errorf("tripletsWithSum0(%v) = %v, want %v", tt.nums, result, tt.expected)
			}
		})
	}
}
