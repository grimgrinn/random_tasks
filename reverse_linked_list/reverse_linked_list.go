package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func createList(nums []int) *ListNode {
	if len(nums) == 0 {
		return nil
	}

	head := &ListNode{Val: nums[0]}
	curr := head

	for i := 1; i < len(nums); i++ {
		curr.Next = &ListNode{Val: nums[i]}
		curr = curr.Next
	}

	return head
}

func printList(head *ListNode) {
	fmt.Print("[")
	for curr := head; curr != nil; curr = curr.Next {
		fmt.Print(curr.Val)
		if curr.Next != nil {
			fmt.Print(" ")
		}
	}
	fmt.Println("]")
}

func reverseList(head *ListNode) *ListNode {

	fmt.Println(head)

	var prev *ListNode
	curr := head

	for curr != nil {
		next := curr.Next
		curr.Next = prev
		prev = curr
		curr = next

	}

	return prev
}

func main() {
	nums := []int{1, 2, 3, 4, 5}
	list := createList(nums)

	fmt.Println("Bylo: ")
	printList(list)

	res := reverseList(list)
	fmt.Println("Stalo: ")
	printList(res)
}
