package sliding_window

import "testing"

func TestLeastConsecutiveCardsToMatch(t *testing.T) {
	tests := []struct {
		name     string
		cards    []int
		expected int
	}{
		{"documented example", []int{3, 4, 2, 3, 4, 7}, 4},
		{"nil slice", nil, -1},
		{"empty slice", []int{}, -1},
		{"single card", []int{5}, -1},
		{"no matching pair", []int{1, 2, 3, 4}, -1},
		{"two matching cards", []int{5, 5}, 2},
		{"adjacent match at start", []int{1, 1, 2, 3}, 2},
		{"adjacent match at end", []int{1, 2, 3, 3}, 2},
		{"adjacent match in middle", []int{1, 2, 2, 3}, 2},
		{"all cards match", []int{7, 7, 7, 7}, 2},
		{"only match spans entire array", []int{7, 1, 2, 3, 7}, 5},
		{"later pair has shorter window", []int{1, 2, 3, 1, 4, 2, 4}, 3},
		{"earlier pair has shorter window", []int{1, 2, 1, 3, 4, 2}, 3},
		{"most recent occurrence gives shortest window", []int{5, 1, 2, 5, 3, 5}, 3},
		{"zero and maximum card values", []int{1000000, 0, 1000000}, 3},
		{"matching zero cards", []int{0, 1, 0}, 3},
	}

	implementations := []struct {
		name string
		fn   func([]int) int
	}{
		{"leastConsecutiveCardsToMatch", leastConsecutiveCardsToMatch},
		{"leastConsecutiveCardsToMatchImplementationTwo", leastConsecutiveCardsToMatchImplementationTwo},
	}

	for _, implementation := range implementations {
		t.Run(implementation.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					result := implementation.fn(tt.cards)
					if result != tt.expected {
						t.Errorf("%s(%v) = %d, want %d", implementation.name, tt.cards, result, tt.expected)
					}
				})
			}
		})
	}
}
