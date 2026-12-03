package main

import "fmt"

//sam
// func kSmallestPairs(nums1 []int, nums2 []int, k int) [][]int {
// 	fmt.Println(nums1, nums2, k)
// 	res := [][]int{}

// 	for i := 0; i < len(nums1); i++ {
// 		for j := 0; j < len(nums2); j++ {
// 			add := []int{nums1[i], nums2[j]}
// 			res = append(res, add)
// 		}

// 		fmt.Println(res)
// 	}

// 	return res
// }

// sprosil
type Node struct {
	i, j int
}

type MinHeap struct {
	data  []Node
	nums1 []int
	nums2 []int
}

func (h *MinHeap) push(n Node) {
	h.data = append(h.data, n)
	h.siftUp(len(h.data) - 1)
}

func (h *MinHeap) pop() Node {
	if len(h.data) == 0 {
		return Node{}
	}
	top := h.data[0]
	h.data[0] = h.data[len(h.data)-1]
	h.data = h.data[:len(h.data)-1]
	h.siftDown(0)
	return top
}

func (h *MinHeap) siftUp(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if h.nums1[h.data[i].i]+h.nums2[h.data[i].j] < h.nums1[h.data[parent].i]+h.nums2[h.data[parent].j] {
			h.data[i], h.data[parent] = h.data[parent], h.data[i]
			i = parent
		} else {
			break
		}
	}
}

func (h *MinHeap) siftDown(i int) {
	for {
		left := 2*i + 1
		right := 2*i + 2
		smallest := i

		if left < len(h.data) && h.nums1[h.data[left].i]+h.nums2[h.data[left].j] < h.nums1[h.data[smallest].i]+h.nums2[h.data[smallest].j] {
			smallest = left
		}
		if right < len(h.data) && h.nums1[h.data[right].i]+h.nums2[h.data[right].j] < h.nums1[h.data[smallest].i]+h.nums2[h.data[smallest].j] {
			smallest = right
		}

		if smallest == i {
			break
		}

		h.data[i], h.data[smallest] = h.data[smallest], h.data[i]
		i = smallest
	}
}

func kSmallestPairs(nums1 []int, nums2 []int, k int) [][]int {
	if len(nums1) == 0 || len(nums2) == 0 {
		return [][]int{}
	}

	h := &MinHeap{
		data:  make([]Node, 0),
		nums1: nums1,
		nums2: nums2,
	}

	visited := make(map[[2]int]bool)

	res := [][]int{}

	h.push(Node{0, 0})
	visited[[2]int{0, 0}] = true

	for len(res) < k && len(h.data) > 0 {
		best := h.pop()
		i, j := best.i, best.j
		res = append(res, []int{nums1[i], nums2[j]})

		if i+1 < len(nums1) && !visited[[2]int{i + 1, j}] {
			h.push(Node{i + 1, j})
			visited[[2]int{i + 1, j}] = true
		}

		if j+1 < len(nums2) && !visited[[2]int{i, j + 1}] {
			h.push(Node{i, j + 1})
			visited[[2]int{i, j + 1}] = true
		}
	}

	return res
}

func main() {
	nums1 := []int{1, 7, 11}
	nums2 := []int{2, 4, 6}
	k := 3

	fmt.Println(kSmallestPairs(nums1, nums2, k))
}
