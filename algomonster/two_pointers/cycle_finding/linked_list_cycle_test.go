package cyclefinding

import "testing"

func TestHasCycle(t *testing.T) {
	testHasCycle(t, hasCycle)
}

// buildList creates a linked list from vals. If cycleIndex is non-negative,
// the tail's next pointer is linked back to the node at that index.
func buildList(vals []int, cycleIndex int) *Node {
	if len(vals) == 0 {
		return nil
	}

	nodes := make([]*Node, len(vals))
	for i, v := range vals {
		nodes[i] = &Node{val: v}
		if i > 0 {
			nodes[i-1].next = nodes[i]
		}
	}

	if cycleIndex >= 0 {
		nodes[len(nodes)-1].next = nodes[cycleIndex]
	}

	return nodes[0]
}

func testHasCycle(t *testing.T, fn func(*Node) bool) {
	t.Helper()

	tests := []struct {
		name       string
		vals       []int
		cycleIndex int
		expected   bool
	}{
		{"empty list", nil, -1, false},
		{"single node without cycle", []int{1}, -1, false},
		{"single node pointing to itself", []int{1}, 0, true},
		{"two nodes without cycle", []int{1, 2}, -1, false},
		{"two nodes with cycle", []int{1, 2}, 0, true},
		{"long list without cycle", []int{0, 1, 2, 3, 4, 5}, -1, false},
		{"tail links to head", []int{0, 1, 2, 3, 4, 5}, 0, true},
		{"tail links to middle", []int{0, 1, 2, 3, 4, 5}, 2, true},
		{"tail links to itself", []int{0, 1, 2, 3, 4, 5}, 5, true},
		{"duplicate values without cycle", []int{1, 1, 1, 1}, -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head := buildList(tt.vals, tt.cycleIndex)
			if result := fn(head); result != tt.expected {
				t.Errorf("vals %v, cycle index %d: got %v, want %v",
					tt.vals, tt.cycleIndex, result, tt.expected)
			}
		})
	}
}
