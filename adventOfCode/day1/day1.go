package day1

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
	"strconv"
)

type Element struct {
	index    int
	value    int
	repeated int
}

type maxHeap []*Element

func (pq maxHeap) Len() int { return len(pq) }

func (pq maxHeap) Less(i, j int) bool {
	return pq[i].repeated > pq[j].repeated
}

func (pq maxHeap) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *maxHeap) Push(x any) {
	n := len(*pq)
	item := x.(*Element)
	item.index = n
	*pq = append(*pq, item)
}
func (pq *maxHeap) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // don't stop the GC from reclaiming the item eventually
	item.index = -1 // for safety
	*pq = old[0 : n-1]
	return item
}

func Ejercicio_dia_1() {
	file, err := os.Open("input1.txt")

	if err != nil {
		fmt.Println("error opening file: ", err)
		return
	}

	scanner := bufio.NewScanner(file)

	mapita := make(map[int]int)
	//just use a maxHeap
	for scanner.Scan() {
		line := scanner.Text()
		num, err := strconv.Atoi(line)

		if err != nil {
			fmt.Println("error parsing number: ", err, " string was: ", line)
			return
		}
		mapita[num]++
	}

	var mh maxHeap
	heap.Init(&mh)

	//return the first 3 elements of the heap. and multiply them and thats it
	for numVal, repeatedTimes := range mapita {
		newElement := &Element{
			value:    numVal,
			repeated: repeatedTimes,
		}
		heap.Push(&mh, newElement)
	}

	acumulate := 1
	fmt.Println("terminando")
	for i := 0; i < 4; i++ {
		e := heap.Pop(&mh).(*Element)
		acumulate *= e.value
		fmt.Printf("value: %d repeated: %d \n", e.value, e.repeated)
	}

	fmt.Println("final: ", acumulate)

}
