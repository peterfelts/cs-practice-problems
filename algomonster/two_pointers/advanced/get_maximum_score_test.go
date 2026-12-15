package advanced

import "testing"

func TestMaximumScore(t *testing.T) {
	tests := []struct {
		name     string
		arr1     []int
		arr2     []int
		expected int
	}{
		{"documented example", []int{2, 4, 5, 8, 10}, []int{4, 6, 8, 9}, 30},
		{"equal single values counted once", []int{5}, []int{5}, 5},
		{"different single values", []int{1}, []int{2}, 2},
		{"identical arrays", []int{1, 3, 5}, []int{1, 3, 5}, 9},
		{"disjoint arrays favor first", []int{3, 5, 7}, []int{1, 2, 4}, 15},
		{"disjoint arrays favor second", []int{1, 2, 4}, []int{3, 5, 7}, 15},
		{"switch from first to second", []int{2, 3, 5, 7}, []int{1, 5, 10}, 20},
		{"switch from second to first", []int{1, 5, 10}, []int{2, 3, 5, 7}, 20},
		{"switch multiple times", []int{1, 4, 5, 8, 9, 10, 20}, []int{2, 4, 6, 7, 10, 11}, 58},
		{"shared first value", []int{1, 2, 3}, []int{1, 4, 5}, 10},
		{"shared last value", []int{1, 2, 10}, []int{3, 4, 10}, 17},
		{"one array ends at shared value", []int{1, 5}, []int{2, 5, 6, 7}, 20},
		{"other array ends at shared value", []int{2, 5, 6, 7}, []int{1, 5}, 20},
		{"AlgoMonster test #2", []int{1, 4, 5, 8, 9}, []int{2, 3, 6, 7, 10}, 28},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximumScore(tt.arr1, tt.arr2)
			if result != tt.expected {
				t.Errorf("maximumScore(%v, %v) = %d, want %d", tt.arr1, tt.arr2, result, tt.expected)
			}
		})
	}
}

func TestMaximumScoreLargeSums(t *testing.T) {
	t.Run("compare scores before applying modulo", func(t *testing.T) {
		arr1 := make([]int, 50000)
		for i := range arr1 {
			arr1[i] = i + 1
		}
		arr2 := []int{10000000}
		const expected = 250024993

		result := maximumScore(arr1, arr2)
		if result != expected {
			t.Errorf("maximumScore() = %d, want %d", result, expected)
		}
	})

	t.Run("shared sum exceeds 32 bits and multiple moduli", func(t *testing.T) {
		arr1 := make([]int, 50000)
		arr2 := make([]int, 50000)
		for i := range arr1 {
			arr1[i] = 9950001 + i
			arr2[i] = arr1[i]
		}
		const sum int64 = (9950001 + 10000000) * 50000 / 2
		const expected = int(sum % 1000000007)

		result := maximumScore(arr1, arr2)
		if result != expected {
			t.Errorf("maximumScore() = %d, want %d", result, expected)
		}
	})
}
