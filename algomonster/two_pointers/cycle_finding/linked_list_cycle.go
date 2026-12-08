package cyclefinding

// Linked List Cycle

// Given a linked list with potentially a loop, determine whether the linked
// list from the first node contains a cycle in it. For bonus points, do this
// with constant space.

// Parameters
// nodes: The first node of a linked list with potentially a loop.
// Result
// Whether there is a loop contained in the linked list.

type Node struct {
	val  int
	next *Node
}

func hasCycle(nodes *Node) bool {
	// WRITE YOUR BRILLIANT CODE HERE

	// use two pointers: fast and slow.
	// if the two pointers meet -> return true
	// If either encounters a nil value for `next` -> false

	if nodes == nil {
		return false
	}

	slow := nodes
	fast := nodes

	for {

		// if we've found the end of the list, by definition, there is no cycle
		if slow.next == nil || fast.next == nil || fast.next.next == nil {
			return false
		}

		// progress each pointer
		slow = slow.next
		fast = fast.next.next

		// The two pointers have met. We've found a cycle.
		if slow == fast {
			break
		}

	}

	return true
}
