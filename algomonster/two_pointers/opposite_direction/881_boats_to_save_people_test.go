package opposite_direction

import "testing"

func TestBoatsToSavePeople(t *testing.T) {
	tests := []struct {
		name     string
		people   []int
		limit    int
		expected int
	}{
		{"documented single boat", []int{1, 2}, 3, 1},
		{"documented three boats", []int{3, 2, 2, 1}, 3, 3},
		{"nil slice", nil, 3, 0},
		{"empty slice", []int{}, 3, 0},
		{"single person below limit", []int{2}, 3, 1},
		{"single person at limit", []int{3}, 3, 1},
		{"pair below limit", []int{1, 2}, 4, 1},
		{"pair exceeds limit", []int{2, 2}, 3, 2},
		{"at most two people per boat", []int{1, 1, 1}, 3, 2},
		{"everyone must travel alone", []int{3, 5, 3, 4}, 5, 4},
		{"equal weights pair evenly", []int{2, 2, 2, 2}, 4, 2},
		{"pair lightest with heaviest", []int{1, 2, 2, 3}, 4, 2},
		{"unsorted input", []int{3, 1, 4, 2}, 5, 2},
		{"descending input", []int{4, 3, 2, 1}, 5, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := boatsToSavePeople(tt.people, tt.limit)
			if result != tt.expected {
				t.Errorf("boatsToSavePeople(%v, %d) = %d, want %d",
					tt.people, tt.limit, result, tt.expected)
			}
		})
	}
}
