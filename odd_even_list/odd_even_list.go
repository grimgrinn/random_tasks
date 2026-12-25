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

// sam
func oddEvenList(head *ListNode) *ListNode {
	fmt.Println(head)

	fmt.Println(head.Next, head.Val)

	curr := head

	for i := 1; curr != nil; i++ {

		fmt.Println(curr.Val)

		if i%2 == 0 {
			fmt.Println(i, "even")
			curr.Val, curr.Next.Val = curr.Next.Val, curr.Val
			curr.Next, curr.Next.Next = curr.Next.Next, curr.Next
		} else {
			fmt.Println(i, "odd")
		}
		curr = curr.Next
	}

	return head
}

// sprocsil
func oddEvenList1(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}

	odd := head
	even := head.Next
	evenHead := even

	for even != nil && even.Next != nil {
		odd.Next = even.Next // нечетный цепляется через одного
		odd = odd.Next       // двигаем odd
		even.Next = odd.Next // четный цепляется через одного
		even = even.Next
	}
	odd.Next = evenHead // прицепляем четные в конец
	return head
}

func main() {
	nums := []int{1, 2, 3, 4, 5}
	head := createList(nums)

	fmt.Print("Вход: ")
	printList(head)

	res := oddEvenList1(head)

	fmt.Print("Выход: ")
	printList(res)
}
