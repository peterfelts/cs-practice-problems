package sliding_window

import "testing"

func TestMinSwaps(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"documented example", []int{1, 0, 1, 0, 1}, 1},
		{"nil slice", nil, 0},
		{"empty slice", []int{}, 0},
		{"single zero", []int{0}, 0},
		{"single one", []int{1}, 0},
		{"all zeros", []int{0, 0, 0, 0}, 0},
		{"all ones", []int{1, 1, 1, 1}, 0},
		{"one isolated one", []int{0, 0, 1, 0, 0}, 0},
		{"already grouped at start", []int{1, 1, 0, 0}, 0},
		{"already grouped at end", []int{0, 0, 1, 1}, 0},
		{"already grouped in middle", []int{0, 1, 1, 0}, 0},
		{"best window at start", []int{1, 1, 0, 1, 0, 0}, 1},
		{"best window at end", []int{0, 0, 1, 0, 1, 1}, 1},
		{"best window in middle", []int{1, 0, 0, 1, 1, 0, 0}, 1},
		{"multiple swaps required", []int{1, 0, 1, 0, 1, 0, 1, 0, 1}, 2},
		{"swaps need not be adjacent", []int{1, 0, 0, 0, 0, 1}, 1},
		{"array is not circular", []int{1, 1, 0, 0, 1, 1}, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := minSwaps(tt.data)
			if result != tt.expected {
				t.Errorf("minSwaps(%v) = %d, want %d", tt.data, result, tt.expected)
			}
		})
	}
}
