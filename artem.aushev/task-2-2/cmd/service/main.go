package main

import (
	"container/heap"
	"fmt"

	intheap "task-2-2/cmd/service/internal/intheap"
)

func main() {
	var totalItems int

	if _, scanErr := fmt.Scanf("%d", &totalItems); scanErr != nil {
		fmt.Println(scanErr.Error() + ": the format of count is wrong")

		return
	}

	storage := &intheap.MaxHeap{}
	heap.Init(storage)

	for range totalItems {
		var currentVal int

		if _, scanErr := fmt.Scanf("%d", &currentVal); scanErr != nil {
			fmt.Println(scanErr.Error() + ": the format of number is wrong")

			return
		}

		heap.Push(storage, currentVal)
	}

	var targetRank int

	if _, scanErr := fmt.Scanf("%d", &targetRank); scanErr != nil {
		fmt.Println(scanErr.Error() + ": the format of position is wrong")

		return
	}

	if targetRank > totalItems {
		fmt.Println("The position is too big if compare with count")

		return
	}

	for step := 1; step < targetRank; step++ {
		heap.Pop(storage)
	}

	answer := heap.Pop(storage)

	fmt.Println(answer)
}
