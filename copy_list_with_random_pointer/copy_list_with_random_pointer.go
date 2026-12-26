package main

import "fmt"

type Node struct {
	Val    int
	Next   *Node
	Random *Node
}

func createRandomList(data [][2]int) *Node {
	if len(data) == 0 {
		return nil
	}

	nodes := make([]*Node, len(data))
	for i, pair := range data {
		nodes[i] = &Node{Val: pair[0]}
	}

	for i := 0; i < len(nodes)-1; i++ {
		nodes[i].Next = nodes[i+1]
	}

	for i, pair := range data {
		randomIdx := pair[1]
		if randomIdx >= 0 && randomIdx < len(nodes) {
			nodes[i].Random = nodes[randomIdx]
		}
	}

	return nodes[0]
}

func printRandomList(head *Node) {
	indexOf := make(map[*Node]int)
	curr := head
	idx := 0
	for curr != nil {
		indexOf[curr] = idx
		curr = curr.Next
		idx++
	}

	fmt.Print("[")
	curr = head
	for curr != nil {
		randIdx := -1
		if curr.Random != nil {
			if id, ok := indexOf[curr.Random]; ok {
				randIdx = id
			} else {
				randIdx = -999
			}
		}
		fmt.Printf("[%d,%d]", curr.Val, randIdx)
		if curr.Next != nil {
			fmt.Print(", ")
		}
		curr = curr.Next
	}
	fmt.Println("]")
}

func copyRandomList(head *Node) *Node {
	fmt.Println(head)

	if head == nil {
		return nil
	}

	oldToCopy := make(map[*Node]*Node)

	curr := head
	for curr != nil {
		oldToCopy[curr] = &Node{Val: curr.Val}
		curr = curr.Next
	}

	curr = head
	for curr != nil {
		copyNode := oldToCopy[curr]
		copyNode.Next = oldToCopy[curr.Next]
		copyNode.Random = oldToCopy[curr.Random]
		curr = curr.Next
	}

	return oldToCopy[head]
}

func main() {
	data := [][2]int{{7, -1}, {13, 0}, {11, 4}, {10, 2}, {1, 0}}
	head := createRandomList(data)

	fmt.Println("Original: ")
	printRandomList(head)

	copied := copyRandomList(head)

	fmt.Println("Copied: ")
	printRandomList(copied)

	if head != copied {
		fmt.Println("Heads are different (copy created)")
	} else {
		fmt.Println("Same node! Deep copy doesnt created")
	}
}
