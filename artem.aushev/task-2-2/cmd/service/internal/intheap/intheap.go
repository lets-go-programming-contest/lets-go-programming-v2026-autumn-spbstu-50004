package intheap

import "fmt"

type MaxHeap []int

func (mh *MaxHeap) Swap(firstIdx, secondIdx int) {
	size := mh.Len()
	if firstIdx < 0 || secondIdx < 0 || firstIdx >= size || secondIdx >= size {
		fmt.Println("Out of bound")

		return
	}

	(*mh)[firstIdx], (*mh)[secondIdx] = (*mh)[secondIdx], (*mh)[firstIdx]
}

func (mh *MaxHeap) Less(firstIdx, secondIdx int) bool {
	size := mh.Len()
	if firstIdx < 0 || secondIdx < 0 || firstIdx >= size || secondIdx >= size {
		fmt.Println("Out of bound")

		return false
	}

	return (*mh)[firstIdx] > (*mh)[secondIdx]
}

func (mh *MaxHeap) Len() int {
	return len(*mh)
}

func (mh *MaxHeap) Pop() any {
	items := *mh
	lastIdx := len(items) - 1
	topElement := items[lastIdx]
	*mh = items[:lastIdx]

	return topElement
}

func (mh *MaxHeap) Push(item any) {
	number, valid := item.(int)
	if !valid {
		return
	}

	*mh = append(*mh, number)
}
